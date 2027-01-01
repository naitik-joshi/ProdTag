package main

import (
	"ProdTag/internal/agent"
	"ProdTag/internal/agentipc"
	"ProdTag/internal/agentmgr"
	"ProdTag/internal/core"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"time"

	"golang.design/x/hotkey/mainthread"
)

const usage = `Usage:
  prodtag-agent run      Run in the foreground
  prodtag-agent status   Print status as JSON
  prodtag-agent stop     Ask the running agent to quit
  prodtag-agent version`

func main() {
	command := "help"
	if len(os.Args) > 1 {
		command = os.Args[1]
	}
	switch command {
	case "run":
		mainthread.Init(run)
	case "status":
		status, err := agentmgr.Status()
		exitOn(err)
		data, err := json.MarshalIndent(status, "", "  ")
		exitOn(err)
		fmt.Println(string(data))
	case "stop":
		paths, err := core.GetAppDataPaths()
		exitOn(err)
		_, err = agentipc.Send(paths.AgentEndpoint, agentipc.NewRequest(agentipc.OpShutdown), time.Second)
		exitOn(err)
	case "version", "--version", "-v":
		fmt.Println("prodtag-agent", core.Version)
	case "help", "--help", "-h":
		fmt.Println(usage)
	default:
		fmt.Fprintf(os.Stderr, "unknown command %q\n%s\n", command, usage)
		os.Exit(2)
	}
}

// run exits non-zero on failure so launchd restarts a crashed agent, but not
// one that stopped because another copy is already running.
func run() {
	if err := agent.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "prodtag-agent:", err)
		if !errors.Is(err, agent.ErrAlreadyRunning) {
			os.Exit(1)
		}
	}
}

func exitOn(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "prodtag-agent:", err)
		os.Exit(1)
	}
}
