export namespace agentipc {
	
	export class HotkeyStatus {
	    action: string;
	    display: string;
	    enabled: boolean;
	    registered: boolean;
	    error?: string;
	
	    static createFrom(source: any = {}) {
	        return new HotkeyStatus(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.action = source["action"];
	        this.display = source["display"];
	        this.enabled = source["enabled"];
	        this.registered = source["registered"];
	        this.error = source["error"];
	    }
	}
	export class AgentStatus {
	    running: boolean;
	    state: string;
	    pid: number;
	    version: string;
	    startedAt?: string;
	    hotkeysSupported: boolean;
	    hotkeysMessage: string;
	    hotkeys: HotkeyStatus[];
	    launchAtLogin: boolean;
	    installed: boolean;
	    playback: core.PlaybackStatus;
	
	    static createFrom(source: any = {}) {
	        return new AgentStatus(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.running = source["running"];
	        this.state = source["state"];
	        this.pid = source["pid"];
	        this.version = source["version"];
	        this.startedAt = source["startedAt"];
	        this.hotkeysSupported = source["hotkeysSupported"];
	        this.hotkeysMessage = source["hotkeysMessage"];
	        this.hotkeys = this.convertValues(source["hotkeys"], HotkeyStatus);
	        this.launchAtLogin = source["launchAtLogin"];
	        this.installed = source["installed"];
	        this.playback = this.convertValues(source["playback"], core.PlaybackStatus);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}

}

export namespace core {
	
	export class HotkeyBinding {
	    enabled: boolean;
	    modifiers: string[];
	    key: string;
	    display: string;
	
	    static createFrom(source: any = {}) {
	        return new HotkeyBinding(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.enabled = source["enabled"];
	        this.modifiers = source["modifiers"];
	        this.key = source["key"];
	        this.display = source["display"];
	    }
	}
	export class HotkeySettings {
	    stopAudio: HotkeyBinding;
	    toggleListening: HotkeyBinding;
	    toggleMute: HotkeyBinding;
	    openApp: HotkeyBinding;
	
