package core

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
)

// maxSocketPath stays under the 104-byte sun_path limit on macOS (108 on Linux).
const maxSocketPath = 100

func GetAppDataPaths() (AppDataPaths, error) { return appDataPaths(runtime.GOOS) }

func appDataPaths(goos string) (AppDataPaths, error) {
	configBase, err := os.UserConfigDir()
	if err != nil {
		return AppDataPaths{}, fmt.Errorf("find user config directory: %w", err)
	}
	name := "ProdTag"
	if goos == "linux" {
		name = "prodtag"
	}
	configDir := filepath.Join(configBase, name)
	dataDir := configDir
	if goos == "linux" {
		base, err := userDataDir()
		if err != nil {
			return AppDataPaths{}, err
		}
		dataDir = filepath.Join(base, name)
	}
	suffix := ""
	if goos == "windows" {
		suffix = ".exe"
	}
	bin := filepath.Join(dataDir, "bin")
	integrations := filepath.Join(dataDir, "integrations")
	return AppDataPaths{
		ConfigDir: configDir, DataDir: dataDir,
		ConfigFile:        filepath.Join(configDir, "config.json"),
		ShellFilterFile:   filepath.Join(configDir, "shell-filter.txt"),
		OriginalSoundsDir: filepath.Join(dataDir, "sounds", "originals"), ProcessedSoundsDir: filepath.Join(dataDir, "sounds", "processed"),
		LogsDir: filepath.Join(dataDir, "logs"), BinDir: bin, IntegrationsDir: integrations,
		HelperBinary: filepath.Join(bin, "prodtag-helper"+suffix), AgentBinary: filepath.Join(bin, "prodtag-agent"+suffix),
		ZshScript: filepath.Join(integrations, "prodtag.zsh"), BashScript: filepath.Join(integrations, "prodtag.bash"), PowerShellScript: filepath.Join(integrations, "prodtag.ps1"),
		RuntimeStateFile:   filepath.Join(dataDir, "runtime-state.json"),
		RuntimeVersionFile: filepath.Join(bin, "version"),
		AppLocationFile:    filepath.Join(dataDir, "app-location"),
		AgentEndpoint:      agentEndpoint(goos, dataDir, configDir), AgentLockFile: filepath.Join(dataDir, "agent.lock"),
	}, nil
}

func agentEndpoint(goos, dataDir, configDir string) string {
	hash := fmt.Sprintf("%x", sha256.Sum256([]byte(configDir)))[:12]
	if goos == "windows" {
		return `\\.\pipe\prodtag-agent-` + hash
	}
	endpoint := filepath.Join(dataDir, "agent.sock")
	if len(endpoint) > maxSocketPath {
		return filepath.Join(os.TempDir(), "prodtag-"+hash+".sock")
	}
	return endpoint
}

// EnsureAppData creates the per-user folders. They are private (0700) because
// the activity log contains commands the user typed.
func EnsureAppData() error {
	paths, err := GetAppDataPaths()
	if err != nil {
		return err
	}
	for _, dir := range []string{paths.ConfigDir, paths.DataDir, paths.OriginalSoundsDir, paths.ProcessedSoundsDir, paths.LogsDir, paths.BinDir, paths.IntegrationsDir} {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			return fmt.Errorf("create %s: %w", dir, err)
		}
	}
	if runtime.GOOS != "windows" {
		for _, dir := range []string{paths.ConfigDir, paths.DataDir} {
			if info, err := os.Stat(dir); err == nil && info.Mode().Perm()&0o077 != 0 {
				_ = os.Chmod(dir, 0o700)
			}
		}
	}
	if _, err := os.Stat(paths.ConfigFile); errors.Is(err, os.ErrNotExist) {
		if err := writeConfigFiles(paths, DefaultConfig()); err != nil {
			return err
		}
	}
	return nil
}

func userDataDir() (string, error) {
	if value := os.Getenv("XDG_DATA_HOME"); value != "" {
		return value, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	if home == "" {
		return "", errors.New("user home directory is empty")
	}
	return filepath.Join(home, ".local", "share"), nil
}
