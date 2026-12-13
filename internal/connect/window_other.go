//go:build !windows

package connect

import "os/exec"

func configureWindow(*exec.Cmd) {}
