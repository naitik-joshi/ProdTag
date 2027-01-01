import {useState} from 'react';
import {AudioLines, FolderOpen, ListPlus, Pencil, Plus, Search, Trash2} from 'lucide-react';
import {AddSoundsToPlaylist, AddStarterPack, DeleteSounds, LevelSound, RenameSound, RevealSound, SelectSoundFiles} from '../../wailsjs/go/main/App';
import {core} from '../../wailsjs/go/models';
import {Dialog} from '../components/Dialog';
import {Menu} from '../components/Menu';
import {Button, Empty, PageHeader, PlayButton, Segmented, Spinner} from '../components/ui';
import {useApp} from '../lib/app';
import {duration, plural} from '../lib/format';
import {rulesUsing} from '../lib/rules';
import {PlaylistEditor, Playlists} from './Playlists';

// A tag should be over before the next command is. Longer clips still work.
const LONG_MS = 10_000;

type Open = {kind: 'rename'; sound: core.SoundRecord} | {kind: 'delete'; ids: string[]} | {kind: 'playlist'; ids: string[]} | null;

export function Sounds() {
  const {config, attempt, save, importing, importFiles} = useApp();
  const [tab, setTab] = useState<'sounds' | 'playlists'>('sounds');
  const [query, setQuery] = useState('');
  const [selecting, setSelecting] = useState(false);
  const [selected, setSelected] = useState<string[]>([]);
  const [open, setOpen] = useState<Open>(null);
  const [creating, setCreating] = useState(false);

  const shown = config.sounds.filter((sound) => sound.name.toLowerCase().includes(query.trim().toLowerCase()));
  const hasStarter = config.sounds.some((sound) => sound.id.startsWith('starter-'));
  const add = () => void attempt(SelectSoundFiles()).then((paths) => importFiles(paths ?? []));
  const stopSelecting = () => {
    setSelecting(false);
    setSelected([]);
  };

  return (
    <>
      <PageHeader title="Sounds">
        <Segmented label="Show" value={tab} onChange={setTab} options={[{id: 'sounds', label: 'Library'}, {id: 'playlists', label: 'Playlists'}]} />
        {tab === 'sounds'
          ? <Button look="primary" onClick={add} disabled={Boolean(importing)}><Plus size={15} />Add sounds</Button>
          : <Button look="primary" onClick={() => setCreating(true)} disabled={config.sounds.length === 0}><Plus size={15} />New playlist</Button>}
      </PageHeader>

      {importing && <p role="status" className="mb-4 flex items-center gap-2 rounded-xl bg-accent-soft px-4 py-2.5"><Spinner />{importing}</p>}

      {tab === 'playlists' && <Playlists />}

      {tab === 'sounds' && config.sounds.length === 0 && (
        <Empty title="Drop sounds anywhere in this window" detail="MP3, WAV, M4A, OGG or FLAC. Short clips of one to three seconds work best. Your original files are never changed.">
          <Button look="accent" onClick={() => void save(AddStarterPack(), 'Added six sounds, with rules.')}>Add the starter pack</Button>
          <Button onClick={add}>Choose files</Button>
        </Empty>
      )}

      {tab === 'sounds' && config.sounds.length > 0 && (
        <>
          <div className="mb-2 flex min-h-8 items-center gap-2">
            <label className="relative w-56">
              <Search size={14} className="absolute left-2.5 top-2 text-muted" aria-hidden />
              <input className="field pl-8" type="search" placeholder={`Search ${plural(config.sounds.length, 'sound')}`} aria-label="Search sounds" value={query} onChange={(event) => setQuery(event.target.value)} />
            </label>
            <span className="flex-1" />
            {selecting ? (
              <>
                <span className="text-[13px] text-muted">{selected.length} selected</span>
                <Button disabled={!selected.length} onClick={() => setOpen({kind: 'playlist', ids: selected})}><ListPlus size={14} />Add to playlist</Button>
                <Button disabled={!selected.length} onClick={() => setOpen({kind: 'delete', ids: selected})}><Trash2 size={14} />Delete</Button>
                <Button look="primary" onClick={stopSelecting}>Done</Button>
              </>
            ) : (
              <>
                {!hasStarter && <Button onClick={() => void save(AddStarterPack(), 'Added six sounds.')}>Add starter pack</Button>}
                <Button onClick={() => setSelecting(true)}>Select</Button>
              </>
            )}
          </div>
          <ul className="group-box">
            {shown.map((sound) => (
              <SoundRow
                key={sound.id} sound={sound} onOpen={setOpen} selecting={selecting} selected={selected.includes(sound.id)}
                onSelect={() => setSelected((ids) => (ids.includes(sound.id) ? ids.filter((id) => id !== sound.id) : [...ids, sound.id]))}
              />
            ))}
            {shown.length === 0 && <li className="px-4 py-8 text-center text-muted">No sound is called “{query}”.</li>}
          </ul>
          <p className="mt-3 px-1 text-[13px] text-muted">Drop files anywhere in this window to add more.</p>
        </>
      )}

      {open?.kind === 'rename' && <RenameDialog sound={open.sound} onClose={() => setOpen(null)} />}
      {open?.kind === 'delete' && <DeleteDialog ids={open.ids} onClose={() => setOpen(null)} onDeleted={stopSelecting} />}
      {open?.kind === 'playlist' && <AddToPlaylistDialog ids={open.ids} onClose={() => setOpen(null)} onAdded={stopSelecting} />}
      {creating && <PlaylistEditor onClose={() => setCreating(false)} />}
    </>
  );
}

type RowProps = {sound: core.SoundRecord; onOpen: (open: Open) => void; selecting: boolean; selected: boolean; onSelect: () => void};

