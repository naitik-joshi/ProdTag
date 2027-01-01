import {ButtonHTMLAttributes, CSSProperties, ReactNode, useEffect, useRef, useState} from 'react';
import {Check, Copy, LoaderCircle, Play, Square} from 'lucide-react';
import {ClipboardSetText} from '../../wailsjs/runtime/runtime';
import {useApp} from '../lib/app';
import {cx} from '../lib/format';

type ButtonProps = ButtonHTMLAttributes<HTMLButtonElement> & {look?: 'primary' | 'accent' | 'plain' | 'deck' | 'danger'; busy?: boolean};

export function Button({look = 'plain', busy, className, children, disabled, ...props}: ButtonProps) {
  return (
    <button type="button" {...props} disabled={disabled || busy} className={cx('button', `button-${look}`, className)}>
      {busy && <Spinner />}
      {children}
    </button>
  );
}

export function IconButton({label, className, ...props}: ButtonHTMLAttributes<HTMLButtonElement> & {label: string}) {
  return <button type="button" aria-label={label} title={label} {...props} className={cx('icon-button', className)} />;
}

export function Spinner() {
  return <LoaderCircle aria-hidden size={14} style={{animation: 'spin 900ms linear infinite'}} />;
}

export function Toggle({on, onChange, label, disabled}: {on: boolean; onChange: (on: boolean) => void; label: string; disabled?: boolean}) {
  return (
    <button
      type="button" role="switch" aria-checked={on} aria-label={label} disabled={disabled} onClick={() => onChange(!on)}
      className={cx('relative h-[22px] w-[38px] shrink-0 rounded-full transition-colors disabled:opacity-45', on ? 'bg-accent' : 'bg-line-strong')}
    >
      <span className={cx('absolute left-0.5 top-0.5 size-[18px] rounded-full bg-white shadow-sm transition-transform', on && 'translate-x-4')} />
    </button>
  );
}

export function PlayButton({kind, id, name, disabled}: {kind: 'sound' | 'playlist' | 'rule'; id: string; name: string; disabled?: boolean}) {
  const {playing, preview} = useApp();
  const active = playing === `${kind}:${id}`;
  return (
    <button
      type="button" disabled={disabled} aria-label={active ? `Stop ${name}` : `Play ${name}`} title={active ? 'Stop' : 'Play'} onClick={() => preview(kind, id)}
      className={cx('flex size-8 shrink-0 items-center justify-center rounded-full transition-colors disabled:opacity-35', active ? 'bg-accent text-[#1d1b18]' : 'bg-sunken text-ink not-disabled:hover:bg-accent not-disabled:hover:text-[#1d1b18]')}
    >
      {active ? <Square size={11} fill="currentColor" /> : <Play size={13} fill="currentColor" className="ml-0.5" />}
    </button>
  );
}

export function PageHeader({title, children, note}: {title: string; children?: ReactNode; note?: ReactNode}) {
  return (
    <header className="mb-5 flex items-start justify-between gap-4">
      <div className="min-w-0">
        <h1 className="text-[22px] font-semibold leading-8 tracking-tight">{title}</h1>
        {note && <p className="mt-0.5 max-w-[62ch] text-muted">{note}</p>}
      </div>
      {children && <div className="flex shrink-0 items-center gap-2">{children}</div>}
    </header>
  );
}

export function Section({title, note, actions, children}: {title: string; note?: ReactNode; actions?: ReactNode; children: ReactNode}) {
  return (
    <section className="mb-7">
      <div className="mb-2 flex min-h-8 items-center justify-between gap-4 px-1">
        <div>
          <h2 className="font-semibold">{title}</h2>
          {note && <p className="mt-0.5 max-w-[62ch] text-[13px] text-muted">{note}</p>}
        </div>
        {actions && <div className="flex shrink-0 items-center gap-2">{actions}</div>}
      </div>
      {children}
    </section>
  );
}

/** One setting: what it is on the left, its control on the right. */
export function Setting({title, detail, children}: {title: ReactNode; detail?: ReactNode; children?: ReactNode}) {
  return (
    <div className="row justify-between">
      <div className="min-w-0">
        <div className="font-medium">{title}</div>
        {detail && <div className="mt-0.5 max-w-[60ch] text-[13px] text-muted">{detail}</div>}
      </div>
      <div className="flex shrink-0 items-center gap-2">{children}</div>
    </div>
  );
}

export function Empty({title, detail, children}: {title: string; detail: ReactNode; children?: ReactNode}) {
  return (
    <div className="rounded-xl border border-dashed border-line-strong px-6 py-12 text-center">
      <div className="text-base font-semibold">{title}</div>
      <p className="mx-auto mt-1 max-w-[46ch] text-muted">{detail}</p>
      {children && <div className="mt-5 flex justify-center gap-2">{children}</div>}
    </div>
  );
}

export function Segmented<T extends string>({value, options, onChange, label}: {value: T; options: {id: T; label: string}[]; onChange: (value: T) => void; label: string}) {
  return (
    <div role="group" aria-label={label} className="inline-flex h-8 shrink-0 rounded-lg bg-sunken p-0.5">
      {options.map((option) => (
        <button
          key={option.id} type="button" aria-pressed={value === option.id} onClick={() => onChange(option.id)}
          className={cx('rounded-[7px] px-3 text-[13px] font-medium transition-colors', value === option.id ? 'bg-surface text-ink shadow-sm' : 'text-muted hover:text-ink')}
        >
          {option.label}
        </button>
      ))}
    </div>
  );
}

/** Follows the pointer at once, but saves only when the value settles. */
export function Volume({value, onSave, onDeck}: {value: number; onSave: (value: number) => void; onDeck?: boolean}) {
  const [draft, setDraft] = useState(value);
  const timer = useRef<ReturnType<typeof setTimeout>>(undefined);
  useEffect(() => setDraft(value), [value]);
  useEffect(() => () => clearTimeout(timer.current), []);
  const style = {'--level': `${draft}%`, '--fill': onDeck ? 'var(--accent)' : 'var(--ink)', '--track': onDeck ? '#4a453e' : 'var(--line-strong)'} as CSSProperties;
  return (
    <div className={cx('flex items-center gap-2.5', onDeck ? 'w-36' : 'w-44')}>
      <input
        type="range" min={0} max={100} value={draft} aria-label="Volume" className="volume" style={style}
        onChange={(event) => {
          const next = Number(event.target.value);
          setDraft(next);
          clearTimeout(timer.current);
          timer.current = setTimeout(() => onSave(next), 250);
        }}
      />
      <span className="w-9 text-right text-[13px] tabular-nums">{draft}%</span>
    </div>
  );
}

export function Command({text}: {text: string}) {
  const [copied, setCopied] = useState(false);
  useEffect(() => {
    if (!copied) return;
    const timer = setTimeout(() => setCopied(false), 1600);
    return () => clearTimeout(timer);
  }, [copied]);
  return (
    <div className="flex items-center gap-2 rounded-lg bg-sunken py-1 pl-3 pr-1">
      <code className="selectable min-w-0 flex-1 truncate font-mono text-[12.5px]" title={text}>{text}</code>
      <IconButton label={copied ? 'Copied' : 'Copy command'} className="size-7" onClick={() => void ClipboardSetText(text).then(setCopied)}>
        {copied ? <Check size={14} className="text-good" /> : <Copy size={14} />}
      </IconButton>
    </div>
  );
}
