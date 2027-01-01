package core

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
)

type commandLookup func(string) (string, error)

// player is an OS program that can play a file and exit.
type player struct {
	name   string
	volume bool
	// formats lists the extensions it decodes; nil means everything we import.
	formats []string
}

func (p player) plays(extension string) bool {
	if p.formats == nil {
		return true
	}
	for _, format := range p.formats {
		if format == extension {
			return true
		}
	}
	return false
}

// players are in order of preference. aplay plays compressed files as loud
// noise, so its format list matters.
func players(goos string) []player {
	switch goos {
	case "darwin":
		return []player{{name: "afplay", volume: true}}
	case "windows":
		return []player{{name: "powershell", volume: true}, {name: "pwsh", volume: true}}
	case "linux":
		return []player{
			{name: "pw-play", volume: true, formats: []string{".wav", ".flac", ".ogg"}},
			{name: "paplay", volume: true, formats: []string{".wav", ".flac", ".ogg"}},
			{name: "ffplay", volume: true},
			{name: "aplay", formats: []string{".wav"}},
		}
	}
	return nil
}

type playbackChoice struct {
	player
	Executable string
}

// selectPlayer finds an installed player for the extension, and the names of
// all installed players.
func selectPlayer(goos, extension string, lookup commandLookup) (playbackChoice, []string) {
	var choice playbackChoice
	found := []string{}
	for _, candidate := range players(goos) {
		path, err := lookup(candidate.name)
		if err != nil {
			continue
		}
		found = append(found, candidate.name)
		if choice.Executable == "" && candidate.plays(extension) {
			choice = playbackChoice{player: candidate, Executable: path}
		}
	}
	return choice, found
}

// active holds every sound this process started, so Stop silences them all.
var active = struct {
	sync.Mutex
	commands map[*exec.Cmd]struct{}
}{commands: map[*exec.Cmd]struct{}{}}

func DetectPlayback(goos string, lookup commandLookup) PlaybackStatus {
	choice, found := selectPlayer(goos, ".wav", lookup)
	status := PlaybackStatus{Supported: choice.Executable != "", Platform: goos, Method: choice.name, Alternatives: found, Suggestions: playbackSuggestions(goos), VolumeSupported: choice.volume}
	if status.Supported {
		status.Message = "Sounds play through " + choice.name + "."
	} else {
		status.Method, status.Message = "unavailable", missingPlayerMessage(goos, "")
	}
	if !status.VolumeSupported {
		status.VolumeMessage = "This player follows the system volume, so the ProdTag volume slider has no effect."
	}
	active.Lock()
	status.Playing = len(active.commands) > 0
	active.Unlock()
	return status
}

func GetPlaybackStatus() PlaybackStatus { return DetectPlayback(runtime.GOOS, FindTool) }

// StartPlayback plays path in the background and returns once it has started.
func StartPlayback(path string, stopPrevious bool, volume int) error {
	if path == "" {
		return errors.New("sound path is empty")
	}
	if _, err := os.Stat(path); err != nil {
		return fmt.Errorf("sound file unavailable: %w", err)
	}
	extension := strings.ToLower(filepath.Ext(path))
	choice, _ := selectPlayer(runtime.GOOS, extension, FindTool)
	if choice.Executable == "" {
		return errors.New(missingPlayerMessage(runtime.GOOS, extension))
	}
	cmd := playbackCommand(choice, path, clamp(volume, 0, 100))
	HideWindow(cmd)

	active.Lock()
	defer active.Unlock()
	if stopPrevious {
		stopActiveLocked()
	}
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("start %s: %w", choice.name, err)
	}
	active.commands[cmd] = struct{}{}
	go func() {
		_ = cmd.Wait()
		active.Lock()
		delete(active.commands, cmd)
		active.Unlock()
	}()
	return nil
}

func StopPlayback() error {
	active.Lock()
	defer active.Unlock()
	return stopActiveLocked()
}

