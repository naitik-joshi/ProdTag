package main

import (
	"ProdTag/internal/core"
	"ProdTag/internal/starter"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func newTestApp(t *testing.T) *App {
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
	return NewApp()
}

func writeFile(t *testing.T, name, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

// tone is real audio, because imports check that a file can be decoded.
var tone = string(starter.Pack[0].WAV())

func addSound(t *testing.T, app *App, name string) core.SoundRecord {
	t.Helper()
	result, err := app.ImportSounds([]string{writeFile(t, name, tone)})
	if err != nil || len(result.Imported) != 1 {
		t.Fatalf("import %s: %+v %v", name, result.Failures, err)
	}
	sounds := result.Snapshot.Config.Sounds
	return sounds[len(sounds)-1]
}

func mustSaveRule(t *testing.T, app *App, request RuleRequest) core.RuleRecord {
	t.Helper()
	snapshot, err := app.SaveRule(request)
	if err != nil {
		t.Fatal(err)
	}
	return snapshot.Config.Rules[len(snapshot.Config.Rules)-1]
}

func TestImportKeepsGoodFilesWhenOthersFail(t *testing.T) {
	app := newTestApp(t)
	good := writeFile(t, "my_producer__tag.WAV", tone)
	result, err := app.ImportSounds([]string{writeFile(t, "notes.txt", "x"), good, writeFile(t, "empty.wav", ""), t.TempDir(), "/missing.wav"})
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Imported) != 1 || len(result.Failures) != 4 || len(result.Snapshot.Config.Sounds) != 1 {
		t.Fatalf("imported %v, failures %+v", result.Imported, result.Failures)
	}
	for _, failure := range result.Failures {
		if failure.File == "" || failure.Reason == "" {
			t.Errorf("unhelpful failure %+v", failure)
		}
	}
	sound := result.Snapshot.Config.Sounds[0]
	if sound.Name != "my producer tag" || sound.Format != "wav" || sound.OriginalPath == good {
		t.Errorf("sound = %+v", sound)
	}
	if data, err := os.ReadFile(sound.OriginalPath); err != nil || string(data) != tone {
		t.Errorf("library copy has %d bytes, %v", len(data), err)
	}
}

func TestImportRefusesDamagedAudio(t *testing.T) {
	if _, err := core.FindTool("ffprobe"); err != nil && runtime.GOOS != "darwin" {
		t.Skip("no decoder installed to judge the file")
	}
	app := newTestApp(t)
	result, err := app.ImportSounds([]string{writeFile(t, "broken.mp3", "not audio")})
	if err != nil || len(result.Imported) != 0 || len(result.Failures) != 1 || result.Failures[0].Reason != errNotAudio.Error() {
		t.Fatalf("imported %v, failures %+v, %v", result.Imported, result.Failures, err)
	}
}

func TestRenameAndDeleteSounds(t *testing.T) {
	app := newTestApp(t)
	first, second := addSound(t, app, "one.wav"), addSound(t, app, "two.wav")
	if _, err := app.RenameSound(first.ID, "  "); err == nil {
		t.Error("blank name accepted")
	}
	snapshot, err := app.RenameSound(first.ID, " Drop ")
	if err != nil || snapshot.Config.Sounds[0].Name != "Drop" {
		t.Fatalf("rename = %+v, %v", snapshot.Config.Sounds, err)
	}
	snapshot, err = app.SavePlaylist(PlaylistRequest{Name: "Mix", SoundIDs: []string{first.ID, second.ID, first.ID}})
	if err != nil || len(snapshot.Config.Playlists[0].SoundIDs) != 2 {
		t.Fatalf("playlist = %+v, %v", snapshot.Config.Playlists, err)
	}
	if _, err := app.DeleteSounds([]string{first.ID, "unknown"}); err == nil {
		t.Error("deleting an unknown sound succeeded")
	}
	if _, err := os.Stat(first.OriginalPath); err != nil {
		t.Error("a refused delete still removed a file")
	}
	snapshot, err = app.DeleteSounds([]string{first.ID})
	if err != nil || len(snapshot.Config.Sounds) != 1 || len(snapshot.Config.Playlists[0].SoundIDs) != 1 {
		t.Fatalf("after delete = %+v, %v", snapshot.Config, err)
	}
	if _, err := os.Stat(first.OriginalPath); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("library file remains: %v", err)
	}
}

