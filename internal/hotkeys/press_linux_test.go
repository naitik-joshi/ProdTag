//go:build linux && cgo

package hotkeys

import (
	"os"
	"os/exec"
	"strings"
	"testing"
)

func requirePresses(t *testing.T) {
	t.Helper()
	if _, err := exec.LookPath("xdotool"); err != nil || os.Getenv("DISPLAY") == "" {
		t.Skip("needs an X11 display and xdotool")
	}
	if supported, message := Capability(); !supported {
		t.Skip(message)
	}
}

func xdotool(t *testing.T, keys string) {
	t.Helper()
	if output, err := exec.Command("xdotool", "key", keys).CombinedOutput(); err != nil {
		t.Fatalf("xdotool: %v %s", err, strings.TrimSpace(string(output)))
	}
}

func press(t *testing.T, key string) { t.Helper(); xdotool(t, "ctrl+alt+shift+"+key) }

func withLockKeys(t *testing.T, action func()) {
	t.Helper()
	xdotool(t, "Num_Lock")
	defer xdotool(t, "Num_Lock")
	action()
}

// The agent must start on a machine with no display at all.
func TestWithoutDisplay(t *testing.T) {
	t.Setenv("DISPLAY", "")
	if release, err := grab([]string{"Ctrl"}, "F9", func() {}); err == nil {
		release()
		t.Fatal("a hotkey was registered without a display")
	}
}
