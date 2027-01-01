import {createContext, ReactNode, useCallback, useContext, useEffect, useMemo, useRef, useState} from 'react';
import {EventsOn} from '../../wailsjs/runtime/runtime';
import {
  GetAgentStatus, GetAppInfo, GetAudioTools, GetPreview, ImportSounds, LevelSound, ListActivity, ListShells, LoadConfig, RunDoctor, UpdateSettings,
} from '../../wailsjs/go/main/App';
import {agentipc, core, integrations, main} from '../../wailsjs/go/models';
import {errorText, plural} from './format';

export type Page = 'home' | 'sounds' | 'rules' | 'terminals' | 'hotkeys' | 'settings';
export type Toast = {id: number; tone: 'good' | 'bad'; text: string; action?: {label: string; run: () => void}};
type PreviewKind = 'sound' | 'playlist' | 'rule';

type Store = {
  info: main.AppInfo;
  config: core.AppConfig;
  paths: core.AppDataPaths;
  tools: main.AudioTools;
  agent: agentipc.AgentStatus;
  shells: integrations.Status[];
  checks: integrations.Check[];
  activity: core.RecentEventRecord[];
  page: Page;
  go: (page: Page) => void;
  /** Runs work, reports a failure as a toast, and returns null if it failed. */
  attempt: <T>(work: Promise<T>, done?: string) => Promise<T | null>;
  /** Like attempt, for calls that return the new configuration. */
  save: (work: Promise<core.ConfigSnapshot>, done?: string) => Promise<core.ConfigSnapshot | null>;
  settings: (patch: Partial<main.SettingsPatch>) => Promise<core.ConfigSnapshot | null>;
  refreshSystem: () => Promise<void>;
  setActivity: (records: core.RecentEventRecord[]) => void;
  toasts: Toast[];
  toast: (tone: Toast['tone'], text: string, action?: Toast['action']) => void;
  dismissToast: (id: number) => void;
  playing: string;
  preview: (kind: PreviewKind, id: string) => void;
  stopPreview: () => void;
  importing: string;
  importFiles: (paths: string[]) => Promise<void>;
};

const AppContext = createContext<Store | null>(null);

export function useApp(): Store {
  const store = useContext(AppContext);
  if (!store) throw new Error('useApp needs AppProvider');
  return store;
}

type Loaded = Pick<Store, 'info' | 'config' | 'paths' | 'tools' | 'agent' | 'shells' | 'checks' | 'activity'>;

const loadSystem = async () => {
  const [agent, shells, doctor] = await Promise.all([GetAgentStatus(), ListShells(), RunDoctor()]);
  return {agent, shells, checks: doctor.checks};
};

