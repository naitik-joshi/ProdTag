# ProdTag Phased Roadmap

This roadmap is intentionally short. The goal is to build a usable v1 quickly, not accidentally start a six-month startup.

## Left before a public 1.0

As of 1 January 2027 the code for 1.0 is complete. It is verified by hand on macOS (Apple silicon), and the shell hooks, agent and hotkeys pass automated tests on macOS, Windows and Ubuntu. What is left needs other machines or accounts:

- [x] Run CI for the first time and fix what Windows and Linux turn up.
- [ ] Try the app by hand on Windows: the window, sound output, login item after a restart, installer.
- [ ] Try the app by hand on Linux: the window, sound output, autostart after a restart.
- [ ] Sign and notarize the Mac app. This needs an Apple Developer account. Without it, macOS warns people who download the app.
- [ ] Choose a license.

The phases below are the original plan, kept as a record.

## Phase 1 — Skeleton App

Status: Complete.

Goal: Get the app opening and the basic project structure ready.

Tasks:

- [x] Create Wails v2 app with React + Tailwind.
- [x] Add base layout and navigation.
- [x] Create pages: Dashboard, Sounds, Rules, Hotkeys, Integrations, Settings.
- [x] Add Go services for config read/write.
- [x] Define app data directory structure.
- [x] Add initial `config.json` creation.

Done when:

- [x] The desktop app opens.
- [x] Navigation works.
- [x] Config can be loaded and saved.

Notes:

- Phase 1.1 added a component/page split, basic design tokens, clearer Settings copy, loading state, and path row polish.
- Phase 1.2 modernized frontend tooling to Vite 8, Tailwind 4 through `@tailwindcss/vite`, React Vite plugin 5, and TypeScript 6.
- Phase 1.2 removed obsolete Tailwind 3/PostCSS config files after the Tailwind 4 build passed.
- Manual `wails build` passed after Phase 1.2 and produced `build/bin/ProdTag.app`; the earlier Codex-side macOS packaging warning is considered resolved for now.
- Dev servers should be stopped after Codex verification so the user can run them manually.

## Phase 2 — Sound Library

Status: Phase 2.6 complete except playlists/groups.

Goal: Let users import, preview, and manage sounds.

Tasks:

- [x] Add drag-and-drop sound import.
- [x] Store original files in app data.
- [x] Use FFmpeg to normalize and convert imported audio to internal WAV.
- [x] Show import progress steps in the UI.
- [x] Add sound list with name, duration, format, and preview button.
- [x] Add delete/rename sound.
- [x] Add playlists/groups.

Done when:

- [x] User can import a sound, see progress, preview it, and assign it to a group.

Notes:

- Phase 2 MVP intentionally keeps `processedPath` and `durationMs` empty until FFmpeg probing/normalization.
- Library preview uses UI-side audio from a backend data URL; event playback is owned by the agent when it is running.
- Playlist/group assignment was completed in Phase 4.5.
- Phase 2.1 enabled Wails file drop, added active drop feedback, custom delete confirmation, single/bulk delete, and toast/status feedback.
- Phase 2.5 added FFmpeg/ffprobe detection, duration probing, manual per-sound normalization, Normalize all, processed WAV output, processed-file preview preference, and processed-file cleanup on delete.
- Phase 2.5 kept normalization manual so missing FFmpeg does not block import, preview, rename, or delete.
- Phase 2.5 moved secondary row actions behind an ellipsis menu to keep sound cards calm as actions grow.
- Phase 2.6 added Lucide icons, icon-aware buttons, accessible icon buttons, reusable spinner/progress components, clearer audio-tool status rows, and more stable sound-card action states.
- Phase 2.6 intentionally deferred one-click FFmpeg/dependency installation to a later setup/integrations phase.

## Phase 3 — Rules MVP

Status: Complete.

Goal: Let users attach sounds to command outcomes.

Tasks:

- [x] Create rules model with name, enabled state, event type, sound assignment, optional command matching fields, and timestamps.
- [x] Add MVP event types for command, Git, test, and build success/failure outcomes.
- [x] Add rule create, edit, enable/disable, delete, and test-sound UI.
- [x] Show missing sound state when a referenced sound is deleted.
- [x] Add backend rule CRUD methods and config persistence tests.
- [x] Add internal rule matcher and in-app event simulator.
- [x] Generate lightweight matcher cache for shell integrations.

Done when:

- [x] User can create a rule like `npm test` success/fail and test the assigned sound in the UI.

Notes:

- Rules are definitions only in Phase 3; real terminal detection, helper playback, shell hooks, and daemon behavior are intentionally deferred.
- Phase 4.5 expanded Phase 3 rules from a single sound to explicit sound or playlist targets.
- Phase 3.1 matcher priority is deterministic: enabled rules matching the event type are considered, exact/regex and command-specific rules outrank broad any rules, exit-code-specific rules get a small priority bump, and equal priority keeps first-created/config order.
- Phase 3.1 recent simulated events are in memory only; persistent logging belongs to the helper/integration phase.

## Phase 4 — Helper + Shell Integration

Status: Phase 4.5 audio/rule domain completion implemented; real Windows/Linux runtime QA and packaged assets remain.

Goal: Make rules react to real terminal commands without requiring the UI to stay open.

Tasks:

- [x] Create `prodtag-helper` Go process.
- [x] Add CLI command for sending events to helper.
- [x] Implement async backend playback from matched local sound files on macOS through `afplay`.
- [x] Add local event handling API that evaluates events, starts backend playback, and records recent handled events.
- [x] Add listening/muted/playback config handling for the backend event path.
- [x] Add stop-current-audio backend/UI action.
- [x] Add shell-ready Dashboard readiness display.
- [x] Clean up Rules information architecture before shell integration.
- [x] Reorganize Integrations so shell setup is primary and diagnostics are secondary.
- [x] Clarify runtime settings for listening, rule engine, muted audio, and backend playback.
- [x] Add persistent handled-event JSONL log for helper/CLI events.
- [x] Add manual macOS zsh integration script.
- [x] Add manual macOS zsh setup documentation.
- [x] Add helper status display in Dashboard.
- [x] Add zsh integration first.
- [x] Add bash integration.
- [x] Add PowerShell integration.
- [x] Generate lightweight matcher cache for shell integrations.
- [x] Add install/uninstall buttons in Integrations page.
- [x] Add doctor checks for installed shell integrations.
- [x] Add playlists that reference existing sounds, with shuffle and immediate-repeat avoidance.
- [x] Migrate rules from direct `soundId` assignment to sound/playlist targets without breaking legacy configs.
- [x] Resolve playlist targets in the shared matcher/helper path using lightweight cross-process runtime state.
- [x] Add app-only playback volume with backend capability reporting.
- [x] Add compact playlist management and target selection UI.

Done when:

- [x] Running a matching command in zsh, bash, or PowerShell can trigger the assigned rule sound through the helper.

Notes:

- Phase 4.0 adds the local app backend path only: `HandleTerminalEvent` evaluates a terminal event, selects the matched sound, starts backend playback when enabled, and records an in-memory recent event entry.
- Phase 4.0 initially supported macOS through `afplay`; Phase 4.4 added Windows/Linux playback selection.
- Phase 4.1 addressed the UX audit: Rules now keeps management primary with simulator/logs secondary, New/Edit opens in a modal, Integrations is setup-first, Settings groups runtime controls, Dashboard shows readiness, and paths are compacted.
- Phase 4.2 added a CLI/helper-first macOS zsh MVP. The helper is built manually with `go build -tags prodtaghelper -o build/bin/prodtag-helper .`, and `scripts/prodtag.zsh` is sourced manually for the current shell session.
- The zsh script captures command text, exit code, cwd, and duration, infers MVP event types, and calls `prodtag-helper emit` in the background.
- Phase 4.3 made helper invocation silent, added debug logging and matcher-cache prefiltering, capped event logs, and added explicit safe zsh install/uninstall plus structured doctor UI.
- Persistent installation uses stable app-data paths and an idempotent backed-up `.zshrc` marker block. Current terminals still require the copyable source command.
- Phase 4.3 retained the tagged root helper build; Phase 4.4 replaced it with a normal shared-core CLI entrypoint. Release packaging must still bundle helper/script assets instead of building from a source checkout.
- Local HTTP intake, package-manager execution, login startup, and daemon/tray behavior remain deferred.
- Phase 4.4 moved shared runtime behavior into importable internal packages and replaced the custom build-tag helper with `go build -o build/bin/prodtag-helper ./cmd/prodtag-helper`.
- Backend playback now selects `afplay` on macOS, PowerShell SoundPlayer on Windows, and `paplay`, `aplay`, or `ffplay` on Linux, with structured alternatives and install guidance.
- Bash and PowerShell integrations now share cache semantics and safe explicit profile install/uninstall behavior with zsh. Real Windows/Linux runtime QA remains required.
- Event logs use portable lock-file coordination and retain 500 complete records; malformed partial lines are ignored on read.
- Phase 4.5 completes playlist-based audio rotation before background lifecycle work. Playlist references are cleaned when sounds are deleted, while deleted/empty targets remain visible and safely unavailable to rules.
- Config version 3 migrates legacy sound rules to `targetType: sound` and `targetId` while preserving IDs, match settings, and timestamps.
- Playlist selection state lives in app-data `runtime-state.json`, not the main config, so concurrent helper runs can avoid immediate repeats across processes.
- ProdTag volume is supported by macOS `afplay` and Linux `paplay`/`ffplay`; Linux `aplay` and Windows PowerShell SoundPlayer use system volume and report the limitation through playback status.
- A dynamic `All ready sounds` target is deferred; implementing it later should use a reserved dynamic target rather than persisted duplicate sound IDs.
- Future UI backlog: first-run setup wizard, simpler Dashboard after onboarding, compact/collapsible rule cards, and a final cross-page consistency pass.

