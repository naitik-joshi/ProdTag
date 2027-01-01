package main

import (
	"ProdTag/internal/agentipc"
	"ProdTag/internal/agentmgr"
	"ProdTag/internal/core"
	"context"
	"os"
	"path/filepath"
	goruntime "runtime"
	"strings"
	"sync"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// Events sent to the frontend when something outside the window changes state,
// for example a hotkey press or a sound played by the agent.
const (
	eventConfigChanged   = "config:changed"
	eventActivityChanged = "activity:changed"
	eventRuntimeProblem  = "runtime:problem"
)

// App is the API the frontend calls.
type App struct {
	ctx context.Context
	// syncing is held while the agent is being updated or started, so the first
	// status the user sees is the settled one.
	syncing sync.WaitGroup
}

func NewApp() *App { return &App{} }

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	if err := core.EnsureAppData(); err != nil {
		return // LoadConfig reports the same problem to the user.
	}
	recordAppLocation()
	_ = core.DropUnmatchedActivity() // Retried at the next start; nothing depends on it.
	a.syncing.Add(1)
	go func() {
		defer a.syncing.Done()
		if err := agentmgr.Sync(); err != nil {
			runtime.EventsEmit(ctx, eventRuntimeProblem, "ProdTag could not update its background files: "+err.Error())
		}
	}()
	go watchFiles(ctx)
}

// recordAppLocation lets the "Open ProdTag" hotkey find the app wherever it is
// installed.
func recordAppLocation() {
	paths, err := core.GetAppDataPaths()
	if err != nil {
		return
	}
	location, err := os.Executable()
	if err != nil {
		return
	}
	if image := os.Getenv("APPIMAGE"); image != "" {
		location = image
	}
	if before, _, found := strings.Cut(location, ".app/Contents/"); found {
		location = before + ".app"
	}
	_ = core.WriteFileAtomic(paths.AppLocationFile, []byte(location), 0o600, false)
}

// watchFiles notices changes made by the agent. Two stat calls a second cost
// nothing measurable and stop when the window closes.
func watchFiles(ctx context.Context) {
	paths, err := core.GetAppDataPaths()
	if err != nil {
		return
	}
	activity, err := core.ActivityPath()
	if err != nil {
		return
	}
	watched := []struct{ path, event string }{{paths.ConfigFile, eventConfigChanged}, {activity, eventActivityChanged}}
	last := make([]time.Time, len(watched))
	for i, item := range watched {
		last[i] = modified(item.path)
	}
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			for i, item := range watched {
				if now := modified(item.path); !now.Equal(last[i]) {
					last[i] = now
					runtime.EventsEmit(ctx, item.event)
				}
			}
		}
	}
}

func modified(path string) time.Time {
	info, err := os.Stat(path)
	if err != nil {
		return time.Time{}
	}
	return info.ModTime()
}

type AppInfo struct {
	Version  string `json:"version"`
	Platform string `json:"platform"`
	Home     string `json:"home"`
}

func (a *App) GetAppInfo() AppInfo {
	home, _ := os.UserHomeDir() // only used to shorten paths on screen
	return AppInfo{Version: core.Version, Platform: goruntime.GOOS, Home: home}
}

func (a *App) LoadConfig() (core.ConfigSnapshot, error) { return core.LoadConfigSnapshot() }

// SettingsPatch changes only the fields that are present.
type SettingsPatch struct {
	Listening              *bool `json:"listening,omitempty"`
	Muted                  *bool `json:"muted,omitempty"`
	PlaybackVolume         *int  `json:"playbackVolume,omitempty"`
	StopPreviousOnNewEvent *bool `json:"stopPreviousSoundOnNewEvent,omitempty"`
	AutoLevel              *bool `json:"autoLevel,omitempty"`
	SetupDismissed         *bool `json:"setupDismissed,omitempty"`
}

func (a *App) UpdateSettings(patch SettingsPatch) (core.ConfigSnapshot, error) {
	snapshot, err := core.UpdateConfig(func(config *core.AppConfig) error {
		set(&config.Listening, patch.Listening)
		set(&config.Muted, patch.Muted)
		set(&config.PlaybackVolume, patch.PlaybackVolume)
		set(&config.StopPreviousOnNewEvent, patch.StopPreviousOnNewEvent)
		set(&config.AutoLevel, patch.AutoLevel)
		set(&config.SetupDismissed, patch.SetupDismissed)
		return nil
	})
	if err == nil && ((patch.Muted != nil && *patch.Muted) || (patch.Listening != nil && !*patch.Listening)) {
		_ = stopEverywhere()
	}
	return snapshot, err
}

func set[T any](target *T, value *T) {
	if value != nil {
		*target = *value
	}
}

func (a *App) SaveHotkeys(settings core.HotkeySettings) (core.ConfigSnapshot, error) {
	if err := core.ValidateHotkeySettings(settings); err != nil {
		return core.ConfigSnapshot{}, err
	}
	snapshot, err := core.UpdateConfig(func(config *core.AppConfig) error {
		config.Hotkeys = settings
		return nil
	})
	if err == nil {
		// Register the new shortcuts now instead of at the next event.
		_, _ = agentmgr.Request(agentipc.OpReload)
	}
	return snapshot, err
}

// RevealDataFolder opens ProdTag's folder in the system file manager.
func (a *App) RevealDataFolder() error {
	paths, err := core.GetAppDataPaths()
	if err != nil {
		return err
	}
	return openInFileManager(paths.DataDir)
}

// RevealSound shows a sound's library file in the system file manager.
func (a *App) RevealSound(id string) error {
	snapshot, err := core.LoadConfigSnapshot()
	if err != nil {
		return err
	}
	index, err := findSound(snapshot.Config, id)
	if err != nil {
		return err
	}
	return openInFileManager(filepath.Clean(core.PlayablePath(snapshot.Config.Sounds[index])))
}
