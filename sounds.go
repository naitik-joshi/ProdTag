package main

import (
	"ProdTag/internal/core"
	"ProdTag/internal/starter"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	mathrand "math/rand/v2"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// Producer tags are seconds long; this only keeps out accidental albums.
const maxImportBytes = 50 << 20

var audioTypes = map[string]string{
	".mp3": "audio/mpeg", ".wav": "audio/wav", ".m4a": "audio/mp4", ".ogg": "audio/ogg", ".flac": "audio/flac",
}

// ImportResult reports files that could not be imported next to those that
// could, so one bad file never blocks the rest.
type ImportResult struct {
	Snapshot core.ConfigSnapshot `json:"snapshot"`
	Imported []string            `json:"imported"`
	Failures []ImportFailure     `json:"failures"`
}

type ImportFailure struct {
	File   string `json:"file"`
	Reason string `json:"reason"`
}

func (a *App) SelectSoundFiles() ([]string, error) {
	return runtime.OpenMultipleFilesDialog(a.ctx, runtime.OpenDialogOptions{
		Title:   "Add sounds",
		Filters: []runtime.FileFilter{{DisplayName: "Audio (MP3, WAV, M4A, OGG, FLAC)", Pattern: "*.mp3;*.wav;*.m4a;*.ogg;*.flac"}},
	})
}

func (a *App) ImportSounds(paths []string) (ImportResult, error) {
	result := ImportResult{Imported: []string{}, Failures: []ImportFailure{}}
	if err := core.EnsureAppData(); err != nil {
		return result, err
	}
	dataPaths, err := core.GetAppDataPaths()
	if err != nil {
		return result, err
	}
	records := []core.SoundRecord{}
	for _, path := range paths {
		record, err := importSound(strings.TrimSpace(path), dataPaths.OriginalSoundsDir)
		if err != nil {
			result.Failures = append(result.Failures, ImportFailure{File: filepath.Base(path), Reason: err.Error()})
			continue
		}
		records = append(records, record)
		result.Imported = append(result.Imported, record.ID)
	}
	if len(records) == 0 {
		result.Snapshot, err = core.LoadConfigSnapshot()
		return result, err
	}
	result.Snapshot, err = core.UpdateConfig(func(config *core.AppConfig) error {
		config.Sounds = append(config.Sounds, records...)
		return nil
	})
	return result, err
}

func importSound(source, library string) (core.SoundRecord, error) {
	info, err := os.Stat(source)
	if err != nil {
		return core.SoundRecord{}, errors.New("the file could not be opened")
	}
	extension := strings.ToLower(filepath.Ext(source))
	switch {
	case info.IsDir():
		return core.SoundRecord{}, errors.New("this is a folder; drop the audio files inside it instead")
	case audioTypes[extension] == "":
		return core.SoundRecord{}, errors.New("only MP3, WAV, M4A, OGG and FLAC files are supported")
	case info.Size() == 0:
		return core.SoundRecord{}, errors.New("the file is empty")
	case info.Size() > maxImportBytes:
		return core.SoundRecord{}, fmt.Errorf("the file is larger than %d MB; trim it to a short clip first", maxImportBytes>>20)
	}
	duration, err := audioDurationMs(source)
	if errors.Is(err, errNotAudio) {
		return core.SoundRecord{}, err
	}
	id, err := newID()
	if err != nil {
		return core.SoundRecord{}, err
	}
	stem := strings.TrimSuffix(filepath.Base(source), filepath.Ext(source))
	target := filepath.Join(library, id+"-"+fileSlug(stem)+extension)
	if err := copyFile(source, target); err != nil {
		return core.SoundRecord{}, err
	}
	record := core.SoundRecord{ID: id, Name: displayName(stem), OriginalPath: target, Format: extension[1:], CreatedAt: timestamp(), Status: "imported"}
	if duration > 0 {
		record.DurationMs = &duration
	}
	return record, nil
}

func (a *App) RenameSound(id, name string) (core.ConfigSnapshot, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return core.ConfigSnapshot{}, errors.New("give the sound a name")
	}
	return core.UpdateConfig(func(config *core.AppConfig) error {
		index, err := findSound(*config, id)
		if err == nil {
			config.Sounds[index].Name = name
		}
		return err
	})
}

