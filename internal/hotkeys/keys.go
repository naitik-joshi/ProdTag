//go:build windows || (linux && cgo)

package hotkeys

import (
	"errors"
	"strconv"
	"strings"
)

// keyCodes are the platform's numbers for the keys that are not a single
// letter or digit. The function keys follow f1 in order.
type keyCodes struct {
	named  map[string]uintptr
	f1     uintptr
	letter func(byte) uintptr
}

func (codes keyCodes) find(key string) (uintptr, error) {
	if code, ok := codes.named[key]; ok {
		return code, nil
	}
	if len(key) == 1 && (key[0] >= 'A' && key[0] <= 'Z' || key[0] >= '0' && key[0] <= '9') {
		return codes.letter(key[0]), nil
	}
	if number, err := strconv.Atoi(strings.TrimPrefix(key, "F")); err == nil && strings.HasPrefix(key, "F") && number >= 1 && number <= 12 {
		return codes.f1 + uintptr(number-1), nil
	}
	return 0, errors.New("unsupported hotkey key " + key)
}

func modifierMask(names []string, masks map[string]uintptr) (uintptr, error) {
	result := uintptr(0)
	for _, name := range names {
		mask, ok := masks[name]
		if !ok {
			return 0, errors.New("unsupported modifier " + name)
		}
		result |= mask
	}
	return result, nil
}
