package core

import (
	"path"
	"strings"
)

// Kinds of command a rule can target by meaning rather than by exact text.
const (
	KindCommand   = "command"
	KindGitCommit = "git_commit"
	KindGitPush   = "git_push"
	KindTest      = "test"
	KindBuild     = "build"
)

// kindHints are substrings at least one of which appears in any command that
// ClassifyCommand maps to the kind. The shell hooks use them as a cheap,
// deliberately loose prefilter; TestKindHintsCoverClassifier keeps them honest.
var kindHints = map[string][]string{
	KindGitCommit: {"commit"},
	KindGitPush:   {"push"},
	KindTest:      {"test", "jest", "mocha", "ava", "cypress", "playwright", "tox", "nox", "spec", "check", "verify", "npm t", "cargo t", "phpunit"},
	KindBuild:     {"build", "make", "ninja", "tsc", "webpack", "rollup", "package", "install", "assemble", "compile", "publish", "bake", "cargo b"},
}

// InferTerminalEventType names the event for a finished command, for example
// "test_failure".
func InferTerminalEventType(command string, exitCode *int) string {
	return ClassifyCommand(command) + "_" + outcomeName(exitCode)
}

func outcomeName(exitCode *int) string {
	if exitCode != nil && *exitCode != 0 {
		return "failure"
	}
	return "success"
}

// ClassifyCommand recognises what a command line does, looking through
// environment prefixes, wrappers and chained commands. When several parts are
// recognised the last one wins, because it decided the exit code.
func ClassifyCommand(command string) string {
	kind := KindCommand
	for _, words := range splitCommands(command) {
		if found := classifyWords(stripPrefixes(words)); found != KindCommand {
			kind = found
		}
	}
	return kind
}

// splitCommands breaks a command line into words per simple command. It is a
// small tokenizer, not a shell parser: quotes group words, operators split.
func splitCommands(line string) [][]string {
	var commands [][]string
	var words []string
	var word strings.Builder
	inWord := false
	endWord := func() {
		if inWord {
			words = append(words, word.String())
			word.Reset()
			inWord = false
		}
	}
	endCommand := func() {
		endWord()
		if len(words) > 0 {
			commands = append(commands, words)
			words = nil
		}
	}
	var quote rune
	escaped := false
	for _, char := range line {
		switch {
		case escaped:
			word.WriteRune(char)
			inWord, escaped = true, false
		case quote != 0:
			if char == quote {
				quote = 0
			} else {
				word.WriteRune(char)
			}
		case char == '\'' || char == '"':
			quote, inWord = char, true
		case char == '\\':
			escaped = true
		case char == ' ' || char == '\t':
			endWord()
		case char == ';' || char == '&' || char == '|' || char == '\n' || char == '(' || char == ')':
			endCommand()
		default:
			word.WriteRune(char)
			inWord = true
		}
	}
	endCommand()
	return commands
}

var wrappers = map[string]bool{
	"sudo": true, "time": true, "nohup": true, "command": true, "exec": true, "env": true, "nice": true, "caffeinate": true,
	"npx": true, "bunx": true, "pnpx": true, "then": true, "do": true, "!": true,
}

// runners take a subcommand before the real program, e.g. `uv run pytest`.
var runners = map[string]map[string]bool{
	"uv": {"run": true}, "poetry": {"run": true}, "pipenv": {"run": true}, "pdm": {"run": true}, "hatch": {"run": true}, "rye": {"run": true},
	"bundle": {"exec": true}, "pnpm": {"exec": true, "dlx": true}, "yarn": {"exec": true, "dlx": true}, "npm": {"exec": true}, "mise": {"exec": true, "x": true}, "direnv": {"exec": true},
}

func stripPrefixes(words []string) []string {
	for len(words) > 0 {
		first := programName(words[0])
		switch {
		case isAssignment(words[0]):
			words = words[1:]
		case wrappers[first]:
			words = skipFlags(words[1:])
		case len(words) > 2 && runners[first][words[1]]:
			words = skipFlags(words[2:])
		default:
			return words
		}
	}
	return words
}

func isAssignment(word string) bool {
	name, _, found := strings.Cut(word, "=")
	if !found || name == "" {
		return false
	}
	for i, char := range name {
		letter := char == '_' || (char >= 'a' && char <= 'z') || (char >= 'A' && char <= 'Z')
		if !letter && (i == 0 || char < '0' || char > '9') {
			return false
		}
	}
	return true
}

