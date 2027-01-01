package integrations

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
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
	data, err := os.ReadFile(path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	content := string(data)
	switch markerState(content) {
	case ProfilePartial:
		return errPartialBlock
	case ProfileConfigured:
		start, end := blockRange(content)
		if content[start:end] == block {
			return nil
		}
		return os.WriteFile(path, []byte(content[:start]+block+content[end:]), 0o600)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	if len(data) > 0 {
		backup := path + ".prodtag-backup"
		if _, err := os.Stat(backup); errors.Is(err, os.ErrNotExist) {
			if err := os.WriteFile(backup, data, 0o600); err != nil {
				return err
			}
		}
	}
	content = strings.TrimRight(content, "\r\n")
	if content != "" {
		content += "\n\n"
	}
	return os.WriteFile(path, []byte(content+block+"\n"), 0o600)
}

// RemoveMarkedBlock undoes InstallMarkedBlock.
func RemoveMarkedBlock(path string) error {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	content := string(data)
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
		before += "\n"
		if after != "" {
			before += "\n"
		}
	}
	return os.WriteFile(path, []byte(before+after), 0o600)
}

func DetectMarkerState(path string) string {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return ProfileMissing
	}
	if err != nil {
		return ProfileUnreadable
	}
	return markerState(string(data))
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
