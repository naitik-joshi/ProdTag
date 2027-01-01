//go:build windows || (darwin && cgo) || (linux && cgo)

// Package hotkeys registers global hotkeys. Each platform provides grab, which
// reserves one combination, reports every press and returns a release function.
package hotkeys

import (
	"ProdTag/internal/agentipc"
	"ProdTag/internal/core"
	"errors"
	"sync"
)

var errInUse = errors.New("Another app or the system already uses this shortcut.")

type Manager struct {
	mu       sync.Mutex
	releases []func()
	statuses []agentipc.HotkeyStatus
}

func Capability() (bool, string) { return core.HotkeyCapability() }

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
		release, err := watch(item.binding, func() { callback(item.action) })
		if err != nil {
			status.Error = err.Error()
			statuses = append(statuses, status)
			continue
		}
		status.Registered = true
		m.releases = append(m.releases, release)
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
	for _, release := range m.releases {
		release()
	}
	m.releases = nil
}

// watch runs action on its own goroutine, because an action may lead to hotkeys
// being registered again, which waits for the platform's event loop to end.
func watch(binding core.HotkeyBinding, action func()) (func(), error) {
	presses := make(chan struct{}, 4)
	release, err := grab(binding.Modifiers, binding.Key, func() {
		select {
		case presses <- struct{}{}:
		default:
		}
	})
	if err != nil {
		return nil, err
	}
	go func() {
		for range presses {
			action()
		}
	}()
	return func() { release(); close(presses) }, nil
}
