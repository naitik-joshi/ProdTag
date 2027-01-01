//go:build cgo

package hotkeys

import (
	"os"
	"os/exec"
	"strings"
	"testing"
)

var macTestKeys = map[string]string{"F9": "101"}

func sendKey(key string) (string, error) {
	output, err := exec.Command("osascript", "-e", `tell application "System Events" to key code `+macTestKeys[key]+` using {control down, option down, shift down}`).CombinedOutput()
	return strings.TrimSpace(string(output)), err
}

func requirePresses(t *testing.T) {
	t.Helper()
	if os.Getenv("CI") == "" {
		t.Skip("presses real keys")
	}
	if output, err := sendKey("F9"); err != nil {
		t.Skipf("this machine does not let tests press keys: %s", output)
	}
}

func press(t *testing.T, key string) {
	t.Helper()
	if output, err := sendKey(key); err != nil {
		t.Fatalf("press %s: %v %s", key, err, output)
	}
}

func withLockKeys(_ *testing.T, action func()) { action() }
