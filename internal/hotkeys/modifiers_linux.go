//go:build linux && cgo

package hotkeys

import (
	"errors"
	"golang.design/x/hotkey"
	"strings"
)

func nativeModifiers(values []string) ([]hotkey.Modifier, error) {
	mods := []hotkey.Modifier{}
	for _, value := range values {
		switch strings.ToLower(value) {
		case "ctrl", "control":
			mods = append(mods, hotkey.ModCtrl)
		case "alt", "option":
			mods = append(mods, hotkey.Mod1)
		case "shift":
			mods = append(mods, hotkey.ModShift)
		case "meta", "command", "cmd", "super":
			mods = append(mods, hotkey.Mod4)
		default:
			return nil, errors.New("unsupported modifier " + value)
		}
	}
	return mods, nil
}
