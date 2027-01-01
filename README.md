# ProdTag

Producer tags for your terminal. Tests pass, you hear a level up. The build breaks, you hear a womp womp.

![ProdTag's home screen: recent commands drawn as a waveform, successes up and failures down](docs/images/home.jpg)

- **One-click setup.** Starter sounds, rules for tests, builds and git, and your shell, all connected in one step and undone just as easily.
- **Your own sounds.** Drop in MP3, WAV, M4A, OGG or FLAC. Group them into playlists that shuffle without repeats.
- **Rules that read like sentences.** "When a build fails, play Wrong answer." Match by kind of command, text, exit code or how long it took.
- **Works with the window closed.** Global hotkeys mute, pause or stop a sound from any app.
- **Private.** ProdTag never goes online. It logs only commands that matched a rule, and keeps roughly the last 300.

![The rules page](docs/images/rules.jpg)

## Light on your machine

Measured on an Apple silicon MacBook Air:

| | |
|---|---|
| Added to each zsh command | 0.07 ms |
| Added to each command in the bash 3.2 that ships with macOS | 0.4 to 1.8 ms |
| Background agent, idle | 10 MB of memory, no measurable CPU over 45 s |
| App size, Apple silicon build | 11 MB |

Commands that no rule cares about start no process at all.

## Platforms

| | Status |
|---|---|
| macOS 12 or later, zsh and bash | Tested by hand and by automated tests, on Apple silicon |
| Windows, PowerShell 5.1 and 7 | The hook, agent and hotkeys pass automated tests on Windows. The window and sound output have not been tried by hand |
| Linux, bash and zsh | The hooks, agent and hotkeys pass automated tests on Ubuntu 24.04. The window and sound output have not been tried by hand. Hotkeys need X11, not Wayland |

FFmpeg is optional. With it, ProdTag evens out the volume of the clips you import. On Linux you also need one of `pw-play`, `paplay`, `ffplay` or `aplay`.

## Build it

You need [Go](https://go.dev/dl/) 1.24 to 1.26 (Wails 2.12 does not work with 1.27), [Node.js](https://nodejs.org) 22 or later, and the [Wails](https://wails.io/docs/gettingstarted/installation) command line tool:

```bash
go install github.com/wailsapp/wails/v2/cmd/wails@v2.12.0
```

```bash
wails build -trimpath -ldflags "-s -w"
```

The app lands in `build/bin`. On Ubuntu 24.04, install `libgtk-3-dev libwebkit2gtk-4.1-dev libx11-dev` first and add `-tags webkit2_41`.

Open the app and choose **Set up everything**. It asks before it changes anything.

## Remove it

Choose **Settings → Remove from this computer** before you delete the app. It takes ProdTag's lines out of your shell profile, removes the login item and stops the agent. Your sounds and rules stay until you delete the data folder.

## Work on it

```bash
wails dev
```

```bash
go test ./...
```

`go test` embeds `frontend/dist`, so run `npm ci && npm run build` in `frontend` once first.

- [Architecture](docs/ARCHITECTURE.md): how a command becomes a sound
- [Background agent](docs/BACKGROUND_AGENT.md)
- Shells: [zsh](docs/SHELL_INTEGRATION_MACOS_ZSH.md), [bash](docs/SHELL_INTEGRATION_BASH.md), [PowerShell](docs/SHELL_INTEGRATION_POWERSHELL.md)
- [Releasing](docs/RELEASING.md)
- [Roadmap](docs/ROADMAP.md)