func TestRemoveLibraryFileStaysInsideLibrary(t *testing.T) {
	outside := writeFile(t, "precious.wav", "keep")
	if err := removeLibraryFile(outside, t.TempDir()); err == nil {
		t.Fatal("deleted a file outside the library")
	}
	if _, err := os.Stat(outside); err != nil {
		t.Fatal(err)
	}
}

func TestLevelSoundWithoutFFmpegExplainsItself(t *testing.T) {
	app := newTestApp(t)
	sound := addSound(t, app, "raw.wav")
	original := findTool
	defer func() { findTool = original }()
	findTool = func(string) (string, error) { return "", errors.New("missing") }
	if app.GetAudioTools().CanLevel {
		t.Error("levelling reported as available")
	}
	snapshot, err := app.LevelSound(sound.ID)
	if err != nil {
		t.Fatal(err)
	}
	got := snapshot.Config.Sounds[0]
	if got.Status != "failed" || got.Error == nil || !strings.Contains(*got.Error, "FFmpeg") {
		t.Fatalf("sound = %+v", got)
	}
}

func TestLevelSoundWithFFmpeg(t *testing.T) {
	if _, err := core.FindTool("ffmpeg"); err != nil {
		t.Skip("ffmpeg not installed")
	}
	app := newTestApp(t)
	snapshot, err := app.AddStarterPack()
	if err != nil {
		t.Fatal(err)
	}
	id := snapshot.Config.Sounds[0].ID
	snapshot, err = app.LevelSound(id)
	if err != nil {
		t.Fatal(err)
	}
	sound := snapshot.Config.Sounds[0]
	if sound.Status != "ready" || sound.ProcessedPath == nil || sound.DurationMs == nil || *sound.DurationMs < 700 || *sound.DurationMs > 1000 {
		t.Fatalf("sound = %+v", sound)
	}
	broken := addSound(t, app, "broken.wav")
	if err := os.WriteFile(broken.OriginalPath, []byte("damaged later"), 0o600); err != nil {
		t.Fatal(err)
	}
	snapshot, err = app.LevelSound(broken.ID)
	if err != nil {
		t.Fatal(err)
	}
	failed := snapshot.Config.Sounds[len(snapshot.Config.Sounds)-1]
	if failed.Status != "failed" || failed.Error == nil || strings.Contains(*failed.Error, "ffmpeg version") {
		t.Fatalf("failure message = %v", *failed.Error)
	}
}

func TestDurationNeedsNoExternalToolsForWAV(t *testing.T) {
	original := findTool
	defer func() { findTool = original }()
	findTool = func(string) (string, error) { return "", exec.ErrNotFound }
	app := newTestApp(t)
	snapshot, err := app.AddStarterPack()
	if err != nil {
		t.Fatal(err)
	}
	sound := snapshot.Config.Sounds[0]
	if ms, err := audioDurationMs(sound.OriginalPath); err != nil || ms != *sound.DurationMs {
		t.Fatalf("duration = %d, %v; want %d", ms, err, *sound.DurationMs)
	}
	if ms, err := wavDurationMs(writeFile(t, "bad.wav", "RIFF????WAVEjunk")); err == nil {
		t.Fatalf("damaged WAV reported %d ms", ms)
	}
}

func TestStarterPackIsIdempotentAndRespectsExistingRules(t *testing.T) {
	app := newTestApp(t)
	mine := addSound(t, app, "mine.wav")
	mustSaveRule(t, app, RuleRequest{Name: "Mine", Enabled: true, EventType: "test_success", TargetType: "sound", TargetID: mine.ID})
	for i := 0; i < 2; i++ {
		snapshot, err := app.AddStarterPack()
		if err != nil {
			t.Fatal(err)
		}
		if len(snapshot.Config.Sounds) != 7 || len(snapshot.Config.Rules) != 6 {
			t.Fatalf("pass %d: %d sounds, %d rules", i, len(snapshot.Config.Sounds), len(snapshot.Config.Rules))
		}
	}
}

