import {useMemo, useRef, useState} from 'react';
import {ListMusic, Pencil, Play, Plus, Save, Shuffle, Trash2, X} from 'lucide-react';
import {
  AddSoundsToPlaylist,
  CreatePlaylist,
  DeletePlaylist,
  GetPlaylistPreviewDataURL,
  UpdatePlaylist,
} from '../../wailsjs/go/main/App';
import {Badge} from '../components/Badge';
import {Button} from '../components/Button';
import {Card} from '../components/Card';
import {ConfirmDialog} from '../components/ConfirmDialog';
import {EmptyState} from '../components/EmptyState';
import {Toast, ToastState} from '../components/Toast';
import {AppConfig, ConfigSnapshot, PlaylistRecord} from '../types/app';

type PlaylistForm = {
  id: string;
  name: string;
  soundIds: string[];
  shuffleEnabled: boolean;
  avoidImmediateRepeat: boolean;
};

const emptyForm: PlaylistForm = {
  id: '',
  name: '',
  soundIds: [],
  shuffleEnabled: true,
  avoidImmediateRepeat: true,
};

export function PlaylistPanel({config, onConfigUpdated}: {config: AppConfig; onConfigUpdated: (snapshot: ConfigSnapshot) => void}) {
  const [form, setForm] = useState<PlaylistForm | null>(null);
  const [confirmPlaylist, setConfirmPlaylist] = useState<PlaylistRecord | null>(null);
  const [busyId, setBusyId] = useState<string | null>(null);
  const [playingId, setPlayingId] = useState<string | null>(null);
  const [toast, setToast] = useState<ToastState | null>(null);
  const audioRef = useRef<HTMLAudioElement | null>(null);
  const soundsById = useMemo(() => new Map(config.sounds.map((sound) => [sound.id, sound])), [config.sounds]);

  function editPlaylist(playlist: PlaylistRecord) {
    setForm({
      id: playlist.id,
      name: playlist.name,
      soundIds: playlist.soundIds.filter((id) => soundsById.has(id)),
      shuffleEnabled: playlist.shuffleEnabled,
      avoidImmediateRepeat: playlist.avoidImmediateRepeat,
    });
  }

  async function savePlaylist() {
    if (!form?.name.trim()) {
      setToast({message: 'Playlist name is required', tone: 'rose'});
      return;
    }
    setBusyId(form.id || 'new');
    try {
      const request = {...form, name: form.name.trim()};
      const snapshot = form.id ? await UpdatePlaylist(request) : await CreatePlaylist(request);
      onConfigUpdated(snapshot as ConfigSnapshot);
      setForm(null);
      setToast({message: form.id ? 'Playlist updated' : 'Playlist created', tone: 'green'});
    } catch (error) {
      setToast({message: failureMessage(error), tone: 'rose'});
    } finally {
      setBusyId(null);
    }
  }

  async function deletePlaylist() {
    if (!confirmPlaylist) return;
    setBusyId(confirmPlaylist.id);
    try {
      const snapshot = await DeletePlaylist(confirmPlaylist.id);
      onConfigUpdated(snapshot as ConfigSnapshot);
      setConfirmPlaylist(null);
      setToast({message: 'Playlist deleted. Referencing rules were kept.', tone: 'green'});
    } catch (error) {
      setToast({message: failureMessage(error), tone: 'rose'});
    } finally {
      setBusyId(null);
    }
  }

  async function previewPlaylist(playlist: PlaylistRecord) {
    setPlayingId(playlist.id);
    try {
      stopPreview();
      setPlayingId(playlist.id);
      const dataURL = await GetPlaylistPreviewDataURL(playlist.id);
      const audio = new Audio(dataURL);
      audio.volume = Math.max(0, Math.min(1, config.playbackVolume / 100));
      audioRef.current = audio;
      audio.addEventListener('ended', () => setPlayingId(null), {once: true});
      await audio.play();
    } catch (error) {
      setPlayingId(null);
      setToast({message: failureMessage(error), tone: 'rose'});
    }
  }

  function stopPreview() {
    audioRef.current?.pause();
    audioRef.current = null;
    setPlayingId(null);
  }

  return (
    <div className="space-y-4">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <h2 className="text-base font-semibold">Playlists</h2>
          <p className="mt-1 text-sm text-neutral-500">Group existing sounds and choose one at runtime.</p>
        </div>
        <Button leftIcon={<Plus size={16} />} onClick={() => setForm({...emptyForm})} variant="secondary">New playlist</Button>
      </div>
      {toast && <Toast toast={toast} onDismiss={() => setToast(null)} />}
      {config.playlists.length === 0 ? (
        <Card><EmptyState icon={<ListMusic size={20} />} title="No playlists yet" body="Create a playlist to rotate several producer tags from one rule." /></Card>
      ) : (
        <div className="grid gap-4">
          {config.playlists.map((playlist) => {
            const validSounds = playlist.soundIds.map((id) => soundsById.get(id)).filter(Boolean);
            return (
              <Card className="p-4" key={playlist.id}>
                <div className="flex flex-wrap items-start justify-between gap-4">
                  <div className="min-w-0 flex-1">
                    <div className="flex flex-wrap items-center gap-2">
                      <ListMusic className="text-amber-700" size={18} />
                      <h3 className="truncate text-base font-semibold">{playlist.name}</h3>
                      <Badge tone={validSounds.length ? 'green' : 'amber'}>{validSounds.length} sound{validSounds.length === 1 ? '' : 's'}</Badge>
                      {playlist.shuffleEnabled && <Badge><Shuffle size={13} /> Shuffle</Badge>}
                      {playlist.avoidImmediateRepeat && <Badge>Avoid repeat</Badge>}
                    </div>
                    <p className="mt-2 truncate text-sm text-neutral-500">
                      {validSounds.length ? validSounds.map((sound) => sound?.name).join(', ') : 'Empty playlist. Add sounds before using it.'}
                    </p>
                  </div>
                  <div className="flex shrink-0 flex-wrap gap-2">
                    <Button disabled={!validSounds.length} isLoading={playingId === playlist.id} leftIcon={<Play size={15} />} onClick={() => previewPlaylist(playlist)} variant="success">Preview</Button>
                    <Button leftIcon={<Pencil size={15} />} onClick={() => editPlaylist(playlist)} variant="ghost">Edit</Button>
                    <Button disabled={busyId === playlist.id} leftIcon={<Trash2 size={15} />} onClick={() => setConfirmPlaylist(playlist)} variant="danger">Delete</Button>
                  </div>
                </div>
              </Card>
            );
          })}
        </div>
      )}

      {form && (
        <div className="modal-backdrop">
          <section aria-modal="true" className="rule-modal-panel" role="dialog">
            <div className="flex items-start justify-between gap-4">
              <div><h2 className="text-lg font-semibold">{form.id ? 'Edit playlist' : 'New playlist'}</h2><p className="mt-1 text-sm text-neutral-500">References only. Your sound files are not duplicated.</p></div>
              <Button leftIcon={<X size={16} />} onClick={() => setForm(null)} variant="ghost">Cancel</Button>
            </div>
            <label className="mt-5 grid gap-2">
              <span className="text-sm font-semibold text-neutral-700">Playlist name</span>
              <input autoFocus className="rounded-lg border border-neutral-300 bg-white px-3 py-2 text-sm outline-none focus:border-neutral-950" onChange={(event) => setForm({...form, name: event.target.value})} placeholder="Success rotation" value={form.name} />
            </label>
            <div className="mt-4 grid gap-2">
              <div className="text-sm font-semibold text-neutral-700">Sounds</div>
              <div className="max-h-56 overflow-y-auto rounded-lg border border-neutral-200 bg-neutral-50 p-2">
                {config.sounds.length === 0 ? <p className="p-2 text-sm text-neutral-500">No sounds are available yet.</p> : config.sounds.map((sound) => (
                  <label className="flex items-center gap-3 rounded-lg px-2 py-2 text-sm hover:bg-white" key={sound.id}>
                    <input checked={form.soundIds.includes(sound.id)} className="h-4 w-4 accent-neutral-950" onChange={(event) => setForm({...form, soundIds: event.target.checked ? [...form.soundIds, sound.id] : form.soundIds.filter((id) => id !== sound.id)})} type="checkbox" />
                    <span className="min-w-0 flex-1 truncate font-medium">{sound.name}</span><Badge tone={sound.status === 'ready' ? 'green' : 'neutral'}>{sound.status}</Badge>
                  </label>
                ))}
              </div>
            </div>
            <div className="mt-4 grid gap-3 sm:grid-cols-2">
              <OptionToggle checked={form.shuffleEnabled} label="Shuffle selection" onChange={(shuffleEnabled) => setForm({...form, shuffleEnabled})} />
              <OptionToggle checked={form.avoidImmediateRepeat} label="Avoid immediate repeat" onChange={(avoidImmediateRepeat) => setForm({...form, avoidImmediateRepeat})} />
            </div>
            <div className="mt-5 flex justify-end gap-2">
              <Button onClick={() => setForm(null)} variant="ghost">Cancel</Button>
              <Button isLoading={busyId === (form.id || 'new')} leftIcon={<Save size={16} />} onClick={savePlaylist}>{form.id ? 'Save playlist' : 'Create playlist'}</Button>
            </div>
          </section>
        </div>
      )}
      {confirmPlaylist && <ConfirmDialog body={`Delete "${confirmPlaylist.name}"? Its sounds stay in the library. Rules using it will show a missing playlist warning.`} confirmLabel="Delete playlist" isConfirming={busyId === confirmPlaylist.id} onCancel={() => setConfirmPlaylist(null)} onConfirm={deletePlaylist} title="Delete playlist?" />}
    </div>
  );
}

