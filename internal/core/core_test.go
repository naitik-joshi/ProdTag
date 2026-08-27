package core

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
)

func TestInferTerminalEventType(t *testing.T) {
	success, failure := 0, 1
	tests := []struct {
		command string
		code    *int
		want    string
	}{{"ls", &success, "command_success"}, {"git commit -m x", &failure, "git_commit_failure"}, {"git push", &success, "git_push_success"}, {"npm test", &success, "test_success"}, {"go build ./...", &failure, "build_failure"}}
	for _, test := range tests {
		if got := InferTerminalEventType(test.command, test.code); got != test.want {
			t.Errorf("InferTerminalEventType(%q)=%q want %q", test.command, got, test.want)
		}
	}
}
func TestWindowsPlaybackSelection(t *testing.T) {
	choice := selectPlayback("windows", lookupWith("pwsh", "powershell"))
	if choice.Method != "pwsh" {
		t.Fatalf("method=%q", choice.Method)
	}
	choice = selectPlayback("windows", lookupWith("powershell"))
	if choice.Method != "powershell" {
		t.Fatalf("fallback=%q", choice.Method)
	}
}
func TestLinuxPlaybackSelection(t *testing.T) {
	choice := selectPlayback("linux", lookupWith("ffplay", "aplay"))
	if choice.Method != "aplay" {
		t.Fatalf("priority=%q", choice.Method)
	}
	choice = selectPlayback("linux", lookupWith("ffplay"))
	if choice.Method != "ffplay" {
		t.Fatalf("fallback=%q", choice.Method)
	}
	choice = selectPlayback("linux", lookupWith())
	if choice.Method != "" || len(choice.Suggestions) == 0 {
		t.Fatalf("missing choice=%+v", choice)
	}
}

func TestPlaybackVolumeArguments(t *testing.T) {
	afplay := playbackCommand(playbackChoice{Method: "afplay", Executable: "/usr/bin/afplay"}, "/sound.wav", 42)
	if got := strings.Join(afplay.Args, " "); !strings.Contains(got, "-v 0.42") {
		t.Fatalf("afplay args = %q", got)
	}
	paplay := playbackCommand(playbackChoice{Method: "paplay", Executable: "/usr/bin/paplay"}, "/sound.wav", 50)
	if got := strings.Join(paplay.Args, " "); !strings.Contains(got, "--volume=32768") {
		t.Fatalf("paplay args = %q", got)
	}
	ffplay := playbackCommand(playbackChoice{Method: "ffplay", Executable: "/usr/bin/ffplay"}, "/sound.wav", 75)
	if got := strings.Join(ffplay.Args, " "); !strings.Contains(got, "-volume 75") {
		t.Fatalf("ffplay args = %q", got)
	}
}
func lookupWith(names ...string) commandLookup {
	available := map[string]bool{}
	for _, name := range names {
		available[name] = true
	}
	return func(name string) (string, error) {
		if available[name] {
			return filepath.Join("/tools", name), nil
		}
		return "", errors.New("missing")
	}
}

func TestConcurrentEventLogWritesRemainReadable(t *testing.T) {
	isolateDirs(t)
	const count = 40
	var wg sync.WaitGroup
	errorsCh := make(chan error, count)
	for i := 0; i < count; i++ {
		wg.Add(1)
		go func(index int) {
			defer wg.Done()
			errorsCh <- AppendHandledEventLog(RecentEventRecord{ID: fmt.Sprintf("event-%d", index), Timestamp: "2026-01-01T00:00:00Z"})
		}(i)
	}
	wg.Wait()
	close(errorsCh)
	for err := range errorsCh {
		if err != nil {
			t.Fatal(err)
		}
	}
	records, err := ReadHandledEventLog(count)
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != count {
		t.Fatalf("records=%d want %d", len(records), count)
	}
}
func TestMatcherCacheInvalidFallbackRegenerates(t *testing.T) {
	isolateDirs(t)
	paths, err := GetAppDataPaths()
	if err != nil {
		t.Fatal(err)
	}
	if err := EnsureAppData(); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(paths.MatcherCacheFile, []byte("{broken"), 0o644); err != nil {
		t.Fatal(err)
	}
	snapshot, err := LoadConfigSnapshot()
	if err != nil {
		t.Fatal(err)
	}
	cache, err := ReadMatcherCache(snapshot.Paths.MatcherCacheFile)
	if err != nil || !cache.Complete {
		t.Fatalf("cache=%+v err=%v", cache, err)
	}
}

func TestNormalizeConfigMigratesLegacySoundRule(t *testing.T) {
	config := NormalizeConfig(AppConfig{
		Version: 2,
		Rules: []RuleRecord{{
			ID: "rule-1", Name: "Legacy", Enabled: true, EventType: "command_success",
			SoundID: "sound-1", MatchMode: "contains", CommandPattern: "go test",
		}},
	})

	if config.Version != ConfigVersion || config.PlaybackVolume != 100 {
		t.Fatalf("migration version/volume = %d/%d", config.Version, config.PlaybackVolume)
	}
	rule := config.Rules[0]
	if rule.ID != "rule-1" || rule.TargetType != "sound" || rule.TargetID != "sound-1" || rule.CommandPattern != "go test" {
		t.Fatalf("legacy rule was not preserved: %+v", rule)
	}
}

