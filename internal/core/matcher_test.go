package core

import (
	"strings"
	"testing"
)

var classified = []struct{ command, kind string }{
	{"ls -la", KindCommand}, {"", KindCommand}, {"echo git push", KindCommand}, {"git status", KindCommand}, {"npm install", KindCommand},
	{"git commit-tree abc", KindCommand}, {"cat test.txt", KindCommand}, {"npm run dev", KindCommand}, {`echo "a && npm test"`, KindCommand},
	{"git commit -m 'push it'", KindGitCommit}, {"git -c user.name=x commit", KindGitCommit}, {"git add . && git commit -m wip", KindGitCommit},
	{"git push", KindGitPush}, {"git push origin main", KindGitPush}, {"git -C ../repo push", KindGitPush}, {"/usr/bin/git push", KindGitPush}, {"npm test && git push", KindGitPush},
	{"npm test", KindTest}, {"npm t", KindTest}, {"npm run test:unit -- --watch=false", KindTest}, {"CI=1 npm test", KindTest}, {"cd app && npm test", KindTest}, {"npm test | tee out.log", KindTest},
	{"pnpm --filter web test", KindTest}, {"yarn workspace web test", KindTest}, {"bun test", KindTest}, {"npx jest", KindTest}, {"npx vitest run", KindTest}, {"npx playwright test", KindTest}, {"npx cypress run", KindTest},
	{"pytest -q", KindTest}, {"python3 -m pytest", KindTest}, {"uv run pytest", KindTest}, {"tox", KindTest}, {"nox", KindTest}, {"bundle exec rspec", KindTest}, {"ava", KindTest}, {"mocha", KindTest}, {"phpunit", KindTest},
	{"go test ./...", KindTest}, {"time go test ./...", KindTest}, {"cargo test", KindTest}, {"cargo t", KindTest}, {"./gradlew check", KindTest}, {"mvn verify", KindTest}, {"make test", KindTest}, {"make check", KindTest}, {"rake spec", KindTest}, {"sudo make -C src test", KindTest}, {"ctest", KindTest}, {"dotnet test", KindTest},
	{"npm run build", KindBuild}, {"yarn build", KindBuild}, {"go build ./...", KindBuild}, {"cargo build --release", KindBuild}, {"cargo b", KindBuild}, {"make", KindBuild}, {"make -j8 all", KindBuild}, {"ninja", KindBuild}, {"cmake --build out", KindBuild},
	{"tsc -p .", KindBuild}, {"npx webpack", KindBuild}, {"rollup -c", KindBuild}, {"vite build", KindBuild}, {"docker build .", KindBuild}, {"docker compose build", KindBuild}, {"docker buildx bake", KindBuild}, {"mvn package", KindBuild}, {"mvn install", KindBuild}, {"./gradlew assemble", KindBuild}, {"mix compile", KindBuild}, {"dotnet publish", KindBuild}, {"xcodebuild -scheme App", KindBuild}, {"wails build", KindBuild},
}

func TestClassifyCommand(t *testing.T) {
	for _, test := range classified {
		if got := ClassifyCommand(test.command); got != test.kind {
			t.Errorf("ClassifyCommand(%q) = %q, want %q", test.command, got, test.kind)
		}
	}
}

// A command the classifier recognises but the hints miss would never reach the
// helper, so its sound would silently never play.
func TestKindHintsCoverClassifier(t *testing.T) {
	for _, test := range classified {
		if test.kind == KindCommand {
			continue
		}
		covered := false
		for _, hint := range kindHints[test.kind] {
			covered = covered || strings.Contains(test.command, hint)
		}
		if !covered {
			t.Errorf("no %s hint appears in %q", test.kind, test.command)
		}
	}
}

func finished(command string, exit int) TerminalEvent {
	return NormalizeTerminalEvent(TerminalEvent{Command: command, ExitCode: &exit})
}

func ruleID(rule *RuleRecord) string {
	if rule == nil {
		return ""
	}
	return rule.ID
}

