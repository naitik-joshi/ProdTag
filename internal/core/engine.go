package core

import (
	"encoding/json"
	"math/rand/v2"
	"os"
	"sync"
	"time"
)

// RuntimeState is what the engine remembers between events.
type RuntimeState struct {
	PlaylistLastSound map[string]string `json:"playlistLastSound"`
	RuleLastPlayed    map[string]int64  `json:"ruleLastPlayed"`
}

func newRuntimeState() RuntimeState {
	return RuntimeState{PlaylistLastSound: map[string]string{}, RuleLastPlayed: map[string]int64{}}
}

// StateStore gives the engine exclusive access to its runtime state.
type StateStore interface {
	With(func(*RuntimeState)) error
}

// MemoryStore is the long-lived agent's state.
type MemoryStore struct {
	mu    sync.Mutex
	state RuntimeState
}

func NewMemoryStore() *MemoryStore { return &MemoryStore{state: newRuntimeState()} }

func (store *MemoryStore) With(use func(*RuntimeState)) error {
	store.mu.Lock()
	defer store.mu.Unlock()
	use(&store.state)
	return nil
}

// FileStore shares state between short-lived helper processes when no agent is
// running.
type FileStore struct{ Path string }

func (store FileStore) With(use func(*RuntimeState)) error {
	return withFileLock(store.Path+".lock", func() error {
		state := newRuntimeState()
		if data, err := os.ReadFile(store.Path); err == nil && json.Unmarshal(data, &state) != nil {
			state = newRuntimeState()
		}
		if state.PlaylistLastSound == nil {
			state.PlaylistLastSound = map[string]string{}
		}
		if state.RuleLastPlayed == nil {
			state.RuleLastPlayed = map[string]int64{}
		}
		use(&state)
		return WriteJSON(store.Path, state)
	})
}

type PlaybackStarter func(path string, stopPrevious bool, volume int) error

// Engine turns a terminal event into at most one sound.
type Engine struct {
	State  StateStore
	Play   PlaybackStarter
	Log    func(RecentEventRecord) error
	Now    func() time.Time
	Random func(n int) int
}

// NewEngine returns an engine that plays through the OS and records activity.
func NewEngine(state StateStore) *Engine {
	return &Engine{State: state, Play: StartPlayback, Log: AppendActivity, Now: time.Now, Random: rand.IntN}
}

// Preview reports what an event would do without playing, logging or changing
// any state.
func Preview(config AppConfig, event TerminalEvent) RuleMatchResult {
	event = NormalizeTerminalEvent(event)
	rule := FindRule(config, event)
	if rule == nil {
		return RuleMatchResult{Message: "No rule matches this command", Event: event}
	}
	sound, problem := ResolveTarget(config, *rule, rand.IntN, "")
	return matchResult(event, rule, sound, problem)
}

// Handle processes a real event. Only matches are logged: commands that no
// rule cares about are never written to disk.
func (engine *Engine) Handle(config AppConfig, event TerminalEvent) (RuleMatchResult, error) {
	event = NormalizeTerminalEvent(event)
	if !config.Listening {
		return RuleMatchResult{Message: "Listening is paused", Event: event}, nil
	}
	rule := FindRule(config, event)
	if rule == nil {
		return RuleMatchResult{Message: "No rule matches this command", Event: event}, nil
	}

	var sound *SoundRecord
	var problem, held string
	now := engine.Now()
	err := engine.State.With(func(state *RuntimeState) {
		if held = engine.holdReason(*rule, state.RuleLastPlayed[rule.ID], now); held != "" {
			return
		}
		sound, problem = ResolveTarget(config, *rule, engine.Random, state.PlaylistLastSound[rule.TargetID])
		if sound == nil || config.Muted {
			return
		}
		state.RuleLastPlayed[rule.ID] = now.UnixMilli()
		if rule.TargetType == "playlist" {
			state.PlaylistLastSound[rule.TargetID] = sound.ID
		}
	})
	if err != nil {
		return RuleMatchResult{}, err
	}
	if held != "" {
		return RuleMatchResult{Matched: true, Rule: rule, Message: held, Event: event}, nil
	}

	result := matchResult(event, rule, sound, problem)
	switch {
	case sound == nil:
	case config.Muted:
		result.Message = "Matched while muted"
	default:
		result.PlaybackAttempted = true
		if err := engine.Play(result.SoundPath, config.StopPreviousOnNewEvent, config.PlaybackVolume); err != nil {
			result.PlaybackError, result.Message = err.Error(), "Matched, but the sound could not play"
		} else {
			result.PlaybackStarted, result.Message = true, "Played"
		}
	}
	if engine.Log != nil {
		return result, engine.Log(NewRecentEventRecord(result))
	}
	return result, nil
}

func (engine *Engine) holdReason(rule RuleRecord, lastPlayed int64, now time.Time) string {
	if rule.CooldownMs > 0 && lastPlayed > 0 {
		if elapsed := now.UnixMilli() - lastPlayed; elapsed >= 0 && elapsed < rule.CooldownMs {
			return "Matched, but the rule is cooling down"
		}
	}
	if rule.Probability > 0 && rule.Probability < 100 && engine.Random(100) >= rule.Probability {
		return "Matched, but skipped by chance"
	}
	return ""
}

func matchResult(event TerminalEvent, rule *RuleRecord, sound *SoundRecord, problem string) RuleMatchResult {
	if sound == nil {
		return RuleMatchResult{Matched: true, Rule: rule, MissingSound: rule.TargetType != "playlist", TargetUnavailable: true, Message: problem, Event: event}
	}
	return RuleMatchResult{Matched: true, Rule: rule, Sound: sound, SoundPath: PlayablePath(*sound), Message: "Matched", Event: event}
}

// PlayablePath prefers the volume-levelled copy and falls back to the original
// when that copy is missing.
func PlayablePath(sound SoundRecord) string {
	if sound.ProcessedPath != nil && *sound.ProcessedPath != "" {
		if _, err := os.Stat(*sound.ProcessedPath); err == nil {
			return *sound.ProcessedPath
		}
	}
	return sound.OriginalPath
}
