import {useState} from 'react';
import {GetAudioTools, RemoveFromSystem, RestartAgent, RevealDataFolder, SetLaunchAtLogin, StartAgent, StopAgent} from '../../wailsjs/go/main/App';
import {Dialog} from '../components/Dialog';
import {Button, Command, PageHeader, Section, Setting, Toggle, Volume} from '../components/ui';
import {useApp} from '../lib/app';

export function Settings() {
  const {config, info, tools, agent, settings, attempt, refreshSystem} = useApp();
  const [busy, setBusy] = useState('');
  const [removing, setRemoving] = useState(false);

  const agentAction = async (name: string, work: () => Promise<unknown>) => {
    setBusy(name);
    await attempt(work());
    await refreshSystem();
    setBusy('');
  };

  return (
    <>
      <PageHeader title="Settings" />

      <Section title="Sound">
        <div className="group-box">
          <Setting title="Volume" detail="Only for ProdTag. Your system volume still applies."><Volume value={config.playbackVolume} onSave={(playbackVolume) => void settings({playbackVolume})} /></Setting>
          <Setting title="One sound at a time" detail="A new sound cuts off the one before it.">
            <Toggle label="One sound at a time" on={config.stopPreviousSoundOnNewEvent} onChange={(on) => void settings({stopPreviousSoundOnNewEvent: on})} />
          </Setting>
          <Setting title="Even out volume of new sounds" detail={tools.canLevel ? 'A quiet clip and a loud one end up equally loud. Originals are kept.' : 'This needs FFmpeg, a free audio tool. Install it, then reopen ProdTag.'}>
            <Toggle label="Even out volume of new sounds" disabled={!tools.canLevel} on={config.autoLevel && tools.canLevel} onChange={(on) => void settings({autoLevel: on})} />
          </Setting>
          {!tools.canLevel && <div className="px-4 py-3"><Command text={tools.installCommand} /></div>}
        </div>
      </Section>

      <Section title="Background agent" note="A small process that plays sounds and listens for hotkeys while this window is closed.">
        <div className="group-box">
          <Setting title={agent.running ? 'Running' : agent.state === 'unresponsive' ? 'Not responding' : 'Stopped'} detail={agent.running ? undefined : 'Sounds still play, but hotkeys and quiet periods do not work.'}>
            {agent.running && <Button busy={busy === 'stop'} disabled={Boolean(busy)} onClick={() => void agentAction('stop', StopAgent)}>Stop</Button>}
            {agent.state === 'stopped'
              ? <Button look="primary" busy={busy === 'start'} onClick={() => void agentAction('start', StartAgent)}>Start</Button>
              : <Button busy={busy === 'restart'} disabled={Boolean(busy)} onClick={() => void agentAction('restart', RestartAgent)}>Restart</Button>}
          </Setting>
          <Setting title="Start when I log in">
            <Toggle label="Start when I log in" disabled={Boolean(busy)} on={agent.launchAtLogin} onChange={(on) => void agentAction('login', () => SetLaunchAtLogin(on))} />
          </Setting>
        </div>
      </Section>

      <Section title="Your data">
        <div className="group-box">
          <Setting title="Everything stays on this computer" detail="ProdTag never goes online. It keeps your sounds, your rules and roughly the last 300 commands that matched a rule.">
            <Button onClick={() => void attempt(RevealDataFolder())}>Open folder</Button>
          </Setting>
          <Setting title="Remove from this computer" detail="Undoes the changes to your shell and login items and stops the agent. Do this before you delete the app.">
            <Button onClick={() => setRemoving(true)}>Remove…</Button>
          </Setting>
        </div>
      </Section>

      <p className="px-1 text-[13px] text-muted">ProdTag {info.version}</p>

      {removing && (
        <Dialog
          danger title="Remove ProdTag from this computer?" submit="Remove" onClose={() => setRemoving(false)}
          onSubmit={async () => {
            const done = await attempt(RemoveFromSystem().then(() => true), 'Removed. You can delete the app now.');
            await settings({setupDismissed: false});
            await refreshSystem();
            return Boolean(done);
          }}
        >
          <p className="text-muted">Your shell profile goes back to how it was, and nothing starts when you log in. Your sounds and rules are kept, in case you come back.</p>
        </Dialog>
      )}
    </>
  );
}