func programName(word string) string {
	name := strings.ToLower(path.Base(strings.ReplaceAll(word, `\`, "/")))
	for _, suffix := range []string{".exe", ".cmd", ".bat", ".ps1"} {
		name = strings.TrimSuffix(name, suffix)
	}
	return name
}

func skipFlags(words []string) []string {
	for len(words) > 0 && strings.HasPrefix(words[0], "-") {
		words = words[1:]
	}
	return words
}

// firstArg returns the first non-flag argument and everything after it.
// valueFlags lists flags whose following word belongs to the flag.
func firstArg(args []string, valueFlags ...string) (string, []string) {
	for i := 0; i < len(args); i++ {
		if !strings.HasPrefix(args[i], "-") {
			return strings.ToLower(args[i]), args[i+1:]
		}
		for _, flag := range valueFlags {
			if args[i] == flag {
				i++
				break
			}
		}
	}
	return "", nil
}

func classifyWords(words []string) string {
	if len(words) == 0 {
		return KindCommand
	}
	program, args := programName(words[0]), words[1:]
	switch program {
	case "git":
		switch sub, _ := firstArg(args, "-C", "-c", "--git-dir", "--work-tree", "--namespace"); sub {
		case "commit":
			return KindGitCommit
		case "push":
			return KindGitPush
		}
	case "npm", "pnpm", "yarn", "bun":
		return classifyScript(program, args)
	case "jest", "vitest", "mocha", "ava", "pytest", "py.test", "tox", "nox", "rspec", "phpunit", "ctest", "nosetests":
		return KindTest
	case "playwright":
		return oneOf(args, []string{"test"}, nil)
	case "cypress":
		return oneOf(args, []string{"run"}, nil)
	case "python", "python3", "py":
		for i, arg := range args {
			if arg == "-m" && i+1 < len(args) {
				switch args[i+1] {
				case "pytest", "unittest", "tox", "nox":
					return KindTest
				case "build":
					return KindBuild
				}
			}
		}
	case "go", "flutter", "dart", "swift", "zig", "bazel", "turbo", "nx", "deno", "stack", "cabal", "gleam", "dotnet", "mix":
		return oneOf(args, []string{"test"}, []string{"build", "publish", "compile"})
	case "cargo":
		return oneOf(args, []string{"test", "t", "nextest"}, []string{"build", "b"})
	case "mvn", "mvnw":
		return oneOf(args, []string{"test", "verify"}, []string{"package", "install", "compile"})
	case "gradle", "gradlew":
		return oneOf(args, []string{"test", "check"}, []string{"build", "assemble"})
	case "rake":
		return oneOf(args, []string{"test", "spec"}, []string{"build"})
	case "xcodebuild":
		for _, arg := range args {
			if arg == "test" || arg == "test-without-building" {
				return KindTest
			}
		}
		return KindBuild
	case "make", "gmake", "just", "task":
		target, _ := firstArg(args, "-C", "-f", "-j", "--directory", "--file")
		switch {
		case strings.HasPrefix(target, "test") || target == "check":
			return KindTest
		case strings.HasPrefix(target, "build"), strings.HasSuffix(program, "make") && (target == "" || target == "all"):
			return KindBuild
		}
	case "cmake":
		for _, arg := range args {
			if arg == "--build" {
				return KindBuild
			}
		}
	case "ninja", "tsc", "webpack", "rollup":
		return KindBuild
	case "vite", "next", "astro", "remix", "nuxt", "wails", "tauri", "hugo", "podman":
		return oneOf(args, nil, []string{"build"})
	case "docker":
		sub, rest := firstArg(args, "--context", "-c", "-H")
		if sub == "compose" || sub == "buildx" || sub == "image" {
			sub, _ = firstArg(rest, "-f", "--file", "-p", "--project-name")
		}
		if sub == "build" || sub == "bake" {
			return KindBuild
		}
	}
	return KindCommand
}

func oneOf(args, tests, builds []string) string {
	sub, _ := firstArg(args, "-C", "--manifest-path", "-p")
	for _, name := range tests {
		if sub == name {
			return KindTest
		}
	}
	for _, name := range builds {
		if sub == name {
			return KindBuild
		}
	}
	return KindCommand
}

func classifyScript(program string, args []string) string {
	script, rest := firstArg(args, "--filter", "-F", "-C", "--dir", "--prefix", "--workspace", "--cwd")
	if script == "workspace" && len(rest) > 1 {
		script, rest = firstArg(rest[1:])
	}
	if script == "run" || script == "run-script" {
		script, _ = firstArg(rest, "--filter", "-F", "-C", "--dir", "--prefix", "--workspace", "--cwd")
	} else if program == "npm" && (script == "t" || script == "tst") {
		script = "test"
	}
	switch {
	case script == "test" || strings.HasPrefix(script, "test:") || script == "vitest" || script == "jest":
		return KindTest
	case script == "build" || strings.HasPrefix(script, "build:"):
		return KindBuild
	}
	return KindCommand
}
