//go:build !windows

package core

import "os/exec"

// HideWindow keeps console programs from flashing a window on Windows.
func HideWindow(*exec.Cmd) {}
