package agent

import (
	"ProdTag/internal/agentipc"
	"ProdTag/internal/core"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func newTestAgent(t *testing.T) *Agent {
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
	_, err := core.UpdateConfig(func(c *core.AppConfig) error {
		c.Sounds = []core.SoundRecord{{ID: "s", Name: "Sound", OriginalPath: "/not-played.wav"}}
		c.Rules = []core.RuleRecord{{ID: "r", Name: "Rule", Enabled: true, EventType: "command_success", TargetType: "sound", TargetID: "s"}}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	instance, err := New()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(instance.hotkeys.Close)
	return instance
}

func TestSingleInstance(t *testing.T) {
	path := filepath.Join(t.TempDir(), "agent.lock")
	// A PID left by a crash, even one now used by another live process, must
	// not stop a new agent from starting.
	if err := os.WriteFile(path, []byte("1\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	lock, err := acquireLock(path)
	if err != nil {
		t.Fatalf("stale lock blocked startup: %v", err)
	}
	if _, err := acquireLock(path); !errors.Is(err, ErrAlreadyRunning) {
		t.Fatalf("second agent: %v", err)
	}
	lock.Release()
}

func TestAgentHandlesEventsAndSeesConfigChanges(t *testing.T) {
	agent := newTestAgent(t)
	played := 0
	agent.engine.Play = func(string, bool, int) error { played++; return nil }
	emit := func() *core.RuleMatchResult {
		request := agentipc.NewRequest(agentipc.OpEmit)
		exit := 0
		request.Event = core.TerminalEvent{Command: "ls", ExitCode: &exit}
		response := agent.handle(request)
		if !response.OK || response.Result == nil {
			t.Fatalf("response = %+v", response)
		}
		return response.Result
	}
	if result := emit(); !result.PlaybackStarted || played != 1 {
		t.Fatalf("result = %+v, played %d", result, played)
	}
	if _, err := core.UpdateConfig(func(c *core.AppConfig) error { c.Listening = false; return nil }); err != nil {
		t.Fatal(err)
	}
	if result := emit(); result.Matched || played != 1 {
		t.Fatalf("paused agent still played: %+v", result)
	}
}

func TestHotkeyTogglesAreSaved(t *testing.T) {
	agent := newTestAgent(t)
	for _, want := range []bool{false, true} {
		agent.handleHotkey("toggleListening")
		agent.handleHotkey("toggleMute")
		snapshot, err := core.LoadConfigSnapshot()
		if err != nil {
			t.Fatal(err)
		}
		if snapshot.Config.Listening != want || snapshot.Config.Muted != !want {
			t.Fatalf("listening=%t muted=%t, want %t/%t", snapshot.Config.Listening, snapshot.Config.Muted, want, !want)
		}
	}
}

func TestStatusAndUnknownOperation(t *testing.T) {
	agent := newTestAgent(t)
	if response := agent.handle(agentipc.NewRequest(agentipc.OpStatus)); !response.OK || response.Status.PID != os.Getpid() || len(response.Status.Hotkeys) != 4 {
		t.Fatalf("status = %+v", response.Status)
	}
	if response := agent.handle(agentipc.NewRequest("dance")); response.OK || response.Error == "" {
		t.Fatalf("response = %+v", response)
	}
}
