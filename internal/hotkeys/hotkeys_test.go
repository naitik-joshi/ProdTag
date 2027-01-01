//go:build windows || (darwin && cgo) || (linux && cgo)

package hotkeys

import (
	"ProdTag/internal/core"
	"testing"
	"time"
)

func muteOn(key string) core.HotkeySettings {
	return core.HotkeySettings{ToggleMute: core.HotkeyBinding{Enabled: true, Modifiers: []string{"Ctrl", "Alt", "Shift"}, Key: key}}
}

func registerMute(t *testing.T, manager *Manager, key string, callback func(string)) string {
	t.Helper()
	for _, status := range manager.Register(muteOn(key), callback) {
		if status.Action == "toggleMute" {
			if status.Registered != (status.Error == "") {
				t.Fatalf("status = %+v", status)
			}
			return status.Error
		}
	}
	t.Fatal("no status for toggleMute")
	return ""
}

func within(t *testing.T, what string, action func()) {
	t.Helper()
	done := make(chan struct{})
	go func() { action(); close(done) }()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatalf("%s never finished", what)
	}
}

// TestRealKeyPresses presses keys on this machine, so it runs only where
// requirePresses allows it.
func TestRealKeyPresses(t *testing.T) {
	requirePresses(t)
	presses := make(chan string, 16)
	expect := func(what, want string) {
		t.Helper()
		select {
		case got := <-presses:
			if got != want {
				t.Fatalf("%s: got %q, want %q", what, got, want)
			}
		case <-time.After(3 * time.Second):
			if want != "" {
				t.Fatalf("%s: no press arrived", what)
			}
		}
	}
	var first, second Manager
	defer first.Close()
	defer second.Close()
	// Registering again from inside the callback is what a config change does.
	callback := func(action string) {
		first.Register(muteOn("F9"), func(action string) { presses <- "again " + action })
		presses <- action
	}
	if problem := registerMute(t, &first, "F9", callback); problem != "" {
		t.Fatal(problem)
	}
	press(t, "F9")
	expect("first press", "toggleMute")
	press(t, "F9")
	expect("after registering again", "again toggleMute")
	withLockKeys(t, func() {
		press(t, "F9")
		expect("with Num Lock changed", "again toggleMute")
	})

	if problem := registerMute(t, &second, "F9", callback); problem != errInUse.Error() {
		t.Fatalf("a taken shortcut gave %q", problem)
	}
	within(t, "closing", first.Close)
	press(t, "F9")
	expect("after closing", "")
	if problem := registerMute(t, &second, "F9", func(action string) { presses <- "second " + action }); problem != "" {
		t.Fatalf("the shortcut was not given back: %s", problem)
	}
	press(t, "F9")
	expect("new owner", "second toggleMute")
}

func TestUnknownKeysAreRefused(t *testing.T) {
	for _, key := range []string{"", "F0", "F13", "é", "ESCAPE"} {
		if release, err := grab([]string{"Ctrl"}, key, func() {}); err == nil {
			release()
			t.Errorf("%q was accepted", key)
		}
	}
	if _, err := grab([]string{"Hyper"}, "A", func() {}); err == nil {
		t.Error("an unknown modifier was accepted")
	}
}
