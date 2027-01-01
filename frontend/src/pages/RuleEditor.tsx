import {ReactNode, useState} from 'react';
import {ChevronRight} from 'lucide-react';
import {SaveRule} from '../../wailsjs/go/main/App';
import {Dialog} from '../components/Dialog';
import {PlayButton, Segmented} from '../components/ui';
import {useApp} from '../lib/app';
import {cx} from '../lib/format';
import {Draft, Kind, kinds, matchModes, requestFromDraft, splitTarget, suggestedName} from '../lib/rules';

export function RuleEditor({initial, onClose}: {initial: Draft; onClose: () => void}) {
  const {config, save} = useApp();
  const [draft, setDraft] = useState(initial);
  const [more, setMore] = useState(Boolean(initial.minSeconds || initial.exitCode || initial.chance || initial.cooldownSeconds || (initial.commandPattern && initial.kind !== 'text')));
  const change = (patch: Partial<Draft>) => setDraft((current) => ({...current, ...patch}));
  const [targetType, targetId] = splitTarget(draft.target);
  const targetExists = (targetType === 'playlist' ? config.playlists : config.sounds).some((item: {id: string}) => item.id === targetId);

  const textFilter = (
    <div className="flex gap-2">
      <select className="field w-36! shrink-0" aria-label="How to compare the text" value={draft.matchMode} onChange={(event) => change({matchMode: event.target.value})}>
        {matchModes.map((mode) => <option key={mode.id} value={mode.id}>{mode.label}</option>)}
      </select>
      <input
        className="field font-mono" aria-label="Command text" autoFocus={draft.kind === 'text' && !initial.id} spellCheck={false} autoCorrect="off" autoCapitalize="off"
        placeholder={draft.matchMode === 'regex' ? '^docker (push|pull)' : 'docker push'} value={draft.commandPattern} onChange={(event) => change({commandPattern: event.target.value})}
      />
    </div>
  );

  return (
    <Dialog
      width={540} title={initial.id ? 'Edit rule' : 'New rule'} submit={initial.id ? 'Save' : 'Create rule'} onClose={onClose}
      disabled={!targetExists || (draft.kind === 'text' && !draft.commandPattern.trim())}
      onSubmit={async () => Boolean(await save(SaveRule(requestFromDraft(draft))))}
    >
      <Line label="When">
        <select autoFocus className="field" aria-label="Which command" value={draft.kind} onChange={(event) => change({kind: event.target.value as Kind})}>
          {kinds.map((kind) => <option key={kind.id} value={kind.id}>{kind.option}</option>)}
        </select>
      </Line>
      {draft.kind === 'text' && <Line label="that">{textFilter}</Line>}
      <Line label="">
        <Segmented label="Outcome" value={draft.outcome} onChange={(outcome) => change({outcome})} options={[{id: 'success', label: 'succeeds'}, {id: 'failure', label: 'fails'}]} />
      </Line>
      <Line label="play">
        <div className="flex gap-2">
          <select className="field" aria-label="Sound or playlist" value={targetExists ? draft.target : ''} onChange={(event) => change({target: event.target.value})}>
            {!targetExists && <option value="" disabled>Choose a sound</option>}
            <optgroup label="Sounds">{config.sounds.map((sound) => <option key={sound.id} value={`sound:${sound.id}`}>{sound.name}</option>)}</optgroup>
            {config.playlists.length > 0 && <optgroup label="Playlists">{config.playlists.map((playlist) => <option key={playlist.id} value={`playlist:${playlist.id}`}>{playlist.name}</option>)}</optgroup>}
          </select>
          <PlayButton kind={targetType === 'playlist' ? 'playlist' : 'sound'} id={targetId} name="this sound" disabled={!targetExists} />
        </div>
      </Line>

      <button type="button" aria-expanded={more} onClick={() => setMore(!more)} className="mt-3 flex items-center gap-1 rounded-md py-1 text-[13px] font-medium text-muted hover:text-ink">
        <ChevronRight size={14} className={cx('transition-transform', more && 'rotate-90')} />Only sometimes
      </button>
      {more && (
        <div className="mt-1 rounded-xl bg-sunken/60 px-4 py-2">
          {draft.kind !== 'text' && draft.kind !== 'command' && <div className="border-b border-line py-2.5"><div className="mb-1.5 text-[13px]">If its text</div>{textFilter}</div>}
          <Limit text="If it ran for at least" unit="seconds" max={86400} value={draft.minSeconds} onChange={(minSeconds) => change({minSeconds})} />
          {draft.outcome === 'failure' && <Limit text="If the exit code is" max={255} placeholder="any" value={draft.exitCode} onChange={(exitCode) => change({exitCode})} />}
          <Limit text="Play this often" unit="% of the time" min={1} max={100} placeholder="100" value={draft.chance} onChange={(chance) => change({chance})} />
          <Limit text="After playing, stay quiet for" unit="seconds" max={86400} value={draft.cooldownSeconds} onChange={(cooldownSeconds) => change({cooldownSeconds})} />
        </div>
      )}

      <label className="mt-4 block">
        <span className="mb-1 block text-[13px] font-medium">Name</span>
        <input className="field" value={draft.name} maxLength={80} placeholder={suggestedName(draft)} onChange={(event) => change({name: event.target.value})} />
      </label>
    </Dialog>
  );
}

function Line({label, children}: {label: string; children: ReactNode}) {
  return (
    <div className="mb-2.5 grid grid-cols-[3rem_1fr] items-center">
      <span className="font-medium text-muted">{label}</span>
      <div className="min-w-0">{children}</div>
    </div>
  );
}

type LimitProps = {text: string; unit?: string; value: string; onChange: (value: string) => void; min?: number; max: number; placeholder?: string};

function Limit({text, unit, value, onChange, min = 0, max, placeholder = '0'}: LimitProps) {
  return (
    <label className="flex items-center gap-2 border-b border-line py-2 text-[13px] last:border-0">
      <span className="flex-1">{text}</span>
      <input
        type="number" inputMode="numeric" min={min} max={max} step={1} placeholder={placeholder} value={value} className="field w-20! text-right tabular-nums"
        onChange={(event) => onChange(event.target.value)}
        onBlur={() => value !== '' && onChange(String(Math.min(max, Math.max(min, Number(value) || 0))))}
      />
      <span className="w-24 text-muted">{unit}</span>
    </label>
  );
}
