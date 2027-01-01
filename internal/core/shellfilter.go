package core

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

// The shell filter is a tiny text file the shell hooks read with builtins only,
// so a command no rule cares about costs no process launch at all. After the
// header, each line is:
//
//	<outcome> TAB <minimum duration in ms> TAB <text the command must contain>
//
// outcome is "ok", "fail" or an exact exit code. Empty text means any command.
// Lines are deliberately loose: a hit only means "ask the helper", and the Go
// matcher makes the real decision.
const shellFilterHeader = "prodtag-filter 1"

func BuildShellFilter(config AppConfig) string {
	lines := []string{shellFilterHeader}
	if config.Listening {
		seen := map[string]bool{}
		for _, rule := range config.Rules {
			for _, line := range shellFilterLines(rule) {
				if !seen[line] {
					seen[line] = true
					lines = append(lines, line)
				}
			}
		}
	}
	return strings.Join(lines, "\n") + "\n"
}

func shellFilterLines(rule RuleRecord) []string {
	if !rule.Enabled {
		return nil
	}
	split := strings.LastIndex(rule.EventType, "_")
	if split < 0 {
		return nil
	}
	kind, outcome := rule.EventType[:split], "ok"
	if rule.EventType[split+1:] == "failure" {
		outcome = "fail"
	}
	if rule.ExitCode != nil {
		if (*rule.ExitCode == 0) != (outcome == "ok") {
			return nil
		}
		outcome = strconv.Itoa(*rule.ExitCode)
	}
	hints := kindHints[kind]
	if pattern := strings.TrimSpace(rule.CommandPattern); pattern != "" && rule.MatchMode != "" && rule.MatchMode != "any" && rule.MatchMode != "regex" {
		hints = []string{pattern}
		if strings.ContainsAny(pattern, "\t\r\n") {
			hints = nil
		}
	}
	if len(hints) == 0 {
		hints = []string{""}
	}
	lines := make([]string, 0, len(hints))
	for _, hint := range hints {
		lines = append(lines, fmt.Sprintf("%s\t%d\t%s", outcome, rule.MinDurationMs, hint))
	}
	return lines
}

func writeShellFilter(path string, config AppConfig) error {
	if err := WriteFileAtomic(path, []byte(BuildShellFilter(config)), 0o600, false); err != nil {
		return fmt.Errorf("write shell filter: %w", err)
	}
	return nil
}

// ensureShellFilter repairs a missing or outdated filter.
func ensureShellFilter(paths AppDataPaths, config AppConfig) error {
	if ShellFilterCurrent(paths, config) {
		return nil
	}
	return writeShellFilter(paths.ShellFilterFile, config)
}

// ShellFilterCurrent reports whether the file on disk matches the rules.
func ShellFilterCurrent(paths AppDataPaths, config AppConfig) bool {
	data, err := os.ReadFile(paths.ShellFilterFile)
	return err == nil && string(data) == BuildShellFilter(config)
}
