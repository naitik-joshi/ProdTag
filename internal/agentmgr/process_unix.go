//go:build !windows

package agentmgr

import (
	"os"
	"os/exec"
	"syscall"
)

func configureDetached(cmd *exec.Cmd) {
	cmd.Stdin = nil
	cmd.Stdout = nil
	cmd.Stderr = nil
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
}
func configureHidden(cmd *exec.Cmd) { cmd.Stdin = nil; cmd.Stdout = nil; cmd.Stderr = nil }
func homeDir() (string, error)      { return os.UserHomeDir() }
func processAlive(pid int) bool {
	err := syscall.Kill(pid, 0)
	return err == nil || err == syscall.EPERM
}
