# Background agent

`prodtag-agent` is one small process per user. It matches events, plays sounds, holds global hotkeys and writes the activity log while the window is closed.

## Lifecycle

- **Set up everything**, or Settings → Background agent, installs and starts it. Nothing is installed before you ask.
- **Start when I log in** adds a LaunchAgent on macOS, a `Run` registry value on Windows, or an autostart entry on Linux. All are per user and need no administrator rights.
- A kernel file lock keeps it to one copy. The lock disappears with the process, so a crash never blocks the next start.
- If the app opens and the login item is on but the agent is not running, the app starts it. If the agent is older than the app, the app replaces it.

## Talking to it

Newline-separated JSON over a Unix socket in the data folder, or a per-user named pipe on Windows. Messages are limited in size and have short deadlines. There is no TCP port.

```bash
"$HOME/Library/Application Support/ProdTag/bin/prodtag-agent" status
```

Other commands: `stop`, `version`, and `run`, which runs it in the foreground.

## Without it

Sounds still play, because the helper does the work itself. Hotkeys and stopping a sound do not work.

## Hotkeys

None are set by default. A hotkey needs at least one modifier key. If another app already uses the combination, the Hotkeys page says so. On Linux, hotkeys need an X11 session; Wayland does not allow them.

Waiting for a hotkey uses no CPU. macOS goes through a library. Linux and Windows talk to X11 and Win32 directly, because that library panics without a display on Linux and polls on Windows.
