import {useEffect, useState} from 'react';
import {Copy, Pencil, Plus, Trash2} from 'lucide-react';
import {AddStarterPack, DeleteRule, PreviewEvent, SaveRule, SendEvent, ToggleRule} from '../../wailsjs/go/main/App';
import {core} from '../../wailsjs/go/models';
import {Menu} from '../components/Menu';
import {Button, Empty, PageHeader, PlayButton, Section, Segmented, Toggle} from '../components/ui';
import {useApp} from '../lib/app';
import {cx} from '../lib/format';
import {describe, Draft, draftFromRule, newDraft, requestFromDraft, suggestedName, targetName} from '../lib/rules';
import {RuleEditor} from './RuleEditor';

export function Rules() {
  const {config, save, toast, go} = useApp();
  const [editing, setEditing] = useState<Draft | null>(null);

  const remove = async (rule: core.RuleRecord) => {
    if (!(await save(DeleteRule(rule.id)))) return;
    toast('good', `Deleted “${rule.name}”.`, {label: 'Undo', run: () => void save(SaveRule(requestFromDraft({...draftFromRule(rule), id: ''})))});
  };

  return (
    <>
      <PageHeader title="Rules" note={config.rules.length > 1 && 'If several rules match a command, the most specific one plays.'}>
        <Button look="primary" disabled={config.sounds.length === 0} onClick={() => setEditing(newDraft(config))}><Plus size={15} />New rule</Button>
      </PageHeader>

      {config.rules.length === 0 ? (
        <Empty
          title={config.sounds.length ? 'Nothing plays yet' : 'Rules need a sound to play'}
          detail={config.sounds.length ? 'A rule says which commands play which sound, like “when a test run fails, play Womp womp”.' : 'Add a sound of your own, or start with the six that come with ProdTag.'}
        >
          <Button look="accent" onClick={() => void save(AddStarterPack(), 'Added rules for tests, builds and Git.')}>Add starter rules</Button>
          {config.sounds.length === 0 && <Button onClick={() => go('sounds')}>Go to Sounds</Button>}
        </Empty>
      ) : (
        <>
          <ul className="group-box mb-7">
            {config.rules.map((rule) => (
              <RuleRow
                key={rule.id} rule={rule} onEdit={() => setEditing(draftFromRule(rule))} onDelete={() => void remove(rule)}
                onDuplicate={() => setEditing({...draftFromRule(rule), id: '', name: ''})}
              />
            ))}
          </ul>
          <Tester />
        </>
      )}
      {editing && <RuleEditor initial={editing} onClose={() => setEditing(null)} />}
    </>
  );
}

type RowProps = {rule: core.RuleRecord; onEdit: () => void; onDuplicate: () => void; onDelete: () => void};

function RuleRow({rule, onEdit, onDuplicate, onDelete}: RowProps) {
  const {config, save} = useApp();
  const {before, code, outcome, conditions} = describe(rule);
  const target = targetName(config, rule);
  // A generated name would only repeat the sentence.
  const details = rule.name === suggestedName(draftFromRule(rule)) ? conditions : [rule.name, ...conditions];
  return (
    <li className="row row-hover">
      <Toggle on={rule.enabled} label={`${rule.name} is on`} onChange={(on) => void save(ToggleRule(rule.id, on))} />
      <button type="button" className={cx('min-w-0 flex-1 text-left', !rule.enabled && 'opacity-50')} onClick={onEdit}>
        {/* Only the pattern may be cut short, never the outcome. */}
        <div className="flex items-baseline gap-1">
          <span className="shrink-0">When {before}</span>
          {code && <code className="code min-w-0 truncate" title={code}>{code}</code>}
          <span className={cx('shrink-0 font-semibold', outcome === 'fails' && 'text-bad')}>{outcome}</span>
        </div>
        {details.length > 0 && <div className="truncate text-[13px] text-muted">{details.join(', ')}</div>}
      </button>
      <span className={cx('max-w-40 shrink-0 truncate text-right', target ? 'font-medium' : 'text-bad', !rule.enabled && 'opacity-50')} title={target ?? undefined}>{target ?? 'No sound chosen'}</span>
      <PlayButton kind="rule" id={rule.id} name={rule.name} disabled={!target} />
      <Menu
        label={`More for ${rule.name}`}
        items={[
          {label: 'Edit', icon: <Pencil size={14} />, run: onEdit},
          {label: 'Duplicate', icon: <Copy size={14} />, run: onDuplicate},
          {label: 'Delete', icon: <Trash2 size={14} />, danger: true, run: onDelete},
        ]}
      />
    </li>
  );
}

/** Answers "what would happen if I ran this?" without leaving the app. */
function Tester() {
  const {config, attempt} = useApp();
  const [command, setCommand] = useState('npm test');
  const [outcome, setOutcome] = useState<'success' | 'failure'>('failure');
  const [result, setResult] = useState<core.RuleMatchResult | null>(null);

  const event = (durationMs?: number) => core.TerminalEvent.createFrom({eventType: '', command, exitCode: outcome === 'success' ? 0 : 1, durationMs, timestamp: ''});
  useEffect(() => {
    if (!command.trim()) return setResult(null);
    let current = true;
    const timer = setTimeout(() => {
      // Assume it ran for an hour, so time limits do not hide a match.
      PreviewEvent(event(3_600_000)).then((next) => current && setResult(next), () => undefined);
    }, 120);
    return () => {
      current = false;
      clearTimeout(timer);
    };
  }, [command, outcome, config]);

  return (
    <Section title="Try a command" note="See which rule would answer. Nothing is run.">
      <div className="group-box">
        <div className="row">
          <input className="field flex-1 font-mono" aria-label="Command to try" placeholder="git push" spellCheck={false} autoCorrect="off" autoCapitalize="off" value={command} onChange={(change) => setCommand(change.target.value)} />
          <Segmented label="Result" value={outcome} onChange={setOutcome} options={[{id: 'success', label: 'Succeeds'}, {id: 'failure', label: 'Fails'}]} />
        </div>
        <div className="row justify-between" role="status">
          {!result ? <span className="text-muted">Type a command to see what it would play.</span>
            : result.sound ? <span className="min-w-0 truncate">Plays <strong className="font-semibold">{result.sound.name}</strong>, from “{result.rule?.name}”.</span>
            : <span className="text-muted">{result.matched ? result.message : 'Silence. No rule matches.'}</span>}
          {result?.sound && <Button onClick={() => void attempt(SendEvent(event(3_600_000)))}>Play it</Button>}
        </div>
      </div>
    </Section>
  );
}
