package core

import (
	"crypto/rand"
	"encoding/binary"
	"fmt"
	"regexp"
	"strings"
	"sync"
	"time"
)

type TargetResolver func(AppConfig, RuleRecord) (*SoundRecord, string)
type RandomIndex func(int) int

type RuntimeTargetSelector struct {
	mu        sync.Mutex
	lastSound map[string]string
	random    RandomIndex
}

func NewRuntimeTargetSelector(random RandomIndex) *RuntimeTargetSelector {
	if random == nil {
		random = cryptoRandomIndex
	}
	return &RuntimeTargetSelector{lastSound: map[string]string{}, random: random}
}

func (selector *RuntimeTargetSelector) Resolve(config AppConfig, rule RuleRecord) (*SoundRecord, string) {
	selector.mu.Lock()
	defer selector.mu.Unlock()
	last := selector.lastSound[rule.TargetID]
	sound, message := resolveRuleTarget(config, rule, selector.random, last)
	if sound != nil && normalizedTargetType(rule) == "playlist" {
		selector.lastSound[rule.TargetID] = sound.ID
	}
	return sound, message
}

func (selector *RuntimeTargetSelector) LastSound(playlistID string) string {
	selector.mu.Lock()
	defer selector.mu.Unlock()
	return selector.lastSound[playlistID]
}

func InferTerminalEventType(command string, exitCode *int) string {
	command = strings.ToLower(strings.TrimSpace(command))
	suffix := "success"
	if exitCode != nil && *exitCode != 0 {
		suffix = "failure"
	}
	switch {
	case strings.HasPrefix(command, "git commit"):
		return "git_commit_" + suffix
	case strings.HasPrefix(command, "git push"):
		return "git_push_" + suffix
	case isTestCommand(command):
		return "test_" + suffix
	case isBuildCommand(command):
		return "build_" + suffix
	default:
		return "command_" + suffix
	}
}
func isTestCommand(c string) bool {
	for _, p := range []string{"npm test", "npm run test", "pnpm test", "pnpm run test", "yarn test", "pytest", "go test", "cargo test", "flutter test"} {
		if strings.HasPrefix(c, p) {
			return true
		}
	}
	return false
}
func isBuildCommand(c string) bool {
	for _, p := range []string{"npm run build", "pnpm build", "pnpm run build", "yarn build", "go build", "cargo build", "flutter build"} {
		if strings.HasPrefix(c, p) {
			return true
		}
	}
	return false
}
func NormalizeTerminalEvent(e TerminalEvent) TerminalEvent {
	e.EventType = strings.TrimSpace(e.EventType)
	e.Command = strings.TrimSpace(e.Command)
	e.Cwd = strings.TrimSpace(e.Cwd)
	if e.Timestamp == "" {
		e.Timestamp = time.Now().UTC().Format(time.RFC3339Nano)
	}
	if e.EventType == "" {
		e.EventType = InferTerminalEventType(e.Command, e.ExitCode)
	}
	return e
}
func EvaluateEvent(config AppConfig, event TerminalEvent) RuleMatchResult {
	return EvaluateEventWithResolver(config, event, ResolveRuleTargetRuntime)
}

func EvaluateEventWithResolver(config AppConfig, event TerminalEvent, resolve TargetResolver) RuleMatchResult {
	event = NormalizeTerminalEvent(event)
	best, bestScore := -1, -1
	for i, rule := range config.Rules {
		score, ok := ruleMatchScore(rule, event)
		if ok && score > bestScore {
			best, bestScore = i, score
		}
	}
	if best < 0 {
		return RuleMatchResult{Message: "No matching rule", Event: event}
	}
	rule := config.Rules[best]
	sound, unavailable := resolve(config, rule)
	if sound == nil {
		return RuleMatchResult{Matched: true, Rule: &rule, MissingSound: normalizedTargetType(rule) == "sound", TargetUnavailable: true, Message: unavailable, Event: event}
	}
	path := sound.OriginalPath
	if sound.ProcessedPath != nil && *sound.ProcessedPath != "" {
		path = *sound.ProcessedPath
	}
	return RuleMatchResult{Matched: true, Rule: &rule, Sound: sound, SoundPath: path, Message: "Matched rule", Event: event}
}

func ResolveRuleTargetRuntime(config AppConfig, rule RuleRecord) (*SoundRecord, string) {
	if normalizedTargetType(rule) == "sound" {
		return resolveRuleTarget(config, rule, cryptoRandomIndex, "")
	}
	paths, err := GetAppDataPaths()
	if err != nil {
		return nil, "Matched rule, but playlist state is unavailable"
	}
	var selected *SoundRecord
	var message string
	err = withFileLock(paths.RuntimeStateFile+".lock", func() error {
		state := readRuntimeState(paths.RuntimeStateFile)
		selected, message = resolveRuleTarget(config, rule, cryptoRandomIndex, state.PlaylistLastSound[rule.TargetID])
		if selected != nil {
			state.PlaylistLastSound[rule.TargetID] = selected.ID
			return WriteJSON(paths.RuntimeStateFile, state)
		}
		return nil
	})
	if err != nil {
		return nil, "Matched rule, but playlist state could not be updated"
	}
	return selected, message
}

