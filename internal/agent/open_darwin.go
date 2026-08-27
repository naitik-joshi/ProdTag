//go:build darwin

package agent

import "os/exec"

func openDesktopApp() error { return exec.Command("open", "-a", "ProdTag").Start() }
