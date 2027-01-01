package core

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

const ConfigVersion = 5

const defaultVolume = 80

// errConfigUnreadable marks content that exists but is not valid config JSON.
var errConfigUnreadable = errors.New("config is unreadable")

// LoadConfigSnapshot reads config without locking: writers replace the file
// atomically, so readers always see one complete version.
func LoadConfigSnapshot() (ConfigSnapshot, error) {
	if err := EnsureAppData(); err != nil {
		return ConfigSnapshot{}, err
	}
	paths, err := GetAppDataPaths()
	if err != nil {
		return ConfigSnapshot{}, err
	}
	config, err := ReadConfig(paths.ConfigFile)
	if errors.Is(err, errConfigUnreadable) {
		err = withConfigLock(paths, func() error {
			var recoverErr error
			config, recoverErr = readOrRecoverConfig(paths)
			return recoverErr
		})
	}
	if err != nil {
		return ConfigSnapshot{}, err
	}
	if err := ensureShellFilter(paths, config); err != nil {
		return ConfigSnapshot{}, err
	}
	return ConfigSnapshot{Config: config, Paths: paths}, nil
}

// UpdateConfig applies mutate to the latest config while holding a lock shared
// by the app, the agent and the helper, so concurrent changes never clobber
// each other. Returning an error from mutate leaves the file untouched.
func UpdateConfig(mutate func(*AppConfig) error) (ConfigSnapshot, error) {
	if err := EnsureAppData(); err != nil {
		return ConfigSnapshot{}, err
	}
	paths, err := GetAppDataPaths()
	if err != nil {
		return ConfigSnapshot{}, err
	}
	var saved AppConfig
	err = withConfigLock(paths, func() error {
		config, err := readOrRecoverConfig(paths)
		if err != nil {
			return err
		}
		if err := mutate(&config); err != nil {
			return err
		}
		saved = NormalizeConfig(config)
		saved.UpdatedAt = nowStamp()
		return writeConfigFiles(paths, saved)
	})
	if err != nil {
		return ConfigSnapshot{}, err
	}
	return ConfigSnapshot{Config: saved, Paths: paths}, nil
}

// SaveConfig replaces the whole config. Prefer UpdateConfig for changes.
func SaveConfig(config AppConfig) (ConfigSnapshot, error) {
	return UpdateConfig(func(current *AppConfig) error {
		*current = config
		return nil
	})
}

func withConfigLock(paths AppDataPaths, action func() error) error {
	return withFileLock(paths.ConfigFile+".lock", action)
}

func writeConfigFiles(paths AppDataPaths, config AppConfig) error {
	if previous, err := os.ReadFile(paths.ConfigFile); err == nil && json.Valid(previous) {
		_ = os.WriteFile(backupPath(paths), previous, 0o600)
	}
	if err := writeJSON(paths.ConfigFile, config, true); err != nil {
		return err
	}
	return writeShellFilter(paths.ShellFilterFile, config)
}

// readOrRecoverConfig falls back to the previous good version, then to
// defaults, when config.json is damaged. The damaged file is kept for
// inspection. Callers must hold the config lock.
func readOrRecoverConfig(paths AppDataPaths) (AppConfig, error) {
	config, err := ReadConfig(paths.ConfigFile)
	if err == nil || !errors.Is(err, errConfigUnreadable) {
		return config, err
	}
	if err := os.Rename(paths.ConfigFile, paths.ConfigFile+".corrupt"); err != nil {
		return AppConfig{}, fmt.Errorf("set aside damaged config: %w", err)
	}
	config, err = ReadConfig(backupPath(paths))
	if err != nil {
		config = DefaultConfig()
	}
	return config, writeConfigFiles(paths, config)
}

func backupPath(paths AppDataPaths) string { return paths.ConfigFile + ".bak" }

// legacyToggles are switches removed in version 5. They overlapped with
// Listening and Muted, so their "off" positions fold into those.
type legacyToggles struct {
	EventEngineEnabled    *bool `json:"eventEngineEnabled"`
	PlaybackEnabled       *bool `json:"playbackEnabled"`
	LaunchHelperAtStartup bool  `json:"launchHelperAtStartup"`
}

