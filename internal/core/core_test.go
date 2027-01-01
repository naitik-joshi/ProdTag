package core

import (
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func isolateDirs(t *testing.T) AppDataPaths {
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
	if err := EnsureAppData(); err != nil {
		t.Fatal(err)
	}
	paths, err := GetAppDataPaths()
	if err != nil {
		t.Fatal(err)
	}
	return paths
}

func ptr[T any](value T) *T { return &value }

func soundRule(id, event string) RuleRecord {
	return RuleRecord{ID: id, Name: id, Enabled: true, EventType: event, TargetType: "sound", TargetID: "sound"}
}

func configWith(rules ...RuleRecord) AppConfig {
	config := DefaultConfig()
	config.Sounds = []SoundRecord{{ID: "sound", Name: "Sound", OriginalPath: "/original.wav", Status: "ready"}}
	config.Rules = rules
	return config
}

// fakeEngine records plays and logs instead of touching the OS.
type fakeEngine struct {
	*Engine
	played []string
	volume int
	logged []RecentEventRecord
	now    time.Time
	roll   int
}

func newFakeEngine() *fakeEngine {
	fake := &fakeEngine{now: time.Unix(1_700_000_000, 0)}
	fake.Engine = &Engine{
		State: NewMemoryStore(),
		Play: func(path string, _ bool, volume int) error {
			fake.played = append(fake.played, path)
			fake.volume = volume
			return nil
		},
		Log:    func(record RecentEventRecord) error { fake.logged = append(fake.logged, record); return nil },
		Now:    func() time.Time { return fake.now },
		Random: func(n int) int { return min(fake.roll, n-1) },
	}
	return fake
}
