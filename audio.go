package main

import (
	"ProdTag/internal/core"
	"encoding/binary"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	goruntime "runtime"
	"strconv"
	"strings"
)

// Replaced in tests.
var (
	findTool   = core.FindTool
	newCommand = func(name string, args ...string) *exec.Cmd {
		cmd := exec.Command(name, args...)
		core.HideWindow(cmd)
		return cmd
	}
)

var (
	errDurationUnknown = errors.New("duration is not available")
	errNotAudio        = errors.New("this file is damaged or is not really audio")
)

type AudioTools struct {
	CanLevel       bool   `json:"canLevel"`
	InstallCommand string `json:"installCommand"`
}

// GetAudioTools reports whether FFmpeg is available to even out volume.
func (a *App) GetAudioTools() AudioTools {
	_, err := findTool("ffmpeg")
	tools := AudioTools{CanLevel: err == nil}
	switch goruntime.GOOS {
	case "darwin":
		tools.InstallCommand = "brew install ffmpeg"
	case "windows":
		tools.InstallCommand = "winget install Gyan.FFmpeg"
	default:
		tools.InstallCommand = "sudo apt install ffmpeg"
	}
	return tools
}

// levelAudio writes a WAV copy at a consistent loudness, which also gives every
// player a format it can decode.
func levelAudio(source, target string) error {
	ffmpeg, err := findTool("ffmpeg")
	if err != nil {
		return errors.New("FFmpeg is needed to even out volume, and it is not installed")
	}
	output, err := newCommand(ffmpeg, "-nostdin", "-hide_banner", "-loglevel", "error", "-y",
		"-i", source, "-vn", "-af", "loudnorm=I=-16:TP=-1.5:LRA=11", "-ar", "44100", "-ac", "2", target).CombinedOutput()
	if err == nil {
		return nil
	}
	_ = os.Remove(target)
	if line, _, _ := strings.Cut(strings.TrimSpace(string(output)), "\n"); line != "" {
		return fmt.Errorf("FFmpeg could not read this file: %s", line)
	}
	return fmt.Errorf("FFmpeg failed: %w", err)
}

var afinfoDuration = regexp.MustCompile(`(?m)^estimated duration: ([0-9.]+) sec`)

// audioDurationMs tries the cheapest reader first. It returns errNotAudio only
// when a decoder looked at the file and rejected it; without a decoder the
// length is merely unknown.
func audioDurationMs(path string) (int64, error) {
	if ms, err := wavDurationMs(path); err == nil {
		return ms, nil
	}
	if ffprobe, err := findTool("ffprobe"); err == nil {
		output, err := newCommand(ffprobe, "-v", "error", "-show_entries", "format=duration", "-of", "default=noprint_wrappers=1:nokey=1", path).Output()
		if err != nil {
			return 0, errNotAudio
		}
		if ms := secondsToMs(strings.TrimSpace(string(output))); ms > 0 {
			return ms, nil
		}
		return 0, errDurationUnknown
	}
	if goruntime.GOOS == "darwin" {
		output, err := newCommand("/usr/bin/afinfo", path).Output()
		if err != nil && strings.ToLower(filepath.Ext(path)) != ".ogg" { // older macOS cannot read Ogg
			return 0, errNotAudio
		}
		if match := afinfoDuration.FindSubmatch(output); match != nil {
			if ms := secondsToMs(string(match[1])); ms > 0 {
				return ms, nil
			}
		}
	}
	return 0, errDurationUnknown
}

func secondsToMs(value string) int64 {
	seconds, err := strconv.ParseFloat(value, 64)
	if err != nil {
		return 0
	}
	return int64(seconds * 1000)
}

// wavDurationMs reads the length from a WAV header without external tools.
func wavDurationMs(path string) (int64, error) {
	file, err := os.Open(path)
	if err != nil {
		return 0, err
	}
	defer file.Close()
	header := make([]byte, 12)
	if _, err := file.ReadAt(header, 0); err != nil || string(header[:4]) != "RIFF" || string(header[8:]) != "WAVE" {
		return 0, errDurationUnknown
	}
	info, err := file.Stat()
	if err != nil {
		return 0, err
	}
	var bytesPerSecond int64
	chunk := make([]byte, 8)
	for offset := int64(12); ; {
		if _, err := file.ReadAt(chunk, offset); err != nil {
			return 0, errDurationUnknown
		}
		size := int64(binary.LittleEndian.Uint32(chunk[4:]))
		switch string(chunk[:4]) {
		case "fmt ":
			format := make([]byte, 12)
			if _, err := file.ReadAt(format, offset+8); err != nil {
				return 0, errDurationUnknown
			}
			bytesPerSecond = int64(binary.LittleEndian.Uint32(format[8:]))
		case "data":
			// Streamed WAVs carry a placeholder size, so trust the file length.
			size = min(size, info.Size()-offset-8)
			if bytesPerSecond == 0 || size <= 0 {
				return 0, errDurationUnknown
			}
			return size * 1000 / bytesPerSecond, nil
		}
		offset += 8 + size + size%2
	}
}
