// Package agent is ProdTag's background process: it receives finished commands
// from the shell helper, plays sounds and owns the global hotkeys.
package agent

import (
	"ProdTag/internal/agentipc"
	"ProdTag/internal/core"
	"ProdTag/internal/hotkeys"
	"errors"
	"fmt"
	"os"
	"reflect"
	"sync"
	"time"
)

var ErrAlreadyRunning = errors.New("the ProdTag agent is already running")

type Agent struct {
	paths     core.AppDataPaths
	engine    *core.Engine
	hotkeys   hotkeys.Manager
	startedAt string

	mu       sync.Mutex
	config   core.AppConfig
	loaded   bool
	modified time.Time
	size     int64

	shutdown     chan struct{}
	shutdownOnce sync.Once
}

func New() (*Agent, error) {
	if err := core.EnsureAppData(); err != nil {
		return nil, err
	}
	paths, err := core.GetAppDataPaths()
	if err != nil {
		return nil, err
	}
	agent := &Agent{paths: paths, engine: core.NewEngine(core.NewMemoryStore()), startedAt: time.Now().UTC().Format(time.RFC3339), shutdown: make(chan struct{})}
	if _, err := agent.currentConfig(); err != nil {
		return nil, err
	}
	return agent, nil
}

// Run serves requests until a shutdown request arrives.
func Run() error {
	if err := core.EnsureAppData(); err != nil {
		return err
	}
	paths, err := core.GetAppDataPaths()
	if err != nil {
		return err
	}
	lock, err := acquireLock(paths.AgentLockFile)
	if err != nil {
		return err
	}
	defer lock.Release()
	agent, err := New()
	if err != nil {
		return err
	}
	listener, err := agentipc.Listen(paths.AgentEndpoint)
	if err != nil {
		return err
	}
	defer func() {
		_ = listener.Close()
		agentipc.Cleanup(paths.AgentEndpoint)
		agent.hotkeys.Close()
		_ = core.StopPlayback()
	}()
	return agentipc.Serve(listener, agent.shutdown, agent.handle)
}

// acquireLock retries briefly because a status check may hold the lock for a
// moment while testing whether an agent is alive.
func acquireLock(path string) (*core.FileLock, error) {
	for attempt := 0; attempt < 5; attempt++ {
		lock, err := core.TryLock(path)
		if err != nil {
			return nil, err
		}
		if lock != nil {
			if err := lock.WriteString(fmt.Sprintln(os.Getpid())); err != nil {
				lock.Release()
				return nil, err
			}
			return lock, nil
		}
		time.Sleep(40 * time.Millisecond)
	}
	return nil, ErrAlreadyRunning
}

func (agent *Agent) handle(request agentipc.Request) agentipc.Response {
	switch request.Op {
	case agentipc.OpStatus, agentipc.OpReload:
		if _, err := agent.currentConfig(); err != nil {
			return failure(err)
		}
		return agent.statusResponse()
	case agentipc.OpEmit:
		config, err := agent.currentConfig()
		if err != nil {
			return failure(err)
		}
		result, err := agent.engine.Handle(config, request.Event)
		if err != nil {
			return failure(err)
		}
		return agentipc.Response{OK: true, Result: &result}
	case agentipc.OpStopPlayback:
		if err := core.StopPlayback(); err != nil {
			return failure(err)
		}
		return agent.statusResponse()
	case agentipc.OpShutdown:
		agent.shutdownOnce.Do(func() { close(agent.shutdown) })
		return agentipc.Response{OK: true}
	}
	return failure(fmt.Errorf("unsupported agent operation %q", request.Op))
}

func failure(err error) agentipc.Response { return agentipc.Response{Error: err.Error()} }

// currentConfig returns the config on disk, re-reading it only when the file
// changed. There is no polling: an idle agent does nothing.
func (agent *Agent) currentConfig() (core.AppConfig, error) {
	agent.mu.Lock()
	defer agent.mu.Unlock()
	info, err := os.Stat(agent.paths.ConfigFile)
	if err == nil && agent.loaded && info.ModTime().Equal(agent.modified) && info.Size() == agent.size {
		return agent.config, nil
	}
	snapshot, err := core.LoadConfigSnapshot()
	if err != nil {
		return core.AppConfig{}, err
	}
	if info != nil {
		agent.modified, agent.size = info.ModTime(), info.Size()
	}
	if !agent.loaded || !reflect.DeepEqual(agent.config.Hotkeys, snapshot.Config.Hotkeys) {
		agent.hotkeys.Register(snapshot.Config.Hotkeys, agent.handleHotkey)
	}
	agent.config, agent.loaded = snapshot.Config, true
	return agent.config, nil
}

func (agent *Agent) statusResponse() agentipc.Response {
	supported, message := hotkeys.Capability()
	return agentipc.Response{OK: true, Status: &agentipc.AgentStatus{
		Running: true, State: agentipc.StateRunning, PID: os.Getpid(), Version: core.Version, StartedAt: agent.startedAt,
		HotkeysSupported: supported, HotkeysMessage: message, Hotkeys: agent.hotkeys.Statuses(), Playback: core.GetPlaybackStatus(),
	}}
}

// handleHotkey saves toggles to config, so the app, the shells and the agent
// always agree on whether ProdTag is paused or muted.
func (agent *Agent) handleHotkey(action string) {
	switch action {
	case "stopAudio":
		_ = core.StopPlayback()
	case "toggleListening":
		_, _ = core.UpdateConfig(func(c *core.AppConfig) error { c.Listening = !c.Listening; return nil })
	case "toggleMute":
		snapshot, err := core.UpdateConfig(func(c *core.AppConfig) error { c.Muted = !c.Muted; return nil })
		if err == nil && snapshot.Config.Muted {
			_ = core.StopPlayback()
		}
	case "openApp":
		_ = openDesktopApp(agent.paths)
	}
}
