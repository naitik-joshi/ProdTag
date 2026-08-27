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

const version = "ProdTag agent Phase 5"

func main() {
	command := "help"
	if len(os.Args) > 1 {
		command = os.Args[1]
	}
	switch command {
	case "run":
		mainthread.Init(func() {
			if err := agent.Run(); err != nil {
				if errors.Is(err, agent.ErrAlreadyRunning) {
					fmt.Fprintln(os.Stderr, err)
					return
				}
				fmt.Fprintln(os.Stderr, "prodtag-agent:", err)
			}
		})
	case "status":
		status, err := agentmgr.Status()
		if err != nil {
			fatal(err)
		}
		data, _ := json.MarshalIndent(status, "", "  ")
		fmt.Println(string(data))
	case "ping":
		paths, err := core.GetAppDataPaths()
		if err != nil {
			fatal(err)
		}
		status, err := agentipc.Ping(paths.AgentEndpoint)
		if err != nil {
			fatal(err)
		}
		fmt.Printf("agent running pid=%d\n", status.PID)
	case "stop", "reload":
		paths, err := core.GetAppDataPaths()
		if err != nil {
			fatal(err)
		}
		op := "shutdown"
		if command == "reload" {
			op = "reload"
		}
		if _, err := agentipc.Send(paths.AgentEndpoint, agentipc.NewRequest(op), time.Second); err != nil {
			fatal(err)
		}
		fmt.Println("agent " + command + " request accepted")
	case "version", "--version", "-v":
		fmt.Println(version)
	case "help", "--help", "-h":
		usage()
	default:
		fmt.Fprintf(os.Stderr, "unknown command %q\n", command)
		usage()
		os.Exit(2)
	}
}
func fatal(err error) { fmt.Fprintln(os.Stderr, err); os.Exit(1) }
func usage() {
	fmt.Println("Usage:\n  prodtag-agent run\n  prodtag-agent status\n  prodtag-agent ping\n  prodtag-agent reload\n  prodtag-agent stop\n  prodtag-agent version")
}