func ResolveRuleTarget(config AppConfig, rule RuleRecord, randomIndex RandomIndex, lastSoundID string) (*SoundRecord, string) {
	return resolveRuleTarget(config, rule, randomIndex, lastSoundID)
}

func resolveRuleTarget(config AppConfig, rule RuleRecord, randomIndex RandomIndex, lastSoundID string) (*SoundRecord, string) {
	targetType := normalizedTargetType(rule)
	targetID := rule.TargetID
	if targetID == "" {
		targetID = rule.SoundID
	}
	if targetType == "sound" {
		for i := range config.Sounds {
			if config.Sounds[i].ID == targetID {
				return &config.Sounds[i], ""
			}
		}
		return nil, "Matched rule, but assigned sound is missing"
	}
	if targetType != "playlist" {
		return nil, "Matched rule, but its target type is invalid"
	}
	var playlist *PlaylistRecord
	for i := range config.Playlists {
		if config.Playlists[i].ID == targetID {
			playlist = &config.Playlists[i]
			break
		}
	}
	if playlist == nil {
		return nil, "Matched rule, but assigned playlist is missing"
	}
	valid := make([]*SoundRecord, 0, len(playlist.SoundIDs))
	for _, id := range playlist.SoundIDs {
		for i := range config.Sounds {
			if config.Sounds[i].ID == id {
				valid = append(valid, &config.Sounds[i])
				break
			}
		}
	}
	if len(valid) == 0 {
		return nil, "Matched rule, but assigned playlist has no available sounds"
	}
	candidates := valid
	if playlist.AvoidImmediateRepeat && len(valid) > 1 && lastSoundID != "" {
		filtered := make([]*SoundRecord, 0, len(valid)-1)
		for _, sound := range valid {
			if sound.ID != lastSoundID {
				filtered = append(filtered, sound)
			}
		}
		if len(filtered) > 0 {
			candidates = filtered
		}
	}
	index := 0
	if playlist.ShuffleEnabled {
		index = randomIndex(len(candidates))
		if index < 0 || index >= len(candidates) {
			index = 0
		}
	} else if playlist.AvoidImmediateRepeat && lastSoundID != "" {
		for i, sound := range valid {
			if sound.ID == lastSoundID {
				index = (i + 1) % len(valid)
				break
			}
		}
		candidates = valid
	}
	return candidates[index], ""
}

func normalizedTargetType(rule RuleRecord) string {
	if rule.TargetType != "" {
		return rule.TargetType
	}
	if rule.SoundID != "" {
		return "sound"
	}
	return ""
}
func cryptoRandomIndex(limit int) int {
	if limit <= 1 {
		return 0
	}
	var data [8]byte
	if _, err := rand.Read(data[:]); err != nil {
		return 0
	}
	return int(binary.LittleEndian.Uint64(data[:]) % uint64(limit))
}
func ruleMatchScore(rule RuleRecord, event TerminalEvent) (int, bool) {
	if !rule.Enabled || strings.TrimSpace(rule.EventType) != strings.TrimSpace(event.EventType) {
		return 0, false
	}
	if rule.ExitCode != nil && (event.ExitCode == nil || *event.ExitCode != *rule.ExitCode) {
		return 0, false
	}
	score, ok := commandMatchScore(rule.MatchMode, rule.CommandPattern, event.Command)
	if rule.ExitCode != nil {
		score += 5
	}
	return score, ok
}
func commandMatchScore(mode, pattern, command string) (int, bool) {
	mode = strings.TrimSpace(mode)
	pattern = strings.TrimSpace(pattern)
	command = strings.TrimSpace(command)
	if mode == "" {
		mode = "any"
	}
	if pattern == "" || mode == "any" {
		return 0, true
	}
	if command == "" {
		return 0, false
	}
	switch mode {
	case "exact":
		return 40, command == pattern
	case "regex":
		ok, err := regexp.MatchString(pattern, command)
		return 40, err == nil && ok
	case "startsWith":
		return 30, strings.HasPrefix(command, pattern)
	case "endsWith":
		return 30, strings.HasSuffix(command, pattern)
	case "contains":
		return 30, strings.Contains(command, pattern)
	default:
		return 0, false
	}
}
func NewRecentEventRecord(result RuleMatchResult) RecentEventRecord {
	id := fmt.Sprintf("event-%d", time.Now().UnixNano())
	r := RecentEventRecord{ID: id, Event: result.Event, Matched: result.Matched, MissingSound: result.MissingSound, TargetUnavailable: result.TargetUnavailable, PlaybackAttempted: result.PlaybackAttempted, PlaybackStarted: result.PlaybackStarted, PlaybackError: result.PlaybackError, Message: result.Message, Timestamp: time.Now().UTC().Format(time.RFC3339Nano)}
	if result.Rule != nil {
		r.RuleID = result.Rule.ID
		r.RuleName = result.Rule.Name
	}
	if result.Sound != nil {
		r.SoundID = result.Sound.ID
		r.SoundName = result.Sound.Name
	}
	if !r.PlaybackStarted && r.PlaybackError == "" {
		r.PlaybackSkipped = true
		r.PlaybackSkipReason = result.Message
	}
	return r
}