// LevelSound evens out a sound's volume. The slow conversion runs before the
// config is locked, so the rest of the app stays responsive.
func (a *App) LevelSound(id string) (core.ConfigSnapshot, error) {
	snapshot, err := core.LoadConfigSnapshot()
	if err != nil {
		return core.ConfigSnapshot{}, err
	}
	index, err := findSound(snapshot.Config, id)
	if err != nil {
		return core.ConfigSnapshot{}, err
	}
	target := filepath.Join(snapshot.Paths.ProcessedSoundsDir, id+".wav")
	levelErr := levelAudio(snapshot.Config.Sounds[index].OriginalPath, target)
	return core.UpdateConfig(func(config *core.AppConfig) error {
		index, err := findSound(*config, id)
		if err != nil {
			_ = os.Remove(target) // Deleted while converting.
			return err
		}
		sound := &config.Sounds[index]
		if levelErr != nil {
			message := levelErr.Error()
			sound.Status, sound.Error = "failed", &message
			return nil
		}
		if sound.ProcessedPath != nil && *sound.ProcessedPath != target {
			_ = removeLibraryFile(*sound.ProcessedPath, snapshot.Paths.ProcessedSoundsDir)
		}
		sound.ProcessedPath, sound.Status, sound.Error = &target, "ready", nil
		if ms, err := audioDurationMs(target); err == nil {
			sound.DurationMs = &ms
		}
		return nil
	})
}

// DeleteSounds removes the records first. If removing a file then fails, the
// worst case is an orphaned file rather than a broken library entry.
func (a *App) DeleteSounds(ids []string) (core.ConfigSnapshot, error) {
	doomed := map[string]bool{}
	for _, id := range ids {
		doomed[id] = true
	}
	var removed []core.SoundRecord
	snapshot, err := core.UpdateConfig(func(config *core.AppConfig) error {
		kept := []core.SoundRecord{}
		for _, sound := range config.Sounds {
			if doomed[sound.ID] {
				removed = append(removed, sound)
			} else {
				kept = append(kept, sound)
			}
		}
		if len(removed) != len(doomed) {
			return errors.New("that sound is no longer in the library")
		}
		config.Sounds = kept
		for i := range config.Playlists {
			playlist := &config.Playlists[i]
			remaining := []string{}
			for _, id := range playlist.SoundIDs {
				if !doomed[id] {
					remaining = append(remaining, id)
				}
			}
			if len(remaining) != len(playlist.SoundIDs) {
				playlist.SoundIDs, playlist.UpdatedAt = remaining, timestamp()
			}
		}
		return nil
	})
	if err != nil {
		return core.ConfigSnapshot{}, err
	}
	for _, sound := range removed {
		_ = removeLibraryFile(sound.OriginalPath, snapshot.Paths.OriginalSoundsDir)
		if sound.ProcessedPath != nil {
			_ = removeLibraryFile(*sound.ProcessedPath, snapshot.Paths.ProcessedSoundsDir)
		}
	}
	return snapshot, nil
}

// AddStarterPack adds the built-in sounds, plus a rule for each event that has
// none yet. Running it twice changes nothing.
func (a *App) AddStarterPack() (core.ConfigSnapshot, error) {
	if err := core.EnsureAppData(); err != nil {
		return core.ConfigSnapshot{}, err
	}
	paths, err := core.GetAppDataPaths()
	if err != nil {
		return core.ConfigSnapshot{}, err
	}
	for _, sound := range starter.Pack {
		if err := core.WriteFileAtomic(starterPath(paths, sound), sound.WAV(), 0o600, false); err != nil {
			return core.ConfigSnapshot{}, err
		}
	}
	return core.UpdateConfig(func(config *core.AppConfig) error {
		covered := map[string]bool{}
		for _, rule := range config.Rules {
			covered[rule.EventType] = true
		}
		for _, sound := range starter.Pack {
			if _, err := findSound(*config, sound.ID); err != nil {
				duration := sound.DurationMs()
				config.Sounds = append(config.Sounds, core.SoundRecord{ID: sound.ID, Name: sound.Name, OriginalPath: starterPath(paths, sound), DurationMs: &duration, Format: "wav", CreatedAt: timestamp(), Status: "ready"})
			}
			if covered[sound.EventType] {
				continue
			}
			id, err := newID()
			if err != nil {
				return err
			}
			config.Rules = append(config.Rules, core.RuleRecord{ID: id, Name: sound.RuleName, Enabled: true, EventType: sound.EventType, SoundID: sound.ID, TargetType: "sound", TargetID: sound.ID, CreatedAt: timestamp(), UpdatedAt: timestamp()})
		}
		return nil
	})
}

