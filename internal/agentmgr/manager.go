package agentmgr

import (
	"ProdTag/internal/agentipc"
	"ProdTag/internal/core"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
)

func Status() (agentipc.AgentStatus, error) {
	paths, err := core.GetAppDataPaths()
	if err != nil {
		return agentipc.AgentStatus{}, err
	}
	status := inspect(paths)
	status.LaunchAtLogin, _ = LaunchAtLoginStatus(paths)
	return status, nil
}

func inspect(paths core.AppDataPaths) agentipc.AgentStatus {
	hotkeysSupported, hotkeysMessage := platformHotkeyCapability()
	status := agentipc.AgentStatus{Supported: true, Platform: runtime.GOOS, IPCSupported: true, StartupSupported: true, Endpoint: paths.AgentEndpoint, FallbackAvailable: true, Playback: core.GetPlaybackStatus(), HotkeysSupported: hotkeysSupported, HotkeysMessage: hotkeysMessage, Hotkeys: []agentipc.HotkeyStatus{}}
	if info, err := os.Stat(paths.AgentBinary); err == nil && !info.IsDir() {
		status.AgentInstalled = true
	}
	if live, err := agentipc.Ping(paths.AgentEndpoint); err == nil && live != nil {
		live.AgentInstalled = status.AgentInstalled
		return *live
	}
	data, err := os.ReadFile(paths.AgentLockFile)
	if errors.Is(err, os.ErrNotExist) {
		status.LockState = "missing"
		return status
	}
	pid, parseErr := strconv.Atoi(strings.TrimSpace(string(data)))
	status.PID = pid
	if err != nil || parseErr != nil || pid <= 0 || !processAlive(pid) {
		status.LockState = "stale"
	} else {
		status.LockState = "unreachable"
	}
	return status
}

func platformHotkeyCapability() (bool, string) {
	if runtime.GOOS == "linux" && os.Getenv("WAYLAND_DISPLAY") != "" && os.Getenv("DISPLAY") == "" {
		return false, "Global hotkeys require X11; this Wayland session is unsupported."
	}
	if runtime.GOOS == "darwin" || runtime.GOOS == "windows" || runtime.GOOS == "linux" {
		return true, "Global hotkeys are supported when the OS grants registration permission."
	}
	return false, "Global hotkeys are unavailable on this platform."
}

func Install() (agentipc.AgentStatus, error) {
	if err := core.EnsureAppData(); err != nil {
		return agentipc.AgentStatus{}, err
	}
	paths, err := core.GetAppDataPaths()
	if err != nil {
		return agentipc.AgentStatus{}, err
	}
	if err := installAgentBinary(paths); err != nil {
		return agentipc.AgentStatus{}, err
	}
	return Status()
}

func Start() (agentipc.AgentStatus, error) {
	paths, err := core.GetAppDataPaths()
	if err != nil {
		return agentipc.AgentStatus{}, err
	}
	if live, err := agentipc.Ping(paths.AgentEndpoint); err == nil && live != nil {
		return Status()
	}
	if info, err := os.Stat(paths.AgentBinary); err != nil || info.IsDir() {
		if _, err := Install(); err != nil {
			return agentipc.AgentStatus{}, err
		}
	}
	cmd := exec.Command(paths.AgentBinary, "run")
	configureDetached(cmd)
	if err := cmd.Start(); err != nil {
		return agentipc.AgentStatus{}, fmt.Errorf("start agent: %w", err)
	}
	_ = cmd.Process.Release()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if _, err := agentipc.Ping(paths.AgentEndpoint); err == nil {
			return Status()
		}
		time.Sleep(50 * time.Millisecond)
	}
	status, statusErr := Status()
	if statusErr != nil {
		return agentipc.AgentStatus{}, statusErr
	}
	return status, fmt.Errorf("agent did not become reachable within 3 seconds")
}

func Stop() (agentipc.AgentStatus, error) {
	paths, err := core.GetAppDataPaths()
	if err != nil {
		return agentipc.AgentStatus{}, err
	}
	_, err = agentipc.Send(paths.AgentEndpoint, agentipc.NewRequest("shutdown"), time.Second)
	if err != nil && !errors.Is(err, agentipc.ErrUnavailable) {
		return agentipc.AgentStatus{}, err
	}
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if _, err := agentipc.Ping(paths.AgentEndpoint); err != nil {
			break
		}
		time.Sleep(40 * time.Millisecond)
	}
	return Status()
}
func Restart() (agentipc.AgentStatus, error) {
	if _, err := Stop(); err != nil {
		return agentipc.AgentStatus{}, err
	}
	return Start()
}

func Request(op string, value *bool) (agentipc.AgentStatus, error) {
	paths, err := core.GetAppDataPaths()
	if err != nil {
		return agentipc.AgentStatus{}, err
	}
	request := agentipc.NewRequest(op)
	request.Value = value
	response, err := agentipc.Send(paths.AgentEndpoint, request, time.Second)
	if err != nil {
		return agentipc.AgentStatus{}, err
	}
	if response.Status != nil {
		return *response.Status, nil
	}
	return Status()
}

func SetLaunchAtLogin(enabled bool) (agentipc.AgentStatus, error) {
	paths, err := core.GetAppDataPaths()
	if err != nil {
		return agentipc.AgentStatus{}, err
	}
	if enabled {
		if info, err := os.Stat(paths.AgentBinary); err != nil || info.IsDir() {
			if _, err := Install(); err != nil {
				return agentipc.AgentStatus{}, err
			}
		}
	}
	if err := setLaunchAtLogin(paths, enabled); err != nil {
		return agentipc.AgentStatus{}, err
	}
	snapshot, err := core.LoadConfigSnapshot()
	if err == nil {
		snapshot.Config.LaunchAgentAtLogin = enabled
		_, err = core.SaveConfig(snapshot.Config)
	}
	if err != nil {
		return agentipc.AgentStatus{}, err
	}
	return Status()
}

func installAgentBinary(paths core.AppDataPaths) error {
	root, err := findProjectRoot()
	if err != nil {
		return fmt.Errorf("locate development agent source: %w", err)
	}
	tmp := paths.AgentBinary + ".tmp"
	cmd := exec.Command("go", "build", "-o", tmp, "./cmd/prodtag-agent")
	cmd.Dir = root
	configureHidden(cmd)
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("build agent: %w: %s", err, output)
	}
	if err := os.Chmod(tmp, 0o755); err != nil {
		return err
	}
	return os.Rename(tmp, paths.AgentBinary)
}

func findProjectRoot() (string, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for current := cwd; ; current = filepath.Dir(current) {
		if _, err := os.Stat(filepath.Join(current, "go.mod")); err == nil {
			return current, nil
		}
		parent := filepath.Dir(current)
		if parent == current {
			break
		}
		current = parent
	}
	return "", errors.New("go.mod not found")
}
