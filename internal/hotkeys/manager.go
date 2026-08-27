//go:build windows || (darwin && cgo) || (linux && cgo)

package hotkeys

import (
	"ProdTag/internal/agentipc"
	"ProdTag/internal/core"
	"errors"
	"os"
	"runtime"
	"strings"
	"sync"

	"golang.design/x/hotkey"
)

type Manager struct {
	mu         sync.Mutex
	registered []*hotkey.Hotkey
	statuses   []agentipc.HotkeyStatus
}

func Capability() (bool, string) {
	if runtime.GOOS == "linux" && os.Getenv("WAYLAND_DISPLAY") != "" && os.Getenv("DISPLAY") == "" {
		return false, "Global hotkeys require an X11 session; this Wayland session does not expose one."
	}
	if runtime.GOOS != "darwin" && runtime.GOOS != "windows" && runtime.GOOS != "linux" {
		return false, "Global hotkeys are unavailable on this platform."
	}
	return true, "Global hotkeys are available when the OS grants registration permission."
}

func (m *Manager) Register(settings core.HotkeySettings, callback func(string)) []agentipc.HotkeyStatus {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.unregisterLocked()
	supported, message := Capability()
	bindings := []struct {
		action  string
		binding core.HotkeyBinding
	}{
		{"stopAudio", settings.StopAudio}, {"toggleListening", settings.ToggleListening},
		{"toggleMute", settings.ToggleMute}, {"openApp", settings.OpenApp},
	}
	statuses := make([]agentipc.HotkeyStatus, 0, len(bindings))
	for _, item := range bindings {
		status := agentipc.HotkeyStatus{Action: item.action, Display: core.FormatHotkey(item.binding), Enabled: item.binding.Enabled}
		if !item.binding.Enabled {
			statuses = append(statuses, status)
			continue
		}
		if !supported {
			status.Error = message
			statuses = append(statuses, status)
			continue
		}
		mods, key, err := nativeBinding(item.binding)
		if err != nil {
			status.Error = err.Error()
			statuses = append(statuses, status)
			continue
		}
		hk := hotkey.New(mods, key)
		if err := hk.Register(); err != nil {
			status.Error = err.Error()
			statuses = append(statuses, status)
			continue
		}
		status.Registered = true
		m.registered = append(m.registered, hk)
		action := item.action
		go func() {
			for range hk.Keydown() {
				callback(action)
			}
		}()
		statuses = append(statuses, status)
	}
	m.statuses = statuses
	return append([]agentipc.HotkeyStatus(nil), statuses...)
}

func (m *Manager) Statuses() []agentipc.HotkeyStatus {
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([]agentipc.HotkeyStatus(nil), m.statuses...)
}
func (m *Manager) Close() { m.mu.Lock(); defer m.mu.Unlock(); m.unregisterLocked() }
func (m *Manager) unregisterLocked() {
	for _, hk := range m.registered {
		_ = hk.Unregister()
	}
	m.registered = nil
}

func nativeBinding(binding core.HotkeyBinding) ([]hotkey.Modifier, hotkey.Key, error) {
	mods, err := nativeModifiers(binding.Modifiers)
	if err != nil {
		return nil, 0, err
	}
	key, ok := nativeKey(strings.ToUpper(binding.Key))
	if !ok {
		return nil, 0, errors.New("unsupported hotkey key " + binding.Key)
	}
	return mods, key, nil
}

func nativeKey(key string) (hotkey.Key, bool) {
	keys := map[string]hotkey.Key{
		"A": hotkey.KeyA, "B": hotkey.KeyB, "C": hotkey.KeyC, "D": hotkey.KeyD, "E": hotkey.KeyE, "F": hotkey.KeyF,
		"G": hotkey.KeyG, "H": hotkey.KeyH, "I": hotkey.KeyI, "J": hotkey.KeyJ, "K": hotkey.KeyK, "L": hotkey.KeyL,
		"M": hotkey.KeyM, "N": hotkey.KeyN, "O": hotkey.KeyO, "P": hotkey.KeyP, "Q": hotkey.KeyQ, "R": hotkey.KeyR,
		"S": hotkey.KeyS, "T": hotkey.KeyT, "U": hotkey.KeyU, "V": hotkey.KeyV, "W": hotkey.KeyW, "X": hotkey.KeyX,
		"Y": hotkey.KeyY, "Z": hotkey.KeyZ, "0": hotkey.Key0, "1": hotkey.Key1, "2": hotkey.Key2, "3": hotkey.Key3,
		"4": hotkey.Key4, "5": hotkey.Key5, "6": hotkey.Key6, "7": hotkey.Key7, "8": hotkey.Key8, "9": hotkey.Key9,
		"SPACE": hotkey.KeySpace,
	}
	value, ok := keys[key]
	return value, ok
}
