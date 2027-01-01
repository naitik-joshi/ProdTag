package core

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"
)

func writeConfigText(t *testing.T, paths AppDataPaths, text string) {
	t.Helper()
	if err := os.WriteFile(paths.ConfigFile, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestLegacyConfigMigrates(t *testing.T) {
	paths := isolateDirs(t)
	writeConfigText(t, paths, `{"version":2,"listening":true,"muted":false,"eventEngineEnabled":true,"playbackEnabled":true,"stopPreviousSoundOnNewEvent":true,
		"sounds":[{"id":"s","name":"Tag","originalPath":"/a.mp3","status":"ready"}],
		"rules":[{"id":"r","name":"Old","enabled":true,"eventType":"command_success","soundId":"s","matchMode":"exact","commandPattern":"ls -a"}]}`)
	snapshot, err := LoadConfigSnapshot()
	if err != nil {
		t.Fatal(err)
	}
	config := snapshot.Config
	if config.Version != ConfigVersion || config.PlaybackVolume != 100 || !config.AutoLevel || !config.Listening || config.Muted {
		t.Fatalf("migrated config = %+v", config)
	}
	rule := config.Rules[0]
	if rule.TargetType != "sound" || rule.TargetID != "s" || rule.CommandPattern != "ls -a" {
		t.Fatalf("legacy rule was not preserved: %+v", rule)
	}
}

func TestRemovedTogglesFoldIntoListeningAndMuted(t *testing.T) {
	paths := isolateDirs(t)
	writeConfigText(t, paths, `{"version":4,"listening":true,"muted":false,"eventEngineEnabled":false,"playbackEnabled":false,"playbackVolume":0}`)
	config, err := ReadConfig(paths.ConfigFile)
	if err != nil {
		t.Fatal(err)
	}
	if config.Listening || !config.Muted {
		t.Fatalf("listening=%t muted=%t, want paused and muted", config.Listening, config.Muted)
	}
	if config.PlaybackVolume != 0 {
		t.Fatalf("an intentional volume of 0 became %d", config.PlaybackVolume)
	}
}

func TestDamagedConfigRestoresPreviousVersion(t *testing.T) {
	for name, damage := range map[string]string{"truncated": `{"version":5,"rul`, "empty": ""} {
		t.Run(name, func(t *testing.T) {
			paths := isolateDirs(t)
			for _, volume := range []int{33, 44} {
				if _, err := UpdateConfig(func(c *AppConfig) error { c.PlaybackVolume = volume; return nil }); err != nil {
					t.Fatal(err)
				}
			}
			writeConfigText(t, paths, damage)
			snapshot, err := LoadConfigSnapshot()
			if err != nil {
				t.Fatalf("damaged config should recover: %v", err)
			}
			if snapshot.Config.PlaybackVolume != 33 {
				t.Fatalf("volume = %d, want the backed-up 33", snapshot.Config.PlaybackVolume)
			}
			if kept, err := os.ReadFile(paths.ConfigFile + ".corrupt"); err != nil || string(kept) != damage {
				t.Fatalf("damaged file was not kept: %q %v", kept, err)
			}
		})
	}
}

func TestConcurrentUpdatesAreNotLost(t *testing.T) {
	isolateDirs(t)
	const count = 25
	var wg sync.WaitGroup
	for i := 0; i < count; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := UpdateConfig(func(c *AppConfig) error {
				c.Rules = append(c.Rules, soundRule("r", EventCommandSuccess))
				return nil
			})
			if err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	snapshot, err := LoadConfigSnapshot()
	if err != nil {
		t.Fatal(err)
	}
	if len(snapshot.Config.Rules) != count {
		t.Fatalf("rules = %d, want %d", len(snapshot.Config.Rules), count)
	}
}

func TestAppDataIsPrivate(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX permissions")
	}
	paths := isolateDirs(t)
	if err := os.Chmod(paths.DataDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := EnsureAppData(); err != nil {
		t.Fatal(err)
	}
	if err := AppendActivity(RecentEventRecord{ID: "one"}); err != nil {
		t.Fatal(err)
	}
	log, _ := ActivityPath()
	for path, want := range map[string]os.FileMode{paths.DataDir: 0o700, paths.ConfigFile: 0o600, log: 0o600} {
		info, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		if got := info.Mode().Perm(); got != want {
			t.Errorf("%s mode = %o, want %o", path, got, want)
		}
	}
}

func TestLongHomeFallsBackToShortSocketPath(t *testing.T) {
	long := "/home/" + strings.Repeat("x", 120)
	if got := agentEndpoint("linux", long, long); len(got) > maxSocketPath {
		t.Fatalf("endpoint %q is %d bytes", got, len(got))
	}
	if got := agentEndpoint("linux", "/home/me/data", "/home/me/config"); filepath.ToSlash(got) != "/home/me/data/agent.sock" {
		t.Fatalf("endpoint = %q", got)
	}
}

func TestLockIsExclusiveAndReusable(t *testing.T) {
	path := t.TempDir() + "/lock"
	first, err := TryLock(path)
	if err != nil || first == nil {
		t.Fatalf("first lock = %v, %v", first, err)
	}
	if second, err := TryLock(path); err != nil || second != nil {
		t.Fatalf("second lock = %v, %v; want it refused", second, err)
	}
	first.Release()
	third, err := TryLock(path)
	if err != nil || third == nil {
		t.Fatalf("lock after release = %v, %v", third, err)
	}
	third.Release()
}

func TestWriteFileAtomicWaitsForReaders(t *testing.T) {
	path := filepath.Join(t.TempDir(), "filter")
	if err := WriteFileAtomic(path, []byte("old"), 0o600, false); err != nil {
		t.Fatal(err)
	}
	reader, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	time.AfterFunc(100*time.Millisecond, func() { _ = reader.Close() })
	if err := WriteFileAtomic(path, []byte("new"), 0o600, false); err != nil {
		t.Fatal(err)
	}
	if data, _ := os.ReadFile(path); string(data) != "new" {
		t.Fatalf("content = %q", data)
	}
}
