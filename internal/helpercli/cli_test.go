package helpercli

import (
	"ProdTag/internal/agentipc"
	"ProdTag/internal/core"
	"bytes"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestEmitUsesAgentWithoutFallbackPlaybackOrLogging(t *testing.T) {
	isolate(t)
	original := sendAgentRequest
	defer func() { sendAgentRequest = original }()
	sendAgentRequest = func(_ string, _ agentipc.Request, _ time.Duration) (agentipc.Response, error) {
		result := core.RuleMatchResult{Matched: true, Rule: &core.RuleRecord{ID: "rule", Name: "Agent rule"}, Sound: &core.SoundRecord{Name: "Agent sound"}, PlaybackStarted: true, Message: "Matched rule; playback started"}
		return agentipc.Response{OK: true, Result: &result}, nil
	}
	played := false
	var out, stderr bytes.Buffer
	code := Run([]string{"emit", "--event-type", "command_success", "--command", "ls", "--exit-code", "0"}, &out, &stderr, func(string, bool, int) error { played = true; return nil })
	if code != 0 || played {
		t.Fatalf("code=%d played=%t err=%s", code, played, stderr.String())
	}
	paths, _ := core.GetAppDataPaths()
	if records, err := core.ReadHandledEventLog(10); err == nil && len(records) > 0 {
		t.Fatalf("helper duplicated agent log at %s", paths.LogsDir)
	}
}

func TestEmitFallsBackWhenAgentUnavailable(t *testing.T) {
	isolate(t)
	original := sendAgentRequest
	defer func() { sendAgentRequest = original }()
	sendAgentRequest = func(string, agentipc.Request, time.Duration) (agentipc.Response, error) {
		return agentipc.Response{}, agentipc.ErrUnavailable
	}
	if err := core.EnsureAppData(); err != nil {
		t.Fatal(err)
	}
	snapshot, _ := core.LoadConfigSnapshot()
	snapshot.Config.Sounds = []core.SoundRecord{{ID: "s", Name: "Sound", OriginalPath: "/fake.wav"}}
	snapshot.Config.Rules = []core.RuleRecord{{ID: "r", Name: "Rule", Enabled: true, EventType: "command_success", SoundID: "s", TargetType: "sound", TargetID: "s"}}
	if _, err := core.SaveConfig(snapshot.Config); err != nil {
		t.Fatal(err)
	}
	played := false
	var out, stderr bytes.Buffer
	code := Run([]string{"emit", "--event-type", "command_success"}, &out, &stderr, func(string, bool, int) error { played = true; return nil })
	if code != 0 || !played {
		t.Fatalf("code=%d played=%t err=%s", code, played, stderr.String())
	}
}

func isolate(t *testing.T) {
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
