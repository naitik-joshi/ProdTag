package scripts

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

type powerShellEvent struct {
	Command    string `json:"command"`
	ExitCode   int    `json:"exitCode"`
	DurationMs int64  `json:"durationMs"`
	Cwd        string `json:"cwd"`
}

func powerShells(t *testing.T) map[string]string {
	t.Helper()
	found := map[string]string{}
	for _, name := range []string{"pwsh", "powershell"} {
		if path, err := exec.LookPath(name); err == nil {
			found[name] = path
		}
	}
	if len(found) == 0 {
		t.Skip("PowerShell not installed")
	}
	return found
}

func powerShellQuote(value string) string { return "'" + strings.ReplaceAll(value, "'", "''") + "'" }

// powerShellSession types lines into a real interactive PowerShell and returns
// the events the hook sent. It waits for at least want events.
func powerShellSession(t *testing.T, want int, executable, filter, setup string, lines ...string) []powerShellEvent {
	t.Helper()
	dir := t.TempDir()
	log := filepath.Join(dir, "calls")
	source, err := Files.ReadFile("prodtag.ps1")
	if err != nil {
		t.Fatal(err)
	}
	hook := strings.NewReplacer("@PRODTAG_HELPER@", powerShellQuote(helper), "@PRODTAG_FILTER@", powerShellQuote(filepath.Join(dir, "filter"))).Replace(string(source))
	for name, content := range map[string]string{
		"filter": filter, "hook.ps1": hook,
		"profile.ps1": "$program = " + powerShellQuote(helper) + "\n" + setup + "\n. " + powerShellQuote(filepath.Join(dir, "hook.ps1")) + "\n",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, executable, "-NoLogo", "-NoProfile", "-ExecutionPolicy", "Bypass", "-NoExit", "-File", filepath.Join(dir, "profile.ps1"))
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), logVariable+"="+log)
	cmd.Stdin = strings.NewReader(strings.Join(lines, "\n") + "\nexit 0\n")
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("%s: %v\n%.3000s", executable, err, output)
	}

	data := []byte{}
	for deadline := time.Now().Add(15 * time.Second); time.Now().Before(deadline); time.Sleep(20 * time.Millisecond) {
		if data, _ = os.ReadFile(log); strings.Count(string(data), "\n") >= want {
			break
		}
	}
	time.Sleep(500 * time.Millisecond) // In case there is one launch too many.
	data, _ = os.ReadFile(log)

	events := []powerShellEvent{}
	for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		if line == "" {
			continue
		}
		payload, found := strings.CutPrefix(line, "emit|--quiet|--payload|")
		decoded, err := base64.StdEncoding.DecodeString(strings.TrimSuffix(payload, "|"))
		event := powerShellEvent{}
		if !found || err != nil || json.Unmarshal(decoded, &event) != nil {
			t.Fatalf("unexpected launch %q", line)
		}
		events = append(events, event)
	}
	if len(events) != want {
		t.Logf("session output:\n%.3000s", output)
	}
	return events
}

func TestPowerShellReportsOnlyWhatRulesNeed(t *testing.T) {
	filter := "prodtag-filter 1\nok\t0\tgit push\nfail\t0\tpytest\n42\t0\t\nok\t3600000\t\n"
	for name, executable := range powerShells(t) {
		t.Run(name, func(t *testing.T) {
			events := powerShellSession(t, 5, executable, filter, "",
				"echo hello", "", "echo 'git push'", "", "", "& $program exit 0 pytest", "& $program exit 1 pytest",
				"& $program exit 130 pytest", "& $program exit 7", "& $program exit 42", "$global:LASTEXITCODE = 0",
				"Get-Item pytest-is-missing", "echo 'git push \"it''s\"'")
			want := map[string]int{"echo 'git push'": 0, "& $program exit 1 pytest": 1, "& $program exit 42": 42, "Get-Item pytest-is-missing": 1, "echo 'git push \"it''s\"'": 0}
			for _, event := range events {
				code, expected := want[event.Command]
				if !expected || code != event.ExitCode || event.Cwd == "" || event.DurationMs < 0 {
					t.Errorf("unexpected event %+v", event)
				}
				delete(want, event.Command)
			}
			if len(want) != 0 {
				t.Errorf("never reported: %v", want)
			}
		})
	}
}

func TestPowerShellKeepsThePromptIntact(t *testing.T) {
	for name, executable := range powerShells(t) {
		t.Run(name, func(t *testing.T) {
			marker := filepath.Join(t.TempDir(), "marker")
			setup := "function global:prompt { $ok = $?; [IO.File]::AppendAllText(" + powerShellQuote(marker) + ", \"$ok $global:LASTEXITCODE;\"); 'PS> ' }"
			events := powerShellSession(t, 1, executable, "prodtag-filter 1\nfail\t0\t\n", setup,
				"& $program exit 9", "$env:PRODTAG_ENABLED = '0'", "& $program exit 3")
			if len(events) != 1 || events[0].ExitCode != 9 {
				t.Errorf("events = %+v", events)
			}
			data, err := os.ReadFile(marker)
			if states := string(data); err != nil || !strings.Contains(states, "False 9;True 9;False 3;") {
				t.Errorf("the original prompt saw %q, %v", states, err)
			}
		})
	}
}
