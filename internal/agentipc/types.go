package agentipc

import (
	"ProdTag/internal/core"
	"time"
)

const (
	ProtocolVersion = 1
	MaxMessageBytes = 64 * 1024
)

// Operations the agent understands.
const (
	OpStatus       = "status"
	OpEmit         = "emit"
	OpReload       = "reload"
	OpStopPlayback = "stop_playback"
	OpShutdown     = "shutdown"
)

type Request struct {
	Version int                `json:"version"`
	ID      string             `json:"id"`
	Op      string             `json:"op"`
	Event   core.TerminalEvent `json:"event,omitempty"`
}

type Response struct {
	Version int                   `json:"version"`
	ID      string                `json:"id"`
	OK      bool                  `json:"ok"`
	Error   string                `json:"error,omitempty"`
	Result  *core.RuleMatchResult `json:"result,omitempty"`
	Status  *AgentStatus          `json:"status,omitempty"`
}

// Agent states as seen from outside the agent process.
const (
	StateRunning      = "running"
	StateStopped      = "stopped"
	StateUnresponsive = "unresponsive"
)

type AgentStatus struct {
	Running          bool                `json:"running"`
	State            string              `json:"state"`
	PID              int                 `json:"pid"`
	Version          string              `json:"version"`
	StartedAt        string              `json:"startedAt,omitempty"`
	HotkeysSupported bool                `json:"hotkeysSupported"`
	HotkeysMessage   string              `json:"hotkeysMessage"`
	Hotkeys          []HotkeyStatus      `json:"hotkeys"`
	LaunchAtLogin    bool                `json:"launchAtLogin"`
	Installed        bool                `json:"installed"`
	Playback         core.PlaybackStatus `json:"playback"`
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
