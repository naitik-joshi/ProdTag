//go:build !windows

package agentmgr

import (
	"os/exec"
	"syscall"
)

// configureDetached puts the agent in its own session so it outlives the app.
func configureDetached(cmd *exec.Cmd) { cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true} }
