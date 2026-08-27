import {useEffect, useMemo, useState} from 'react';
import {AppWindow, Ear, Keyboard, Square, VolumeX, X} from 'lucide-react';
import {GetAgentStatus, SaveHotkeys} from '../../wailsjs/go/main/App';
import {core as wailsModels} from '../../wailsjs/go/models';
import {Badge} from '../components/Badge';
import {Button} from '../components/Button';
import {Card} from '../components/Card';
import {Toast, ToastState} from '../components/Toast';
import {AgentStatus, AppConfig, ConfigSnapshot, HotkeyBinding} from '../types/app';

type ActionKey = 'stopAudio' | 'toggleListening' | 'toggleMute' | 'openApp';
const actions: {key: ActionKey; label: string; description: string; icon: React.ReactNode}[] = [
  {key: 'stopAudio', label: 'Stop current audio', description: 'Immediately stop the sound currently playing.', icon: <Square size={17} />},
  {key: 'toggleListening', label: 'Toggle listening', description: 'Pause or resume incoming terminal events without opening ProdTag.', icon: <Ear size={17} />},
  {key: 'toggleMute', label: 'Mute / unmute', description: 'Keep matching and logging events while silencing playback.', icon: <VolumeX size={17} />},
  {key: 'openApp', label: 'Open ProdTag', description: 'Bring the desktop control center forward when supported.', icon: <AppWindow size={17} />},
];

export function HotkeysPage({config, onConfigUpdated}: {config: AppConfig; onConfigUpdated: (snapshot: ConfigSnapshot) => void}) {
  const [agent, setAgent] = useState<AgentStatus | null>(null);
  const [recording, setRecording] = useState<ActionKey | null>(null);
  const [candidate, setCandidate] = useState<HotkeyBinding | null>(null);
  const [busy, setBusy] = useState<ActionKey | null>(null);
  const [toast, setToast] = useState<ToastState | null>(null);
  const registrations = useMemo(() => new Map((agent?.hotkeys ?? []).map((status) => [status.action, status])), [agent]);

  useEffect(() => { void refreshAgent(); }, [config.updatedAt]);
  async function refreshAgent() { try { setAgent(await GetAgentStatus() as AgentStatus); } catch { setAgent(null); } }

  async function save(action: ActionKey, binding: HotkeyBinding) {
    setBusy(action);
    try {
      const settings = {...config.hotkeys, [action]: binding};
      const snapshot = await SaveHotkeys(settings as unknown as wailsModels.HotkeySettings);
      onConfigUpdated(snapshot as ConfigSnapshot);
      await refreshAgent();
      setRecording(null); setCandidate(null);
      setToast({message: binding.key ? 'Shortcut updated' : 'Shortcut cleared', tone: 'green'});
    } catch (error) { setToast({message: failureMessage(error), tone: 'rose'}); }
    finally { setBusy(null); }
  }

  function beginRecording(action: ActionKey) { setRecording(action); setCandidate(null); }
  function toggleEnabled(action: ActionKey, enabled: boolean) {
    const current = config.hotkeys[action];
    if (enabled && !current.key) { beginRecording(action); return; }
    void save(action, {...current, enabled});
  }

  return (
    <div className="space-y-5">
      <Card>
        <div className="flex flex-wrap items-start justify-between gap-4">
          <div><div className="flex items-center gap-2"><Keyboard size={19} /><h2 className="text-lg font-semibold">Global hotkeys</h2></div><p className="mt-1 text-sm text-neutral-500">Control ProdTag while this window is closed. The background agent must be running.</p></div>
          <Badge tone={agent?.running && agent.hotkeysSupported ? 'green' : 'amber'}>{agent?.running ? agent.hotkeysSupported ? 'Agent ready' : 'Limited here' : 'Agent stopped'}</Badge>
        </div>
        {agent && !agent.hotkeysSupported && <p className="mt-4 rounded-lg bg-amber-50 px-3 py-2 text-sm text-amber-800">{agent.hotkeysMessage}</p>}
        {toast && <Toast onDismiss={() => setToast(null)} toast={toast} />}
      </Card>

      <div className="grid gap-4">
        {actions.map((action) => {
          const binding = config.hotkeys[action.key];
          const registration = registrations.get(action.key);
          const assigned = Boolean(binding.key && binding.modifiers.length);
          return <Card className="p-4" key={action.key}>
            <div className="flex flex-wrap items-center justify-between gap-4">
              <div className="flex min-w-0 flex-1 items-start gap-3">
                <div className="mt-0.5 rounded-lg bg-neutral-100 p-2 text-neutral-600">{action.icon}</div>
                <div className="min-w-0"><div className="flex flex-wrap items-center gap-2"><h3 className="font-semibold">{action.label}</h3><Badge tone={registration?.registered ? 'green' : registration?.error ? 'rose' : binding.enabled ? 'amber' : 'neutral'}>{registration?.registered ? 'Registered' : registration?.error ? 'Conflict' : binding.enabled ? 'Waiting for agent' : 'Disabled'}</Badge></div><p className="mt-1 text-sm text-neutral-500">{action.description}</p>{registration?.error && <p className="mt-2 text-xs text-rose-700">{registration.error}</p>}</div>
              </div>
              <div className="flex w-full flex-wrap items-center justify-end gap-2 sm:w-auto">
                <kbd className="min-w-32 rounded-lg border border-neutral-200 bg-neutral-50 px-3 py-2 text-center text-sm font-semibold text-neutral-700">{assigned ? binding.display : 'Not assigned'}</kbd>
                <label className="flex items-center gap-2 px-2 text-sm font-medium text-neutral-600"><input checked={binding.enabled} className="h-4 w-4 accent-neutral-950" disabled={busy === action.key} onChange={(event) => toggleEnabled(action.key, event.target.checked)} type="checkbox" />Enabled</label>
                <Button disabled={busy === action.key} onClick={() => beginRecording(action.key)} variant="secondary">{assigned ? 'Change' : 'Assign'}</Button>
                <Button disabled={!assigned || busy === action.key} onClick={() => save(action.key, {enabled:false, modifiers:[], key:'', display:''})} variant="ghost">Clear</Button>
              </div>
            </div>
          </Card>;
        })}
      </div>

      {recording && <ShortcutRecorder action={recording} candidate={candidate} existing={config.hotkeys} onCancel={() => { setRecording(null); setCandidate(null); }} onCandidate={setCandidate} onConfirm={() => candidate && save(recording, candidate)} />}
    </div>
  );
}

