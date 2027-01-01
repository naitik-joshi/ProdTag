//go:build !windows

package scripts

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// helper is a stand-in for prodtag-helper that logs its arguments. All tests
// share it because macOS scans every new executable on its first launch.
var helper string

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "prodtag-shell-test")
	if err != nil {
		panic(err)
	}
	helper = filepath.Join(dir, "it's helper")
	// One write per call, so parallel launches cannot interleave.
	script := "#!/bin/sh\n[ $# = 0 ] && exit\ncall=$(printf '%s|' \"$@\" | tr '\\n' ' ')\nprintf '%s\\n' \"$call\" >>\"$PRODTAG_TEST_LOG\"\n"
	if err := os.WriteFile(helper, []byte(script), 0o700); err == nil {
		err = exec.Command(helper).Run()
	}
	if err != nil {
		panic(err)
	}
	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}

// session runs lines in a real interactive shell and returns the arguments of
// every helper launch. It waits for at least want launches.
func session(t *testing.T, want int, executable, script, filter, setup string, lines ...string) []string {
	t.Helper()
	dir := t.TempDir()
	log := filepath.Join(dir, "calls")
	write := func(path, content string, mode os.FileMode) {
		t.Helper()
		if err := os.WriteFile(path, []byte(content), mode); err != nil {
			t.Fatal(err)
		}
	}
	write(filepath.Join(dir, "filter"), filter, 0o600)
	source, err := Files.ReadFile(script)
	if err != nil {
		t.Fatal(err)
	}
	quote := func(value string) string { return "'" + strings.ReplaceAll(value, "'", `'\''`) + "'" }
	if script == "prodtag.ps1" {
		quote = func(value string) string { return "'" + strings.ReplaceAll(value, "'", "''") + "'" }
	}
	hook := filepath.Join(dir, "hook"+filepath.Ext(script))
	write(hook, strings.NewReplacer("@PRODTAG_HELPER@", quote(helper), "@PRODTAG_FILTER@", quote(filepath.Join(dir, "filter"))).Replace(string(source)), 0o600)
	// An earlier session's history must never be replayed.
	write(filepath.Join(dir, "history"), "git push from-yesterday\n", 0o600)

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	var cmd *exec.Cmd
	loads := setup + "\n. " + quote(hook) + "\n"
	switch script {
	case "prodtag.zsh":
		write(filepath.Join(dir, ".zshrc"), loads, 0o600)
		cmd = exec.CommandContext(ctx, executable, "-i")
	case "prodtag.bash":
		write(filepath.Join(dir, "rc"), loads, 0o600)
		cmd = exec.CommandContext(ctx, executable, "--noprofile", "--rcfile", filepath.Join(dir, "rc"), "-i")
	}
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "HOME="+dir, "ZDOTDIR="+dir, "HISTFILE="+filepath.Join(dir, "history"), "HISTCONTROL=ignoredups", "BASH_SILENCE_DEPRECATION_WARNING=1", "TERM=dumb", "PRODTAG_TEST_LOG="+log)
	cmd.Stdin = strings.NewReader(strings.Join(lines, "\n") + "\nexit 0\n")
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("%s: %v\n%.2000s", executable, err, output)
	}
	if text := string(output); strings.Contains(text, "[1]") || strings.Contains(text, "command not found") {
		t.Errorf("the hook printed to the terminal:\n%s", text)
	}
	// The helper runs in the background, so wait for it, and then a little longer
	// in case there is one launch too many.
	data := []byte{}
	for deadline := time.Now().Add(10 * time.Second); time.Now().Before(deadline); time.Sleep(20 * time.Millisecond) {
		if data, _ = os.ReadFile(log); strings.Count(string(data), "\n") >= want {
			break
		}
	}
	time.Sleep(300 * time.Millisecond)
	data, _ = os.ReadFile(log)
	return strings.Split(strings.TrimSuffix(string(data), "\n"), "\n")
}

type target struct{ name, executable, script string }

func targets(t *testing.T) []target {
	t.Helper()
	found := []target{}
	seen := map[string]bool{}
	for _, candidate := range []target{
		{"zsh", "zsh", "prodtag.zsh"}, {"bash", "bash", "prodtag.bash"},
		{"bash-system", "/bin/bash", "prodtag.bash"}, {"bash-homebrew", "/opt/homebrew/bin/bash", "prodtag.bash"},
	} {
		path, err := exec.LookPath(candidate.executable)
		if err != nil || seen[path] {
			continue
		}
		seen[path] = true
		candidate.executable = path
		found = append(found, candidate)
	}
	if len(found) == 0 {
		t.Skip("no supported shell installed")
	}
	return found
}

func commandsOf(calls []string) []string {
	commands := []string{}
	for _, call := range calls {
		if _, rest, found := strings.Cut(call, "emit|--command|"); found {
			command, _, _ := strings.Cut(rest, "|")
			commands = append(commands, command)
		}
	}
	return commands
}

