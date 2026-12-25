import type { FormEvent } from 'react'
import { ArrowUpRight, ListMusic, Plus } from 'lucide-react'
import type { AppState } from '../../bindings/musica-nativa/internal/core/models'
import { Dialog } from './Dialog'

type CreatePlaylistDialogProps = {
  open: boolean
  name: string
  targetTitle?: string
  onName: (name: string) => void
  onSubmit: (event: FormEvent) => void
  onClose: () => void
}

// CreatePlaylistDialog names a new playlist. When it was opened from a song,
// the song is added as soon as the playlist exists.
export function CreatePlaylistDialog({ open, name, targetTitle, onName, onSubmit, onClose }: CreatePlaylistDialogProps) {
  return <Dialog open={open} onClose={onClose} title="Crea un espacio propio." icon={<ListMusic size={19} />}>
    <form className="dialog-form" onSubmit={onSubmit}>
      <p>{targetTitle ? `Una playlist nueva para guardar “${targetTitle}” y las canciones que quieras.` : 'Una playlist para el momento, el viaje o el estado de ánimo.'}</p>
      <input className="dialog-input" data-autofocus value={name} onChange={(event) => onName(event.target.value)} placeholder="Nombre de la playlist" aria-label="Nombre de la playlist" maxLength={60} />
      <button className="primary-button full-button" type="submit" disabled={!name.trim()}>Crear playlist <ArrowUpRight size={16} /></button>
    </form>
  </Dialog>
}

type PlaylistPickerDialogProps = {
  open: boolean
  trackTitle: string
  playlists: AppState['playlists']
  onChoose: (playlistID: string) => void
  onCreateNew: () => void
  onClose: () => void
}

// PlaylistPickerDialog lists the playlists a song can be added to, with a
// shortcut to create a new one.
export function PlaylistPickerDialog({ open, trackTitle, playlists, onChoose, onCreateNew, onClose }: PlaylistPickerDialogProps) {
  return <Dialog open={open} onClose={onClose} title="Añade a una playlist." icon={<ListMusic size={19} />} className="playlist-picker">
    <p>{trackTitle}</p>
    <div className="playlist-picker-list">
      {playlists.map((playlist, index) => <button key={playlist.id} type="button" data-autofocus={index === 0 ? '' : undefined} onClick={() => onChoose(playlist.id)}>
        <ListMusic size={15} /><span>{playlist.name}</span><ArrowUpRight size={14} />
      </button>)}
    </div>
    <button type="button" className="quiet-button full-button" onClick={onCreateNew}><Plus size={15} /> Crear una nueva playlist</button>
  </Dialog>
}
