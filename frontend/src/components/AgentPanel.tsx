import {useEffect, useState} from 'react';
import {CircleStop, Power, RefreshCw, RotateCw} from 'lucide-react';
import {GetAgentStatus, LoadConfig, RestartAgent, SetAgentLaunchAtLogin, StartAgent, StopAgent} from '../../wailsjs/go/main/App';
import {AgentStatus, ConfigSnapshot} from '../types/app';
import {Badge} from './Badge';
import {Button} from './Button';
import {Card} from './Card';
import {Toast, ToastState} from './Toast';

export function AgentPanel({onConfigUpdated}: {onConfigUpdated: (snapshot: ConfigSnapshot) => void}) {
  const [status, setStatus] = useState<AgentStatus | null>(null);
  const [busy, setBusy] = useState<string | null>(null);
  const [toast, setToast] = useState<ToastState | null>(null);

  useEffect(() => { void refresh(); }, []);
  async function refresh() {
    try { setStatus(await GetAgentStatus() as AgentStatus); }
    catch (error) { setToast({message: failureMessage(error), tone: 'rose'}); }
  }
  async function action(name: 'start' | 'stop' | 'restart') {
    setBusy(name);
    try {
      const result = name === 'start' ? await StartAgent() : name === 'stop' ? await StopAgent() : await RestartAgent();
      setStatus(result as AgentStatus);
      setToast({message: name === 'start' ? 'Background agent started' : name === 'stop' ? 'Background agent stopped' : 'Background agent restarted', tone: 'green'});
    } catch (error) { setToast({message: failureMessage(error), tone: 'rose'}); }
    finally { setBusy(null); }
  }
  async function setStartup(enabled: boolean) {
    setBusy('startup');
    try {
      setStatus(await SetAgentLaunchAtLogin(enabled) as AgentStatus);
      onConfigUpdated(await LoadConfig() as ConfigSnapshot);
      setToast({message: enabled ? 'Start at login enabled' : 'Start at login disabled', tone: 'green'});
    } catch (error) { setToast({message: failureMessage(error), tone: 'rose'}); }
    finally { setBusy(null); }
  }

  return (
    <Card>
      <div className="flex flex-wrap items-start justify-between gap-4">
        <div>
          <div className="flex items-center gap-2"><Power size={18} /><h2 className="text-lg font-semibold">Background agent</h2></div>
          <p className="mt-1 text-sm text-neutral-500">ProdTag can keep listening for terminal events even when this window is closed.</p>
        </div>
        <Badge tone={status?.running ? 'green' : status?.lockState === 'stale' ? 'rose' : 'amber'}>{status?.running ? 'Running' : status ? 'Stopped' : 'Checking'}</Badge>
      </div>
      <div className="mt-5 grid gap-3 sm:grid-cols-3">
        <AgentFact label="Agent" value={status?.agentInstalled ? 'Installed' : 'Installed on first start'} />
        <AgentFact label="Local IPC" value={status?.ipcReachable ? 'Connected' : 'Fallback available'} />
        <AgentFact label="Hotkeys" value={status?.hotkeysSupported ? 'Supported' : status?.hotkeysMessage || 'Checking'} />
      </div>
      <div className="mt-4 flex flex-wrap gap-2">
        <Button disabled={status?.running} isLoading={busy === 'start'} leftIcon={<Power size={15} />} onClick={() => action('start')}>Start</Button>
        <Button disabled={!status?.running} isLoading={busy === 'stop'} leftIcon={<CircleStop size={15} />} onClick={() => action('stop')} variant="secondary">Stop</Button>
        <Button disabled={!status?.agentInstalled} isLoading={busy === 'restart'} leftIcon={<RotateCw size={15} />} onClick={() => action('restart')} variant="ghost">Restart</Button>
        <Button isLoading={busy === 'refresh'} leftIcon={<RefreshCw size={15} />} onClick={() => { setBusy('refresh'); void refresh().finally(() => setBusy(null)); }} variant="ghost">Refresh</Button>
      </div>
      <label className="mt-5 flex items-center justify-between gap-4 rounded-lg border border-neutral-200 bg-neutral-50 px-4 py-3">
        <div><div className="text-sm font-semibold text-neutral-800">Start at login</div><p className="mt-1 text-xs text-neutral-500">Uses your current-user startup folder or profile. Administrator access is not required.</p></div>
        <input checked={Boolean(status?.launchAtLogin)} className="h-4 w-4 accent-neutral-950" disabled={busy === 'startup'} onChange={(event) => setStartup(event.target.checked)} type="checkbox" />
      </label>
      {status?.running && <p className="mt-3 text-xs text-neutral-500">PID {status.pid} · runtime listening {status.listening ? 'on' : 'paused'} · {status.muted ? 'muted' : 'audible'}</p>}
      {toast && <Toast onDismiss={() => setToast(null)} toast={toast} />}
    </Card>
  );
}

function AgentFact({label, value}: {label: string; value: string}) { return <div className="rounded-lg border border-neutral-200 bg-neutral-50 px-3 py-2"><div className="text-xs font-semibold uppercase text-neutral-500">{label}</div><div className="mt-1 truncate text-sm font-semibold text-neutral-800" title={value}>{value}</div></div>; }
function failureMessage(error: unknown) { return error instanceof Error ? `Failed: ${error.message}` : typeof error === 'string' ? `Failed: ${error}` : 'Failed: something went wrong'; }