func expectCommands(t *testing.T, calls []string, want ...string) {
	t.Helper()
	got := commandsOf(calls)
	counts := map[string]int{}
	for _, command := range want {
		counts[command]++
	}
	for _, command := range got {
		counts[command]--
	}
	for command, count := range counts {
		if count != 0 {
			t.Errorf("launches = %q, want %q (difference at %q)", got, want, command)
			return
		}
	}
}

func TestHookReportsEachCommandOnce(t *testing.T) {
	for _, shell := range targets(t) {
		t.Run(shell.name, func(t *testing.T) {
			t.Parallel()
			calls := session(t, 5, shell.executable, shell.script, "prodtag-filter 1\nok\t0\t\n", "",
				"echo one", "", "", "echo 'two words'", "echo one", "echo one", "", "for i in 1 2 3; do true; done")
			expectCommands(t, calls, "echo one", "echo 'two words'", "echo one", "echo one", "for i in 1 2 3; do true; done")
		})
	}
}

func TestHookFiltersWithoutLaunching(t *testing.T) {
	filter := "prodtag-filter 1\nok\t0\tgit push\nfail\t0\tpytest\n42\t0\t\nok\t3600000\t\n"
	for _, shell := range targets(t) {
		t.Run(shell.name, func(t *testing.T) {
			t.Parallel()
			calls := session(t, 3, shell.executable, shell.script, filter, "git() { true; }; pytest() { return $1; }; boom() { return $1; }",
				"echo hello", "false", "git status", "git push", "pytest 0", "pytest 1", "boom 7", "boom 42", "pytest 130")
			expectCommands(t, calls, "git push", "pytest 1", "boom 42")
			for _, call := range calls {
				if strings.Contains(call, "pytest 1|") && !strings.Contains(call, "--exit-code|1|") {
					t.Errorf("wrong exit code: %s", call)
				}
			}
		})
	}
}

func TestHookStaysOutOfTheWay(t *testing.T) {
	setups := map[string]string{
		"zsh":  "precmd_functions+=(mine); mine() { print -r -- \"saw=$?\"; false; }; setopt ksh_arrays sh_word_split; alias gp='git push'; git() { true; }",
		"bash": "set -u; traps=0; PROMPT_COMMAND='echo \"saw=$?\"; '; trap ': $((traps += 1)) \"$_\"' DEBUG",
	}
	for _, shell := range targets(t) {
		t.Run(shell.name, func(t *testing.T) {
			t.Parallel()
			family, _, _ := strings.Cut(shell.name, "-")
			marker := filepath.Join(t.TempDir(), "marker")
			calls := session(t, 1, shell.executable, shell.script, "prodtag-filter 1\nfail\t0\t\n", setups[family]+"\nboom() { return 9; }",
				"boom a word", "echo \"after=$? last=$_\" >'"+marker+"'", "PRODTAG_ENABLED=0", "false")
			expectCommands(t, calls, "boom a word")
			if data, err := os.ReadFile(marker); err != nil || string(data) != "after=9 last=word\n" {
				t.Errorf("state after the prompt = %q, %v", data, err)
			}
		})
	}
}

func TestZshReportsExpandedAlias(t *testing.T) {
	zsh, err := exec.LookPath("zsh")
	if err != nil {
		t.Skip("zsh not installed")
	}
	calls := session(t, 1, zsh, "prodtag.zsh", "prodtag-filter 1\nok\t0\tpush\n", "alias gp='git push'; git() { true; }", "gp origin")
	if len(calls) != 1 || !strings.Contains(calls[0], "--command|gp origin|--expanded|git push origin|") {
		t.Fatalf("calls = %q", calls)
	}
}

func TestPausedFilterLaunchesNothing(t *testing.T) {
	for _, shell := range targets(t) {
		if calls := commandsOf(session(t, 0, shell.executable, shell.script, "prodtag-filter 1\n", "", "echo a", "false")); len(calls) != 0 {
			t.Errorf("%s launched %q", shell.name, calls)
		}
	}
}

// A command kept out of history leaves the previous one at the end of it. Its
// result must not be pinned on that command, but a repeated command, which
// ignoreboth also leaves out, still counts.
func TestBashIgnoresCommandsKeptOutOfHistory(t *testing.T) {
	filter := "prodtag-filter 1\nfail\t0\tmake build\nok\t0\tmake build\nok\t0\tmb\n"
	setup := "HISTCONTROL=ignoreboth\nmake() { return ${code:-0}; }\nshopt -s expand_aliases\nalias mb='make build'"
	for _, shell := range targets(t) {
		if shell.script != "prodtag.bash" {
			continue
		}
		t.Run(shell.name, func(t *testing.T) {
			calls := session(t, 5, shell.executable, shell.script, filter, setup,
				"make build", " false", "make build", "make build >/dev/null", "mb", " false", "mb", "set +o history", "false")
			got := []string{}
			for _, call := range calls {
				fields := strings.Split(call, "|")
				got = append(got, fields[2]+"="+fields[4])
			}
			slices.Sort(got)
			want := []string{"make build >/dev/null=0", "make build=0", "make build=0", "mb=0", "mb=0"}
			if !slices.Equal(got, want) {
				t.Errorf("reported %q, want %q", got, want)
			}
		})
	}
}
