import {useState} from 'react';
import {Check, Pause, Play, Square, TriangleAlert, Volume2, VolumeX} from 'lucide-react';
import {AddStarterPack, ClearActivity, ConnectShell, RestartAgent, SelectSoundFiles, SendEvent, SetLaunchAtLogin, StartAgent, StopSounds} from '../../wailsjs/go/main/App';
import {core, integrations} from '../../wailsjs/go/models';
import {Waveform} from '../components/Waveform';
import {Button, Command, Section, Volume} from '../components/ui';
import {useApp} from '../lib/app';
import {clock, cx, duration, errorText, plural, tilde} from '../lib/format';

export function Home() {
  const {config} = useApp();
  return (
    <>
      <h1 className="sr-only">Home</h1>
      <StatusDeck />
      {config.setupDismissed ? <Problems /> : <Setup />}
      <Recent />
    </>
  );
}

function StatusDeck() {
  const {config, activity, shells, settings, attempt} = useApp();
  const connected = shells.filter((shell) => shell.connected).map((shell) => shell.displayName);
  const active = config.rules.filter((rule) => rule.enabled).length;
  const title = !config.listening ? 'Paused' : config.muted ? 'Muted' : connected.length === 0 ? 'Waiting for a terminal' : 'Listening';
  const detail = !config.listening
    ? 'Commands are ignored for now.'
    : `${connected.length ? connected.join(' and ') : 'No terminal connected'}, ${plural(active, 'rule')} on`;

  return (
    <section aria-label="Status" className="mb-7 rounded-2xl bg-deck p-5 text-deck-ink">
      <div className="flex flex-wrap items-start justify-between gap-4">
        {/* A fixed basis, so a longer status never moves the controls. */}
        <div className="min-w-0 flex-[1_1_15rem]">
          <p className="text-[26px] font-semibold leading-8 tracking-tight" role="status">{title}</p>
          <p className="mt-0.5 text-deck-muted">{detail}</p>
        </div>
        <div className="flex shrink-0 items-center gap-2">
          <Volume onDeck value={config.playbackVolume} onSave={(playbackVolume) => void settings({playbackVolume})} />
          <Button look="deck" title="Stop every sound that is playing" aria-label="Stop sound" onClick={() => void attempt(StopSounds())}><Square size={12} fill="currentColor" /></Button>
          <Button look="deck" className="w-24" onClick={() => void settings({muted: !config.muted})}>
            {config.muted ? <VolumeX size={15} /> : <Volume2 size={15} />}{config.muted ? 'Unmute' : 'Mute'}
          </Button>
          <Button look={config.listening ? 'deck' : 'accent'} className="w-24" onClick={() => void settings({listening: !config.listening})}>
            {config.listening ? <Pause size={14} fill="currentColor" /> : <Play size={14} fill="currentColor" />}{config.listening ? 'Pause' : 'Resume'}
          </Button>
        </div>
      </div>
      <div className="mt-5"><Waveform activity={activity} /></div>
    </section>
  );
}

type Step = {title: string; todo: string; done: string; ready: boolean};

function Setup() {
  const {config, info, shells, agent, save, settings, attempt, refreshSystem, importFiles, toast} = useApp();
  const [working, setWorking] = useState('');
  const shell = shells.find((item) => item.default && item.available) ?? shells.find((item) => item.available);
  const connected = shells.find((item) => item.connected);
  const steps: Step[] = [
    {title: 'Sounds and rules', todo: 'Add six original sounds, with rules for tests, builds and Git.', done: `${plural(config.sounds.length, 'sound')}, ${plural(config.rules.length, 'rule')}.`, ready: config.rules.some((rule) => rule.enabled) && config.sounds.length > 0},
    {title: 'Your terminal', todo: shell ? `Add one line to ${tilde(shell.profilePath, info.home)}. You can undo this at any time.` : 'No supported shell was found on this computer.', done: `${connected?.displayName} is connected.`, ready: Boolean(connected)},
    {title: 'In the background', todo: 'Keep a tiny agent running after you log in, so sounds play with this window closed.', done: 'Running, and opens when you log in.', ready: agent.running && agent.launchAtLogin},
  ];
  const complete = steps.every((step) => step.ready);

  const setUp = async () => {
    try {
      if (!steps[0].ready) {
        setWorking(steps[0].title);
        if (!(await save(AddStarterPack()))) return;
      }
      if (!steps[1].ready && shell) {
        setWorking(steps[1].title);
        await ConnectShell(shell.shell);
      }
      if (!steps[2].ready) {
        setWorking(steps[2].title);
        await StartAgent();
        await SetLaunchAtLogin(true);
      }
    } catch (error) {
      toast('bad', errorText(error));
    } finally {
      await refreshSystem();
      setWorking('');
    }
  };

  const hearIt = async () => {
    const rule = config.rules.find((item) => item.enabled)!;
    const result = await attempt(SendEvent(core.TerminalEvent.createFrom({eventType: rule.eventType, command: rule.commandPattern, exitCode: rule.exitCode ?? undefined, durationMs: rule.minDurationMs || 1000, timestamp: ''})));
    if (result && !result.playbackStarted) toast('bad', result.message);
  };

  return (
    <Section
      title={complete ? 'You are ready' : 'Set up ProdTag'}
      note={complete ? `Open a new terminal window and ${config.rules.some((rule) => rule.eventType === 'test_success') ? 'run your tests, a build, or make a commit' : 'run a command one of your rules covers'}.` : 'Three things, one click.'}
      actions={complete
        ? <><Button onClick={() => void hearIt()}>Hear a sound</Button><Button look="primary" onClick={() => void settings({setupDismissed: true})}>Done</Button></>
        : <><Button onClick={() => void settings({setupDismissed: true})}>Skip</Button><Button look="accent" busy={Boolean(working)} disabled={!shell && !connected} onClick={() => void setUp()}>Set up everything</Button></>}
    >
      <ol className="group-box">
        {steps.map((step, index) => (
          <li key={step.title} className="row">
            <span className={cx('flex size-6 shrink-0 items-center justify-center rounded-full text-[13px] font-semibold', step.ready ? 'bg-good-soft text-good' : 'bg-sunken text-muted')}>
              {step.ready ? <Check size={14} strokeWidth={3} aria-label="Done" /> : index + 1}
            </span>
            <div className="min-w-0 flex-1">
              <div className="font-medium">{step.title}</div>
              <div className="truncate text-[13px] text-muted" title={step.ready ? step.done : step.todo}>{working === step.title ? 'Working on it…' : step.ready ? step.done : step.todo}</div>
            </div>
            {index === 0 && !step.ready && <Button onClick={() => void attempt(SelectSoundFiles()).then((paths) => importFiles(paths ?? []))}>Use my own</Button>}
          </li>
        ))}
      </ol>
      {complete && connected && (
        <div className="mt-3 px-1">
          <p className="mb-1.5 text-[13px] text-muted">To use a terminal that is already open, run this in it:</p>
          <Command text={connected.activateCommand} />
        </div>
      )}
    </Section>
  );
}