	    static createFrom(source: any = {}) {
	        return new HotkeySettings(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.stopAudio = this.convertValues(source["stopAudio"], HotkeyBinding);
	        this.toggleListening = this.convertValues(source["toggleListening"], HotkeyBinding);
	        this.toggleMute = this.convertValues(source["toggleMute"], HotkeyBinding);
	        this.openApp = this.convertValues(source["openApp"], HotkeyBinding);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class RuleRecord {
	    id: string;
	    name: string;
	    enabled: boolean;
	    eventType: string;
	    soundId: string;
	    targetType: string;
	    targetId: string;
	    matchMode?: string;
	    commandPattern?: string;
	    exitCode?: number;
	    minDurationMs?: number;
	    cooldownMs?: number;
	    probability?: number;
	    createdAt: string;
	    updatedAt: string;
	
	    static createFrom(source: any = {}) {
	        return new RuleRecord(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.enabled = source["enabled"];
	        this.eventType = source["eventType"];
	        this.soundId = source["soundId"];
	        this.targetType = source["targetType"];
	        this.targetId = source["targetId"];
	        this.matchMode = source["matchMode"];
	        this.commandPattern = source["commandPattern"];
	        this.exitCode = source["exitCode"];
	        this.minDurationMs = source["minDurationMs"];
	        this.cooldownMs = source["cooldownMs"];
	        this.probability = source["probability"];
	        this.createdAt = source["createdAt"];
	        this.updatedAt = source["updatedAt"];
	    }
	}
	export class PlaylistRecord {
	    id: string;
	    name: string;
	    soundIds: string[];
	    shuffleEnabled: boolean;
	    avoidImmediateRepeat: boolean;
	    createdAt: string;
	    updatedAt: string;
	
	    static createFrom(source: any = {}) {
	        return new PlaylistRecord(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.soundIds = source["soundIds"];
	        this.shuffleEnabled = source["shuffleEnabled"];
	        this.avoidImmediateRepeat = source["avoidImmediateRepeat"];
	        this.createdAt = source["createdAt"];
	        this.updatedAt = source["updatedAt"];
	    }
	}
	export class SoundRecord {
	    id: string;
	    name: string;
	    originalPath: string;
	    processedPath?: string;
	    durationMs?: number;
	    format: string;
	    createdAt: string;
	    status: string;
	    error?: string;
	
	    static createFrom(source: any = {}) {
	        return new SoundRecord(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.originalPath = source["originalPath"];
	        this.processedPath = source["processedPath"];
	        this.durationMs = source["durationMs"];
	        this.format = source["format"];
	        this.createdAt = source["createdAt"];
	        this.status = source["status"];
	        this.error = source["error"];
	    }
	}
	export class AppConfig {
	    version: number;
	    listening: boolean;
	    muted: boolean;
	    playbackVolume: number;
	    stopPreviousSoundOnNewEvent: boolean;
	    autoLevel: boolean;
	    launchAgentAtLogin: boolean;
	    setupDismissed: boolean;
	    sounds: SoundRecord[];
	    playlists: PlaylistRecord[];
	    rules: RuleRecord[];
	    hotkeys: HotkeySettings;
	    updatedAt: string;
	
	    static createFrom(source: any = {}) {
	        return new AppConfig(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.version = source["version"];
	        this.listening = source["listening"];
	        this.muted = source["muted"];
	        this.playbackVolume = source["playbackVolume"];
	        this.stopPreviousSoundOnNewEvent = source["stopPreviousSoundOnNewEvent"];
	        this.autoLevel = source["autoLevel"];
	        this.launchAgentAtLogin = source["launchAgentAtLogin"];
	        this.setupDismissed = source["setupDismissed"];
	        this.sounds = this.convertValues(source["sounds"], SoundRecord);
	        this.playlists = this.convertValues(source["playlists"], PlaylistRecord);
	        this.rules = this.convertValues(source["rules"], RuleRecord);
	        this.hotkeys = this.convertValues(source["hotkeys"], HotkeySettings);
	        this.updatedAt = source["updatedAt"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class AppDataPaths {
	    configDir: string;
	    dataDir: string;
	    configFile: string;
	    shellFilterFile: string;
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
	    runtimeVersionFile: string;
	    appLocationFile: string;
	    agentBinary: string;
	    agentEndpoint: string;
	    agentLockFile: string;
	
	    static createFrom(source: any = {}) {
	        return new AppDataPaths(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.configDir = source["configDir"];
	        this.dataDir = source["dataDir"];
	        this.configFile = source["configFile"];
	        this.shellFilterFile = source["shellFilterFile"];
	        this.originalSoundsDir = source["originalSoundsDir"];
	        this.processedSoundsDir = source["processedSoundsDir"];
	        this.logsDir = source["logsDir"];
	        this.binDir = source["binDir"];
	        this.integrationsDir = source["integrationsDir"];
	        this.helperBinary = source["helperBinary"];
	        this.zshScript = source["zshScript"];
	        this.bashScript = source["bashScript"];
	        this.powerShellScript = source["powerShellScript"];
	        this.runtimeStateFile = source["runtimeStateFile"];
	        this.runtimeVersionFile = source["runtimeVersionFile"];
	        this.appLocationFile = source["appLocationFile"];
	        this.agentBinary = source["agentBinary"];
	        this.agentEndpoint = source["agentEndpoint"];
	        this.agentLockFile = source["agentLockFile"];
	    }
	}
	export class ConfigSnapshot {
	    config: AppConfig;
	    paths: AppDataPaths;
	
	    static createFrom(source: any = {}) {
	        return new ConfigSnapshot(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.config = this.convertValues(source["config"], AppConfig);
	        this.paths = this.convertValues(source["paths"], AppDataPaths);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class DependencySuggestion {
	    platform: string;
	    label: string;
	    command?: string;
	    detail: string;
	
	    static createFrom(source: any = {}) {
	        return new DependencySuggestion(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.platform = source["platform"];
	        this.label = source["label"];
	        this.command = source["command"];
	        this.detail = source["detail"];
	    }
	}
	
	
	export class PlaybackStatus {
	    supported: boolean;
	    platform: string;
	    method: string;
	    playing: boolean;
	    message: string;
	    alternatives: string[];
	    suggestions: DependencySuggestion[];
	    volumeSupported: boolean;
	    volumeMessage: string;
	
	    static createFrom(source: any = {}) {
	        return new PlaybackStatus(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.supported = source["supported"];
	        this.platform = source["platform"];
	        this.method = source["method"];
	        this.playing = source["playing"];
	        this.message = source["message"];
	        this.alternatives = source["alternatives"];
	        this.suggestions = this.convertValues(source["suggestions"], DependencySuggestion);
	        this.volumeSupported = source["volumeSupported"];
	        this.volumeMessage = source["volumeMessage"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	export class TerminalEvent {
	    eventType: string;
	    command?: string;
	    expanded?: string;
	    exitCode?: number;
	    cwd?: string;
	    timestamp: string;
	    durationMs?: number;
	
	    static createFrom(source: any = {}) {
	        return new TerminalEvent(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.eventType = source["eventType"];
	        this.command = source["command"];
	        this.expanded = source["expanded"];
	        this.exitCode = source["exitCode"];
	        this.cwd = source["cwd"];
	        this.timestamp = source["timestamp"];
	        this.durationMs = source["durationMs"];
	    }
	}
	export class RecentEventRecord {
	    id: string;
	    event: TerminalEvent;
	    matched: boolean;
	    ruleId?: string;
	    ruleName?: string;
	    soundId?: string;
	    soundName?: string;
	    targetUnavailable: boolean;
	    playbackStarted: boolean;
	    playbackError?: string;
	    message: string;
	    timestamp: string;
	
	    static createFrom(source: any = {}) {
	        return new RecentEventRecord(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.event = this.convertValues(source["event"], TerminalEvent);
	        this.matched = source["matched"];
	        this.ruleId = source["ruleId"];
	        this.ruleName = source["ruleName"];
	        this.soundId = source["soundId"];
	        this.soundName = source["soundName"];
	        this.targetUnavailable = source["targetUnavailable"];
	        this.playbackStarted = source["playbackStarted"];
	        this.playbackError = source["playbackError"];
	        this.message = source["message"];
	        this.timestamp = source["timestamp"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class RuleMatchResult {
	    matched: boolean;
	    rule?: RuleRecord;
	    sound?: SoundRecord;
	    soundPath?: string;
	    missingSound: boolean;
	    targetUnavailable: boolean;
	    playbackAttempted: boolean;
	    playbackStarted: boolean;
	    playbackError?: string;
	    message: string;
	    event: TerminalEvent;
	
	    static createFrom(source: any = {}) {
	        return new RuleMatchResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.matched = source["matched"];
	        this.rule = this.convertValues(source["rule"], RuleRecord);
	        this.sound = this.convertValues(source["sound"], SoundRecord);
	        this.soundPath = source["soundPath"];
	        this.missingSound = source["missingSound"];
	        this.targetUnavailable = source["targetUnavailable"];
	        this.playbackAttempted = source["playbackAttempted"];
	        this.playbackStarted = source["playbackStarted"];
	        this.playbackError = source["playbackError"];
	        this.message = source["message"];
	        this.event = this.convertValues(source["event"], TerminalEvent);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	

}

export namespace integrations {
	
	export class Check {
	    id: string;
	    level: string;
	    title: string;
	    detail: string;
	    fix: string;
	
	    static createFrom(source: any = {}) {
	        return new Check(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.level = source["level"];
	        this.title = source["title"];
	        this.detail = source["detail"];
	        this.fix = source["fix"];
	    }
	}
	export class DoctorResult {
	    ok: boolean;
	    checks: Check[];
	
	    static createFrom(source: any = {}) {
	        return new DoctorResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.checks = this.convertValues(source["checks"], Check);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class Status {
	    shell: string;
	    displayName: string;
	    available: boolean;
	    default: boolean;
	    connected: boolean;
	    profileState: string;
	    profilePath: string;
	    problem: string;
	    activateCommand: string;
	    pauseCommand: string;
	    debugCommand: string;
	    debugLogCommand: string;
	
	    static createFrom(source: any = {}) {
	        return new Status(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.shell = source["shell"];
	        this.displayName = source["displayName"];
	        this.available = source["available"];
	        this.default = source["default"];
	        this.connected = source["connected"];
	        this.profileState = source["profileState"];
	        this.profilePath = source["profilePath"];
	        this.problem = source["problem"];
	        this.activateCommand = source["activateCommand"];
	        this.pauseCommand = source["pauseCommand"];
	        this.debugCommand = source["debugCommand"];
	        this.debugLogCommand = source["debugLogCommand"];
	    }
	}

}

export namespace main {
	
	export class AppInfo {
	    version: string;
	    platform: string;
	    home: string;
	
	    static createFrom(source: any = {}) {
	        return new AppInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.version = source["version"];
	        this.platform = source["platform"];
	        this.home = source["home"];
	    }
	}
	export class AudioTools {
	    canLevel: boolean;
	    installCommand: string;
	
	    static createFrom(source: any = {}) {
	        return new AudioTools(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.canLevel = source["canLevel"];
	        this.installCommand = source["installCommand"];
	    }
	}
	export class ImportFailure {
	    file: string;
	    reason: string;
	
	    static createFrom(source: any = {}) {
	        return new ImportFailure(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.file = source["file"];
	        this.reason = source["reason"];
	    }
	}
	export class ImportResult {
	    snapshot: core.ConfigSnapshot;
	    imported: string[];
	    failures: ImportFailure[];
	
	    static createFrom(source: any = {}) {
	        return new ImportResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.snapshot = this.convertValues(source["snapshot"], core.ConfigSnapshot);
	        this.imported = source["imported"];
	        this.failures = this.convertValues(source["failures"], ImportFailure);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class PlaylistRequest {
	    id: string;
	    name: string;
	    soundIds: string[];
	    shuffleEnabled: boolean;
	    avoidImmediateRepeat: boolean;
	
	    static createFrom(source: any = {}) {
	        return new PlaylistRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.soundIds = source["soundIds"];
	        this.shuffleEnabled = source["shuffleEnabled"];
	        this.avoidImmediateRepeat = source["avoidImmediateRepeat"];
	    }
	}
	export class RuleRequest {
	    id: string;
	    name: string;
	    enabled: boolean;
	    eventType: string;
	    targetType: string;
	    targetId: string;
	    matchMode: string;
	    commandPattern: string;
	    exitCode?: number;
	    minDurationMs: number;
	    cooldownMs: number;
	    probability: number;
	
	    static createFrom(source: any = {}) {
	        return new RuleRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.enabled = source["enabled"];
	        this.eventType = source["eventType"];
	        this.targetType = source["targetType"];
	        this.targetId = source["targetId"];
	        this.matchMode = source["matchMode"];
	        this.commandPattern = source["commandPattern"];
	        this.exitCode = source["exitCode"];
	        this.minDurationMs = source["minDurationMs"];
	        this.cooldownMs = source["cooldownMs"];
	        this.probability = source["probability"];
	    }
	}
	export class SettingsPatch {
	    listening?: boolean;
	    muted?: boolean;
	    playbackVolume?: number;
	    stopPreviousSoundOnNewEvent?: boolean;
	    autoLevel?: boolean;
	    setupDismissed?: boolean;
	
	    static createFrom(source: any = {}) {
	        return new SettingsPatch(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.listening = source["listening"];
	        this.muted = source["muted"];
	        this.playbackVolume = source["playbackVolume"];
	        this.stopPreviousSoundOnNewEvent = source["stopPreviousSoundOnNewEvent"];
	        this.autoLevel = source["autoLevel"];
	        this.setupDismissed = source["setupDismissed"];
	    }
	}
	export class SoundPreview {
	    soundId: string;
	    name: string;
	    url: string;
	
	    static createFrom(source: any = {}) {
	        return new SoundPreview(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.soundId = source["soundId"];
	        this.name = source["name"];
	        this.url = source["url"];
	    }
	}

}

