package core

import (
	"os"
	"strings"
	"testing"
)

func TestShellFilterDescribesEnabledRules(t *testing.T) {
	push := soundRule("push", "git_push_success")
	failed := soundRule("failed", EventCommandFailure)
	failed.MinDurationMs = 2000
	exact := soundRule("exact", EventCommandSuccess)
	exact.MatchMode, exact.CommandPattern = "exact", "ls -a"
	regex := soundRule("regex", "git_commit_failure")
	regex.MatchMode, regex.CommandPattern = "regex", "^git c"
	code := soundRule("code", EventCommandFailure)
	code.ExitCode = ptr(130)
	off := soundRule("off", "test_success")
	off.Enabled = false
	got := BuildShellFilter(configWith(push, failed, exact, regex, code, off, push))
	want := strings.Join([]string{"prodtag-filter 1", "ok\t0\tpush", "fail\t2000\t", "ok\t0\tls -a", "fail\t0\tcommit", "130\t0\t", ""}, "\n")
	if got != want {
		t.Fatalf("filter:\n%s\nwant:\n%s", got, want)
	}
}

func TestShellFilterIsEmptyWhilePaused(t *testing.T) {
	config := configWith(soundRule("rule", EventCommandSuccess))
	config.Listening = false
	if got := BuildShellFilter(config); got != "prodtag-filter 1\n" {
		t.Fatalf("paused filter = %q", got)
	}
}

func TestShellFilterFollowsConfigAndSelfRepairs(t *testing.T) {
	paths := isolateDirs(t)
	if _, err := UpdateConfig(func(c *AppConfig) error { c.Rules = []RuleRecord{soundRule("r", "git_push_success")}; return nil }); err != nil {
		t.Fatal(err)
	}
	read := func() string { data, _ := os.ReadFile(paths.ShellFilterFile); return string(data) }
	want := "prodtag-filter 1\nok\t0\tpush\n"
	if got := read(); got != want {
		t.Fatalf("after save = %q", got)
	}
	if err := os.WriteFile(paths.ShellFilterFile, []byte("junk"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadConfigSnapshot(); err != nil {
		t.Fatal(err)
	}
	if got := read(); got != want {
		t.Fatalf("after repair = %q", got)
	}
}
