//go:build windows

package agent

import "os/exec"

func openDesktopApp() error { return exec.Command("cmd", "/c", "start", "", "ProdTag").Start() }
