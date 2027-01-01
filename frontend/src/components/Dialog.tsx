import {FormEvent, ReactNode, useEffect, useRef, useState} from 'react';
import {Button} from './ui';

type DialogProps = {
  title: string;
  children: ReactNode;
  submit: string;
  danger?: boolean;
  width?: number;
  disabled?: boolean;
  onClose: () => void;
  /** Return false to keep the dialog open, for example after an error. */
  onSubmit: () => Promise<boolean> | boolean;
};

/** A native modal dialog, so Escape, focus and screen readers just work. */
export function Dialog({title, children, submit, danger, width = 420, disabled, onClose, onSubmit}: DialogProps) {
  const ref = useRef<HTMLDialogElement>(null);
  const [busy, setBusy] = useState(false);

  useEffect(() => {
    const dialog = ref.current;
    if (!dialog?.open) dialog?.showModal();
    return () => dialog?.close();
  }, []);

  const handleSubmit = async (event: FormEvent) => {
    event.preventDefault();
    setBusy(true);
    const finished = await onSubmit();
    setBusy(false);
    if (finished) onClose();
  };

  return (
    <dialog ref={ref} style={{width: `min(${width}px, calc(100vw - 3rem))`}} aria-label={title} onCancel={(event) => { event.preventDefault(); onClose(); }}>
      <form onSubmit={handleSubmit} noValidate className="flex max-h-[calc(100vh-3rem)] flex-col">
        <h2 className="px-5 pt-5 text-base font-semibold">{title}</h2>
        <div className="min-h-0 flex-1 overflow-y-auto px-5 py-4">{children}</div>
        <div className="flex justify-end gap-2 border-t border-line px-5 py-3.5">
          <Button onClick={onClose}>Cancel</Button>
          <Button type="submit" look={danger ? 'danger' : 'primary'} busy={busy} disabled={disabled}>{submit}</Button>
        </div>
      </form>
    </dialog>
  );
}