function ShortcutRecorder({action, candidate, existing, onCancel, onCandidate, onConfirm}: {action: ActionKey; candidate: HotkeyBinding | null; existing: AppConfig['hotkeys']; onCancel: () => void; onCandidate: (binding: HotkeyBinding | null) => void; onConfirm: () => void}) {
  const [error, setError] = useState('');
  useEffect(() => {
    function keydown(event: KeyboardEvent) {
      event.preventDefault(); event.stopPropagation();
      if (event.key === 'Escape') { onCancel(); return; }
      if (['Control','Shift','Alt','Meta'].includes(event.key)) { setError('Press a letter, number, or Space with at least one modifier.'); return; }
      const modifiers = [event.ctrlKey && 'Ctrl', event.altKey && 'Alt', event.shiftKey && 'Shift', event.metaKey && 'Meta'].filter(Boolean) as string[];
      const key = event.code === 'Space' ? 'SPACE' : event.key.length === 1 ? event.key.toUpperCase() : '';
      if (!key || modifiers.length === 0) { setError('Use at least one modifier with a letter, number, or Space.'); return; }
      const display = [...modifiers, key === 'SPACE' ? 'Space' : key].join('+');
      if (isUnsafe(display)) { setError('That combination is commonly reserved by the operating system.'); return; }
      const duplicate = Object.entries(existing).find(([name, binding]) => name !== action && binding.enabled && binding.display.toLowerCase() === display.toLowerCase());
      if (duplicate) { setError('That shortcut is already assigned inside ProdTag.'); return; }
      setError(''); onCandidate({enabled:true, modifiers, key, display});
    }
    window.addEventListener('keydown', keydown, true); return () => window.removeEventListener('keydown', keydown, true);
  }, [action, existing, onCancel, onCandidate]);
  return <div className="modal-backdrop"><section aria-modal="true" className="rule-modal-panel" role="dialog"><div className="flex items-start justify-between gap-4"><div><h2 className="text-lg font-semibold">Press shortcut</h2><p className="mt-1 text-sm text-neutral-500">Hold one or more modifiers, then press a letter, number, or Space.</p></div><Button leftIcon={<X size={15} />} onClick={onCancel} variant="ghost">Cancel</Button></div><div className="mt-6 rounded-lg border border-dashed border-amber-400 bg-amber-50 px-4 py-8 text-center"><div className="text-xs font-semibold uppercase text-amber-700">Recording</div><div className="mt-2 text-xl font-semibold text-neutral-900">{candidate?.display || 'Press shortcut...'}</div></div>{error && <p className="mt-3 text-sm text-rose-700">{error}</p>}<div className="mt-5 flex justify-end gap-2"><Button onClick={onCancel} variant="ghost">Cancel</Button><Button disabled={!candidate} onClick={onConfirm}>Use shortcut</Button></div></section></div>;
}

function isUnsafe(display: string) { return ['Meta+Q','Meta+W','Meta+Space','Alt+F4'].includes(display); }
function failureMessage(error: unknown) { return error instanceof Error ? `Failed: ${error.message}` : typeof error === 'string' ? `Failed: ${error}` : 'Failed: something went wrong'; }