func starterPath(paths core.AppDataPaths, sound starter.Sound) string {
	return filepath.Join(paths.OriginalSoundsDir, sound.ID+".wav")
}

// SoundPreview is playable audio for the frontend.
type SoundPreview struct {
	SoundID string `json:"soundId"`
	Name    string `json:"name"`
	URL     string `json:"url"`
}

// GetPreview returns the audio for a "sound", "playlist" or "rule".
func (a *App) GetPreview(kind, id string) (SoundPreview, error) {
	snapshot, err := core.LoadConfigSnapshot()
	if err != nil {
		return SoundPreview{}, err
	}
	target := core.RuleRecord{TargetType: kind, TargetID: id}
	if kind == "rule" {
		index, err := findRule(snapshot.Config, id)
		if err != nil {
			return SoundPreview{}, err
		}
		target = snapshot.Config.Rules[index]
	}
	preview := core.DefaultConfig()
	preview.Sounds, preview.Playlists = snapshot.Config.Sounds, snapshot.Config.Playlists
	sound, problem := core.ResolveTarget(preview, target, mathrand.IntN, "")
	if sound == nil {
		return SoundPreview{}, errors.New(strings.TrimPrefix(problem, "Matched, but "))
	}
	path := core.PlayablePath(*sound)
	data, err := os.ReadFile(path)
	if err != nil {
		return SoundPreview{}, fmt.Errorf("the file for %q is missing", sound.Name)
	}
	url := "data:" + audioTypes[strings.ToLower(filepath.Ext(path))] + ";base64," + base64.StdEncoding.EncodeToString(data)
	return SoundPreview{SoundID: sound.ID, Name: sound.Name, URL: url}, nil
}

func findSound(config core.AppConfig, id string) (int, error) {
	for i := range config.Sounds {
		if config.Sounds[i].ID == id {
			return i, nil
		}
	}
	return -1, errors.New("that sound is no longer in the library")
}

func copyFile(source, target string) error {
	in, err := os.Open(source)
	if err != nil {
		return errors.New("the file could not be opened")
	}
	defer in.Close()
	out, err := os.OpenFile(target, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return fmt.Errorf("could not write to the sound library: %w", err)
	}
	_, err = io.Copy(out, in)
	if closeErr := out.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		_ = os.Remove(target)
		return fmt.Errorf("could not copy the file: %w", err)
	}
	return nil
}

// removeLibraryFile refuses paths outside root, so a hand-edited config can
// never make ProdTag delete someone's original file.
func removeLibraryFile(path, root string) error {
	rel, err := filepath.Rel(root, path)
	if err != nil || rel == "." || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return fmt.Errorf("refusing to delete %s: it is outside the sound library", path)
	}
	if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}

func newID() (string, error) {
	data := make([]byte, 8)
	if _, err := rand.Read(data); err != nil {
		return "", err
	}
	return hex.EncodeToString(data), nil
}

func timestamp() string { return time.Now().UTC().Format(time.RFC3339) }

// displayName turns a file name like "my_tag_01" into "my tag 01".
func displayName(stem string) string {
	if name := strings.Join(strings.Fields(strings.ReplaceAll(stem, "_", " ")), " "); name != "" {
		return name
	}
	return "Untitled sound"
}

func fileSlug(value string) string {
	slug := strings.Map(func(char rune) rune {
		switch {
		case char >= 'a' && char <= 'z', char >= '0' && char <= '9', char == '-', char == '_':
			return char
		case char == ' ' || char == '.':
			return '-'
		}
		return -1
	}, strings.ToLower(value))
	if slug = strings.Trim(slug, "-"); slug == "" {
		return "sound"
	}
	return slug[:min(len(slug), 60)]
}