/** After setup, Home only speaks up when something is broken. */
function Problems() {
  const {checks} = useApp();
  // The status above already shows the switches.
  const problems = checks.filter((check) => check.level !== 'ok' && check.id !== 'switches');
  if (problems.length === 0) return null;
  return (
    <Section title="Needs your attention">
      <div className="group-box">{problems.map((check) => <CheckRow key={check.id} check={check} />)}</div>
    </Section>
  );
}

const fixLabels: Record<string, string> = {
  connect_shell: 'Connect', start_agent: 'Start', restart_agent: 'Restart', resume: 'Resume', unmute: 'Unmute', add_rule: 'Open rules',
};

export function CheckRow({check}: {check: integrations.Check}) {
  const {shells, attempt, settings, refreshSystem, go} = useApp();
  const [busy, setBusy] = useState(false);

  const fix = async () => {
    setBusy(true);
    const shell = shells.find((item) => item.connected) ?? shells.find((item) => item.default && item.available) ?? shells.find((item) => item.available);
    if (check.fix === 'connect_shell') shell ? await attempt(ConnectShell(shell.shell), `${shell.displayName} is connected.`) : go('terminals');
    if (check.fix === 'start_agent') await attempt(StartAgent());
    if (check.fix === 'restart_agent') await attempt(RestartAgent());
    if (check.fix === 'resume') await settings({listening: true});
    if (check.fix === 'unmute') await settings({muted: false});
    if (check.fix === 'add_rule') return go('rules');
    await refreshSystem();
    setBusy(false);
  };

  return (
    <div className="row">
      <span className={cx('flex size-6 shrink-0 items-center justify-center rounded-full', check.level === 'ok' ? 'bg-good-soft text-good' : check.level === 'error' ? 'bg-bad-soft text-bad' : 'bg-accent-soft text-ink')}>
        {check.level === 'ok' ? <Check size={14} strokeWidth={3} aria-label="OK" /> : <TriangleAlert size={13} aria-label={check.level === 'error' ? 'Problem' : 'Warning'} />}
      </span>
      <div className="min-w-0 flex-1">
        <div className="font-medium">{check.title}</div>
        <div className="text-[13px] text-muted">{check.detail}</div>
      </div>
      {check.fix && <Button busy={busy} onClick={() => void fix()}>{fixLabels[check.fix] ?? 'Fix'}</Button>}
    </div>
  );
}

function Recent() {
  const {activity, attempt, setActivity} = useApp();
  const clear = async () => {
    if (await attempt(ClearActivity().then(() => true))) setActivity([]);
  };
  return (
    <Section title="Recent" actions={activity.length > 0 && <Button onClick={() => void clear()}>Clear</Button>}>
      {activity.length === 0 ? (
        <p className="rounded-xl border border-dashed border-line-strong px-4 py-8 text-center text-muted">Commands that match a rule show up here. Everything else is never recorded.</p>
      ) : (
        <ul className="group-box">{activity.slice(0, 20).map((record) => <ActivityRow key={record.id} record={record} />)}</ul>
      )}
    </Section>
  );
}

function ActivityRow({record}: {record: core.RecentEventRecord}) {
  const failed = record.event.eventType.endsWith('_failure');
  const problem = record.playbackError || (record.targetUnavailable ? record.message : '');
  const length = duration(record.event.durationMs);
  return (
    <li className="row min-h-11 py-2">
      <span aria-label={failed ? 'Failed' : 'Succeeded'} title={failed ? `Failed with exit code ${record.event.exitCode ?? 1}` : 'Succeeded'} className={cx('h-4 w-[5px] shrink-0 rounded-full', failed ? 'bg-bad' : 'bg-accent')} />
      <code className="selectable min-w-0 flex-1 truncate font-mono text-[12.5px]" title={record.event.command}>{record.event.command || 'Test event'}</code>
      {length && <span className="shrink-0 text-[13px] tabular-nums text-muted">{length}</span>}
      <span className={cx('w-44 shrink-0 truncate text-right text-[13px]', problem ? 'text-bad' : !record.playbackStarted && 'text-muted')} title={problem || record.message}>
        {problem || (record.playbackStarted ? record.soundName : record.message)}
      </span>
      <time className="w-24 shrink-0 text-right text-[13px] tabular-nums text-muted" dateTime={record.timestamp}>{clock(record.timestamp)}</time>
    </li>
  );
}
