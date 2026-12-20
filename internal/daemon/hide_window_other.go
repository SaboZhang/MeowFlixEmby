//go:build !windows

package daemon

import "os/exec"

func hideProcessWindow(cmd *exec.Cmd) {}