func ReadConfig(path string) (AppConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return AppConfig{}, fmt.Errorf("read config: %w", err)
	}
	var config AppConfig
	if err := json.Unmarshal(data, &config); err != nil {
		return AppConfig{}, fmt.Errorf("%w: %v", errConfigUnreadable, err)
	}
	if config.Version < 5 {
		var legacy legacyToggles
		_ = json.Unmarshal(data, &legacy)
		if legacy.EventEngineEnabled != nil && !*legacy.EventEngineEnabled {
			config.Listening = false
		}
		if legacy.PlaybackEnabled != nil && !*legacy.PlaybackEnabled {
			config.Muted = true
		}
		config.LaunchAgentAtLogin = config.LaunchAgentAtLogin || legacy.LaunchHelperAtStartup
	}
	return NormalizeConfig(config), nil
}

func NormalizeConfig(c AppConfig) AppConfig {
	if c.Version < 2 {
		c.StopPreviousOnNewEvent = true
	}
	if c.Version < 3 && c.PlaybackVolume == 0 {
		c.PlaybackVolume = 100
	}
	if c.Version < 5 {
		c.AutoLevel = true
	}
	c.Version = ConfigVersion
	c.PlaybackVolume = clamp(c.PlaybackVolume, 0, 100)
	if c.Sounds == nil {
		c.Sounds = []SoundRecord{}
	}
	if c.Playlists == nil {
		c.Playlists = []PlaylistRecord{}
	}
	if c.Rules == nil {
		c.Rules = []RuleRecord{}
	}
	normalizeHotkeySettings(&c.Hotkeys)
	if c.UpdatedAt == "" {
		c.UpdatedAt = nowStamp()
	}
	for i := range c.Sounds {
		sound := &c.Sounds[i]
		// "processing" only survives on disk if the app quit mid-conversion.
		if sound.Status == "" || sound.Status == "processing" {
			sound.Status = "imported"
		}
		if sound.CreatedAt == "" {
			sound.CreatedAt = c.UpdatedAt
		}
	}
	for i := range c.Rules {
		rule := &c.Rules[i]
		if rule.TargetType == "" && rule.SoundID != "" {
			rule.TargetType = "sound"
		}
		if rule.TargetType == "sound" && rule.TargetID == "" {
			rule.TargetID = rule.SoundID
		}
		rule.Probability = clamp(rule.Probability, 0, 100)
		rule.CooldownMs = max(rule.CooldownMs, 0)
		rule.MinDurationMs = max(rule.MinDurationMs, 0)
		if rule.CreatedAt == "" {
			rule.CreatedAt = c.UpdatedAt
		}
		if rule.UpdatedAt == "" {
			rule.UpdatedAt = rule.CreatedAt
		}
	}
	for i := range c.Playlists {
		playlist := &c.Playlists[i]
		if playlist.SoundIDs == nil {
			playlist.SoundIDs = []string{}
		}
		if playlist.CreatedAt == "" {
			playlist.CreatedAt = c.UpdatedAt
		}
		if playlist.UpdatedAt == "" {
			playlist.UpdatedAt = playlist.CreatedAt
		}
	}
	return c
}

func DefaultConfig() AppConfig {
	return NormalizeConfig(AppConfig{Version: ConfigVersion, Listening: true, PlaybackVolume: defaultVolume, StopPreviousOnNewEvent: true, AutoLevel: true})
}

// WriteJSON atomically replaces path with indented JSON.
func WriteJSON(path string, value any) error { return writeJSON(path, value, false) }

func writeJSON(path string, value any, durable bool) error {
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return fmt.Errorf("encode json: %w", err)
	}
	return WriteFileAtomic(path, append(data, '\n'), 0o600, durable)
}

// WriteFileAtomic writes through a temporary sibling and a rename, so readers
// see either the old or the new content. durable also flushes it to disk.
func WriteFileAtomic(path string, data []byte, mode os.FileMode, durable bool) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	file, err := os.CreateTemp(filepath.Dir(path), filepath.Base(path)+".tmp-*")
	if err != nil {
		return fmt.Errorf("create temporary file: %w", err)
	}
	tmp := file.Name()
	defer os.Remove(tmp)
	_, err = file.Write(data)
	if err == nil {
		err = file.Chmod(mode)
	}
	if err == nil && durable {
		err = file.Sync()
	}
	if closeErr := file.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return fmt.Errorf("write %s: %w", tmp, err)
	}
	if err := replaceFile(tmp, path); err != nil {
		return fmt.Errorf("replace %s: %w", path, err)
	}
	return nil
}

func nowStamp() string { return time.Now().UTC().Format(time.RFC3339Nano) }

func clamp(value, low, high int) int { return min(max(value, low), high) }
