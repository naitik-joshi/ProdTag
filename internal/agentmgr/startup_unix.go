//go:build !windows

package agentmgr

import (
	"ProdTag/internal/core"
	"errors"
	"os"
	"path/filepath"
	"runtime"
)

// startupFile returns where the login item lives and what it should contain.
func startupFile(paths core.AppDataPaths) (string, string, error) {
	if runtime.GOOS == "darwin" {
		home, err := os.UserHomeDir()
		return filepath.Join(home, "Library", "LaunchAgents", launchAgentLabel+".plist"), MacLaunchAgentPlist(paths.AgentBinary), err
	}
	base, err := os.UserConfigDir()
	return filepath.Join(base, "autostart", "prodtag-agent.desktop"), LinuxAutostartDesktop(paths.AgentBinary), err
}

func setLaunchAtLogin(paths core.AppDataPaths, enabled bool) error {
	path, content, err := startupFile(paths)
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
	return os.WriteFile(path, []byte(content), 0o644)
}

func LaunchAtLoginStatus(paths core.AppDataPaths) (bool, error) {
	path, _, err := startupFile(paths)
	if err != nil {
		return false, err
	}
	if _, err := os.Stat(path); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return false, nil
		}
		return false, err
	}
	return true, nil
}
