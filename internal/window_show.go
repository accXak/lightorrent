package internal

import (
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
)

func ShowWindow() {
	app := application.Get()
	if app == nil {
		return
	}

	var win *application.WebviewWindow
	if all := app.Window.GetAll(); len(all) > 0 {
		win, _ = all[0].(*application.WebviewWindow)
	}

	if win != nil {
		win.Show()
		win.Restore()

		win.SetAlwaysOnTop(true)
		win.Focus()
		time.AfterFunc(100*time.Millisecond, func() {
			win.SetAlwaysOnTop(false)
		})
	}
}
