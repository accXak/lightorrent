package internal

import (
	"fmt"
	"os/exec"
	"runtime"
	"sync"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/services/notifications"
)

type PowerAction string

const (
	PowerActionNone      PowerAction = ""
	PowerActionShutdown  PowerAction = "shutdown"
	PowerActionSleep     PowerAction = "sleep"
	PowerActionHibernate PowerAction = "hibernate"

	NotificationID   = "power:down"
	downDelaySeconds = 60
)

type PowerService struct {
	mu       sync.Mutex
	notifier *notifications.NotificationService
	onChange func(PowerAction)
	onTick   func(int)

	action PowerAction
	stopCh chan struct{}
}

func NewPowerService(
	notifier *notifications.NotificationService,
	onChange func(PowerAction),
	onTick func(int),
) *PowerService {
	ps := &PowerService{
		notifier: notifier,
		onChange: onChange,
		onTick:   onTick,
		action:   PowerActionNone,
	}

	return ps
}

func (ps *PowerService) GetAction() PowerAction {
	ps.mu.Lock()
	defer ps.mu.Unlock()
	return ps.action
}

func (ps *PowerService) Toggle(mode PowerAction) PowerAction {
	ps.mu.Lock()
	defer ps.mu.Unlock()

	ps.stopTimerLocked()

	ps.action = mode

	ps.notifyChangeLocked()
	return ps.action
}

func (ps *PowerService) Cancel() {
	ps.mu.Lock()
	defer ps.mu.Unlock()

	if ps.action == PowerActionNone && ps.stopCh == nil {
		return
	}
	ps.stopTimerLocked()
	ps.action = PowerActionNone
	ps.notifyChangeLocked()
}

func (ps *PowerService) Trigger() {
	ps.mu.Lock()
	defer ps.mu.Unlock()

	if ps.action == PowerActionNone || ps.stopCh != nil {
		return
	}

	action := ps.action
	ps.sendNotification(action)

	stopCh := make(chan struct{})
	ps.stopCh = stopCh

	ps.notifyTickLocked(downDelaySeconds)

	go ps.runCountdown(stopCh)
}

func (ps *PowerService) runCountdown(stopCh chan struct{}) {
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	remaining := downDelaySeconds

	for {
		select {
		case <-stopCh:
			return
		case <-ticker.C:
			remaining--

			ps.mu.Lock()
			if ps.stopCh != stopCh {
				ps.mu.Unlock()
				return
			}

			if remaining > 0 {
				ps.notifyTickLocked(remaining)
				ps.mu.Unlock()
				continue
			}

			action := ps.action
			ps.stopCh = nil
			ps.action = PowerActionNone
			ps.notifyTickLocked(0)
			ps.notifyChangeLocked()
			ps.mu.Unlock()

			if action != PowerActionNone {
				_ = executePowerCommand(action)
			}
			return
		}
	}
}

func (ps *PowerService) stopTimerLocked() {
	if ps.stopCh != nil {
		close(ps.stopCh)
		ps.stopCh = nil
		ps.notifyTickLocked(0)
	}
}

func (ps *PowerService) notifyChangeLocked() {
	if ps.onChange != nil {
		ps.onChange(ps.action)
	}
}

func (ps *PowerService) notifyTickLocked(seconds int) {
	if ps.onTick != nil {
		ps.onTick(seconds)
	}
}

func (ps *PowerService) sendNotification(action PowerAction) {
	if ps.notifier == nil {
		return
	}

	app := application.Get()

	var body string
	switch action {
	case PowerActionShutdown:
		body = "shutdown.shutdown"
	case PowerActionSleep:
		body = "shutdown.sleep"
	case PowerActionHibernate:
		body = "shutdown.hibernate"
	}

	app.Event.Emit("system:notification", NotificationID, "shutdown.title", body, "timeSensitive")
}

func executePowerCommand(action PowerAction) error {
	switch runtime.GOOS {
	case "windows":
		switch action {
		case PowerActionShutdown:
			return exec.Command("shutdown", "/s", "/t", "0").Run()
		case PowerActionHibernate:
			return exec.Command("shutdown", "/h").Run()
		case PowerActionSleep:
			return exec.Command("rundll32.exe", "powrprof.dll,SetSuspendState", "0,1,0").Run()
		}
	case "darwin":
		switch action {
		case PowerActionShutdown:
			return exec.Command("osascript", "-e", `tell app "System Events" to shut down`).Run()
		case PowerActionSleep, PowerActionHibernate:
			return exec.Command("pmset", "sleepnow").Run()
		}
	case "linux":
		switch action {
		case PowerActionShutdown:
			return exec.Command("systemctl", "poweroff").Run()
		case PowerActionSleep:
			return exec.Command("systemctl", "suspend").Run()
		case PowerActionHibernate:
			return windowsSleep()
		}
	}
	return fmt.Errorf("unsupported action %q on %s", action, runtime.GOOS)
}
