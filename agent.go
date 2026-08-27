package main

import (
	"ProdTag/internal/agentipc"
	"ProdTag/internal/agentmgr"
	"ProdTag/internal/core"
)

type AgentStatus = agentipc.AgentStatus
type HotkeyStatus = agentipc.HotkeyStatus

func (a *App) GetAgentStatus() (AgentStatus, error)    { return agentmgr.Status() }
func (a *App) InstallAgent() (AgentStatus, error)      { return agentmgr.Install() }
func (a *App) StartAgent() (AgentStatus, error)        { return agentmgr.Start() }
func (a *App) StopAgent() (AgentStatus, error)         { return agentmgr.Stop() }
func (a *App) RestartAgent() (AgentStatus, error)      { return agentmgr.Restart() }
func (a *App) PingAgent() (AgentStatus, error)         { return agentmgr.Request("status", nil) }
func (a *App) ReloadAgentConfig() (AgentStatus, error) { return agentmgr.Request("reload", nil) }
func (a *App) SetAgentListening(value bool) (AgentStatus, error) {
	return agentmgr.Request("set_listening", &value)
}
func (a *App) SetAgentMuted(value bool) (AgentStatus, error) {
	return agentmgr.Request("set_muted", &value)
}
func (a *App) SetAgentLaunchAtLogin(enabled bool) (AgentStatus, error) {
	return agentmgr.SetLaunchAtLogin(enabled)
}
func (a *App) StopAgentPlayback() (AgentStatus, error) {
	status, err := agentmgr.Request("stop_playback", nil)
	if err == nil {
		return status, nil
	}
	if stopErr := core.StopPlayback(); stopErr != nil {
		return AgentStatus{}, stopErr
	}
	return agentmgr.Status()
}
func (a *App) SaveHotkeys(settings HotkeySettings) (ConfigSnapshot, error) {
	if err := core.ValidateHotkeySettings(settings); err != nil {
		return ConfigSnapshot{}, err
	}
	snapshot, err := core.LoadConfigSnapshot()
	if err != nil {
		return ConfigSnapshot{}, err
	}
	snapshot.Config.Hotkeys = settings
	return a.SaveConfig(snapshot.Config)
}
