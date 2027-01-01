# Architecture

ProdTag plays a short sound when a terminal command finishes. It has to do that without slowing the terminal, and without the window open.

```text
 your shell ── prodtag.zsh / .bash / .ps1
     │   reads shell-filter.txt with builtins only
     │   no rule could match  →  stop here, no process started
     ▼
 prodtag-helper ── short-lived, started in the background
     │   socket or named pipe
     ▼
 prodtag-agent ── matches the rule, picks the sound, plays it, logs it
     ▲
     │   config.json
 ProdTag app ── sounds, playlists, rules, hotkeys, setup
```

If the agent is not running, the helper does the agent's job itself, so sounds still play. Hotkeys and "stop" need the agent. The helper falls back only when the agent never received the event, so a sound cannot play twice.

## Parts

| Path | What it does |
|---|---|
| `main.go`, `app.go`, `sounds.go`, `audio.go`, `system.go` and others in the root | The Wails app: what the window can ask for |
| `frontend/src` | The window: React, Tailwind, one file per page |
| `internal/core` | Config, matching, command classification, playback, activity log, file locks |
| `internal/agent`, `internal/agentipc`, `internal/agentmgr` | The agent, how to talk to it, and how to install, start and stop it |
| `internal/hotkeys` | Global hotkeys |
| `internal/integrations` | Editing shell profiles, and the checks behind "doctor" |
| `internal/runtimefiles`, `internal/bundle`, `tools/bundle` | Packing the agent and helper into the app and installing them |
| `internal/starter` | Starter sounds (generated, not recorded) and rules |
| `scripts` | The shell hooks, and tests that run them in real shells |

## The shell filter

Most commands match no rule, so most commands must cost nothing. Whenever the config is saved, ProdTag writes `shell-filter.txt`: one line per thing worth reporting, with an outcome (`ok`, `fail` or an exit code), a minimum duration and a piece of text the command must contain. The hooks read it with shell builtins.

The filter is deliberately loose. A hit only means "ask the helper". The Go matcher makes the decision, and it is the only place that does. Pausing ProdTag empties the filter.

## Matching

`internal/core/classify.go` works out what a command line does: `cd api && npm test` is a test run, `sudo make build` is a build. `internal/core/matcher.go` then scores every enabled rule, and the most specific one wins. Commands stopped with Ctrl+C count as neither success nor failure.

## Files

| | macOS | Linux | Windows |
|---|---|---|---|
| Config and filter | `~/Library/Application Support/ProdTag` | `~/.config/prodtag` | `%AppData%\ProdTag` |
| Sounds, log, programs | the same folder | `~/.local/share/prodtag` | the same folder |

- `config.json` has a version number. Older versions are upgraded when read. Writes are atomic and locked, because the app and the agent both write it.
- `sounds/originals` holds imports untouched. `sounds/processed` holds volume-levelled copies.
- `logs/handled-events.jsonl` holds commands that matched a rule, trimmed to the newest 300 each time it reaches 400. The folders and the file are readable only by you.

## Packaging

The app carries the agent and helper inside itself, compressed. A Wails pre-build hook runs `tools/bundle` to build them for the target platform. On setup they are copied to the data folder, so the shell and login item keep working if the app moves. When a newer app opens, it replaces them and restarts the agent.

## Choices worth knowing

- **No Git hooks.** `git commit` and `git push` are ordinary commands to the shell. Git actions from an editor's buttons are not seen.
- **No network.** The agent listens on a Unix socket, or a named pipe on Windows. There is no port.
- **Players are the system's own** (`afplay`, `pw-play`, `paplay`, PowerShell's MediaPlayer), so the agent carries no audio engine and idles at about 10 MB.
