//go:build cgo

package hotkeys

import (
	"ProdTag/internal/core"
	"os"
	"testing"

	"golang.design/x/hotkey/mainthread"
)

// macOS registers hotkeys on the main thread, which the agent keeps free too.
func TestMain(m *testing.M) { mainthread.Init(func() { os.Exit(m.Run()) }) }

func TestShortcutsAreTakenAndGivenBack(t *testing.T) {
	settings := core.HotkeySettings{ToggleMute: core.HotkeyBinding{Enabled: true, Modifiers: []string{"Ctrl", "Alt", "Shift", "Meta"}, Key: "F12"}}
	register := func(manager *Manager) (bool, string) {
		for _, status := range manager.Register(settings, func(string) {}) {
			if status.Action == "toggleMute" {
				return status.Registered, status.Error
			}
		}
		return false, "no status"
	}
	var first, second Manager
	defer first.Close()
	defer second.Close()
	for round := 0; round < 3; round++ { // Registering again replaces the old one.
		if ok, problem := register(&first); !ok {
			t.Fatal(problem)
		}
	}
	if ok, problem := register(&second); ok || problem != errInUse.Error() {
		t.Fatalf("a taken shortcut gave %t %q", ok, problem)
	}
	first.Close()
	if ok, problem := register(&second); !ok {
		t.Fatalf("the shortcut was not given back: %s", problem)
	}
}