export function AddToPlaylistDialog({config, soundIds, onCancel, onConfigUpdated}: {config: AppConfig; soundIds: string[]; onCancel: () => void; onConfigUpdated: (snapshot: ConfigSnapshot) => void}) {
  const [playlistId, setPlaylistId] = useState('');
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');
  async function add() {
    if (!playlistId) return;
    setBusy(true);
    setError('');
    try { onConfigUpdated(await AddSoundsToPlaylist(playlistId, soundIds) as ConfigSnapshot); onCancel(); } catch (reason) { setError(failureMessage(reason)); } finally { setBusy(false); }
  }
  return <div className="modal-backdrop"><section aria-modal="true" className="rule-modal-panel" role="dialog"><h2 className="text-lg font-semibold">Add to playlist</h2><p className="mt-1 text-sm text-neutral-500">Add {soundIds.length} selected sound{soundIds.length === 1 ? '' : 's'} without duplicating files.</p><select className="mt-5 w-full rounded-lg border border-neutral-300 bg-white px-3 py-2 text-sm" onChange={(event) => setPlaylistId(event.target.value)} value={playlistId}><option value="">Choose a playlist...</option>{config.playlists.map((playlist) => <option key={playlist.id} value={playlist.id}>{playlist.name}</option>)}</select>{error && <p className="mt-3 rounded-lg bg-rose-50 px-3 py-2 text-sm text-rose-700">{error}</p>}<div className="mt-5 flex justify-end gap-2"><Button onClick={onCancel} variant="ghost">Cancel</Button><Button disabled={!playlistId} isLoading={busy} onClick={add}>Add sounds</Button></div></section></div>;
}

function OptionToggle({checked, label, onChange}: {checked: boolean; label: string; onChange: (checked: boolean) => void}) {
  return <label className="flex items-center gap-3 rounded-lg border border-neutral-200 bg-neutral-50 px-3 py-3 text-sm font-medium"><input checked={checked} className="h-4 w-4 accent-neutral-950" onChange={(event) => onChange(event.target.checked)} type="checkbox" />{label}</label>;
}

function failureMessage(error: unknown) {
  if (error instanceof Error) return `Failed: ${error.message}`;
  if (typeof error === 'string') return `Failed: ${error}`;
  return 'Failed: something went wrong';
}