func stopActiveLocked() error {
	var failures []error
	for cmd := range active.commands {
		if err := cmd.Process.Kill(); err != nil && !errors.Is(err, os.ErrProcessDone) {
			failures = append(failures, fmt.Errorf("stop playback: %w", err))
		}
		delete(active.commands, cmd)
	}
	return errors.Join(failures...)
}

func playbackCommand(choice playbackChoice, path string, volume int) *exec.Cmd {
	switch choice.name {
	case "afplay":
		return exec.Command(choice.Executable, "-v", fmt.Sprintf("%.2f", float64(volume)/100), path)
	case "pw-play":
		return exec.Command(choice.Executable, fmt.Sprintf("--volume=%.2f", float64(volume)/100), path)
	case "paplay":
		return exec.Command(choice.Executable, fmt.Sprintf("--volume=%d", volume*65536/100), path)
	case "ffplay":
		return exec.Command(choice.Executable, "-nodisp", "-autoexit", "-loglevel", "quiet", "-volume", fmt.Sprintf("%d", volume), path)
	case "powershell", "pwsh":
		return exec.Command(choice.Executable, "-NoLogo", "-NoProfile", "-NonInteractive", "-WindowStyle", "Hidden", "-Command", powerShellPlayScript(path, volume))
	}
	return exec.Command(choice.Executable, path)
}

// powerShellPlayScript uses SoundPlayer for plain WAV files at full volume and
// WPF's MediaPlayer for everything else, because SoundPlayer only knows WAV
// and has no volume control.
func powerShellPlayScript(path string, volume int) string {
	quoted := "'" + strings.ReplaceAll(path, "'", "''") + "'"
	if volume == 100 && strings.EqualFold(filepath.Ext(path), ".wav") {
		return "(New-Object System.Media.SoundPlayer " + quoted + ").PlaySync()"
	}
	return "Add-Type -AssemblyName PresentationCore; $p = New-Object System.Windows.Media.MediaPlayer; " +
		fmt.Sprintf("$p.Volume = %d / 100; $p.Open([Uri]%s); ", volume, quoted) +
		"$n = 0; while (-not $p.NaturalDuration.HasTimeSpan -and $n -lt 40) { Start-Sleep -Milliseconds 50; $n++ }; " +
		"$p.Play(); if ($p.NaturalDuration.HasTimeSpan) { Start-Sleep -Milliseconds ([int]$p.NaturalDuration.TimeSpan.TotalMilliseconds + 150) }; $p.Close()"
}

func playbackSuggestions(goos string) []DependencySuggestion {
	switch goos {
	case "windows":
		return []DependencySuggestion{{Platform: "Windows", Label: "PowerShell", Command: "winget install --id Microsoft.PowerShell --source winget", Detail: "Windows PowerShell ships with Windows and is normally found automatically."}}
	case "linux":
		return []DependencySuggestion{
			{Platform: "Debian / Ubuntu", Label: "PulseAudio tools", Command: "sudo apt install pulseaudio-utils", Detail: "Provides paplay."},
			{Platform: "Fedora", Label: "PulseAudio tools", Command: "sudo dnf install pulseaudio-utils", Detail: "Provides paplay."},
			{Platform: "Arch", Label: "PulseAudio tools", Command: "sudo pacman -S libpulse", Detail: "Provides paplay."},
		}
	}
	return []DependencySuggestion{}
}

func missingPlayerMessage(goos, extension string) string {
	switch {
	case goos == "linux" && extension != "" && extension != ".wav":
		return fmt.Sprintf("No installed player supports %s files. Install FFmpeg, then level this sound to convert it.", strings.TrimPrefix(extension, "."))
	case goos == "linux":
		return "No audio player was found. Install pulseaudio-utils (paplay) or FFmpeg (ffplay)."
	case goos == "windows":
		return "PowerShell was not found, so sounds cannot play."
	case goos == "darwin":
		return "The macOS afplay tool was not found, so sounds cannot play."
	}
	return "Sound playback is not available on this platform."
}
