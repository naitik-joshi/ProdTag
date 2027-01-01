package core

import (
	"encoding/json"
	"runtime"
	"strings"
	"testing"
)

func TestLegacyHotkeySettingsMigration(t *testing.T) {
	var settings HotkeySettings
	if err := json.Unmarshal([]byte(`{"stopAudio":"Ctrl+Shift+K"}`), &settings); err != nil {
		t.Fatal(err)
	}
	normalizeHotkeySettings(&settings)
	if !settings.StopAudio.Enabled || settings.StopAudio.Key != "K" || settings.StopAudio.Display != "Ctrl+Shift+K" {
		t.Fatalf("binding=%+v", settings.StopAudio)
	}
}
func TestHotkeyValidationRejectsDuplicateBindings(t *testing.T) {
	binding := HotkeyBinding{Enabled: true, Modifiers: []string{"Ctrl", "Shift"}, Key: "K"}
	settings := HotkeySettings{StopAudio: binding, ToggleMute: binding}
	if err := ValidateHotkeySettings(settings); err == nil || !strings.Contains(err.Error(), "duplicate") {
		t.Fatalf("err=%v", err)
	}
}
func TestHotkeyValidationAllowsUnassignedBindings(t *testing.T) {
	if err := ValidateHotkeySettings(HotkeySettings{}); err != nil {
		t.Fatal(err)
	}
}

func TestHotkeysNeedX11OnLinux(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("Linux only")
	}
	for _, session := range []struct {
		display, wayland string
		want             bool
	}{{":0", "", true}, {":0", "wayland-0", false}, {"", "", false}} {
		t.Setenv("DISPLAY", session.display)
		t.Setenv("WAYLAND_DISPLAY", session.wayland)
		if supported, message := HotkeyCapability(); supported != session.want || supported == (message != "") {
			t.Errorf("%+v: supported=%t %q", session, supported, message)
		}
	}
}
