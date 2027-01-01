package integrations

import (
	"ProdTag/internal/agentipc"
	"ProdTag/internal/agentmgr"
	"ProdTag/internal/core"
	"ProdTag/internal/runtimefiles"
	"fmt"
	"strings"
)

// Check levels.
const (
	LevelOK      = "ok"
	LevelWarning = "warning"
	LevelError   = "error"
)

// Check is one link in the chain from terminal to sound. Fix names the action
// the app can offer, or is empty.
type Check struct {
	ID     string `json:"id"`
	Level  string `json:"level"`
	Title  string `json:"title"`
	Detail string `json:"detail"`
	Fix    string `json:"fix"`
}

type DoctorResult struct {
	OK     bool    `json:"ok"`
	Checks []Check `json:"checks"`
}

// Doctor checks every link in order, so the first problem is the one to fix.
func Doctor() (DoctorResult, error) {
	snapshot, err := core.LoadConfigSnapshot()
	if err != nil {
		return DoctorResult{}, err
	}
	statuses, err := ListStatuses()
	if err != nil {
		return DoctorResult{}, err
	}
	agent, err := agentmgr.Status()
	if err != nil {
		return DoctorResult{}, err
	}
	installed := runtimefiles.Installed(snapshot.Paths)
	checks := []Check{
		checkShells(statuses), checkFiles(installed), checkFilter(snapshot), checkAgent(agent, installed),
		checkSwitches(snapshot.Config), checkRules(snapshot.Config), checkPlayback(agent.Playback),
	}
	result := DoctorResult{OK: true, Checks: checks}
	for _, check := range checks {
		result.OK = result.OK && check.Level == LevelOK
	}
	return result, nil
}

func checkShells(statuses []Status) Check {
	check := Check{ID: "shell", Level: LevelError, Title: "Terminal connected", Detail: "No shell is connected yet, so ProdTag cannot see your commands.", Fix: "connect_shell"}
	connected := []string{}
	for _, status := range statuses {
		if status.Connected {
			connected = append(connected, status.DisplayName)
		}
		if status.ProfileState == ProfileConfigured && status.Problem != "" {
			return Check{ID: "shell", Level: LevelError, Title: check.Title, Detail: status.DisplayName + ": " + status.Problem, Fix: "connect_shell"}
		}
	}
	if len(connected) > 0 {
		check.Level, check.Fix = LevelOK, ""
		check.Detail = strings.Join(connected, ", ") + " connected. Terminals opened before that need a restart."
	}
	return check
}

func checkFiles(installed bool) Check {
	if installed {
		return Check{ID: "files", Level: LevelOK, Title: "Background files", Detail: "Installed for your user account."}
	}
	return Check{ID: "files", Level: LevelError, Title: "Background files", Detail: "Not installed yet. Connecting a shell installs them.", Fix: "connect_shell"}
}

func checkFilter(snapshot core.ConfigSnapshot) Check {
	if core.ShellFilterCurrent(snapshot.Paths, snapshot.Config) {
		return Check{ID: "filter", Level: LevelOK, Title: "Rules shared with your shell", Detail: "Your shell knows which commands matter."}
	}
	return Check{ID: "filter", Level: LevelError, Title: "Rules shared with your shell", Detail: "ProdTag could not write its rule summary. Check disk space and permissions."}
}

func checkAgent(agent agentipc.AgentStatus, installed bool) Check {
	check := Check{ID: "agent", Level: LevelWarning, Title: "Background agent", Fix: "start_agent", Detail: "Not running. Sounds still play, but hotkeys, cooldowns and Stop work best with it on."}
	switch {
	case agent.Running:
		return Check{ID: "agent", Level: LevelOK, Title: check.Title, Detail: fmt.Sprintf("Running (process %d).", agent.PID)}
	case agent.State == agentipc.StateUnresponsive:
		check.Level, check.Detail, check.Fix = LevelError, "Running but not responding. Restarting it usually helps.", "restart_agent"
	case !installed:
		check.Detail = "Starts once ProdTag is set up."
	}
	return check
}

func checkSwitches(config core.AppConfig) Check {
	switch {
	case !config.Listening:
		return Check{ID: "switches", Level: LevelWarning, Title: "Listening", Detail: "ProdTag is paused.", Fix: "resume"}
	case config.Muted:
		return Check{ID: "switches", Level: LevelWarning, Title: "Listening", Detail: "ProdTag is muted, so rules match silently.", Fix: "unmute"}
	case config.PlaybackVolume == 0:
		return Check{ID: "switches", Level: LevelWarning, Title: "Listening", Detail: "The ProdTag volume is at 0%."}
	}
	return Check{ID: "switches", Level: LevelOK, Title: "Listening", Detail: fmt.Sprintf("On, at %d%% volume.", config.PlaybackVolume)}
}

func checkRules(config core.AppConfig) Check {
	enabled, broken := 0, 0
	for _, rule := range config.Rules {
		if !rule.Enabled {
			continue
		}
		enabled++
		if sound, _ := core.ResolveTarget(config, rule, func(int) int { return 0 }, ""); sound == nil {
			broken++
		}
	}
	switch {
	case enabled == 0:
		return Check{ID: "rules", Level: LevelError, Title: "Rules", Detail: "No rule is switched on, so nothing will play.", Fix: "add_rule"}
	case broken > 0:
		return Check{ID: "rules", Level: LevelWarning, Title: "Rules", Detail: fmt.Sprintf("%d of %d active rules have no sound to play.", broken, enabled), Fix: "add_rule"}
	case enabled == 1:
		return Check{ID: "rules", Level: LevelOK, Title: "Rules", Detail: "1 active rule."}
	}
	return Check{ID: "rules", Level: LevelOK, Title: "Rules", Detail: fmt.Sprintf("%d active rules.", enabled)}
}

func checkPlayback(playback core.PlaybackStatus) Check {
	if playback.Supported {
		return Check{ID: "playback", Level: LevelOK, Title: "Audio output", Detail: playback.Message}
	}
	return Check{ID: "playback", Level: LevelError, Title: "Audio output", Detail: playback.Message}
}
