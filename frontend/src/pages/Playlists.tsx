import {useState} from 'react';
import {ArrowDown, ArrowUp, Pencil, Trash2} from 'lucide-react';
import {DeletePlaylist, SavePlaylist} from '../../wailsjs/go/main/App';
import {core, main} from '../../wailsjs/go/models';
import {Dialog} from '../components/Dialog';
import {Menu} from '../components/Menu';
import {Empty, IconButton, PlayButton, Segmented, Toggle} from '../components/ui';
import {useApp} from '../lib/app';
import {plural} from '../lib/format';
import {rulesUsing} from '../lib/rules';

export function Playlists() {
  const {config} = useApp();
  const [editing, setEditing] = useState<core.PlaylistRecord | null>(null);
  const [deleting, setDeleting] = useState<core.PlaylistRecord | null>(null);
  if (config.playlists.length === 0) {
    return <Empty title="Keep it fresh" detail="A playlist plays a different sound each time its rule matches, so you never tire of one clip." />;
  }
  return (
    <>
      <ul className="group-box">
        {config.playlists.map((playlist) => (
          <li key={playlist.id} className="row row-hover">
            <PlayButton kind="playlist" id={playlist.id} name={playlist.name} disabled={playlist.soundIds.length === 0} />
            <button type="button" className="min-w-0 flex-1 text-left" onClick={() => setEditing(playlist)}>
              <div className="truncate font-medium">{playlist.name}</div>
              <div className="text-[13px] text-muted">
                {playlist.soundIds.length === 0 ? 'Empty, so its rules stay silent' : `${plural(playlist.soundIds.length, 'sound')}, ${!playlist.shuffleEnabled ? 'in order' : playlist.avoidImmediateRepeat ? 'random without repeats' : 'random'}`}
              </div>
            </button>
            <Menu
              label={`More for ${playlist.name}`}
              items={[
                {label: 'Edit', icon: <Pencil size={14} />, run: () => setEditing(playlist)},
                {label: 'Delete', icon: <Trash2 size={14} />, danger: true, run: () => setDeleting(playlist)},
              ]}
            />
          </li>
        ))}
      </ul>
      {editing && <PlaylistEditor playlist={editing} onClose={() => setEditing(null)} />}
      {deleting && <DeletePlaylistDialog playlist={deleting} onClose={() => setDeleting(null)} />}
    </>
  );
}

function DeletePlaylistDialog({playlist, onClose}: {playlist: core.PlaylistRecord; onClose: () => void}) {
  const {config, save} = useApp();
  const rules = rulesUsing(config, 'playlist', playlist.id).length;
  return (
    <Dialog danger title={`Delete “${playlist.name}”?`} submit="Delete" onClose={onClose} onSubmit={async () => Boolean(await save(DeletePlaylist(playlist.id), `Deleted “${playlist.name}”.`))}>
      <p className="text-muted">Its sounds stay in your library.{rules > 0 && ` ${plural(rules, 'rule')} will go silent.`}</p>
    </Dialog>
  );
}

export function PlaylistEditor({playlist, initialSounds = [], onClose}: {playlist?: core.PlaylistRecord; initialSounds?: string[]; onClose: () => void}) {
  const {config, save} = useApp();
  const [name, setName] = useState(playlist?.name ?? '');
  const [random, setRandom] = useState(playlist?.shuffleEnabled ?? true);
  const [avoidRepeat, setAvoidRepeat] = useState(playlist?.avoidImmediateRepeat ?? true);
  const [ids, setIds] = useState<string[]>((playlist?.soundIds ?? initialSounds).filter((id) => config.sounds.some((sound) => sound.id === id)));

  const move = (index: number, step: number) => setIds((list) => {
    const next = [...list];
    [next[index], next[index + step]] = [next[index + step], next[index]];
    return next;
  });
  // Chosen sounds come first, in playing order.
  const sounds = [...ids.map((id) => config.sounds.find((sound) => sound.id === id)!), ...config.sounds.filter((sound) => !ids.includes(sound.id))];

  return (
    <Dialog
      width={480} title={playlist ? 'Edit playlist' : 'New playlist'} submit={playlist ? 'Save' : 'Create'} disabled={!name.trim() || ids.length === 0} onClose={onClose}
      onSubmit={async () => Boolean(await save(SavePlaylist(main.PlaylistRequest.createFrom({id: playlist?.id ?? '', name, soundIds: ids, shuffleEnabled: random, avoidImmediateRepeat: avoidRepeat})), playlist ? undefined : `Created “${name.trim()}”.`))}
    >
      <label className="block">
        <span className="mb-1 block text-[13px] font-medium">Name</span>
        <input autoFocus className="field" value={name} maxLength={80} placeholder="Victory laps" onChange={(event) => setName(event.target.value)} />
      </label>
      <div className="mt-4 flex items-center justify-between">
        <span className="text-[13px] font-medium">Play</span>
        <Segmented label="Order" value={random ? 'random' : 'order'} onChange={(value) => setRandom(value === 'random')} options={[{id: 'random', label: 'At random'}, {id: 'order', label: 'In order'}]} />
      </div>
      {random && (
        <div className="mt-3 flex items-center justify-between">
          <span className="text-[13px] font-medium">Never the same sound twice in a row</span>
          <Toggle label="Never the same sound twice in a row" on={avoidRepeat} onChange={setAvoidRepeat} />
        </div>
      )}
      <div className="mb-1 mt-4 text-[13px] font-medium">Sounds</div>
      <ul className="max-h-64 divide-y divide-line overflow-y-auto rounded-lg border border-line">
        {sounds.map((sound, index) => {
          const chosen = ids.includes(sound.id);
          return (
            <li key={sound.id} className="flex h-11 items-center gap-3 px-3">
              <label className="flex min-w-0 flex-1 items-center gap-3">
                <input type="checkbox" className="size-4 accent-[var(--ink)]" checked={chosen} onChange={() => setIds((list) => (chosen ? list.filter((id) => id !== sound.id) : [...list, sound.id]))} />
                <span className="truncate">{sound.name}</span>
              </label>
              {chosen && !random && (
                <span className="flex">
                  <IconButton label={`Move ${sound.name} up`} disabled={index === 0} onClick={() => move(index, -1)}><ArrowUp size={14} /></IconButton>
                  <IconButton label={`Move ${sound.name} down`} disabled={index === ids.length - 1} onClick={() => move(index, 1)}><ArrowDown size={14} /></IconButton>
                </span>
              )}
              <PlayButton kind="sound" id={sound.id} name={sound.name} />
            </li>
          );
        })}
      </ul>
    </Dialog>
  );
}
