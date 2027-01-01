import {useState} from 'react';
import {ConnectShell, DisconnectShell} from '../../wailsjs/go/main/App';
import {integrations} from '../../wailsjs/go/models';
import {Button, Command, PageHeader, Section} from '../components/ui';
import {useApp} from '../lib/app';
import {cx, tilde} from '../lib/format';
import {CheckRow} from './Home';

export function Terminals() {
  const {shells, checks, refreshSystem} = useApp();
  const [checking, setChecking] = useState(false);
  const installed = shells.filter((shell) => shell.available || shell.connected);
  const missing = shells.filter((shell) => !shell.available && !shell.connected).map((shell) => shell.displayName);
  const check = async () => {
    setChecking(true);
    await refreshSystem();
    setChecking(false);
  };

  return (
    <>
      <PageHeader title="Terminals" note="ProdTag connects to your shell, so it works in every terminal app and in the one inside your editor." />
      <div className="mb-7">
        <div className="group-box">{installed.map((shell) => <ShellRow key={shell.shell} shell={shell} />)}</div>
        {missing.length > 0 && <p className="mt-2 px-1 text-[13px] text-muted">Not installed here: {missing.join(', ')}.</p>}
      </div>
      <Section title="Checkup" note="Every link between a command and its sound." actions={<Button busy={checking} onClick={() => void check()}>Check again</Button>}>
        <div className="group-box">{checks.map((item) => <CheckRow key={item.id} check={item} />)}</div>
      </Section>
    </>
  );
}

function ShellRow({shell}: {shell: integrations.Status}) {
  const {info, attempt, refreshSystem} = useApp();
  const [busy, setBusy] = useState(false);
  const change = async (connect: boolean) => {
    setBusy(true);
    await attempt(connect ? ConnectShell(shell.shell) : DisconnectShell(shell.shell), `${shell.displayName} is ${connect ? 'connected' : 'disconnected'}.`);
    await refreshSystem();
    setBusy(false);
  };
  return (
    <div className="px-4 py-3">
      <div className="flex items-center gap-3">
        <div className="min-w-0 flex-1">
          <div className="flex items-center gap-2 font-medium">
            <span className={cx('size-2 rounded-full', shell.connected ? 'bg-good' : 'bg-line-strong')} aria-hidden />
            {shell.displayName}
            {shell.default && <span className="rounded-md bg-sunken px-1.5 py-0.5 text-xs text-muted">Your default</span>}
          </div>
          <div className="mt-0.5 text-[13px] text-muted">
            {shell.connected ? 'Connected through ' : 'Connecting adds one line to '}<span className="selectable">{tilde(shell.profilePath, info.home)}</span>
          </div>
        </div>
        {shell.connected
          ? <Button busy={busy} onClick={() => void change(false)}>Disconnect</Button>
          : <Button look="primary" busy={busy} onClick={() => void change(true)}>{shell.profileState === 'missing' || !shell.problem ? 'Connect' : 'Repair'}</Button>}
      </div>
      {shell.problem && <p className="mt-2 text-[13px] text-bad">{shell.problem}</p>}
      {shell.connected && (
        <div className="mt-3">
          <p className="mb-1.5 text-[13px] text-muted">New terminals are ready. For one that is already open, run this in it:</p>
          <Command text={shell.activateCommand} />
        </div>
      )}
    </div>
  );
}
