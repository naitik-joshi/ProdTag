package agent

import (
	"ProdTag/internal/agentipc"
	"ProdTag/internal/core"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"testing"
	"time"
)

func TestSingleInstanceAndStaleLockRecovery(t *testing.T) {
	path := filepath.Join(t.TempDir(), "agent.lock")
	if err := os.WriteFile(path, []byte(strconv.Itoa(os.Getpid())), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := acquireLock(path); !errors.Is(err, ErrAlreadyRunning) {
		t.Fatalf("err=%v", err)
	}
	if err := os.WriteFile(path, []byte("99999999"), 0o600); err != nil {
		t.Fatal(err)
	}
	old := time.Now().Add(-time.Minute)
	if err := os.Chtimes(path, old, old); err != nil {
		t.Fatal(err)
	}
	lock, err := acquireLock(path)
	if err != nil {
		t.Fatal(err)
	}
	lock.release()
	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("lock remains: %v", err)
	}
}

func TestAgentEmitOwnsLogAndReloadsConfig(t *testing.T) {
	isolateAgentDirs(t)
	if err := core.EnsureAppData(); err != nil {
		t.Fatal(err)
	}
	snapshot, err := core.LoadConfigSnapshot()
	if err != nil {
		t.Fatal(err)
	}
	snapshot.Config.PlaybackEnabled = false
	snapshot.Config.Sounds = []core.SoundRecord{{ID: "sound", Name: "Sound", OriginalPath: "/not-played.wav", Status: "ready"}}
	snapshot.Config.Rules = []core.RuleRecord{{ID: "rule", Name: "Rule", Enabled: true, EventType: "command_success", SoundID: "sound", TargetType: "sound", TargetID: "sound"}}
	if _, err := core.SaveConfig(snapshot.Config); err != nil {
		t.Fatal(err)
	}
	instance, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer instance.hotkeys.Close()
	request := agentipc.NewRequest("emit")
	request.Event = core.TerminalEvent{EventType: "command_success"}
	response := instance.handle(request)
	if !response.OK || response.Result == nil || !response.Result.Matched || response.Result.PlaybackAttempted {
		t.Fatalf("response=%+v", response)
	}
	records, err := core.ReadHandledEventLog(10)
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 1 {
		t.Fatalf("records=%d", len(records))
	}

	snapshot, err = core.LoadConfigSnapshot()
	if err != nil {
		t.Fatal(err)
	}
	snapshot.Config.Listening = false
	if _, err := core.SaveConfig(snapshot.Config); err != nil {
		t.Fatal(err)
	}
	reload := instance.handle(agentipc.NewRequest("reload"))
	if !reload.OK || reload.Status == nil || reload.Status.Listening {
		t.Fatalf("reload=%+v", reload)
	}
}

func TestStopPlaybackRequestWithoutPlayback(t *testing.T) {
	isolateAgentDirs(t)
	instance, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer instance.hotkeys.Close()
	response := instance.handle(agentipc.NewRequest("stop_playback"))
	if !response.OK {
		t.Fatalf("response=%+v", response)
	}
}

func isolateAgentDirs(t *testing.T) {
	t.Helper()
	root := t.TempDir()
	switch runtime.GOOS {
	case "windows":
		t.Setenv("APPDATA", filepath.Join(root, "AppData"))
	case "linux":
		t.Setenv("XDG_CONFIG_HOME", filepath.Join(root, "config"))
		t.Setenv("XDG_DATA_HOME", filepath.Join(root, "data"))
	default:
		t.Setenv("HOME", root)
	}
}
