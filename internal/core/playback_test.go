package core

import (
	"errors"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func lookupWith(names ...string) commandLookup {
	return func(name string) (string, error) {
		for _, available := range names {
			if name == available {
				return filepath.Join("/tools", name), nil
			}
		}
		return "", errors.New("missing")
	}
}

func TestPlayerSelectionRespectsFormats(t *testing.T) {
	for _, test := range []struct {
		goos, extension, want string
		installed             []string
	}{
		{"darwin", ".mp3", "afplay", []string{"afplay"}},
		{"windows", ".mp3", "powershell", []string{"pwsh", "powershell"}},
		{"windows", ".wav", "pwsh", []string{"pwsh"}},
		{"linux", ".wav", "paplay", []string{"aplay", "ffplay", "paplay"}},
		{"linux", ".mp3", "ffplay", []string{"aplay", "ffplay", "paplay"}},
		{"linux", ".wav", "aplay", []string{"aplay"}},
		{"linux", ".mp3", "", []string{"aplay", "paplay"}},
		{"linux", ".wav", "", nil},
	} {
		choice, _ := selectPlayer(test.goos, test.extension, lookupWith(test.installed...))
		if choice.name != test.want {
			t.Errorf("%s %s with %v = %q, want %q", test.goos, test.extension, test.installed, choice.name, test.want)
		}
	}
}

func TestPlaybackStatusExplainsProblems(t *testing.T) {
	if status := DetectPlayback("linux", lookupWith()); status.Supported || len(status.Suggestions) == 0 || status.Message == "" {
		t.Fatalf("status = %+v", status)
	}
	if status := DetectPlayback("linux", lookupWith("aplay")); !status.Supported || status.VolumeSupported || status.VolumeMessage == "" {
		t.Fatalf("status = %+v", status)
	}
}

func TestPlaybackVolumeArguments(t *testing.T) {
	for name, want := range map[string]string{"afplay": "-v 0.42", "pw-play": "--volume=0.42", "paplay": "--volume=27525", "ffplay": "-volume 42", "powershell": "$p.Volume = 42 / 100"} {
		cmd := playbackCommand(playbackChoice{player: player{name: name}, Executable: name}, "/it's.wav", 42)
		if got := strings.Join(cmd.Args, " "); !strings.Contains(got, want) {
			t.Errorf("%s args = %q, want %q", name, got, want)
		}
	}
	if script := powerShellPlayScript("/it's.wav", 100); script != "(New-Object System.Media.SoundPlayer '/it''s.wav').PlaySync()" {
		t.Errorf("script = %q", script)
	}
}

func TestStopPlaybackStopsEverySound(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("uses sleep")
	}
	done := make(chan struct{}, 2)
	for i := 0; i < 2; i++ {
		cmd := exec.Command("sleep", "30")
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		active.Lock()
		active.commands[cmd] = struct{}{}
		active.Unlock()
		go func() { _ = cmd.Wait(); done <- struct{}{} }()
	}
	if err := StopPlayback(); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		select {
		case <-done:
		case <-time.After(5 * time.Second):
			t.Fatal("a sound kept playing after stop")
		}
	}
}
