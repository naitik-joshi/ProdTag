package core

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"runtime"
	"sort"
	"strings"
)

var hotkeyActions = []string{"stopAudio", "toggleListening", "toggleMute", "openApp"}

var hotkeyLabels = map[string]string{"stopAudio": "Stop sound", "toggleListening": "Pause or resume", "toggleMute": "Mute or unmute", "openApp": "Open ProdTag"}

func (settings *HotkeySettings) UnmarshalJSON(data []byte) error {
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	bindings := map[string]*HotkeyBinding{
		"stopAudio": &settings.StopAudio, "toggleListening": &settings.ToggleListening,
		"toggleMute": &settings.ToggleMute, "openApp": &settings.OpenApp,
	}
	for action, target := range bindings {
		value := raw[action]
		if len(value) == 0 || string(value) == "null" {
			continue
		}
		var legacy string
		if json.Unmarshal(value, &legacy) == nil {
			*target = ParseHotkeyDisplay(legacy)
			continue
		}
		if err := json.Unmarshal(value, target); err != nil {
			return err
		}
	}
	return nil
}

func ParseHotkeyDisplay(value string) HotkeyBinding {
	parts := strings.Split(strings.TrimSpace(value), "+")
	if len(parts) < 2 || strings.TrimSpace(value) == "" {
		return HotkeyBinding{Modifiers: []string{}}
	}
	return HotkeyBinding{Enabled: true, Modifiers: parts[:len(parts)-1], Key: parts[len(parts)-1], Display: strings.TrimSpace(value)}
}

func normalizeHotkeySettings(settings *HotkeySettings) {
	for _, binding := range []*HotkeyBinding{&settings.StopAudio, &settings.ToggleListening, &settings.ToggleMute, &settings.OpenApp} {
		if binding.Modifiers == nil {
			binding.Modifiers = []string{}
		}
		binding.Key = strings.ToUpper(strings.TrimSpace(binding.Key))
		for i := range binding.Modifiers {
			binding.Modifiers[i] = normalizeModifier(binding.Modifiers[i])
		}
		binding.Modifiers = uniqueStrings(binding.Modifiers)
		if binding.Key == "" || len(binding.Modifiers) == 0 {
			binding.Enabled = false
		}
		binding.Display = FormatHotkey(*binding)
	}
}

func ValidateHotkeySettings(settings HotkeySettings) error {
	normalizeHotkeySettings(&settings)
	seen := map[string]string{}
	bindings := map[string]HotkeyBinding{"stopAudio": settings.StopAudio, "toggleListening": settings.ToggleListening, "toggleMute": settings.ToggleMute, "openApp": settings.OpenApp}
	for _, action := range hotkeyActions {
		binding := bindings[action]
		if !binding.Enabled {
			continue
		}
		if binding.Key == "" || len(binding.Modifiers) == 0 {
			return errors.New("enabled hotkeys need a modifier and key")
		}
		key := strings.ToLower(FormatHotkey(binding))
		if existing, ok := seen[key]; ok {
			return fmt.Errorf("duplicate hotkey: %s is already used for %s", FormatHotkey(binding), hotkeyLabels[existing])
		}
		seen[key] = action
	}
	return nil
}

func FormatHotkey(binding HotkeyBinding) string {
	if binding.Key == "" || len(binding.Modifiers) == 0 {
		return ""
	}
	mods := append([]string(nil), binding.Modifiers...)
	sort.SliceStable(mods, func(i, j int) bool { return modifierOrder(mods[i]) < modifierOrder(mods[j]) })
	return strings.Join(append(mods, strings.ToUpper(binding.Key)), "+")
}

func normalizeModifier(value string) string {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "cmd", "command", "meta", "super":
		return "Meta"
	case "ctrl", "control":
		return "Ctrl"
	case "option", "alt":
		return "Alt"
	case "shift":
		return "Shift"
	default:
		return strings.TrimSpace(value)
	}
}
func modifierOrder(value string) int {
	switch normalizeModifier(value) {
	case "Ctrl":
		return 0
	case "Alt":
		return 1
	case "Shift":
		return 2
	case "Meta":
		return 3
	}
	return 4
}
func uniqueStrings(values []string) []string {
	seen := map[string]bool{}
	result := []string{}
	for _, value := range values {
		if value != "" && !seen[value] {
			seen[value] = true
			result = append(result, value)
		}
	}
	return result
}

// HotkeyCapability reports whether this session can register global hotkeys,
// and why not. It lives here so the shell helper need not link the GUI
// frameworks the hotkeys package depends on.
func HotkeyCapability() (bool, string) {
	switch runtime.GOOS {
	case "darwin", "windows":
		return true, ""
	case "linux":
		// A Wayland session usually has DISPLAY too, for older apps, but grabs
		// made there work only while one of those apps is in front.
		if os.Getenv("DISPLAY") != "" && os.Getenv("WAYLAND_DISPLAY") == "" {
			return true, ""
		}
		return false, "Global hotkeys need an X11 session. Wayland does not allow apps to register them."
	}
	return false, "Global hotkeys are not available on this platform."
}
