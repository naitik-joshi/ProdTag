//go:build windows

package hotkeys

import (
	"os"
	"strconv"
	"strings"
	"testing"
	"time"
)

var keybdEvent = user32.NewProc("keybd_event")

func requirePresses(t *testing.T) {
	t.Helper()
	if os.Getenv("CI") == "" {
		t.Skip("presses real keys")
	}
}

func press(t *testing.T, key string) {
	t.Helper()
	number, err := strconv.Atoi(strings.TrimPrefix(key, "F"))
	if err != nil {
		t.Fatal(err)
	}
	const keyUp = 2
	codes := []uintptr{0x11, 0x12, 0x10, windowsKeys.f1 + uintptr(number-1)} // Ctrl, Alt, Shift
	for _, code := range codes {
		_, _, _ = keybdEvent.Call(code, 0, 0, 0)
	}
	time.Sleep(30 * time.Millisecond)
	for i := len(codes) - 1; i >= 0; i-- {
		_, _, _ = keybdEvent.Call(codes[i], 0, keyUp, 0)
	}
}

// Lock keys do not affect hotkeys on Windows.
func withLockKeys(_ *testing.T, action func()) { action() }