## Phase 5 — Background Agent, Hotkeys, and Startup

Status: Implemented; macOS runtime smoke-tested, with Windows/Linux native QA remaining.

Goal: Keep matching, playback, and runtime controls active while the desktop UI is closed.

Tasks:

- [x] Add a single-instance background agent executable.
- [x] Add local Unix-socket and Windows named-pipe IPC.
- [x] Make helper emit IPC-first with safe direct fallback.
- [x] Reload agent config after app saves and external file changes.
- [x] Keep playlist selection and playback state in the agent when running.
- [x] Add global hotkey configuration, registration state, and recorder UI.
- [x] Add current-user launch-at-login installation for macOS, Windows, and Linux.
- [x] Add structured agent lifecycle/status Wails APIs and doctor checks.
- [x] Add Settings lifecycle controls and a compact Dashboard state.

Done when:

- [x] Shell events continue through the agent while the Wails UI is closed, with helper fallback when the agent is unavailable.

Notes:

- macOS/Linux use a user-owned Unix socket; Windows uses a per-user named pipe. No HTTP or remote listener is added.
- Config and matcher-cache version 4 stores agent startup and structured hotkey preferences; every supported shell prefilter uses the same cache version.
- Hotkeys are unassigned by default. macOS may require Accessibility/Input Monitoring; pure Wayland sessions report global hotkeys unavailable without disabling the agent.
- Development installation builds the agent from the checkout. Release packaging must bundle platform-specific agent binaries.
- Native Windows/Linux playback, startup, IPC, and hotkey behavior still require real-machine QA.
- macOS computer-use validation covered agent start/restart/stop, shortcut-recorder cancel, doctor feedback, Dashboard state, and a helper event while the Wails window was closed.

## Phase 6 — Onboarding and Release Preparation

Goal: Make ProdTag understandable and installable without development knowledge.

Tasks:

- [x] Add first-run setup and permission guidance.
- [x] Add built-in rule presets for common Git, test, and build commands.
- [x] Bundle helper, agent, and shell assets in packaged releases.
- [x] Add final Dashboard and cross-page consistency pass.
- [ ] Complete Windows and Linux runtime QA.
- [ ] Add release installer/signing/notarization work where applicable.

Done when:

- [ ] A new user can install, configure, and verify ProdTag without a source checkout.

## Phase 7 — Packaging and Polish

Goal: Prepare v1 for friends/open-source release.

Tasks:

- [x] Add app icons and basic branding.
- [x] Add empty-state UI and helpful tooltips.
- [x] Add error handling for missing FFmpeg/helper/shell issues.
- [ ] Add guided dependency setup or one-click install flow for external tools like FFmpeg.
- [x] Add README with install/use instructions.
- [x] Add GitHub release build workflow if possible.
- [ ] Build/test on macOS, Windows, and Linux.

Done when:

- [ ] A friend can install the app, import sounds, add a rule, and get a sound after a command succeeds or fails.

## Keep Out of v1

Do not build these unless the core app is already working:

- Sound marketplace
- Cloud accounts/sync
- Built-in AI audio generation
- Git GUI integration
- AI agent completion detection
- Advanced per-repo profiles
- Analytics dashboard
