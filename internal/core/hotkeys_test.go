package core

import (
	"encoding/json"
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
