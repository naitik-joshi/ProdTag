package core

import (
	"fmt"
	"regexp"
	"strings"
	"time"
)

const (
	EventCommandSuccess = "command_success"
	EventCommandFailure = "command_failure"
)

// SupportedEventTypes lists every event a rule can target.
var SupportedEventTypes = []string{
	EventCommandSuccess, EventCommandFailure,
	"git_commit_success", "git_commit_failure",
	"git_push_success", "git_push_failure",
	"test_success", "test_failure",
	"build_success", "build_failure",
}

// Scores rank rules when several match: exact text beats partial text, which
// beats a kind of command (tests, builds), which beats "any command".
const (
	scoreExact    = 40
	scorePartial  = 30
	scoreKind     = 20
	scoreExitCode = 5
)

// quietExitCodes mean the user stopped or left the command (Ctrl-C, Ctrl-Z, a
// closed pager), not that it failed. Only a rule naming the code matches them.
var quietExitCodes = map[int]bool{130: true, 141: true, 146: true, 148: true}

func NormalizeTerminalEvent(event TerminalEvent) TerminalEvent {
	event.EventType = strings.TrimSpace(event.EventType)
	event.Command = strings.TrimSpace(event.Command)
	event.Expanded = strings.TrimSpace(event.Expanded)
	event.Cwd = strings.TrimSpace(event.Cwd)
	if event.Expanded == event.Command {
		event.Expanded = ""
	}
	if event.Timestamp == "" {
		event.Timestamp = nowStamp()
	}
	if event.EventType == "" {
		command := event.Command
		if event.Expanded != "" {
			command = event.Expanded
		}
		event.EventType = InferTerminalEventType(command, event.ExitCode)
	}
	return event
}

// FindRule returns the best matching enabled rule, or nil. Ties keep the order
// in which rules were created.
func FindRule(config AppConfig, event TerminalEvent) *RuleRecord {
	best, bestScore := -1, -1
	for i, rule := range config.Rules {
		if score, ok := ruleMatchScore(rule, event); ok && score > bestScore {
			best, bestScore = i, score
		}
	}
	if best < 0 {
		return nil
	}
	rule := config.Rules[best]
	return &rule
}

func ruleMatchScore(rule RuleRecord, event TerminalEvent) (int, bool) {
	if !rule.Enabled {
		return 0, false
	}
	score, ok := eventTypeScore(strings.TrimSpace(rule.EventType), event.EventType)
	if !ok {
		return 0, false
	}
	if rule.ExitCode != nil {
		if event.ExitCode == nil || *event.ExitCode != *rule.ExitCode {
			return 0, false
		}
		score += scoreExitCode
	} else if event.ExitCode != nil && quietExitCodes[*event.ExitCode] {
		return 0, false
	}
	if rule.MinDurationMs > 0 && (event.DurationMs == nil || *event.DurationMs < rule.MinDurationMs) {
		return 0, false
	}
	commandScore, ok := commandMatchScore(rule.MatchMode, rule.CommandPattern, event.Command)
	if !ok && event.Expanded != "" {
		commandScore, ok = commandMatchScore(rule.MatchMode, rule.CommandPattern, event.Expanded)
	}
	return score + commandScore, ok
}

// eventTypeScore lets "any command" rules also cover tests, builds and Git.
func eventTypeScore(ruleType, eventType string) (int, bool) {
	switch {
	case ruleType == EventCommandSuccess && strings.HasSuffix(eventType, "_success"),
		ruleType == EventCommandFailure && strings.HasSuffix(eventType, "_failure"):
		return 0, true
	case ruleType != "" && ruleType == eventType:
		return scoreKind, true
	}
	return 0, false
}

func commandMatchScore(mode, pattern, command string) (int, bool) {
	mode, pattern = strings.TrimSpace(mode), strings.TrimSpace(pattern)
	if pattern == "" || mode == "" || mode == "any" {
		return 0, true
	}
	if command == "" {
		return 0, false
	}
	switch mode {
	case "exact":
		return scoreExact, command == pattern
	case "regex":
		matched, err := regexp.MatchString(pattern, command)
		return scoreExact, err == nil && matched
	case "startsWith":
		return scorePartial, strings.HasPrefix(command, pattern)
	case "endsWith":
		return scorePartial, strings.HasSuffix(command, pattern)
	case "contains":
		return scorePartial, strings.Contains(command, pattern)
	}
	return 0, false
}

// ValidateCommandMatch reports a user-readable problem with a rule's filter.
func ValidateCommandMatch(mode, pattern string) error {
	switch mode {
	case "", "any":
		return nil
	case "exact", "startsWith", "endsWith", "contains", "regex":
	default:
		return fmt.Errorf("unsupported command filter %q", mode)
	}
	if strings.TrimSpace(pattern) == "" {
		return fmt.Errorf("enter the command text this rule should look for")
	}
	if mode == "regex" {
		if _, err := regexp.Compile(pattern); err != nil {
			return fmt.Errorf("that regular expression is not valid: %w", err)
		}
	}
	return nil
}

// ResolveTarget picks the sound a rule should play. random returns an index in
// [0, n); lastSoundID supports "don't repeat the same sound twice".
func ResolveTarget(config AppConfig, rule RuleRecord, random func(int) int, lastSoundID string) (*SoundRecord, string) {
	sounds := make(map[string]*SoundRecord, len(config.Sounds))
	for i := range config.Sounds {
		sounds[config.Sounds[i].ID] = &config.Sounds[i]
	}
	targetID := rule.TargetID
	if targetID == "" {
		targetID = rule.SoundID
	}
	if rule.TargetType != "playlist" {
		if sound := sounds[targetID]; sound != nil {
			return sound, ""
		}
		return nil, "Matched, but its sound was deleted"
	}
	var playlist *PlaylistRecord
	for i := range config.Playlists {
		if config.Playlists[i].ID == targetID {
			playlist = &config.Playlists[i]
			break
		}
	}
	if playlist == nil {
		return nil, "Matched, but its playlist was deleted"
	}
	available := make([]*SoundRecord, 0, len(playlist.SoundIDs))
	last := -1
	for _, id := range playlist.SoundIDs {
		if sound := sounds[id]; sound != nil {
			if id == lastSoundID {
				last = len(available)
			}
			available = append(available, sound)
		}
	}
	if len(available) == 0 {
		return nil, "Matched, but its playlist is empty"
	}
	if !playlist.ShuffleEnabled {
		return available[(last+1)%len(available)], ""
	}
	if playlist.AvoidImmediateRepeat && last >= 0 && len(available) > 1 {
		available = append(available[:last:last], available[last+1:]...)
	}
	index := random(len(available))
	if index < 0 || index >= len(available) {
		index = 0
	}
	return available[index], ""
}

func NewRecentEventRecord(result RuleMatchResult) RecentEventRecord {
	now := time.Now().UTC()
	event := result.Event
	event.Expanded = ""
	record := RecentEventRecord{
		ID: fmt.Sprintf("event-%d", now.UnixNano()), Event: event, Matched: result.Matched, TargetUnavailable: result.TargetUnavailable,
		PlaybackStarted: result.PlaybackStarted, PlaybackError: result.PlaybackError, Message: result.Message, Timestamp: now.Format(time.RFC3339Nano),
	}
	if result.Rule != nil {
		record.RuleID, record.RuleName = result.Rule.ID, result.Rule.Name
	}
	if result.Sound != nil {
		record.SoundID, record.SoundName = result.Sound.ID, result.Sound.Name
	}
	return record
}
