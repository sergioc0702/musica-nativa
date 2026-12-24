import { memo, useCallback, useMemo, useRef, useState, type ReactNode } from 'react'
import { ChevronDown, ChevronUp, Clock3, Ellipsis, FolderPlus, Heart, ListMusic, Music2, Play, Plus, RefreshCw, Search, Shuffle, Trash2 } from 'lucide-react'
import type { Track } from '../../bindings/musica-nativa/internal/library/models'
import { rowCoverStyle, formatDuration } from '../lib/format'
import { formatLength, sortNames, sortTracks, type SortKey } from '../lib/trackSort'
import { useVirtualList } from '../lib/virtualList'
import { PageHeading } from './PageHeading'

type TrackPageProps = {
  title: string
  tracks: Track[]
  currentPath: string
  isPlaying: boolean
  onPlay: (track: Track, list: Track[]) => void
  onShuffle?: (list: Track[]) => void
  onFavorite: (track: Track) => void
  onQueue: (track: Track) => void
  onPlaylist: (track: Track) => void
  /** When set, each row's menu offers "Quitar de la playlist". */
  onRemove?: (track: Track) => void
  onRefresh: () => void
  onChooseFolders: () => void
  scanning: boolean
  showHeading?: boolean
  manageLibrary?: boolean
  defaultSort?: SortKey
  toolbar?: boolean
  albumView?: boolean
  /** The active search text, when the list is filtered. Empty string (or omitted) means the library itself is empty. */
  searching?: string
  onClearSearch?: () => void
}

// TrackPage is the sortable song table shared by Canciones, Favoritos, albums,
// artists and playlists. Each variant hides the pieces it does not need.
export function TrackPage({ title, tracks, currentPath, isPlaying, onPlay, onShuffle, onFavorite, onQueue, onPlaylist, onRemove, onRefresh, onChooseFolders, scanning, showHeading = true, manageLibrary = false, defaultSort = 'title', toolbar = true, albumView = false, searching = '', onClearSearch }: TrackPageProps) {
  const [sort, setSort] = useState<{ key: SortKey; descending: boolean }>({ key: defaultSort, descending: false })
  const sorted = useMemo(() => sortTracks(tracks, sort.key, sort.descending), [tracks, sort])
  const firstPlayable = sorted.find((track) => track.available)
  const totalSeconds = tracks.reduce((total, track) => total + (track.durationSeconds || 0), 0)
  const actions = useRef({ onPlay, onFavorite, onQueue, onPlaylist, onRemove })
  actions.current = { onPlay, onFavorite, onQueue, onPlaylist, onRemove }
  const currentTracks = useRef(sorted)
  currentTracks.current = sorted
  const playTrack = useCallback((track: Track) => actions.current.onPlay(track, currentTracks.current), [])
  const favoriteTrack = useCallback((track: Track) => actions.current.onFavorite(track), [])
  const queueTrack = useCallback((track: Track) => actions.current.onQueue(track), [])
  const playlistTrack = useCallback((track: Track) => actions.current.onPlaylist(track), [])
  const removeTrack = useCallback((track: Track) => actions.current.onRemove?.(track), [])
  const { listRef, range, onFocusCapture } = useVirtualList<HTMLTableSectionElement>(sorted.length, 57)
  const sortBy = (key: SortKey) => setSort((current) => (current.key === key ? { key, descending: !current.descending } : { key, descending: false }))
  const header = (key: SortKey, label: ReactNode, className = '') => <th className={className} aria-sort={sort.key === key ? (sort.descending ? 'descending' : 'ascending') : undefined}>
    <button className={`sort-button ${sort.key === key ? 'active' : ''}`} onClick={() => sortBy(key)} aria-label={`Ordenar por ${sortNames[key].toLowerCase()}`}>{label}{sort.key === key && (sort.descending ? <ChevronDown size={13} /> : <ChevronUp size={13} />)}</button>
  </th>
  return <>
    {showHeading && <PageHeading title={title} subtitle={`${tracks.length} ${tracks.length === 1 ? 'canción' : 'canciones'} · ${formatLength(totalSeconds)}`} />}
    {toolbar && tracks.length > 0 && <div className="track-toolbar">
      <button className="toolbar-play" disabled={!firstPlayable} onClick={() => firstPlayable && onPlay(firstPlayable, sorted)} aria-label={`Reproducir ${title}`} title="Reproducir"><Play size={22} fill="currentColor" className="play-icon" /></button>
      {onShuffle && <button className="secondary-button" onClick={() => onShuffle(sorted)}><Shuffle size={15} /> Aleatorio</button>}
      <label className="sort-select"><span>Ordenar por</span>
        <select value={sort.key} onChange={(event) => setSort({ key: event.target.value as SortKey, descending: false })}>
          {(Object.keys(sortNames) as SortKey[]).filter((key) => key !== 'order' || defaultSort === 'order').map((key) => <option key={key} value={key}>{sortNames[key]}</option>)}
        </select>
      </label>
      {manageLibrary && <div className="toolbar-library">
        <button className="quiet-button compact-button" onClick={onRefresh} disabled={scanning}><RefreshCw className={scanning ? 'spinning' : ''} size={15} />{scanning ? 'Actualizando' : 'Actualizar'}</button>
        <button className="quiet-button compact-button" onClick={onChooseFolders}><FolderPlus size={15} /> Añadir carpeta</button>
      </div>}
    </div>}
    {tracks.length ? <div className="track-table-wrap" role="region" aria-label="Canciones; desplázate horizontalmente para ver todas las columnas" tabIndex={0}><table className="track-table" aria-rowcount={sorted.length + 1}><thead><tr><th className="number-col">#</th>{header('title', 'Título')}{!albumView && header('album', 'Álbum')}{header('duration', <Clock3 size={14} />, 'duration-col')}<th><span className="sr-only">Acciones</span></th></tr></thead><tbody ref={listRef} onFocusCapture={onFocusCapture}>
      {range.before > 0 && <tr aria-hidden="true"><td colSpan={albumView ? 4 : 5} style={{ height: range.before, padding: 0, border: 0 }} /></tr>}
      {sorted.slice(range.start, range.end).map((track, offset) => {
        const index = range.start + offset
        const current = currentPath === track.path
        return <TrackRow key={track.id} track={track} index={index} albumView={albumView} current={current} isPlaying={current && isPlaying}
          onPlay={playTrack} onFavorite={favoriteTrack} onQueue={queueTrack} onPlaylist={playlistTrack} onRemove={onRemove ? removeTrack : undefined} />
      })}
      {range.after > 0 && <tr aria-hidden="true"><td colSpan={albumView ? 4 : 5} style={{ height: range.after, padding: 0, border: 0 }} /></tr>}
    </tbody></table></div> : searching
      ? <div className="empty-state"><div className="empty-icon"><Search size={23} /></div><h2>Sin resultados para “{searching}”.</h2><p>Prueba con otro título, artista o álbum, o revisa cómo está escrito.</p>{onClearSearch && <button className="secondary-button" onClick={onClearSearch}>Borrar búsqueda</button>}</div>
      : <div className="empty-state"><div className="empty-icon"><Music2 size={23} /></div><h2>Aquí todavía no hay canciones.</h2><p>Añade una carpeta con música y Música Nativa leerá tus archivos sin moverlos.</p><button className="secondary-button" onClick={onChooseFolders}><FolderPlus size={15} /> Añadir carpeta</button></div>}
  </>
}

