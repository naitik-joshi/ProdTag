import {KeyboardEvent, ReactNode, useEffect, useRef, useState} from 'react';
import {Ellipsis} from 'lucide-react';
import {cx} from '../lib/format';
import {IconButton} from './ui';

export type MenuItem = {label: string; icon?: ReactNode; run: () => void; danger?: boolean; disabled?: string};

/** The "…" button of a row. Closes on Escape, on a choice, or a click outside. */
export function Menu({label, items}: {label: string; items: MenuItem[]}) {
  const [open, setOpen] = useState(false);
  const [above, setAbove] = useState(false);
  const root = useRef<HTMLDivElement>(null);
  const list = useRef<HTMLDivElement>(null);

  useEffect(() => {
    if (!open) return;
    list.current?.querySelector<HTMLButtonElement>('button:not(:disabled)')?.focus();
    const close = (event: PointerEvent) => {
      if (!root.current?.contains(event.target as Node)) setOpen(false);
    };
    window.addEventListener('pointerdown', close);
    return () => window.removeEventListener('pointerdown', close);
  }, [open]);

  const shut = () => {
    setOpen(false);
    root.current?.querySelector('button')?.focus();
  };

  const onKeyDown = (event: KeyboardEvent) => {
    if (event.key === 'Escape') {
      event.stopPropagation();
      shut();
    }
    if (event.key !== 'ArrowDown' && event.key !== 'ArrowUp') return;
    event.preventDefault();
    const buttons = [...(list.current?.querySelectorAll<HTMLButtonElement>('button:not(:disabled)') ?? [])];
    const step = event.key === 'ArrowDown' ? 1 : -1;
    buttons[(buttons.indexOf(document.activeElement as HTMLButtonElement) + step + buttons.length) % buttons.length]?.focus();
  };

  return (
    <div ref={root} className="relative" onKeyDown={open ? onKeyDown : undefined}>
      <IconButton
        label={label} aria-haspopup="menu" aria-expanded={open}
        onClick={(event) => {
          const room = window.innerHeight - event.currentTarget.getBoundingClientRect().bottom;
          setAbove(room < items.length * 32 + 24);
          setOpen(!open);
        }}
      >
        <Ellipsis size={16} />
      </IconButton>
      {open && (
        <div ref={list} role="menu" className={cx('absolute right-0 z-20 min-w-48 rounded-xl border border-line bg-surface p-1 shadow-float', above ? 'bottom-9' : 'top-9')}>
          {items.map((item) => (
            <button
              key={item.label} type="button" role="menuitem" disabled={Boolean(item.disabled)} title={item.disabled}
              onClick={() => { shut(); item.run(); }}
              className={cx('flex h-8 w-full items-center gap-2.5 whitespace-nowrap rounded-lg px-2.5 text-left text-[13px] hover:bg-sunken focus:bg-sunken focus:outline-none disabled:opacity-45', item.danger && 'text-bad')}
            >
              {item.icon}
              {item.label}
            </button>
          ))}
        </div>
      )}
    </div>
  );
}
