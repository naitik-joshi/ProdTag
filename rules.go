package main

import (
	"ProdTag/internal/core"
	"errors"
	"fmt"
	"slices"
	"strings"
)

type RuleRequest struct {
	ID             string `json:"id"`
	Name           string `json:"name"`
	Enabled        bool   `json:"enabled"`
	EventType      string `json:"eventType"`
	TargetType     string `json:"targetType"`
	TargetID       string `json:"targetId"`
	MatchMode      string `json:"matchMode"`
	CommandPattern string `json:"commandPattern"`
	ExitCode       *int   `json:"exitCode"`
	MinDurationMs  int64  `json:"minDurationMs"`
	CooldownMs     int64  `json:"cooldownMs"`
	Probability    int    `json:"probability"`
}

// SaveRule creates a rule, or updates the one with the given ID.
func (a *App) SaveRule(request RuleRequest) (core.ConfigSnapshot, error) {
	return core.UpdateConfig(func(config *core.AppConfig) error {
		rule, err := buildRule(request, *config)
		if err != nil {
			return err
		}
		if request.ID == "" {
			if rule.ID, err = newID(); err != nil {
				return err
			}
			config.Rules = append(config.Rules, rule)
			return nil
		}
		index, err := findRule(*config, request.ID)
		if err != nil {
			return err
		}
		rule.CreatedAt = config.Rules[index].CreatedAt
		config.Rules[index] = rule
		return nil
	})
}

func (a *App) DeleteRule(id string) (core.ConfigSnapshot, error) {
	return core.UpdateConfig(func(config *core.AppConfig) error {
		index, err := findRule(*config, id)
		if err != nil {
			return err
		}
		config.Rules = append(config.Rules[:index], config.Rules[index+1:]...)
		return nil
	})
}

func (a *App) ToggleRule(id string, enabled bool) (core.ConfigSnapshot, error) {
	return core.UpdateConfig(func(config *core.AppConfig) error {
		index, err := findRule(*config, id)
		if err != nil {
			return err
		}
		config.Rules[index].Enabled, config.Rules[index].UpdatedAt = enabled, timestamp()
		return nil
	})
}

func buildRule(request RuleRequest, config core.AppConfig) (core.RuleRecord, error) {
	rule := core.RuleRecord{
		ID: request.ID, Name: strings.TrimSpace(request.Name), Enabled: request.Enabled, EventType: request.EventType,
		TargetType: request.TargetType, TargetID: request.TargetID, MatchMode: request.MatchMode, CommandPattern: strings.TrimSpace(request.CommandPattern),
		ExitCode: request.ExitCode, MinDurationMs: request.MinDurationMs, CooldownMs: request.CooldownMs, Probability: request.Probability,
		CreatedAt: timestamp(), UpdatedAt: timestamp(),
	}
	if rule.Name == "" {
		return rule, errors.New("give the rule a name")
	}
	if !slices.Contains(core.SupportedEventTypes, rule.EventType) {
		return rule, fmt.Errorf("unsupported event %q", rule.EventType)
	}
	if err := core.ValidateCommandMatch(rule.MatchMode, rule.CommandPattern); err != nil {
		return rule, err
	}
	if rule.MatchMode == "" || rule.MatchMode == "any" {
		rule.MatchMode, rule.CommandPattern = "any", ""
	}
	if rule.ExitCode != nil && (*rule.ExitCode == 0) != strings.HasSuffix(rule.EventType, "_success") {
		return rule, errors.New("that exit code can never happen with this outcome: success is always 0")
	}
	if rule.MinDurationMs < 0 || rule.CooldownMs < 0 || rule.Probability < 0 || rule.Probability > 100 {
		return rule, errors.New("timing and chance values must be positive, and chance at most 100%")
	}
	var err error
	switch rule.TargetType {
	case "sound":
		_, err = findSound(config, rule.TargetID)
		rule.SoundID = rule.TargetID
	case "playlist":
		_, err = findPlaylist(config, rule.TargetID)
	default:
		err = errors.New("choose a sound or playlist for this rule")
	}
	if rule.TargetID == "" {
		err = errors.New("choose a sound or playlist for this rule")
	}
	return rule, err
}

func findRule(config core.AppConfig, id string) (int, error) {
	for i := range config.Rules {
		if config.Rules[i].ID == id {
			return i, nil
		}
	}
	return -1, errors.New("that rule no longer exists")
}
