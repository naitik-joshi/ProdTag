package core

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func playlistConfig(shuffle, avoid bool) AppConfig {
	config := configWith(RuleRecord{ID: "rule", Enabled: true, EventType: EventCommandSuccess, TargetType: "playlist", TargetID: "list"})
	config.Sounds = []SoundRecord{{ID: "a", OriginalPath: "a"}, {ID: "b", OriginalPath: "b"}, {ID: "c", OriginalPath: "c"}}
	config.Playlists = []PlaylistRecord{{ID: "list", SoundIDs: []string{"a", "gone", "b", "c"}, ShuffleEnabled: shuffle, AvoidImmediateRepeat: avoid}}
	return config
}

func TestEnginePlaysAndLogsMatches(t *testing.T) {
	engine := newFakeEngine()
	config := configWith(soundRule("rule", EventCommandSuccess))
	config.PlaybackVolume = 42
	result, err := engine.Handle(config, finished("ls", 0))
	if err != nil || !result.PlaybackStarted || result.Sound.ID != "sound" {
		t.Fatalf("result = %+v, %v", result, err)
	}
	if len(engine.played) != 1 || engine.volume != 42 || len(engine.logged) != 1 || engine.logged[0].RuleID != "rule" {
		t.Fatalf("played=%v volume=%d logged=%+v", engine.played, engine.volume, engine.logged)
	}
}

func TestEngineNeverLogsUnmatchedCommands(t *testing.T) {
	engine := newFakeEngine()
	config := configWith(soundRule("rule", "test_success"))
	if _, err := engine.Handle(config, finished("export TOKEN=secret", 0)); err != nil {
		t.Fatal(err)
	}
	config.Listening = false
	if result, err := engine.Handle(config, finished("npm test", 0)); err != nil || result.Matched {
		t.Fatalf("paused result = %+v, %v", result, err)
	}
	if len(engine.logged) != 0 || len(engine.played) != 0 {
		t.Fatalf("logged=%+v played=%v", engine.logged, engine.played)
	}
}

func TestEngineMutedMatchesSilently(t *testing.T) {
	engine := newFakeEngine()
	config := configWith(soundRule("rule", EventCommandSuccess))
	config.Muted = true
	result, _ := engine.Handle(config, finished("ls", 0))
	if !result.Matched || result.PlaybackAttempted || len(engine.played) != 0 || len(engine.logged) != 1 {
		t.Fatalf("muted result = %+v played=%v", result, engine.played)
	}
}

func TestEngineReportsPlaybackFailureAndDeletedSound(t *testing.T) {
	engine := newFakeEngine()
	engine.Play = func(string, bool, int) error { return errors.New("no device") }
	config := configWith(soundRule("rule", EventCommandSuccess))
	if result, err := engine.Handle(config, finished("ls", 0)); err != nil || result.PlaybackError != "no device" || result.PlaybackStarted {
		t.Fatalf("result = %+v, %v", result, err)
	}
	config.Sounds = nil
	if result, _ := engine.Handle(config, finished("ls", 0)); !result.MissingSound || result.PlaybackAttempted {
		t.Fatalf("missing sound result = %+v", result)
	}
}

func TestCooldownAndChance(t *testing.T) {
	engine := newFakeEngine()
	rule := soundRule("rule", EventCommandSuccess)
	rule.CooldownMs = 5000
	config := configWith(rule)
	for _, step := range []struct {
		wait  time.Duration
		plays int
	}{{0, 1}, {4 * time.Second, 1}, {time.Second, 2}} {
		engine.now = engine.now.Add(step.wait)
		_, _ = engine.Handle(config, finished("ls", 0))
		if len(engine.played) != step.plays {
			t.Fatalf("after %s played %d, want %d", step.wait, len(engine.played), step.plays)
		}
	}

	config.Rules[0].CooldownMs, config.Rules[0].Probability = 0, 30
	for roll, plays := range map[int]bool{29: true, 30: false} {
		engine.roll, engine.played = roll, nil
		_, _ = engine.Handle(config, finished("ls", 0))
		if (len(engine.played) == 1) != plays {
			t.Errorf("roll %d played=%v", roll, engine.played)
		}
	}
}

func TestPlaylistOrderAndShuffle(t *testing.T) {
	play := func(config AppConfig, store StateStore, times int) []string {
		engine := newFakeEngine()
		engine.State = store
		for i := 0; i < times; i++ {
			_, _ = engine.Handle(config, finished("ls", 0))
		}
		return engine.played
	}
	ordered := play(playlistConfig(false, false), NewMemoryStore(), 4)
	if want := []string{"a", "b", "c", "a"}; !equal(ordered, want) {
		t.Errorf("in order = %v, want %v", ordered, want)
	}
	// Helper processes share state through the file, so repeats are avoided
	// across processes too.
	store := FileStore{Path: filepath.Join(t.TempDir(), "state.json")}
	shuffled := append(play(playlistConfig(true, true), store, 1), play(playlistConfig(true, true), store, 1)...)
	if shuffled[0] == shuffled[1] {
		t.Errorf("immediate repeat: %v", shuffled)
	}
}

func equal(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func TestPreviewChangesNothing(t *testing.T) {
	isolateDirs(t)
	result := Preview(playlistConfig(true, true), finished("ls", 0))
	if !result.Matched || result.Sound == nil || result.PlaybackAttempted {
		t.Fatalf("preview = %+v", result)
	}
	if records, _ := ReadActivity(10); len(records) != 0 {
		t.Fatalf("preview logged %+v", records)
	}
	if result := Preview(configWith(), finished("ls", 0)); result.Matched || result.Message == "" {
		t.Fatalf("no-match preview = %+v", result)
	}
}

func TestPlayablePathFallsBackToOriginal(t *testing.T) {
	levelled := filepath.Join(t.TempDir(), "levelled.wav")
	sound := SoundRecord{OriginalPath: "/original.mp3", ProcessedPath: &levelled}
	if got := PlayablePath(sound); got != "/original.mp3" {
		t.Errorf("missing levelled copy resolved to %q", got)
	}
	if err := os.WriteFile(levelled, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if got := PlayablePath(sound); got != levelled {
		t.Errorf("resolved to %q", got)
	}
}
