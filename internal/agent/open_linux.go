//go:build linux

package agent

import "os/exec"

func openDesktopApp() error { return exec.Command("gtk-launch", "prodtag").Start() }