func TestResolveRuleTargetPlaylistSelection(t *testing.T) {
	config := AppConfig{
		Sounds: []SoundRecord{{ID: "one", Name: "One"}, {ID: "two", Name: "Two"}, {ID: "three", Name: "Three"}},
		Playlists: []PlaylistRecord{{
			ID: "playlist", SoundIDs: []string{"one", "missing", "two", "three"},
			ShuffleEnabled: true, AvoidImmediateRepeat: true,
		}},
	}
	rule := RuleRecord{TargetType: "playlist", TargetID: "playlist"}

	sound, message := ResolveRuleTarget(config, rule, func(limit int) int {
		if limit != 2 {
			t.Fatalf("candidate count = %d, want 2", limit)
		}
		return 0
	}, "one")
	if message != "" || sound == nil || sound.ID == "one" {
		t.Fatalf("selection = %+v, message = %q", sound, message)
	}
}

func TestRuntimeTargetSelectorKeepsPlaylistStateInMemory(t *testing.T) {
	config := AppConfig{
		Sounds: []SoundRecord{{ID: "one"}, {ID: "two"}},
		Playlists: []PlaylistRecord{{
			ID: "playlist", SoundIDs: []string{"one", "two"}, ShuffleEnabled: true, AvoidImmediateRepeat: true,
		}},
	}
	rule := RuleRecord{TargetType: "playlist", TargetID: "playlist"}
	selector := NewRuntimeTargetSelector(func(int) int { return 0 })
	first, _ := selector.Resolve(config, rule)
	second, _ := selector.Resolve(config, rule)
	if first == nil || second == nil || first.ID == second.ID || selector.LastSound("playlist") != second.ID {
		t.Fatalf("runtime selections = first:%+v second:%+v last:%q", first, second, selector.LastSound("playlist"))
	}
}

func TestResolveRuleTargetPlaylistEdgeCases(t *testing.T) {
	config := AppConfig{
		Sounds: []SoundRecord{{ID: "only", Name: "Only"}},
		Playlists: []PlaylistRecord{
			{ID: "single", SoundIDs: []string{"only"}, ShuffleEnabled: true, AvoidImmediateRepeat: true},
			{ID: "empty", SoundIDs: []string{"missing"}},
		},
	}
	index := func(int) int { return 0 }

	sound, message := ResolveRuleTarget(config, RuleRecord{TargetType: "playlist", TargetID: "single"}, index, "only")
	if sound == nil || sound.ID != "only" || message != "" {
		t.Fatalf("one-item playlist = %+v, %q", sound, message)
	}
	sound, message = ResolveRuleTarget(config, RuleRecord{TargetType: "playlist", TargetID: "empty"}, index, "")
	if sound != nil || message != "Matched rule, but assigned playlist has no available sounds" {
		t.Fatalf("empty playlist = %+v, %q", sound, message)
	}
	sound, message = ResolveRuleTarget(config, RuleRecord{TargetType: "playlist", TargetID: "gone"}, index, "")
	if sound != nil || message != "Matched rule, but assigned playlist is missing" {
		t.Fatalf("missing playlist = %+v, %q", sound, message)
	}
}

func TestEvaluateEventResolvesSoundAndPlaylistTargets(t *testing.T) {
	processed := "/sounds/ready.wav"
	config := AppConfig{
		Sounds:    []SoundRecord{{ID: "sound", OriginalPath: "/sounds/original.wav", ProcessedPath: &processed}},
		Playlists: []PlaylistRecord{{ID: "playlist", SoundIDs: []string{"sound"}}},
		Rules:     []RuleRecord{{ID: "rule", Enabled: true, EventType: "test_success", TargetType: "playlist", TargetID: "playlist"}},
	}
	result := EvaluateEventWithResolver(config, TerminalEvent{EventType: "test_success"}, func(config AppConfig, rule RuleRecord) (*SoundRecord, string) {
		return ResolveRuleTarget(config, rule, func(int) int { return 0 }, "")
	})
	if !result.Matched || result.Sound == nil || result.Sound.ID != "sound" || result.SoundPath != processed {
		t.Fatalf("playlist event result = %+v", result)
	}
}
func isolateDirs(t *testing.T) {
	t.Helper()
	root := t.TempDir()
	switch runtime.GOOS {
	case "windows":
		t.Setenv("APPDATA", filepath.Join(root, "AppData", "Roaming"))
	case "linux":
		t.Setenv("XDG_CONFIG_HOME", filepath.Join(root, ".config"))
		t.Setenv("XDG_DATA_HOME", filepath.Join(root, ".local", "share"))
	default:
		t.Setenv("HOME", root)
	}
}
