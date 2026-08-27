export type PageKey = 'dashboard' | 'sounds' | 'rules' | 'hotkeys' | 'integrations' | 'settings';

export type SoundRecord = {
  id: string;
  name: string;
  originalPath: string;
  processedPath?: string | null;
  durationMs?: number | null;
  format: string;
  createdAt: string;
  status: string;
  error?: string | null;
};

export type AudioToolsStatus = {
  ffmpegAvailable: boolean;
  ffprobeAvailable: boolean;
  ffmpegPath: string;
  ffprobePath: string;
  message: string;
  error?: string | null;
};

export type PlaylistRecord = {
  id: string;
  name: string;
  soundIds: string[];
  shuffleEnabled: boolean;
  avoidImmediateRepeat: boolean;
  createdAt: string;
  updatedAt: string;
};

export type RuleRecord = {
  id: string;
  name: string;
  enabled: boolean;
  eventType: string;
  soundId?: string;
  targetType?: string;
  targetId?: string;
  matchMode?: string;
  commandPattern?: string;
  exitCode?: number | null;
  createdAt: string;
  updatedAt: string;
  playlistId?: string;
  cooldownMs?: number;
  probability?: number;
};

export type TerminalEvent = {
  eventType: string;
  command?: string;
  exitCode?: number | null;
  cwd?: string;
  timestamp: string;
  durationMs?: number | null;
};

export type RuleMatchResult = {
  matched: boolean;
  rule?: RuleRecord | null;
  sound?: SoundRecord | null;
  soundPath?: string;
  missingSound: boolean;
  targetUnavailable: boolean;
  playbackAttempted: boolean;
  playbackStarted: boolean;
  playbackError?: string;
  eventEngineEnabled: boolean;
  playbackEnabled: boolean;
  message: string;
  event: TerminalEvent;
};

export type RecentEventRecord = {
  id: string;
  event: TerminalEvent;
  matched: boolean;
  ruleId?: string;
  ruleName?: string;
  soundId?: string;
  soundName?: string;
  missingSound: boolean;
  targetUnavailable: boolean;
  playbackAttempted: boolean;
  playbackStarted: boolean;
  playbackSkipped: boolean;
  playbackSkipReason?: string;
  playbackError?: string;
  message: string;
  timestamp: string;
};

export type PlaybackStatus = {
  supported: boolean;
  platform: string;
  method: string;
  playing: boolean;
  message: string;
  volumeSupported: boolean;
  volumeMessage: string;
  alternatives: string[];
  suggestions: DependencySuggestion[];
};

export type HotkeyBinding = {
  enabled: boolean;
  modifiers: string[];
  key: string;
  display: string;
};

export type HotkeyRegistrationStatus = {
  action: string;
  display: string;
  enabled: boolean;
  registered: boolean;
  error?: string;
};

export type AgentStatus = {
  supported: boolean;
  platform: string;
  ipcSupported: boolean;
  startupSupported: boolean;
  running: boolean;
  pid: number;
  lockState: string;
  endpoint: string;
  ipcReachable: boolean;
  startedAt?: string;
  listening: boolean;
  muted: boolean;
  configUpdatedAt?: string;
  hotkeysSupported: boolean;
  hotkeysMessage: string;
  hotkeys: HotkeyRegistrationStatus[];
  launchAtLogin: boolean;
  agentInstalled: boolean;
  fallbackAvailable: boolean;
  playback: PlaybackStatus;
};

export type DependencySuggestion = {platform: string; label: string; command?: string; detail: string};

export type ShellIntegrationState = {
  installed: boolean;
  scope: string;
  lastCheck: string;
};

export type AppConfig = {
  version: number;
  listening: boolean;
  muted: boolean;
  eventEngineEnabled: boolean;
  playbackEnabled: boolean;
  playbackVolume: number;
  stopPreviousSoundOnNewEvent: boolean;
  localEventPort?: number;
  launchHelperAtStartup: boolean;
  launchAgentAtLogin: boolean;
  sounds: SoundRecord[];
  playlists: PlaylistRecord[];
  rules: RuleRecord[];
  hotkeys: {
    stopAudio: HotkeyBinding;
    toggleListening: HotkeyBinding;
    toggleMute: HotkeyBinding;
    openApp: HotkeyBinding;
  };
  integrations: {
    zsh: ShellIntegrationState;
    bash: ShellIntegrationState;
    powerShell: ShellIntegrationState;
  };
  updatedAt: string;
};

export type AppDataPaths = {
  configDir: string;
  dataDir: string;
  configFile: string;
  matcherCacheFile: string;
  originalSoundsDir: string;
  processedSoundsDir: string;
  logsDir: string;
  binDir: string;
  integrationsDir: string;
  helperBinary: string;
  zshScript: string;
  bashScript: string;
  powerShellScript: string;
  runtimeStateFile: string;
  agentBinary: string;
  agentEndpoint: string;
  agentLockFile: string;
};

export type CheckResult = {ok: boolean; label: string; detail: string; path?: string};

export type IntegrationStatus = {
  shell: string;
  displayName: string;
  supported: boolean;
  platformRelevant: boolean;
  shellExecutableFound: boolean;
  shellExecutable?: string;
  helperInstalled: boolean;
  helperExecutable: boolean;
  scriptInstalled: boolean;
  profileConfigured: boolean;
  profileState: string;
  profilePath?: string;
  helperPath: string;
  scriptPath: string;
  matcherCachePath: string;
  currentSessionCommand: string;
  disableSessionCommand: string;
  debugEnableCommand: string;
  debugDisableCommand: string;
  debugLogCommand: string;
  problems: string[];
  warnings: string[];
  checks: CheckResult[];
};

export type DoctorResult = {
  ok: boolean;
  platform: string;
  configPath: string;
  matcherCacheValid: boolean;
  ruleCount: number;
  listening: boolean;
  eventEngineEnabled: boolean;
  muted: boolean;
  playbackEnabled: boolean;
  playback: PlaybackStatus;
  integrations: IntegrationStatus[];
  agent: AgentStatus;
};

export type ConfigSnapshot = {
  config: AppConfig;
  paths: AppDataPaths;
};

export type LoadState = 'loading' | 'ready' | 'saving' | 'error';

export type PageNavItem = {
  key: PageKey;
  label: string;
  hint: string;
};

export const pages: PageNavItem[] = [
  {key: 'dashboard', label: 'Dashboard', hint: 'Status'},
  {key: 'sounds', label: 'Sounds', hint: 'Library'},
  {key: 'rules', label: 'Rules', hint: 'Events'},
  {key: 'hotkeys', label: 'Hotkeys', hint: 'Shortcuts'},
  {key: 'integrations', label: 'Integrations', hint: 'Shells'},
  {key: 'settings', label: 'Settings', hint: 'Config'},
];
