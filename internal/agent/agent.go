package agent

import (
	"ProdTag/internal/agentipc"
	"ProdTag/internal/core"
	"ProdTag/internal/hotkeys"
	"errors"
	"net"
	"os"
	"runtime"
	"sync"
	"time"
)

type Agent struct {
	mu                sync.Mutex
	paths             core.AppDataPaths
	config            core.AppConfig
	configModTime     time.Time
	listeningOverride *bool
	mutedOverride     *bool
	selector          *core.RuntimeTargetSelector
	hotkeys           hotkeys.Manager
	hotkeyStatuses    []agentipc.HotkeyStatus
	startedAt         string
	shutdown          chan struct{}
	shutdownOnce      sync.Once
}

func New() (*Agent, error) {
	if err := core.EnsureAppData(); err != nil {
		return nil, err
	}
	paths, err := core.GetAppDataPaths()
	if err != nil {
		return nil, err
	}
	agent := &Agent{paths: paths, selector: core.NewRuntimeTargetSelector(nil), startedAt: time.Now().UTC().Format(time.RFC3339Nano), shutdown: make(chan struct{})}
	if err := agent.reloadConfig(true); err != nil {
		return nil, err
	}
	return agent, nil
}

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
	defer lock.release()
	agent, err := New()
	if err != nil {
		return err
	}
	listener, err := agentipc.Listen(agent.paths.AgentEndpoint)
	if err != nil {
		return err
	}
	defer func() {
		_ = listener.Close()
		agentipc.Cleanup(agent.paths.AgentEndpoint)
		agent.hotkeys.Close()
		_ = core.StopPlayback()
	}()
	return agentipc.Serve(listener, agent.shutdown, agent.handle)
}

func (agent *Agent) handle(request agentipc.Request) agentipc.Response {
	switch request.Op {
	case "status", "ping":
		_ = agent.reloadConfig(false)
		status := agent.status()
		return agentipc.Response{OK: true, Status: &status}
	case "emit":
		if err := agent.reloadConfig(false); err != nil {
			return failure(err)
		}
		config := agent.effectiveConfig()
		result, err := core.HandleTerminalEventWithResolver(config, request.Event, core.StartPlayback, core.AppendHandledEventLog, agent.selector.Resolve)
		if err != nil {
			return failure(err)
		}
		return agentipc.Response{OK: true, Result: &result}
	case "stop_playback":
		if err := core.StopPlayback(); err != nil {
			return failure(err)
		}
		status := agent.status()
		return agentipc.Response{OK: true, Status: &status}
	case "reload":
		if err := agent.reloadConfig(true); err != nil {
			return failure(err)
		}
		status := agent.status()
		return agentipc.Response{OK: true, Status: &status}
	case "set_listening":
		if request.Value == nil {
			return failure(errors.New("listening value is required"))
		}
		agent.mu.Lock()
		value := *request.Value
		agent.listeningOverride = &value
		agent.mu.Unlock()
		status := agent.status()
		return agentipc.Response{OK: true, Status: &status}
	case "set_muted":
		if request.Value == nil {
			return failure(errors.New("muted value is required"))
		}
		agent.mu.Lock()
		value := *request.Value
		agent.mutedOverride = &value
		agent.mu.Unlock()
		status := agent.status()
		return agentipc.Response{OK: true, Status: &status}
	case "shutdown":
		agent.shutdownOnce.Do(func() { close(agent.shutdown) })
		return agentipc.Response{OK: true}
	default:
		return failure(errors.New("unsupported agent operation"))
	}
}

func failure(err error) agentipc.Response { return agentipc.Response{OK: false, Error: err.Error()} }

func (agent *Agent) reloadConfig(force bool) error {
	info, err := os.Stat(agent.paths.ConfigFile)
	if err != nil {
		return err
	}
	agent.mu.Lock()
	unchanged := !force && !info.ModTime().After(agent.configModTime)
	agent.mu.Unlock()
	if unchanged {
		return nil
	}
	snapshot, err := core.LoadConfigSnapshot()
	if err != nil {
		return err
	}
	if err := core.ValidateHotkeySettings(snapshot.Config.Hotkeys); err != nil {
		return err
	}
	agent.mu.Lock()
	agent.config = snapshot.Config
	agent.configModTime = info.ModTime()
	agent.listeningOverride = nil
	agent.mutedOverride = nil
	agent.mu.Unlock()
	statuses := agent.hotkeys.Register(snapshot.Config.Hotkeys, agent.handleHotkey)
	agent.mu.Lock()
	agent.hotkeyStatuses = statuses
	agent.mu.Unlock()
	return nil
}

func (agent *Agent) effectiveConfig() core.AppConfig {
	agent.mu.Lock()
	defer agent.mu.Unlock()
	config := agent.config
	if agent.listeningOverride != nil {
		config.Listening = *agent.listeningOverride
	}
	if agent.mutedOverride != nil {
		config.Muted = *agent.mutedOverride
	}
	return config
}

func (agent *Agent) status() agentipc.AgentStatus {
	config := agent.effectiveConfig()
	agent.mu.Lock()
	statuses := append([]agentipc.HotkeyStatus(nil), agent.hotkeyStatuses...)
	updatedAt := agent.config.UpdatedAt
	agent.mu.Unlock()
	supported, hotkeyMessage := hotkeys.Capability()
	return agentipc.AgentStatus{Supported: true, Platform: runtime.GOOS, IPCSupported: true, StartupSupported: true, Running: true, PID: os.Getpid(), LockState: "running", Endpoint: agent.paths.AgentEndpoint, IPCReachable: true, StartedAt: agent.startedAt, Listening: config.Listening, Muted: config.Muted, ConfigUpdatedAt: updatedAt, HotkeysSupported: supported, HotkeysMessage: hotkeyMessage, Hotkeys: statuses, FallbackAvailable: true, Playback: core.GetPlaybackStatus()}
}

func (agent *Agent) handleHotkey(action string) {
	switch action {
	case "stopAudio":
		_ = core.StopPlayback()
	case "toggleListening":
		agent.mu.Lock()
		current := agent.config.Listening
		if agent.listeningOverride != nil {
			current = *agent.listeningOverride
		}
		value := !current
		agent.listeningOverride = &value
		agent.mu.Unlock()
	case "toggleMute":
		agent.mu.Lock()
		current := agent.config.Muted
		if agent.mutedOverride != nil {
			current = *agent.mutedOverride
		}
		value := !current
		agent.mutedOverride = &value
		agent.mu.Unlock()
	case "openApp":
		_ = openDesktopApp()
	}
}

func Inspect(paths core.AppDataPaths) agentipc.AgentStatus {
	status := agentipc.AgentStatus{Supported: true, Platform: runtime.GOOS, IPCSupported: true, StartupSupported: true, Endpoint: paths.AgentEndpoint, FallbackAvailable: true, Playback: core.GetPlaybackStatus()}
	if info, err := os.Stat(paths.AgentBinary); err == nil && !info.IsDir() {
		status.AgentInstalled = true
	}
	if live, err := agentipc.Ping(paths.AgentEndpoint); err == nil && live != nil {
		live.AgentInstalled = status.AgentInstalled
		return *live
	}
	status.PID, status.LockState = inspectLock(paths.AgentLockFile)
	if status.LockState == "running" {
		status.LockState = "unreachable"
	}
	return status
}

func ServeListener(listener net.Listener, instance *Agent) error {
	return agentipc.Serve(listener, instance.shutdown, instance.handle)
}
