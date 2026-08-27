# ProdTag Background Agent

## Responsibilities

`prodtag-agent` is the persistent per-user runtime. It owns event matching, playlist selection state, playback, runtime listening/mute overrides, global hotkeys, and handled-event logging while the Wails window is closed.

`prodtag-helper` remains the small shell-facing command. It sends `emit` requests to the agent first. If local IPC is unavailable, it safely falls back to the existing direct config/matcher/playback/log path. The helper never repeats matching, playback, or logging after an agent response.

## Local IPC

- macOS/Linux: a user-owned Unix domain socket in ProdTag app data.
- Windows: a per-user named pipe derived from the ProdTag config path.
- Protocol: newline-delimited JSON with a 64 KiB request/response limit and short client deadlines.
- Operations: event emit, status/ping, config reload, stop playback, runtime listening/mute changes, and explicit shutdown.
- No TCP, HTTP, remote interface, or `0.0.0.0` listener is used.

The agent keeps playlist repeat state in memory. Direct helper fallback continues using `runtime-state.json`, so playlist rules remain usable without the agent.

## Lifecycle

The app can install, start, stop, and restart the agent from **Settings**. A PID lock plus the IPC endpoint prevents duplicate per-user agents and safely recovers dead stale locks. Closing the desktop window does not stop the separate agent.

Start-at-login is explicit and current-user only:

- macOS: `~/Library/LaunchAgents/com.prodtag.agent.plist`
- Windows: `HKCU\Software\Microsoft\Windows\CurrentVersion\Run`
- Linux: `$XDG_CONFIG_HOME/autostart/prodtag-agent.desktop`

Development installation builds `./cmd/prodtag-agent` into ProdTag app data. Packaged releases still need to bundle and copy the correct prebuilt agent binary.

## Global Hotkeys

Bindings are unassigned by default and require a modifier plus a letter, number, or Space. Duplicate ProdTag shortcuts are rejected. Supported actions are stop audio, toggle listening, mute/unmute, and optionally open ProdTag.

macOS may require Accessibility/Input Monitoring permission. Linux support is X11-oriented; pure Wayland sessions report hotkeys as unavailable while agent IPC, rules, and playback continue working. Windows and Linux runtime behavior still require native-machine QA.

## Development Observations

On the Phase 5 macOS development run:

- idle agent CPU: approximately `0.0%`
- idle RSS: approximately `35 MB`
- warm helper IPC event: approximately `0.01 s`
- helper direct fallback: below `0.01 s` in the final run
- first cold helper launch observed: approximately `0.49 s`

These are development observations, not formal benchmarks. Shell hooks remain asynchronous and preserve the completed command's exit status.
