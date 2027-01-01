//go:build (!windows && !cgo) || (!windows && !darwin && !linux)

package hotkeys

import (
	"ProdTag/internal/agentipc"
	"ProdTag/internal/core"
)

type Manager struct{ statuses []agentipc.HotkeyStatus }

func Capability() (bool, string) { return false, "Global hotkeys are not available in this build." }
func (m *Manager) Register(settings core.HotkeySettings, _ func(string)) []agentipc.HotkeyStatus {
	message := "Global hotkeys are not available in this build."
	m.statuses = []agentipc.HotkeyStatus{
		{Action: "stopAudio", Display: core.FormatHotkey(settings.StopAudio), Enabled: settings.StopAudio.Enabled, Error: message},
		{Action: "toggleListening", Display: core.FormatHotkey(settings.ToggleListening), Enabled: settings.ToggleListening.Enabled, Error: message},
		{Action: "toggleMute", Display: core.FormatHotkey(settings.ToggleMute), Enabled: settings.ToggleMute.Enabled, Error: message},
		{Action: "openApp", Display: core.FormatHotkey(settings.OpenApp), Enabled: settings.OpenApp.Enabled, Error: message},
	}
	return m.Statuses()
}
func (m *Manager) Statuses() []agentipc.HotkeyStatus {
	return append([]agentipc.HotkeyStatus(nil), m.statuses...)
}
func (m *Manager) Close() {}
