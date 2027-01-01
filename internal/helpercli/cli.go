// Package helpercli is the small command the shell hooks call when a finished
// command might match a rule.
package helpercli

import (
	"ProdTag/internal/agentipc"
	"ProdTag/internal/agentmgr"
	"ProdTag/internal/core"
	"ProdTag/internal/integrations"
	"encoding/base64"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
)

// maxCommandBytes keeps pasted scripts and heredocs inside the IPC limit.
const maxCommandBytes = 8 * 1024

const usageText = `Usage:
  prodtag-helper emit --command "npm test" --exit-code 0
  prodtag-helper doctor
  prodtag-helper version`

// Replaced in tests.
var (
	sendToAgent = agentmgr.Emit
	newEngine   = func(paths core.AppDataPaths) *core.Engine {
		return core.NewEngine(core.FileStore{Path: paths.RuntimeStateFile})
	}
)

func Run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		args = []string{"help"}
	}
	switch args[0] {
	case "emit":
		return emit(args[1:], stdout, stderr)
	case "doctor":
		return doctor(stdout, stderr)
	case "version", "--version", "-v":
		fmt.Fprintln(stdout, "prodtag-helper", core.Version)
		return 0
	case "help", "--help", "-h":
		fmt.Fprintln(stdout, usageText)
		return 0
	}
	fmt.Fprintf(stderr, "unknown command %q\n%s\n", args[0], usageText)
	return 2
}

func emit(args []string, stdout, stderr io.Writer) int {
	event, quiet, err := parseEvent(args, stderr)
	if err != nil {
		fmt.Fprintln(stderr, "prodtag-helper:", err)
		return 2
	}
	result, err := sendToAgent(event)
	// Only fall back when the agent never got the event; otherwise the sound
	// could play twice.
	if errors.Is(err, agentipc.ErrUnavailable) {
		result, err = handleDirectly(event)
	}
	if err != nil {
		fmt.Fprintln(stderr, "prodtag-helper:", err)
		return 1
	}
	if !quiet {
		fmt.Fprintln(stdout, describe(result))
	}
	return 0
}

func handleDirectly(event core.TerminalEvent) (core.RuleMatchResult, error) {
	snapshot, err := core.LoadConfigSnapshot()
	if err != nil {
		return core.RuleMatchResult{}, err
	}
	return newEngine(snapshot.Paths).Handle(snapshot.Config, event)
}

func parseEvent(args []string, stderr io.Writer) (event core.TerminalEvent, quiet bool, err error) {
	flags := flag.NewFlagSet("emit", flag.ContinueOnError)
	flags.SetOutput(stderr)
	var payload string
	var exitCode int
	var duration int64
	flags.StringVar(&event.Command, "command", "", "the command as typed")
	flags.StringVar(&event.Expanded, "expanded", "", "the command with aliases expanded")
	flags.StringVar(&event.EventType, "event-type", "", "override the detected event type")
	flags.StringVar(&event.Cwd, "cwd", "", "working directory")
	flags.IntVar(&exitCode, "exit-code", 0, "exit code of the command")
	flags.Int64Var(&duration, "duration-ms", 0, "how long the command ran")
	flags.StringVar(&payload, "payload", "", "the whole event as base64 JSON, for shells that cannot quote arguments reliably")
	flags.BoolVar(&quiet, "quiet", false, "print nothing on success")
	if err := flags.Parse(args); err != nil {
		return event, quiet, err
	}
	flags.Visit(func(used *flag.Flag) {
		switch used.Name {
		case "exit-code":
			event.ExitCode = &exitCode
		case "duration-ms":
			event.DurationMs = &duration
		}
	})
	if payload != "" {
		data, err := base64.StdEncoding.DecodeString(payload)
		if err != nil {
			return event, quiet, fmt.Errorf("decode payload: %w", err)
		}
		if err := json.Unmarshal(data, &event); err != nil {
			return event, quiet, fmt.Errorf("decode payload: %w", err)
		}
	}
	event.Command, event.Expanded = truncate(event.Command), truncate(event.Expanded)
	if event.Cwd == "" {
		event.Cwd, _ = os.Getwd()
	}
	return event, quiet, nil
}

func truncate(value string) string {
	if len(value) <= maxCommandBytes {
		return value
	}
	return strings.ToValidUTF8(value[:maxCommandBytes], "")
}

func describe(result core.RuleMatchResult) string {
	if result.Rule == nil {
		return "no match: " + result.Message
	}
	text := fmt.Sprintf("rule %q: %s", result.Rule.Name, result.Message)
	if result.Sound != nil {
		text += fmt.Sprintf(" (%s)", result.Sound.Name)
	}
	if result.PlaybackError != "" {
		text += ": " + result.PlaybackError
	}
	return text
}

func doctor(stdout, stderr io.Writer) int {
	result, err := integrations.Doctor()
	if err != nil {
		fmt.Fprintln(stderr, "prodtag-helper:", err)
		return 1
	}
	marks := map[string]string{integrations.LevelOK: "ok  ", integrations.LevelWarning: "warn", integrations.LevelError: "FAIL"}
	for _, check := range result.Checks {
		fmt.Fprintf(stdout, "%s  %-30s %s\n", marks[check.Level], check.Title, check.Detail)
	}
	if !result.OK {
		return 1
	}
	return 0
}
