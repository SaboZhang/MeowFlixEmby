//go:build windows

package daemon

import (
	"os/exec"
	"syscall"
)

const createNoWindow = 0x08000000

// hideProcessWindow keeps console helpers and managed sidecars from flashing
// or leaving a console window the user can accidentally close.
func hideProcessWindow(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{
		HideWindow:    true,
		CreationFlags: createNoWindow,
	}
}
