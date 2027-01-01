package main

import (
	"ProdTag/internal/agentipc"
	"ProdTag/internal/agentmgr"
	"ProdTag/internal/core"
	"errors"
)

const activityLimit = 50

// newEngine is replaced in tests so they stay silent.
var newEngine = func(paths core.AppDataPaths) *core.Engine {
	return core.NewEngine(core.FileStore{Path: paths.RuntimeStateFile})
}

// PreviewEvent reports which rule an event would trigger, without side effects.
func (a *App) PreviewEvent(event core.TerminalEvent) (core.RuleMatchResult, error) {
	snapshot, err := core.LoadConfigSnapshot()
	if err != nil {
		return core.RuleMatchResult{}, err
	}
	return core.Preview(snapshot.Config, event), nil
}

// SendEvent handles an event exactly as if a terminal had reported it.
func (a *App) SendEvent(event core.TerminalEvent) (core.RuleMatchResult, error) {
	result, err := agentmgr.Emit(event)
	if !errors.Is(err, agentipc.ErrUnavailable) {
		return result, err
	}
	snapshot, err := core.LoadConfigSnapshot()
	if err != nil {
		return core.RuleMatchResult{}, err
	}
	return newEngine(snapshot.Paths).Handle(snapshot.Config, event)
}

func (a *App) ListActivity() ([]core.RecentEventRecord, error) {
	return core.ReadActivity(activityLimit)
}

func (a *App) ClearActivity() error { return core.ClearActivity() }

// StopSounds silences everything ProdTag is playing.
func (a *App) StopSounds() error { return stopEverywhere() }

func stopEverywhere() error {
	_, agentErr := agentmgr.Request(agentipc.OpStopPlayback)
	if errors.Is(agentErr, agentipc.ErrUnavailable) {
		agentErr = nil
	}
	return errors.Join(agentErr, core.StopPlayback())
}
