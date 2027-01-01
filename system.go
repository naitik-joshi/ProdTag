package main

import (
	"ProdTag/internal/agentipc"
	"ProdTag/internal/agentmgr"
	"ProdTag/internal/core"
	"ProdTag/internal/integrations"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	goruntime "runtime"
)

func (a *App) GetAgentStatus() (agentipc.AgentStatus, error) {
	a.syncing.Wait()
	return agentmgr.Status()
}

func (a *App) StartAgent() (agentipc.AgentStatus, error)   { return agentmgr.Start() }
func (a *App) StopAgent() (agentipc.AgentStatus, error)    { return agentmgr.Stop() }
func (a *App) RestartAgent() (agentipc.AgentStatus, error) { return agentmgr.Restart() }
func (a *App) SetLaunchAtLogin(enabled bool) (agentipc.AgentStatus, error) {
	return agentmgr.SetLaunchAtLogin(enabled)
}

func (a *App) ListShells() ([]integrations.Status, error) { return integrations.ListStatuses() }

func (a *App) ConnectShell(shell string) ([]integrations.Status, error) {
	if err := integrations.Connect(shell); err != nil {
		return nil, err
	}
	return integrations.ListStatuses()
}

func (a *App) DisconnectShell(shell string) ([]integrations.Status, error) {
	if err := integrations.Disconnect(shell); err != nil {
		return nil, err
	}
	return integrations.ListStatuses()
}

func (a *App) RunDoctor() (integrations.DoctorResult, error) {
	a.syncing.Wait()
	return integrations.Doctor()
}

// RemoveFromSystem undoes everything ProdTag set up outside its own folder:
// shell profiles, the login item and the background agent. Sounds, rules and
// settings are kept.
func (a *App) RemoveFromSystem() error {
	if err := integrations.DisconnectAll(); err != nil {
		return err
	}
	if _, err := agentmgr.SetLaunchAtLogin(false); err != nil {
		return err
	}
	if _, err := agentmgr.Stop(); err != nil {
		return err
	}
	paths, err := core.GetAppDataPaths()
	if err != nil {
		return err
	}
	var failures []error
	for _, path := range []string{paths.HelperBinary, paths.AgentBinary, paths.RuntimeVersionFile} {
		if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
			failures = append(failures, err)
		}
	}
	return errors.Join(failures...)
}

// openInFileManager shows a folder, or selects a file inside its folder.
func openInFileManager(path string) error {
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	var cmd *exec.Cmd
	switch goruntime.GOOS {
	case "darwin":
		cmd = exec.Command("/usr/bin/open", path)
		if !info.IsDir() {
			cmd = exec.Command("/usr/bin/open", "-R", path)
		}
	case "windows":
		cmd = exec.Command("explorer", path)
		if !info.IsDir() {
			cmd = exec.Command("explorer", "/select,", path)
		}
	default:
		if !info.IsDir() {
			path = filepath.Dir(path)
		}
		cmd = exec.Command("xdg-open", path)
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	go func() { _ = cmd.Wait() }()
	return nil
}
