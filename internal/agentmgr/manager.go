// Package agentmgr controls the background agent from other processes.
package agentmgr

import (
	"ProdTag/internal/agentipc"
	"ProdTag/internal/core"
	"ProdTag/internal/runtimefiles"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

func Status() (agentipc.AgentStatus, error) {
	paths, err := core.GetAppDataPaths()
	if err != nil {
		return agentipc.AgentStatus{}, err
	}
	status := agentipc.AgentStatus{State: agentipc.StateStopped}
	if live, err := agentipc.Ping(paths.AgentEndpoint); err == nil && live != nil {
		status = *live
		// An agent from an older version reports no state.
		status.Running, status.State = true, agentipc.StateRunning
	} else {
		status.HotkeysSupported, status.HotkeysMessage = core.HotkeyCapability()
		status.Playback = core.GetPlaybackStatus()
		if pid := lockedPID(paths); pid != 0 {
			status.State, status.PID = agentipc.StateUnresponsive, pid
		}
	}
	if status.Hotkeys == nil {
		status.Hotkeys = []agentipc.HotkeyStatus{}
	}
	status.Installed = runtimefiles.Installed(paths)
	status.LaunchAtLogin, _ = LaunchAtLoginStatus(paths)
	return status, nil
}

// lockedPID returns the PID of a live agent, or 0. Only the process holding
// the kernel lock counts, so a stale file or a reused PID is never mistaken
// for an agent.
func lockedPID(paths core.AppDataPaths) int {
	if _, err := os.Stat(paths.AgentLockFile); err != nil {
		return 0
	}
	lock, err := core.TryLock(paths.AgentLockFile)
	if lock != nil {
		lock.Release()
		return 0
	}
	if err != nil {
		return 0
	}
	data, _ := os.ReadFile(paths.AgentLockFile)
	pid, _ := strconv.Atoi(strings.TrimSpace(string(data)))
	return pid
}

// Start launches the agent if needed, installing it on first use.
func Start() (agentipc.AgentStatus, error) {
	paths, err := core.GetAppDataPaths()
	if err != nil {
		return agentipc.AgentStatus{}, err
	}
	if _, err := agentipc.Ping(paths.AgentEndpoint); err == nil {
		return Status()
	}
	if !runtimefiles.Installed(paths) || runtimefiles.Outdated(paths) {
		if err := runtimefiles.Install(paths); err != nil {
			return agentipc.AgentStatus{}, err
		}
	}
	cmd := exec.Command(paths.AgentBinary, "run")
	configureDetached(cmd)
	if err := cmd.Start(); err != nil {
		return agentipc.AgentStatus{}, fmt.Errorf("start the background agent: %w", err)
	}
	go func() { _ = cmd.Wait() }()
	if !waitUntil(5*time.Second, func() bool { _, err := agentipc.Ping(paths.AgentEndpoint); return err == nil }) {
		return agentipc.AgentStatus{}, errors.New("the background agent did not start in time; try again")
	}
	return Status()
}

// Stop asks the agent to quit and waits until it is gone. An agent that no
// longer answers is ended by PID.
func Stop() (agentipc.AgentStatus, error) {
	paths, err := core.GetAppDataPaths()
	if err != nil {
		return agentipc.AgentStatus{}, err
	}
	_, _ = agentipc.Send(paths.AgentEndpoint, agentipc.NewRequest(agentipc.OpShutdown), time.Second)
	gone := func() bool {
		_, err := agentipc.Ping(paths.AgentEndpoint)
		return err != nil && lockedPID(paths) == 0
	}
	if !waitUntil(2*time.Second, gone) {
		if process, err := os.FindProcess(lockedPID(paths)); err == nil && process.Pid > 0 {
			_ = process.Kill()
		}
		if !waitUntil(2*time.Second, gone) {
			return agentipc.AgentStatus{}, errors.New("the background agent did not stop")
		}
	}
	return Status()
}

func Restart() (agentipc.AgentStatus, error) {
	if _, err := Stop(); err != nil {
		return agentipc.AgentStatus{}, err
	}
	return Start()
}

// Sync puts the background files and the agent in the state they should be in
// when the app opens: current after an app update, and running if it was
// running or is set to start at login. It never installs anything the user has
// not set up.
func Sync() error {
	paths, err := core.GetAppDataPaths()
	if err != nil {
		return err
	}
	if !runtimefiles.Installed(paths) {
		return nil
	}
	_, pingErr := agentipc.Ping(paths.AgentEndpoint)
	atLogin, _ := LaunchAtLoginStatus(paths)
	if runtimefiles.Outdated(paths) {
		if err := runtimefiles.Install(paths); err != nil {
			return err
		}
		if pingErr == nil || atLogin {
			_, err = Restart()
		}
		return err
	}
	if pingErr != nil && atLogin {
		_, err = Start()
	}
	return err
}

// Request sends an operation and returns the resulting status.
func Request(op string) (agentipc.AgentStatus, error) {
	paths, err := core.GetAppDataPaths()
	if err != nil {
		return agentipc.AgentStatus{}, err
	}
	if _, err := agentipc.Send(paths.AgentEndpoint, agentipc.NewRequest(op), time.Second); err != nil {
		return agentipc.AgentStatus{}, err
	}
	return Status()
}

// Emit hands an event to the agent.
func Emit(event core.TerminalEvent) (core.RuleMatchResult, error) {
	paths, err := core.GetAppDataPaths()
	if err != nil {
		return core.RuleMatchResult{}, err
	}
	request := agentipc.NewRequest(agentipc.OpEmit)
	request.Event = event
	response, err := agentipc.Send(paths.AgentEndpoint, request, 2*time.Second)
	if err != nil {
		return core.RuleMatchResult{}, err
	}
	if response.Result == nil {
		return core.RuleMatchResult{}, errors.New("the agent returned no result")
	}
	return *response.Result, nil
}

func SetLaunchAtLogin(enabled bool) (agentipc.AgentStatus, error) {
	paths, err := core.GetAppDataPaths()
	if err != nil {
		return agentipc.AgentStatus{}, err
	}
	if enabled && !runtimefiles.Installed(paths) {
		if err := runtimefiles.Install(paths); err != nil {
			return agentipc.AgentStatus{}, err
		}
	}
	if err := setLaunchAtLogin(paths, enabled); err != nil {
		return agentipc.AgentStatus{}, err
	}
	if _, err := core.UpdateConfig(func(c *core.AppConfig) error { c.LaunchAgentAtLogin = enabled; return nil }); err != nil {
		return agentipc.AgentStatus{}, err
	}
	return Status()
}

func waitUntil(limit time.Duration, done func() bool) bool {
	deadline := time.Now().Add(limit)
	for !done() {
		if time.Now().After(deadline) {
			return false
		}
		time.Sleep(25 * time.Millisecond)
	}
	return true
}