func TestAnyCommandRulesCoverTestsBuildsAndGit(t *testing.T) {
	config := configWith(soundRule("ok", EventCommandSuccess), soundRule("bad", EventCommandFailure))
	for _, command := range []string{"ls", "git push", "npm test", "go build"} {
		if got := ruleID(FindRule(config, finished(command, 0))); got != "ok" {
			t.Errorf("success of %q matched %q", command, got)
		}
		if got := ruleID(FindRule(config, finished(command, 1))); got != "bad" {
			t.Errorf("failure of %q matched %q", command, got)
		}
	}
}

func TestRulePriority(t *testing.T) {
	anyCommand := soundRule("any", EventCommandSuccess)
	tests := soundRule("tests", "test_success")
	partial := soundRule("partial", EventCommandSuccess)
	partial.MatchMode, partial.CommandPattern = "contains", "test"
	exact := soundRule("exact", EventCommandSuccess)
	exact.MatchMode, exact.CommandPattern = "exact", "npm test"
	second := exact
	second.ID = "exact-later"
	rules := []RuleRecord{anyCommand, tests, partial, exact, second}
	for _, want := range []string{"any", "tests", "partial", "exact", "exact"} {
		count := map[string]int{"any": 1, "tests": 2, "partial": 3, "exact": 4}[want]
		if got := ruleID(FindRule(configWith(rules[:count]...), finished("npm test", 0))); got != want {
			t.Errorf("with %d rules matched %q, want %q", count, got, want)
		}
	}
	if got := ruleID(FindRule(configWith(rules...), finished("npm test", 0))); got != "exact" {
		t.Errorf("tie matched %q, want the earlier rule", got)
	}
}

func TestCommandFilters(t *testing.T) {
	for _, test := range []struct {
		mode, pattern, command string
		want                   bool
	}{
		{"exact", "npm test", "npm test", true}, {"exact", "npm test", "npm test -- -w", false},
		{"startsWith", "npm", "npm test", true}, {"startsWith", "test", "npm test", false},
		{"endsWith", "test", "npm test", true}, {"contains", "m t", "npm test", true},
		{"regex", `^npm (test|run)`, "npm run x", true}, {"regex", `[`, "npm", false},
		{"any", "ignored", "ls", true}, {"", "", "ls", true}, {"bogus", "x", "x", false},
	} {
		if _, got := commandMatchScore(test.mode, test.pattern, test.command); got != test.want {
			t.Errorf("%s %q on %q = %t", test.mode, test.pattern, test.command, got)
		}
	}
}

func TestValidateCommandMatch(t *testing.T) {
	for _, bad := range [][2]string{{"regex", "["}, {"contains", "  "}, {"fuzzy", "x"}} {
		if ValidateCommandMatch(bad[0], bad[1]) == nil {
			t.Errorf("%v was accepted", bad)
		}
	}
	for _, good := range [][2]string{{"regex", "^a+$"}, {"any", ""}, {"", ""}, {"exact", "ls"}} {
		if err := ValidateCommandMatch(good[0], good[1]); err != nil {
			t.Errorf("%v: %v", good, err)
		}
	}
}

func TestStoppedCommandsAreNotFailures(t *testing.T) {
	config := configWith(soundRule("failed", EventCommandFailure))
	for code := range quietExitCodes {
		if rule := FindRule(config, finished("npm run dev", code)); rule != nil {
			t.Errorf("exit %d was treated as a failure", code)
		}
	}
	explicit := soundRule("ctrl-c", EventCommandFailure)
	explicit.ExitCode = ptr(130)
	if got := ruleID(FindRule(configWith(explicit), finished("npm run dev", 130))); got != "ctrl-c" {
		t.Errorf("a rule naming exit 130 matched %q", got)
	}
}

func TestMinimumDurationAndAliases(t *testing.T) {
	slow := soundRule("slow", EventCommandSuccess)
	slow.MinDurationMs = 10_000
	event := finished("sleep", 0)
	for duration, want := range map[int64]string{9_999: "", 10_000: "slow"} {
		event.DurationMs = &duration
		if got := ruleID(FindRule(configWith(slow), event)); got != want {
			t.Errorf("%d ms matched %q, want %q", duration, got, want)
		}
	}
	alias := NormalizeTerminalEvent(TerminalEvent{Command: "gp", Expanded: "git push", ExitCode: ptr(0)})
	if got := ruleID(FindRule(configWith(soundRule("push", "git_push_success")), alias)); got != "push" {
		t.Errorf("alias matched %q", got)
	}
}
