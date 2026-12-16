package internal

import (
	"syscall"
	"unsafe"
)

var (
	modAdvapi32               = syscall.NewLazyDLL("advapi32.dll")
	procOpenProcessToken      = modAdvapi32.NewProc("OpenProcessToken")
	procLookupPrivilegeValue  = modAdvapi32.NewProc("LookupPrivilegeValueW")
	procAdjustTokenPrivileges = modAdvapi32.NewProc("AdjustTokenPrivileges")

	modPowrProf                 = syscall.NewLazyDLL("powrprof.dll")
	procSetSuspendState         = modPowrProf.NewProc("SetSuspendState")
	modKernel32                 = syscall.NewLazyDLL("kernel32.dll")
	procSetThreadExecutionState = modKernel32.NewProc("SetThreadExecutionState")
)

const (
	tokenAdjustPrivileges = 0x0020
	tokenQuery            = 0x0008
	sePrivilegeEnabled    = 0x00000002
	seShutdownName        = "SeShutdownPrivilege"
)

type luid struct {
	LowPart  uint32
	HighPart int32
}

type luidAndAttributes struct {
	Luid       luid
	Attributes uint32
}

type tokenPrivileges struct {
	PrivilegeCount uint32
	Privileges     [1]luidAndAttributes
}

func enableShutdownPrivilege() error {
	var token syscall.Handle
	currentProc, err := syscall.GetCurrentProcess()
	if err != nil {
		return err
	}

	r1, _, err := procOpenProcessToken.Call(
		uintptr(currentProc),
		tokenAdjustPrivileges|tokenQuery,
		uintptr(unsafe.Pointer(&token)),
	)
	if r1 == 0 {
		return err
	}
	defer syscall.CloseHandle(token)

	privName, err := syscall.UTF16PtrFromString(seShutdownName)
	if err != nil {
		return err
	}

	var privLuid luid
	r1, _, err = procLookupPrivilegeValue.Call(
		0,
		uintptr(unsafe.Pointer(privName)),
		uintptr(unsafe.Pointer(&privLuid)),
	)
	if r1 == 0 {
		return err
	}

	tp := tokenPrivileges{
		PrivilegeCount: 1,
		Privileges: [1]luidAndAttributes{
			{
				Luid:       privLuid,
				Attributes: sePrivilegeEnabled,
			},
		},
	}

	r1, _, err = procAdjustTokenPrivileges.Call(
		uintptr(token),
		0,
		uintptr(unsafe.Pointer(&tp)),
		0,
		0,
		0,
	)
	if r1 == 0 {
		return err
	}
	return nil
}

const (
	esContinuous = 0x80000000
)

func windowsSleep() error {
	_ = enableShutdownPrivilege()

	procSetThreadExecutionState.Call(uintptr(esContinuous))

	// bHibernate = 0 (Sleep), bForce = 0, bWakeupEventsDisabled = 0
	ret, _, err := procSetSuspendState.Call(0, 0, 0)
	if ret == 0 {
		return err
	}
	return nil
}