type TrackRowProps = {
  track: Track
  index: number
  albumView: boolean
  current: boolean
  isPlaying: boolean
  onPlay: (track: Track) => void
  onFavorite: (track: Track) => void
  onQueue: (track: Track) => void
  onPlaylist: (track: Track) => void
  onRemove?: (track: Track) => void
}

const TrackRow = memo(function TrackRow({ track, index, albumView, current, isPlaying, onPlay, onFavorite, onQueue, onPlaylist, onRemove }: TrackRowProps) {
  const play = () => track.available && onPlay(track)
  return <tr data-virtual-item="" data-virtual-index={index} aria-rowindex={index + 2} className={`${current ? 'current' : ''} ${track.available ? '' : 'missing'}`} onDoubleClick={play}>
    <td className="row-number"><button className="row-play" onClick={play} aria-label={`Reproducir ${track.title}`}>{current ? <span className={`listening-bars ${isPlaying ? 'live' : ''}`} aria-hidden="true"><i /><i /><i /></span> : <span className="row-index">{String(albumView && track.trackNumber ? track.trackNumber : index + 1).padStart(2, '0')}</span>}<Play size={14} fill="currentColor" /></button></td>
    <td><button className="track-cell" onClick={play}><span className="table-cover" style={rowCoverStyle(track, index)}>{track.coverUrl ? null : <Music2 size={14} />}</span><span className="table-title"><strong>{track.title}{track.format && track.format !== 'MP3' && <span className="quality-tag">{track.format}</span>}</strong><small>{track.artist}{!track.available && <em> · Archivo no disponible</em>}</small></span></button></td>
    {!albumView && <td className="album-cell">{track.album}</td>}
    <td className="duration-cell">{formatDuration(track.durationSeconds)}</td>
    <td><div className="row-actions"><button className={`row-icon ${track.favorite ? 'liked' : ''}`} onClick={() => onFavorite(track)} aria-label={track.favorite ? 'Quitar de favoritos' : 'Añadir a favoritos'}><Heart size={15} fill={track.favorite ? 'currentColor' : 'none'} /></button><button className="row-icon" onClick={() => onQueue(track)} aria-label="Añadir a la cola"><Plus size={16} /></button><TrackMenu onPlaylist={() => onPlaylist(track)} onQueue={() => onQueue(track)} onRemove={onRemove ? () => onRemove(track) : undefined} /></div></td>
  </tr>
})

function TrackMenu({ onPlaylist, onQueue, onRemove }: { onPlaylist: () => void; onQueue: () => void; onRemove?: () => void }) {
  const [open, setOpen] = useState(false)
  return <div className="track-menu" onKeyDown={(event) => { if (open && event.key === 'Escape') { event.stopPropagation(); setOpen(false) } }}>
    <button className="row-icon" onClick={() => setOpen((value) => !value)} aria-label="Más acciones" aria-haspopup="menu" aria-expanded={open}><Ellipsis size={17} /></button>
    {open && <>
      <button className="menu-dismiss" onClick={() => setOpen(false)} aria-label="Cerrar menú" tabIndex={-1} />
      <div className="track-menu-pop" role="menu">
        <button role="menuitem" onClick={() => { onQueue(); setOpen(false) }}><Plus size={14} /> Añadir a la cola</button>
        <button role="menuitem" onClick={() => { onPlaylist(); setOpen(false) }}><ListMusic size={14} /> Añadir a playlist</button>
        {onRemove && <button role="menuitem" className="danger" onClick={() => { onRemove(); setOpen(false) }}><Trash2 size={14} /> Quitar de la playlist</button>}
      </div>
    </>}
  </div>
}