export function AppProvider({children, fallback}: {children: ReactNode; fallback: (problem: string, retry: () => void) => ReactNode}) {
  const [data, setData] = useState<Loaded | null>(null);
  const [problem, setProblem] = useState('');
  const [page, setPage] = useState<Page>('home');
  const [toasts, setToasts] = useState<Toast[]>([]);
  const [playing, setPlaying] = useState('');
  const [importing, setImporting] = useState('');
  const audio = useRef<HTMLAudioElement | null>(null);
  const nextToast = useRef(1);

  const merge = useCallback((patch: Partial<Loaded>) => setData((current) => current && {...current, ...patch}), []);

  const dismissToast = useCallback((id: number) => setToasts((list) => list.filter((item) => item.id !== id)), []);
  const toast = useCallback<Store['toast']>((tone, text, action) => {
    const id = nextToast.current++;
    setToasts((list) => [...list.slice(-2), {id, tone, text, action}]);
    setTimeout(() => dismissToast(id), tone === 'bad' || action ? 9000 : 3500);
  }, [dismissToast]);

  const load = useCallback(async () => {
    setProblem('');
    try {
      const [info, snapshot, tools, activity, system] = await Promise.all([GetAppInfo(), LoadConfig(), GetAudioTools(), ListActivity(), loadSystem()]);
      document.documentElement.dataset.platform = info.platform;
      setData({info, tools, activity, ...snapshot, ...system});
    } catch (error) {
      setProblem(errorText(error));
    }
  }, []);

  const attempt = useCallback<Store['attempt']>(async (work, done) => {
    try {
      const result = await work;
      if (done) toast('good', done);
      return result;
    } catch (error) {
      toast('bad', errorText(error));
      return null;
    }
  }, [toast]);

  const refreshSystem = useCallback(async () => {
    const system = await attempt(loadSystem());
    if (system) merge(system);
  }, [attempt, merge]);

  const save = useCallback<Store['save']>(async (work, done) => {
    const snapshot = await attempt(work, done);
    if (snapshot) {
      merge({config: snapshot.config, paths: snapshot.paths});
      void RunDoctor().then((doctor) => merge({checks: doctor.checks}), () => undefined);
    }
    return snapshot;
  }, [attempt, merge]);

  const settings = useCallback<Store['settings']>((patch) => save(UpdateSettings(main.SettingsPatch.createFrom(patch))), [save]);

  useEffect(() => {
    void load();
    const offs = [
      EventsOn('config:changed', () => void LoadConfig().then((snapshot) => merge({config: snapshot.config}), () => undefined)),
      EventsOn('activity:changed', () => void ListActivity().then((activity) => merge({activity}), () => undefined)),
      EventsOn('runtime:problem', (text: string) => toast('bad', text)),
    ];
    // Shells and the agent can change while the window is in the background.
    // Checking when the user comes back avoids polling.
    const onFocus = () => void loadSystem().then(merge, () => undefined);
    window.addEventListener('focus', onFocus);
    return () => {
      offs.forEach((off) => off());
      window.removeEventListener('focus', onFocus);
    };
  }, [load, merge, toast]);

  const stopPreview = useCallback(() => {
    audio.current?.pause();
    audio.current = null;
    setPlaying('');
  }, []);

  const volume = data?.config.playbackVolume ?? 80;
  const preview = useCallback<Store['preview']>(async (kind, id) => {
    const key = `${kind}:${id}`;
    const wasPlaying = audio.current?.dataset.key === key;
    stopPreview();
    if (wasPlaying) return;
    const sound = await attempt(GetPreview(kind, id));
    if (!sound) return;
    audio.current?.pause(); // a second click while this one was loading
    const player = new Audio(sound.url);
    player.dataset.key = key;
    player.volume = volume / 100;
    player.onended = stopPreview;
    audio.current = player;
    setPlaying(key);
    try {
      await player.play();
      if (volume === 0) toast('bad', 'The ProdTag volume is at 0%, so you will not hear this.');
    } catch {
      if (audio.current !== player) return; // stopped or replaced, not broken
      stopPreview();
      toast('bad', `“${sound.name}” cannot be previewed here. Evening out its volume converts it to a format that can.`);
    }
  }, [attempt, stopPreview, toast, volume]);

  const go = useCallback((next: Page) => {
    stopPreview();
    setPage(next);
  }, [stopPreview]);

  const autoLevel = Boolean(data?.config.autoLevel && data.tools.canLevel);
  const importFiles = useCallback<Store['importFiles']>(async (paths) => {
    if (paths.length === 0) return;
    setPage('sounds');
    setImporting(`Adding ${plural(paths.length, 'sound')}…`);
    const result = await attempt(ImportSounds(paths));
    if (result) {
      merge({config: result.snapshot.config});
      for (const [index, id] of (autoLevel ? result.imported : []).entries()) {
        setImporting(`Evening out volume, ${index + 1} of ${result.imported.length}…`);
        await save(LevelSound(id));
      }
      if (result.imported.length) toast('good', `Added ${plural(result.imported.length, 'sound')}.`);
      for (const failure of result.failures) toast('bad', `${failure.file}: ${failure.reason}`);
    }
    setImporting('');
  }, [attempt, autoLevel, merge, save, toast]);

  const setActivity = useCallback((activity: core.RecentEventRecord[]) => merge({activity}), [merge]);

  const store = useMemo<Store | null>(() => data && {
    ...data, page, go, attempt, save, settings, refreshSystem, setActivity, toasts, toast, dismissToast, playing, preview, stopPreview, importing, importFiles,
  }, [data, page, go, attempt, save, settings, refreshSystem, setActivity, toasts, toast, dismissToast, playing, preview, stopPreview, importing, importFiles]);

  if (!store) return <>{fallback(problem, load)}</>;
  return <AppContext.Provider value={store}>{children}</AppContext.Provider>;
}