function SoundRow({sound, onOpen, selecting, selected, onSelect}: RowProps) {
  const {config, tools, attempt, save, go, toast} = useApp();
  const [busy, setBusy] = useState(false);
  const used = rulesUsing(config, 'sound', sound.id).length;
  const starter = sound.id.startsWith('starter-');
  const long = (sound.durationMs ?? 0) > LONG_MS;
  const level = async () => {
    setBusy(true);
    const snapshot = await save(LevelSound(sound.id));
    setBusy(false);
    const error = snapshot?.config.sounds.find((item) => item.id === sound.id)?.error;
    if (error) toast('bad', `“${sound.name}” could not be evened out, so it plays as it is. ${error}`);
    else if (snapshot) toast('good', `“${sound.name}” now matches your other sounds.`);
  };

  return (
    <li className="row row-hover" onClick={(event) => selecting && !(event.target as Element).closest('button') && onSelect()}>
      {selecting && <input type="checkbox" className="size-4 accent-[var(--ink)]" checked={selected} onChange={onSelect} onClick={(event) => event.stopPropagation()} aria-label={`Select ${sound.name}`} />}
      <PlayButton kind="sound" id={sound.id} name={sound.name} />
      <div className="min-w-0 flex-1">
        <div className="truncate font-medium" title={sound.name}>{sound.name}</div>
        <div className="truncate text-[13px] text-muted">
          {[duration(sound.durationMs), starter ? 'Starter' : sound.format.toUpperCase(), sound.processedPath && 'Even volume'].filter(Boolean).join(', ')}
          {long && <span className="text-ink">. Long for a tag, so it may overlap your next command.</span>}
        </div>
      </div>
      {busy && <Spinner />}
      {used > 0 && !selecting && <button type="button" className="rounded-md px-2 py-1 text-[13px] text-muted hover:bg-sunken hover:text-ink" onClick={() => go('rules')}>{plural(used, 'rule')}</button>}
      {!selecting && (
        <Menu
          label={`More for ${sound.name}`}
          items={[
            {label: 'Rename', icon: <Pencil size={14} />, run: () => onOpen({kind: 'rename', sound})},
            {label: 'Add to playlist', icon: <ListPlus size={14} />, run: () => onOpen({kind: 'playlist', ids: [sound.id]})},
            ...(starter ? [] : [{label: sound.processedPath ? 'Even out volume again' : 'Even out volume', icon: <AudioLines size={14} />, run: () => void level(), disabled: tools.canLevel ? undefined : 'Needs FFmpeg. See Settings.'}]),
            {label: 'Show file', icon: <FolderOpen size={14} />, run: () => void attempt(RevealSound(sound.id))},
            {label: 'Delete', icon: <Trash2 size={14} />, danger: true, run: () => onOpen({kind: 'delete', ids: [sound.id]})},
          ]}
        />
      )}
    </li>
  );
}

function RenameDialog({sound, onClose}: {sound: core.SoundRecord; onClose: () => void}) {
  const {save} = useApp();
  const [name, setName] = useState(sound.name);
  return (
    <Dialog title="Rename sound" submit="Rename" disabled={!name.trim()} onClose={onClose} onSubmit={async () => Boolean(await save(RenameSound(sound.id, name)))}>
      <input autoFocus className="field" aria-label="Name" value={name} maxLength={80} onFocus={(event) => event.target.select()} onChange={(event) => setName(event.target.value)} />
    </Dialog>
  );
}

function DeleteDialog({ids, onClose, onDeleted}: {ids: string[]; onClose: () => void; onDeleted: () => void}) {
  const {config, save, stopPreview} = useApp();
  const rules = ids.flatMap((id) => rulesUsing(config, 'sound', id));
  const name = ids.length === 1 ? `“${config.sounds.find((sound) => sound.id === ids[0])?.name}”` : plural(ids.length, 'sound');
  return (
    <Dialog
      danger title={`Delete ${name}?`} submit="Delete" onClose={onClose}
      onSubmit={async () => {
        stopPreview();
        const deleted = Boolean(await save(DeleteSounds(ids), `Deleted ${name}.`));
        if (deleted) onDeleted();
        return deleted;
      }}
    >
      <p className="text-muted">This removes ProdTag’s copy. The file you added it from stays where it is.</p>
      {rules.length > 0 && <p className="mt-2">{rules.length === 1 ? `The rule “${rules[0].name}” uses it and will go silent.` : `${rules.length} rules use ${ids.length === 1 ? 'it' : 'them'} and will go silent.`}</p>}
    </Dialog>
  );
}

function AddToPlaylistDialog({ids, onClose, onAdded}: {ids: string[]; onClose: () => void; onAdded: () => void}) {
  const {config, save} = useApp();
  const [target, setTarget] = useState(config.playlists[0]?.id ?? '');
  if (config.playlists.length === 0) return <PlaylistEditor initialSounds={ids} onClose={() => { onClose(); onAdded(); }} />;
  return (
    <Dialog
      title={`Add ${ids.length === 1 ? 'to a playlist' : plural(ids.length, 'sound') + ' to a playlist'}`} submit="Add" onClose={onClose}
      onSubmit={async () => {
        const added = Boolean(await save(AddSoundsToPlaylist(target, ids), `Added to “${config.playlists.find((item) => item.id === target)?.name}”.`));
        if (added) onAdded();
        return added;
      }}
    >
      <select className="field" aria-label="Playlist" value={target} onChange={(event) => setTarget(event.target.value)}>
        {config.playlists.map((playlist) => <option key={playlist.id} value={playlist.id}>{playlist.name}</option>)}
      </select>
    </Dialog>
  );
}
