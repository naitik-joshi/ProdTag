package agentipc

import (
	"ProdTag/internal/core"
	"time"
)

const (
	ProtocolVersion = 1
	MaxMessageBytes = 64 * 1024
)

type Request struct {
	Version int                `json:"version"`
	ID      string             `json:"id"`
	Op      string             `json:"op"`
	Event   core.TerminalEvent `json:"event,omitempty"`
	Value   *bool              `json:"value,omitempty"`
}

type Response struct {
	Version int                   `json:"version"`
	ID      string                `json:"id"`
	OK      bool                  `json:"ok"`
	Error   string                `json:"error,omitempty"`
	Result  *core.RuleMatchResult `json:"result,omitempty"`
	Status  *AgentStatus          `json:"status,omitempty"`
}

type AgentStatus struct {
	Supported         bool                `json:"supported"`
	Platform          string              `json:"platform"`
	IPCSupported      bool                `json:"ipcSupported"`
	StartupSupported  bool                `json:"startupSupported"`
	Running           bool                `json:"running"`
	PID               int                 `json:"pid"`
	LockState         string              `json:"lockState"`
	Endpoint          string              `json:"endpoint"`
	IPCReachable      bool                `json:"ipcReachable"`
	StartedAt         string              `json:"startedAt,omitempty"`
	Listening         bool                `json:"listening"`
	Muted             bool                `json:"muted"`
	ConfigUpdatedAt   string              `json:"configUpdatedAt,omitempty"`
	HotkeysSupported  bool                `json:"hotkeysSupported"`
	HotkeysMessage    string              `json:"hotkeysMessage"`
	Hotkeys           []HotkeyStatus      `json:"hotkeys"`
	LaunchAtLogin     bool                `json:"launchAtLogin"`
	AgentInstalled    bool                `json:"agentInstalled"`
	FallbackAvailable bool                `json:"fallbackAvailable"`
	Playback          core.PlaybackStatus `json:"playback"`
}

type HotkeyStatus struct {
	Action     string `json:"action"`
	Display    string `json:"display"`
	Enabled    bool   `json:"enabled"`
	Registered bool   `json:"registered"`
	Error      string `json:"error,omitempty"`
}

func NewRequest(op string) Request {
	return Request{Version: ProtocolVersion, ID: time.Now().UTC().Format("20060102T150405.000000000"), Op: op}
}
