package integrations

import (
	"bytes"
	"encoding/binary"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf16"
)

const MarkerStart = "# >>> ProdTag >>>"
const MarkerEnd = "# <<< ProdTag <<<"

// Profile states.
const (
	ProfileMissing       = "missing"
	ProfileUnreadable    = "unreadable"
	ProfileNotConfigured = "not_configured"
	ProfileConfigured    = "configured"
	ProfilePartial       = "partial"
)

var errPartialBlock = errors.New("the ProdTag block in this profile is incomplete; delete the lines around \"" + MarkerStart + "\" and try again")

// InstallMarkedBlock adds block to a shell profile, or updates it in place.
// Everything outside the markers is left exactly as it was, and the original
// file is backed up once.
func InstallMarkedBlock(path, block string) error {
	content, encode, err := readProfile(path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	newline := newlineOf(content)
	block = strings.ReplaceAll(block, "\n", newline)
	switch markerState(content) {
	case ProfilePartial:
		return errPartialBlock
	case ProfileConfigured:
		start, end := blockRange(content)
		if content[start:end] == block {
			return nil
		}
		return os.WriteFile(path, encode(content[:start]+block+content[end:]), 0o600)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	if content != "" {
		backup := path + ".prodtag-backup"
		if _, err := os.Stat(backup); errors.Is(err, os.ErrNotExist) {
			if err := os.WriteFile(backup, encode(content), 0o600); err != nil {
				return err
			}
		}
	}
	content = strings.TrimRight(content, "\r\n")
	if content != "" {
		content += newline + newline
	}
	return os.WriteFile(path, encode(content+block+newline), 0o600)
}

// RemoveMarkedBlock undoes InstallMarkedBlock.
func RemoveMarkedBlock(path string) error {
	content, encode, err := readProfile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	switch markerState(content) {
	case ProfilePartial:
		return errPartialBlock
	case ProfileNotConfigured:
		return nil
	}
	start, end := blockRange(content)
	before := strings.TrimRight(content[:start], "\r\n")
	after := strings.TrimLeft(content[end:], "\r\n")
	if before != "" {
		newline := newlineOf(content)
		before += newline
		if after != "" {
			before += newline
		}
	}
	return os.WriteFile(path, encode(before+after), 0o600)
}

// readProfile returns a profile's text and a function that turns text back into
// the file's own encoding. ">> $PROFILE" in Windows PowerShell makes UTF-16
// files, and adding plain text to one would ruin it.
func readProfile(path string) (string, func(string) []byte, error) {
	data, err := os.ReadFile(path)
	var order interface {
		binary.ByteOrder
		binary.AppendByteOrder
	}
	switch {
	case len(data)%2 == 0 && bytes.HasPrefix(data, []byte{0xFF, 0xFE}):
		order = binary.LittleEndian
	case len(data)%2 == 0 && bytes.HasPrefix(data, []byte{0xFE, 0xFF}):
		order = binary.BigEndian
	default:
		return string(data), func(text string) []byte { return []byte(text) }, err
	}
	units := make([]uint16, 0, len(data)/2)
	for i := 0; i < len(data); i += 2 {
		units = append(units, order.Uint16(data[i:]))
	}
	return string(utf16.Decode(units)), func(text string) []byte {
		encoded := []byte{}
		for _, unit := range utf16.Encode([]rune(text)) {
			encoded = order.AppendUint16(encoded, unit)
		}
		return encoded
	}, err
}

func newlineOf(content string) string {
	if strings.Contains(content, "\r\n") {
		return "\r\n"
	}
	return "\n"
}

func DetectMarkerState(path string) string {
	content, _, err := readProfile(path)
	if errors.Is(err, os.ErrNotExist) {
		return ProfileMissing
	}
	if err != nil {
		return ProfileUnreadable
	}
	return markerState(content)
}

func markerState(content string) string {
	starts, ends := strings.Count(content, MarkerStart), strings.Count(content, MarkerEnd)
	switch {
	case starts == 0 && ends == 0:
		return ProfileNotConfigured
	case starts == 1 && ends == 1 && strings.Index(content, MarkerStart) < strings.Index(content, MarkerEnd):
		return ProfileConfigured
	}
	return ProfilePartial
}

func blockRange(content string) (int, int) {
	return strings.Index(content, MarkerStart), strings.Index(content, MarkerEnd) + len(MarkerEnd)
}
