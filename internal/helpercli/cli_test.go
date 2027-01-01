package helpercli

import (
	"ProdTag/internal/agentipc"
	"ProdTag/internal/core"
	"bytes"
	"encoding/base64"
	"errors"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

type harness struct {
	received []core.TerminalEvent
	played   int
	agentErr error
}

func setup(t *testing.T) *harness {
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
	h := &harness{}
	send, engine := sendToAgent, newEngine
	t.Cleanup(func() { sendToAgent, newEngine = send, engine })
	sendToAgent = func(event core.TerminalEvent) (core.RuleMatchResult, error) {
		h.received = append(h.received, event)
		return core.RuleMatchResult{Matched: true, Rule: &core.RuleRecord{Name: "Rule"}, Message: "Played"}, h.agentErr
	}
	newEngine = func(paths core.AppDataPaths) *core.Engine {
		e := engine(paths)
		e.Play = func(string, bool, int) error { h.played++; return nil }
		return e
	}
	_, err := core.UpdateConfig(func(c *core.AppConfig) error {
		c.Sounds = []core.SoundRecord{{ID: "s", Name: "Sound", OriginalPath: "/fake.wav"}}
		c.Rules = []core.RuleRecord{{ID: "r", Name: "Rule", Enabled: true, EventType: "command_success", TargetType: "sound", TargetID: "s"}}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return h
}

func run(args ...string) (int, string) {
	var out bytes.Buffer
	code := Run(args, &out, &out)
	return code, out.String()
}

func TestEmitPrefersTheAgent(t *testing.T) {
	h := setup(t)
	code, out := run("emit", "--command", "ls", "--exit-code", "0", "--duration-ms", "5")
	if code != 0 || len(h.received) != 1 || h.played != 0 {
		t.Fatalf("code=%d played=%d out=%s", code, h.played, out)
	}
	if event := h.received[0]; event.Command != "ls" || *event.ExitCode != 0 || *event.DurationMs != 5 || event.Cwd == "" {
		t.Fatalf("event = %+v", event)
	}
	if records, _ := core.ReadActivity(10); len(records) != 0 {
		t.Fatal("the helper logged an event the agent already owns")
	}
}

func TestEmitWithoutAgentPlaysDirectly(t *testing.T) {
	h := setup(t)
	h.agentErr = agentipc.ErrUnavailable
	if code, out := run("emit", "--command", "ls", "--exit-code", "0"); code != 0 || h.played != 1 || !strings.Contains(out, "Sound") {
		t.Fatalf("code=%d played=%d out=%s", code, h.played, out)
	}
}

// If the agent got the event but answered badly, playing it again here could
// double the sound.
func TestEmitNeverPlaysTwice(t *testing.T) {
	h := setup(t)
	h.agentErr = errors.New("timed out")
	if code, _ := run("emit", "--command", "ls", "--exit-code", "0"); code != 1 || h.played != 0 {
		t.Fatalf("code=%d played=%d", code, h.played)
	}
}

func TestEmitPayloadAndLimits(t *testing.T) {
	h := setup(t)
	payload := base64.StdEncoding.EncodeToString([]byte(`{"command":"git push \"origin\"","exitCode":1,"durationMs":20}`))
	if code, out := run("emit", "--payload", payload); code != 0 {
		t.Fatal(out)
	}
	if event := h.received[0]; event.Command != `git push "origin"` || *event.ExitCode != 1 {
		t.Fatalf("event = %+v", event)
	}
	if code, _ := run("emit", "--command", strings.Repeat("é", maxCommandBytes), "--exit-code", "0"); code != 0 {
		t.Fatal("long command rejected")
	}
	if got := h.received[1].Command; len(got) > maxCommandBytes || strings.ContainsRune(got, '\uFFFD') {
		t.Fatalf("truncated to %d bytes", len(got))
	}
	for _, args := range [][]string{{"emit", "--payload", "%%"}, {"emit", "--exit-code", "x"}, {"dance"}} {
		if code, _ := run(args...); code != 2 {
			t.Errorf("%v exited %d", args, code)
		}
	}
}
