//go:build linux

package agentmgr

import (
	"ProdTag/internal/core"
	"errors"
	"os"
	"path/filepath"
)

func startupPath() (string, error) {
	base := os.Getenv("XDG_CONFIG_HOME")
	if base == "" {
		home, err := homeDir()
		if err != nil {
			return "", err
		}
		base = filepath.Join(home, ".config")
	}
	return filepath.Join(base, "autostart", "prodtag-agent.desktop"), nil
}
func setLaunchAtLogin(paths core.AppDataPaths, enabled bool) error {
	path, err := startupPath()
	if err != nil {
		return err
	}
	if !enabled {
		if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(LinuxAutostartDesktop(paths.AgentBinary)), 0o644)
}
func LaunchAtLoginStatus(core.AppDataPaths) (bool, error) {
	path, err := startupPath()
	if err != nil {
		return false, err
	}
	_, err = os.Stat(path)
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	return err == nil, err
}
