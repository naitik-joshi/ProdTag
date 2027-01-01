import {Component, ReactNode, useEffect, useRef, useState} from 'react';
import {AudioLines, CircleCheck, House, Keyboard, Music2, Settings as Cog, Terminal, TriangleAlert, Workflow, X} from 'lucide-react';
import {OnFileDrop, OnFileDropOff} from '../wailsjs/runtime/runtime';
import {Logo} from './components/Logo';
import {Button, Spinner} from './components/ui';
import {AppProvider, Page, useApp} from './lib/app';
import {cx, errorText} from './lib/format';
import {Home} from './pages/Home';
import {Hotkeys} from './pages/Hotkeys';
import {Rules} from './pages/Rules';
import {Settings} from './pages/Settings';
import {Sounds} from './pages/Sounds';
import {Terminals} from './pages/Terminals';

const pages: {id: Page; label: string; icon: ReactNode; view: () => ReactNode}[] = [
  {id: 'home', label: 'Home', icon: <House size={16} />, view: () => <Home />},
  {id: 'sounds', label: 'Sounds', icon: <Music2 size={16} />, view: () => <Sounds />},
  {id: 'rules', label: 'Rules', icon: <Workflow size={16} />, view: () => <Rules />},
  {id: 'terminals', label: 'Terminals', icon: <Terminal size={16} />, view: () => <Terminals />},
  {id: 'hotkeys', label: 'Hotkeys', icon: <Keyboard size={16} />, view: () => <Hotkeys />},
  {id: 'settings', label: 'Settings', icon: <Cog size={16} />, view: () => <Settings />},
];

export default function App() {
  return (
    <CrashGuard>
      <AppProvider fallback={(problem, retry) => <Opening title="ProdTag could not open its settings" problem={problem} retry={retry} />}><Shell /></AppProvider>
    </CrashGuard>
  );
}

/** Without this, one rendering error would leave an empty window. */
class CrashGuard extends Component<{children: ReactNode}, {problem: string}> {
  state = {problem: ''};

  static getDerivedStateFromError(error: unknown) {
    return {problem: errorText(error)};
  }

  render() {
    if (!this.state.problem) return this.props.children;
    return <Opening title="This window ran into a problem" problem={`Your sounds and rules are safe. Details: ${this.state.problem}`} retry={() => window.location.reload()} />;
  }
}

function Opening({title, problem, retry}: {title: string; problem: string; retry: () => void}) {
  return (
    <div className="drag flex h-full flex-col items-center justify-center gap-4 p-8 text-center">
      <Logo size={56} />
      {problem ? (
        <div className="no-drag">
          <h1 className="text-base font-semibold">{title}</h1>
          <p className="selectable mx-auto my-3 max-w-[60ch] text-muted">{problem}</p>
          <Button look="primary" onClick={retry}>Try again</Button>
        </div>
      ) : <span className="text-muted"><Spinner /></span>}
    </div>
  );
}

function Shell() {
  const {page, go} = useApp();
  const main = useRef<HTMLElement>(null);

  useEffect(() => {
    main.current?.scrollTo(0, 0);
  }, [page]);

  useEffect(() => {
    const onKey = (event: KeyboardEvent) => {
      if (!(event.metaKey || event.ctrlKey) || event.altKey || event.shiftKey || document.querySelector('dialog[open]')) return;
      const target = event.key === ',' ? 'settings' : pages[Number(event.key) - 1]?.id;
      if (!target) return;
      event.preventDefault();
      go(target);
    };
    window.addEventListener('keydown', onKey);
    return () => window.removeEventListener('keydown', onKey);
  }, [go]);

  return (
    <div className="flex h-full">
      <Sidebar />
      <main ref={main} className="relative min-w-0 flex-1 overflow-y-auto">
        <div className="drag sticky top-0 z-10 h-7" />
        <div key={page} className="mx-auto max-w-3xl px-8 pb-10">{pages.find((item) => item.id === page)!.view()}</div>
      </main>
      <DropZone />
      <Toasts />
    </div>
  );
}

