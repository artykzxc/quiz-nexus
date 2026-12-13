package connect

import (
	"os/exec"
	"syscall"
)

// Keep the desktop application in the foreground while the helper starts.
func configureWindow(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
}