func TestRuleValidation(t *testing.T) {
	app := newTestApp(t)
	sound := addSound(t, app, "tag.wav")
	valid := RuleRequest{Name: "Tests", Enabled: true, EventType: "test_failure", TargetType: "sound", TargetID: sound.ID}
	zero, one := 0, 1
	for name, change := range map[string]func(*RuleRequest){
		"no name":            func(r *RuleRequest) { r.Name = " " },
		"unknown event":      func(r *RuleRequest) { r.EventType = "lunch" },
		"no target":          func(r *RuleRequest) { r.TargetID = "" },
		"deleted target":     func(r *RuleRequest) { r.TargetID = "gone" },
		"bad target type":    func(r *RuleRequest) { r.TargetType = "mixtape" },
		"bad regex":          func(r *RuleRequest) { r.MatchMode, r.CommandPattern = "regex", "(" },
		"empty pattern":      func(r *RuleRequest) { r.MatchMode = "exact" },
		"impossible outcome": func(r *RuleRequest) { r.ExitCode = &zero },
		"chance over 100":    func(r *RuleRequest) { r.Probability = 101 },
		"unknown id":         func(r *RuleRequest) { r.ID = "gone" },
	} {
		request := valid
		change(&request)
		if _, err := app.SaveRule(request); err == nil {
			t.Errorf("%s was accepted", name)
		}
	}
	valid.ExitCode, valid.CooldownMs, valid.Probability, valid.MinDurationMs = &one, 5000, 50, 1000
	rule := mustSaveRule(t, app, valid)
	valid.ID, valid.Name = rule.ID, "Renamed"
	updated := mustSaveRule(t, app, valid)
	if updated.ID != rule.ID || updated.Name != "Renamed" || updated.CooldownMs != 5000 || updated.Probability != 50 || updated.MinDurationMs != 1000 {
		t.Fatalf("updated rule = %+v", updated)
	}
	snapshot, err := app.ToggleRule(rule.ID, false)
	if err != nil || snapshot.Config.Rules[0].Enabled {
		t.Fatalf("toggle = %+v, %v", snapshot.Config.Rules, err)
	}
	if snapshot, err = app.DeleteRule(rule.ID); err != nil || len(snapshot.Config.Rules) != 0 {
		t.Fatalf("delete = %+v, %v", snapshot.Config.Rules, err)
	}
}

func TestSettingsPatchChangesOnlyGivenFields(t *testing.T) {
	app := newTestApp(t)
	muted, volume := true, 250
	snapshot, err := app.UpdateSettings(SettingsPatch{Muted: &muted, PlaybackVolume: &volume})
	if err != nil {
		t.Fatal(err)
	}
	if config := snapshot.Config; !config.Muted || config.PlaybackVolume != 100 || !config.Listening || !config.AutoLevel {
		t.Fatalf("config = %+v", config)
	}
}

func TestPreviewAndEvents(t *testing.T) {
	app := newTestApp(t)
	snapshot, err := app.AddStarterPack()
	if err != nil {
		t.Fatal(err)
	}
	preview, err := app.GetPreview("rule", snapshot.Config.Rules[0].ID)
	if err != nil || preview.Name != "Level up" || !strings.HasPrefix(preview.URL, "data:audio/wav;base64,") {
		t.Fatalf("preview = %.60v, %v", preview, err)
	}
	if _, err := app.GetPreview("sound", "gone"); err == nil {
		t.Error("previewed a deleted sound")
	}

	played := ""
	original := newEngine
	defer func() { newEngine = original }()
	newEngine = func(paths core.AppDataPaths) *core.Engine {
		engine := original(paths)
		engine.Play = func(path string, _ bool, _ int) error { played = path; return nil }
		return engine
	}
	exit := 0
	event := core.TerminalEvent{Command: "npm test", ExitCode: &exit}
	if result, err := app.PreviewEvent(event); err != nil || !result.Matched || played != "" {
		t.Fatalf("preview event = %+v, %v, played %q", result, err, played)
	}
	if result, err := app.SendEvent(event); err != nil || !result.PlaybackStarted || filepath.Base(played) != "starter-level-up.wav" {
		t.Fatalf("send event = %+v, %v, played %q", result, err, played)
	}
	if records, err := app.ListActivity(); err != nil || len(records) != 1 || records[0].RuleName != "Tests passed" {
		t.Fatalf("activity = %+v, %v", records, err)
	}
	if err := app.ClearActivity(); err != nil {
		t.Fatal(err)
	}
}
