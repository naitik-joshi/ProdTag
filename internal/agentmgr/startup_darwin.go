//go:build darwin

package agentmgr

import (
	"ProdTag/internal/core"
	"errors"
	"os"
	"path/filepath"
)

func startupPath() (string, error) {
	home, err := homeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, "Library", "LaunchAgents", launchAgentLabel+".plist"), nil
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
	return os.WriteFile(path, []byte(MacLaunchAgentPlist(paths.AgentBinary)), 0o644)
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
