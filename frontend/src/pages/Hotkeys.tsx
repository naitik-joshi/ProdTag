import {useEffect, useState} from 'react';
import {X} from 'lucide-react';
import {SaveHotkeys, StartAgent} from '../../wailsjs/go/main/App';
import {core} from '../../wailsjs/go/models';
import {Button, IconButton, PageHeader} from '../components/ui';
import {useApp} from '../lib/app';
import {cx} from '../lib/format';

type Action = 'stopAudio' | 'toggleMute' | 'toggleListening' | 'openApp';

const actions: {id: Action; title: string; detail: string}[] = [
  {id: 'stopAudio', title: 'Stop sound', detail: 'Silences whatever is playing.'},
  {id: 'toggleMute', title: 'Mute or unmute', detail: 'For meetings. Commands are still recorded.'},
  {id: 'toggleListening', title: 'Pause or resume', detail: 'Ignores commands completely.'},
  {id: 'openApp', title: 'Open ProdTag', detail: 'Brings up this window.'},
];

// Physical keys, because Option changes what a key types on a Mac.
function keyFromCode(code: string): string | null {
  const plain = /^(?:Key([A-Z])|Digit([0-9])|(F(?:[1-9]|1[0-2])))$/.exec(code);
  if (plain) return plain[1] ?? plain[2] ?? plain[3];
  return {Space: 'SPACE', Enter: 'RETURN', ArrowUp: 'UP', ArrowDown: 'DOWN', ArrowLeft: 'LEFT', ArrowRight: 'RIGHT'}[code] ?? null;
}

const macNames: Record<string, string> = {Ctrl: '⌃', Alt: '⌥', Shift: '⇧', Meta: '⌘'};
const keyNames: Record<string, string> = {SPACE: 'Space', RETURN: '↩', UP: '↑', DOWN: '↓', LEFT: '←', RIGHT: '→'};

export function Hotkeys() {
  const {config, info, agent, attempt, save, refreshSystem, toast} = useApp();
  const [recording, setRecording] = useState<Action | null>(null);
  const [starting, setStarting] = useState(false);
  const mac = info.platform === 'darwin';

  const store = async (action: Action, binding: Partial<core.HotkeyBinding>) => {
    await save(SaveHotkeys(core.HotkeySettings.createFrom({...config.hotkeys, [action]: {enabled: true, display: '', modifiers: [], key: '', ...binding}})));
    await refreshSystem();
  };

  useEffect(() => {
    if (!recording) return;
    const onKey = (event: KeyboardEvent) => {
      event.preventDefault();
      event.stopPropagation();
      if (event.key === 'Escape') return setRecording(null);
      if (['Shift', 'Control', 'Alt', 'Meta'].includes(event.key)) return;
      const key = keyFromCode(event.code);
      const modifiers = [event.ctrlKey && 'Ctrl', event.altKey && 'Alt', event.shiftKey && 'Shift', event.metaKey && 'Meta'].filter(Boolean) as string[];
      if (!key) return toast('bad', 'Use a letter, number, arrow, Space, Return or F-key.');
      if (!modifiers.some((modifier) => modifier !== 'Shift')) return toast('bad', `Hold ${mac ? '⌃, ⌥ or ⌘' : 'Ctrl, Alt or Win'} as well, so normal typing never triggers it.`);
      setRecording(null);
      void store(recording, {modifiers, key});
    };
    const stop = () => setRecording(null);
    window.addEventListener('keydown', onKey, true);
    window.addEventListener('blur', stop);
    return () => {
      window.removeEventListener('keydown', onKey, true);
      window.removeEventListener('blur', stop);
    };
  });

  const start = async () => {
    setStarting(true);
    await attempt(StartAgent());
    await refreshSystem();
    setStarting(false);
  };

  return (
    <>
      <PageHeader title="Hotkeys" note="These work in every app, even when this window is closed." />
      {!agent.hotkeysSupported && <p className="mb-4 rounded-xl bg-accent-soft px-4 py-3">{agent.hotkeysMessage || 'Hotkeys are not available on this system.'}</p>}
      {agent.hotkeysSupported && !agent.running && (
        <div className="mb-4 flex items-center justify-between gap-4 rounded-xl bg-accent-soft px-4 py-2.5">
          <span>Hotkeys need the background agent, which is not running.</span>
          <Button busy={starting} onClick={() => void start()}>Start it</Button>
        </div>
      )}
      <div className="group-box">
        {actions.map((action) => {
          const binding = config.hotkeys[action.id];
          const set = binding.enabled && binding.key;
          const problem = agent.running && set ? agent.hotkeys.find((item) => item.action === action.id)?.error : '';
          const keys = [...binding.modifiers.map((modifier) => (mac ? macNames[modifier] : modifier === 'Meta' ? 'Win' : modifier)), keyNames[binding.key] ?? binding.key];
          return (
            <div key={action.id} className="row justify-between">
              <div className="min-w-0">
                <div className="font-medium">{action.title}</div>
                <div className={cx('text-[13px]', problem ? 'text-bad' : 'text-muted')}>{problem || action.detail}</div>
              </div>
              <div className="flex items-center gap-1">
                <button
                  type="button" disabled={!agent.hotkeysSupported} aria-label={`${set ? `Change hotkey, now ${keys.join(' ')}` : 'Set hotkey'} for ${action.title}`}
                  onClick={() => setRecording(recording === action.id ? null : action.id)}
                  className={cx('flex h-9 min-w-36 items-center justify-center gap-1 rounded-lg border px-2 text-[13px] disabled:opacity-45', recording === action.id ? 'border-accent bg-accent-soft' : set ? 'border-transparent hover:bg-sunken' : 'border-line-strong hover:bg-sunken')}
                >
                  {recording === action.id ? 'Press the keys…' : set ? keys.map((key) => <kbd key={key} className="kbd">{key}</kbd>) : 'Set hotkey'}
                </button>
                <IconButton label={`Remove hotkey for ${action.title}`} className={cx(!set && 'invisible')} onClick={() => void store(action.id, {enabled: false})}><X size={15} /></IconButton>
              </div>
            </div>
          );
        })}
      </div>
    </>
  );
}