function Sidebar() {
  const {config, info, page, go, shells} = useApp();
  const connected = shells.some((shell) => shell.connected);
  const state = !config.listening ? 'Paused' : config.muted ? 'Muted' : connected ? 'Listening' : 'Not connected';
  return (
    <aside className={cx('drag flex w-52 shrink-0 flex-col bg-deck px-3 pb-4 text-deck-ink', info.platform === 'darwin' ? 'pt-14' : 'pt-5')}>
      <div className="mb-6 flex items-center gap-2.5 px-2">
        <Logo size={26} />
        <span className="text-[15px] font-semibold tracking-tight">ProdTag</span>
      </div>
      <nav aria-label="Main" className="no-drag space-y-0.5">
        {pages.map((item) => (
          <button
            key={item.id} type="button" aria-current={page === item.id ? 'page' : undefined} onClick={() => go(item.id)}
            className={cx('flex h-9 w-full items-center gap-2.5 rounded-lg px-2.5 font-medium transition-colors', page === item.id ? 'bg-deck-raised text-deck-ink [&_svg]:text-accent' : 'text-deck-muted hover:text-deck-ink')}
          >
            {item.icon}{item.label}
          </button>
        ))}
      </nav>
      <button type="button" onClick={() => go('home')} className="no-drag mt-auto flex items-center gap-2 rounded-lg px-2.5 py-1.5 text-[13px] text-deck-muted hover:text-deck-ink">
        <span aria-hidden className={cx('size-2 rounded-full', state === 'Listening' ? 'bg-[#63c995]' : 'bg-accent')} />{state}
      </button>
    </aside>
  );
}

/** Accepts audio files dropped anywhere, on any page. */
function DropZone() {
  const {importFiles} = useApp();
  const [over, setOver] = useState(false);

  useEffect(() => {
    OnFileDrop((_x, _y, paths) => {
      setOver(false);
      void importFiles(paths);
    }, false);
    return () => OnFileDropOff();
  }, [importFiles]);

  useEffect(() => {
    const enter = (event: DragEvent) => {
      if (event.dataTransfer?.types.includes('Files')) setOver(true);
    };
    // relatedTarget is empty only when the pointer leaves the window.
    const leave = (event: DragEvent) => {
      if (!event.relatedTarget) setOver(false);
    };
    const drop = () => setOver(false);
    window.addEventListener('dragenter', enter);
    window.addEventListener('dragleave', leave);
    window.addEventListener('drop', drop);
    return () => {
      window.removeEventListener('dragenter', enter);
      window.removeEventListener('dragleave', leave);
      window.removeEventListener('drop', drop);
    };
  }, []);

  if (!over) return null;
  return (
    <div className="pointer-events-none fixed inset-3 z-40 flex items-center justify-center rounded-2xl border-2 border-dashed border-accent bg-bg/90">
      <div className="text-center">
        <AudioLines size={36} className="mx-auto mb-3 text-accent" />
        <p className="text-base font-semibold">Drop to add sounds</p>
      </div>
    </div>
  );
}

function Toasts() {
  const {toasts, dismissToast} = useApp();
  return (
    <div aria-live="polite" className="pointer-events-none fixed bottom-5 right-5 z-50 flex w-80 flex-col gap-2">
      {toasts.map((toast) => (
        <div key={toast.id} role={toast.tone === 'bad' ? 'alert' : undefined} className="pointer-events-auto flex items-start gap-2.5 rounded-xl border border-line bg-surface py-2.5 pl-3 pr-2 text-[13px] shadow-float" style={{animation: 'rise 140ms ease-out'}}>
          {toast.tone === 'good' ? <CircleCheck size={16} className="mt-0.5 shrink-0 text-good" /> : <TriangleAlert size={16} className="mt-0.5 shrink-0 text-bad" />}
          <span className="selectable min-w-0 flex-1 break-words leading-5">{toast.text}</span>
          {toast.action && <button type="button" className="rounded-md px-1.5 font-semibold leading-5 hover:bg-sunken" onClick={() => { toast.action!.run(); dismissToast(toast.id); }}>{toast.action.label}</button>}
          <button type="button" aria-label="Dismiss" className="rounded-md p-0.5 text-muted hover:text-ink" onClick={() => dismissToast(toast.id)}><X size={14} /></button>
        </div>
      ))}
    </div>
  );
}
