import { ArrowUpRight, ListMusic, Music2, Plus, Trash2 } from 'lucide-react'
import type { Playlist } from '../../bindings/musica-nativa/internal/core/models'
import type { Track } from '../../bindings/musica-nativa/internal/library/models'
import { PageHeading } from './PageHeading'
import { TrackPage } from './TrackPage'

// PlaylistPage is the grid of every playlist, with the empty state that
// invites the listener to create the first one.
export function PlaylistPage({ playlists, onOpen, onCreate }: { playlists: Playlist[]; onOpen: (id: string) => void; onCreate: () => void }) {
  return <>
    <PageHeading title="Tus playlists" subtitle="Guarda tus canciones para volver a ellas cuando quieras." action={<button className="primary-button compact-button" onClick={onCreate}><Plus size={16} /> Nueva playlist</button>} />
    {playlists.length
      ? <div className="playlist-grid">{playlists.map((playlist, index) => <button className="playlist-card" key={playlist.id} onClick={() => onOpen(playlist.id)}>
        <span className={`playlist-art playlist-art-${index % 4}`}><ListMusic size={27} strokeWidth={1.25} /></span>
        <strong>{playlist.name}</strong><small>{playlist.trackCount} {playlist.trackCount === 1 ? 'canción' : 'canciones'}</small><span className="playlist-open"><ArrowUpRight size={15} /></span>
      </button>)}</div>
      : <div className="empty-state"><div className="empty-icon"><ListMusic size={23} /></div><h2>Tu primera playlist empieza aquí.</h2><p>Junta canciones con una historia en común.</p><button className="secondary-button" onClick={onCreate}><Plus size={15} /> Crear playlist</button></div>}
  </>
}

type PlaylistDetailProps = {
  playlist: Playlist
  tracks: Track[]
  loading?: boolean
  currentPath: string
  isPlaying: boolean
  onPlay: (track: Track, list: Track[]) => void
  onFavorite: (track: Track) => void
  onQueue: (track: Track) => void
  onPlaylist: (track: Track) => void
  onRemove: (track: Track) => void
  onDelete: (playlist: Playlist) => void
  onBrowse: () => void
  onRefresh: () => void
}

// PlaylistDetail is one playlist: its songs in saved order with a way to
// remove each one, and the delete button for the playlist itself.
export function PlaylistDetail({ playlist, tracks, loading = false, currentPath, isPlaying, onPlay, onFavorite, onQueue, onPlaylist, onRemove, onDelete, onBrowse, onRefresh }: PlaylistDetailProps) {
  const count = `${tracks.length} ${tracks.length === 1 ? 'canción' : 'canciones'}`
  return <>
    <PageHeading title={playlist.name} subtitle={loading ? 'Cargando canciones…' : `${count} · guardada en este equipo.`} action={<button className="quiet-button compact-button danger-button" onClick={() => onDelete(playlist)}><Trash2 size={15} /> Eliminar playlist</button>} />
    {loading
      ? <div className="empty-state" role="status"><span className="scan-spinner" aria-hidden="true" /><p>Cargando la playlist…</p></div>
      : tracks.length
        ? <TrackPage defaultSort="order" title={playlist.name} tracks={tracks} currentPath={currentPath} isPlaying={isPlaying} onPlay={onPlay} onFavorite={onFavorite} onQueue={onQueue} onPlaylist={onPlaylist} onRemove={onRemove} onRefresh={onRefresh} onChooseFolders={() => {}} scanning={false} showHeading={false} />
        : <div className="empty-state"><div className="empty-icon"><ListMusic size={23} /></div><h2>Esta playlist está lista para llenarse.</h2><p>Desde Canciones, abre el menú de acciones y elige “Añadir a playlist”.</p><button className="secondary-button" onClick={onBrowse}><Music2 size={15} /> Ir a Canciones</button></div>}
  </>
}
