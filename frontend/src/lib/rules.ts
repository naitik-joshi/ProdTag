import {core, main} from '../../wailsjs/go/models';
import {duration} from './format';

// "text" is not stored: it is "any command" narrowed down by its text.
export type Kind = 'command' | 'text' | 'test' | 'build' | 'git_commit' | 'git_push';

export const kinds: {id: Kind; option: string; subject: string; name: string}[] = [
  {id: 'command', option: 'any command', subject: 'any command', name: 'Any command'},
  {id: 'text', option: 'a specific command', subject: '', name: ''},
  {id: 'test', option: 'a test run', subject: 'a test run', name: 'Tests'},
  {id: 'build', option: 'a build', subject: 'a build', name: 'Build'},
  {id: 'git_commit', option: 'a git commit', subject: 'a git commit', name: 'Commit'},
  {id: 'git_push', option: 'a git push', subject: 'a git push', name: 'Push'},
];

export const matchModes = [
  {id: 'startsWith', label: 'starts with'},
  {id: 'contains', label: 'contains'},
  {id: 'exact', label: 'is exactly'},
  {id: 'endsWith', label: 'ends with'},
  {id: 'regex', label: 'matches regex'},
];

export type Draft = {
  id: string;
  name: string;
  enabled: boolean;
  kind: Kind;
  outcome: 'success' | 'failure';
  matchMode: string;
  commandPattern: string;
  target: string; // "sound:<id>" or "playlist:<id>"
  minSeconds: string;
  exitCode: string;
  chance: string;
  cooldownSeconds: string;
};

export function newDraft(config: core.AppConfig): Draft {
  return {
    id: '', name: '', enabled: true, kind: 'command', outcome: 'success', matchMode: 'startsWith', commandPattern: '',
    target: config.sounds[0] ? `sound:${config.sounds[0].id}` : '', minSeconds: '', exitCode: '', chance: '', cooldownSeconds: '',
  };
}

export function draftFromRule(rule: core.RuleRecord): Draft {
  const split = rule.eventType.lastIndexOf('_');
  const kind = rule.eventType.slice(0, split) as Kind;
  const filtered = Boolean(rule.commandPattern);
  const seconds = (ms?: number) => (ms ? String(ms / 1000) : '');
  return {
    id: rule.id, name: rule.name, enabled: rule.enabled,
    kind: kind === 'command' && filtered ? 'text' : kind,
    outcome: rule.eventType.slice(split + 1) as Draft['outcome'],
    matchMode: filtered ? rule.matchMode || 'contains' : 'startsWith',
    commandPattern: rule.commandPattern ?? '',
    target: `${rule.targetType || 'sound'}:${rule.targetId || rule.soundId}`,
    minSeconds: seconds(rule.minDurationMs),
    exitCode: rule.exitCode == null ? '' : String(rule.exitCode),
    chance: rule.probability ? String(rule.probability) : '',
    cooldownSeconds: seconds(rule.cooldownMs),
  };
}

export function requestFromDraft(draft: Draft): main.RuleRequest {
  const [targetType, targetId] = splitTarget(draft.target);
  const pattern = draft.kind === 'command' ? '' : draft.commandPattern.trim();
  const ms = (value: string) => Math.round((Number(value) || 0) * 1000);
  return main.RuleRequest.createFrom({
    id: draft.id,
    name: draft.name.trim() || suggestedName(draft),
    enabled: draft.enabled,
    eventType: `${draft.kind === 'text' ? 'command' : draft.kind}_${draft.outcome}`,
    targetType, targetId,
    // An unfinished "specific command" must be an error, not "any command".
    matchMode: pattern || draft.kind === 'text' ? draft.matchMode : 'any',
    commandPattern: pattern,
    exitCode: draft.outcome === 'failure' && draft.exitCode !== '' ? Number(draft.exitCode) : undefined,
    minDurationMs: ms(draft.minSeconds),
    cooldownMs: ms(draft.cooldownSeconds),
    probability: draft.chance === '' || Number(draft.chance) === 100 ? 0 : Number(draft.chance),
  });
}

export function splitTarget(target: string): [string, string] {
  const split = target.indexOf(':');
  return split < 0 ? ['', ''] : [target.slice(0, split), target.slice(split + 1)];
}

export function suggestedName(draft: Draft): string {
  const subject = draft.kind === 'text' ? draft.commandPattern.trim() || 'Command' : kinds.find((kind) => kind.id === draft.kind)!.name;
  return `${subject} ${draft.outcome === 'success' ? 'succeeds' : 'fails'}`;
}

export type Sentence = {before: string; code?: string; outcome: string; conditions: string[]};

// describe turns a rule into words: "When `git push` succeeds".
export function describe(rule: core.RuleRecord): Sentence {
  const draft = draftFromRule(rule);
  const conditions: string[] = [];
  const mode = matchModes.find((item) => item.id === draft.matchMode)?.label ?? '';
  if (draft.kind !== 'text' && draft.commandPattern) conditions.push(`text ${mode} “${draft.commandPattern}”`);
  if (draft.exitCode) conditions.push(`exit code ${draft.exitCode}`);
  if (rule.minDurationMs) conditions.push(`took ${duration(rule.minDurationMs)} or longer`);
  if (rule.probability) conditions.push(`${rule.probability}% of the time`);
  if (rule.cooldownMs) conditions.push(`at most every ${duration(rule.cooldownMs)}`);
  const outcome = draft.outcome === 'success' ? 'succeeds' : 'fails';
  if (draft.kind !== 'text') return {before: kinds.find((kind) => kind.id === draft.kind)?.subject ?? rule.eventType, outcome, conditions};
  const pattern = draft.commandPattern;
  const shown: Record<string, string> = {startsWith: `${pattern} …`, contains: `… ${pattern} …`, endsWith: `… ${pattern}`, regex: `/${pattern}/`};
  return {before: '', code: shown[draft.matchMode] ?? pattern, outcome, conditions};
}

export function targetName(config: core.AppConfig, rule: core.RuleRecord): string | null {
  const id = rule.targetId || rule.soundId;
  const list: {id: string; name: string}[] = rule.targetType === 'playlist' ? config.playlists : config.sounds;
  return list.find((item) => item.id === id)?.name ?? null;
}

// rulesUsing finds rules that would go silent if this sound or playlist went.
export function rulesUsing(config: core.AppConfig, type: 'sound' | 'playlist', id: string): core.RuleRecord[] {
  return config.rules.filter((rule) => (rule.targetType || 'sound') === type && (rule.targetId || rule.soundId) === id);
}
