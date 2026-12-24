import { Disc3, Heart, Music2, X } from 'lucide-react'
import type { Track } from '../../bindings/musica-nativa/internal/library/models'
import { coverStyle, formatDuration } from '../lib/format'

// upNextShown is how many of the next songs the panel lists; the queue page has them all.
const upNextShown = 12

// NowPlayingPanel shows the current song large, with what plays next.
export function NowPlayingPanel({ track, queue, onPlay, onFavorite, onClose, onShowQueue }: { onShowQueue: () => void; track?: Track; queue: Track[]; onPlay: (track: Track) => void; onFavorite?: () => void; onClose: () => void }) {
  const position = track ? queue.findIndex((item) => item.path === track.path) : -1
  const remaining = position >= 0 ? queue.length - position - 1 : 0
  const upNext = position >= 0 ? queue.slice(position + 1, position + 1 + upNextShown) : []
  return <aside className="now-panel" aria-label="Reproduciendo">
    {track?.coverUrl && <div className="now-panel-glow" style={{ backgroundImage: `url("${track.coverUrl}")` }} />}
    <div className="now-panel-head"><span>Reproduciendo</span><button className="icon-button" onClick={onClose} aria-label="Ocultar el panel Reproduciendo"><X size={16} /></button></div>
    {track ? <>
      <div className="now-panel-art" style={coverStyle(track, 0)}>{track.coverUrl ? null : <Disc3 size={64} strokeWidth={1} />}</div>
      <div className="now-panel-meta">
        <div><strong>{track.title}</strong><small>{track.artist}</small><small>{track.album}</small></div>
        {onFavorite && <button className={`player-heart ${track.favorite ? 'liked' : ''}`} onClick={onFavorite} aria-label={track.favorite ? 'Quitar de favoritos' : 'Añadir a favoritos'}><Heart size={18} fill={track.favorite ? 'currentColor' : 'none'} /></button>}
      </div>
      <div className="now-panel-label"><span>A continuación</span>{remaining > upNext.length && <button className="text-button" onClick={onShowQueue}>Ver cola completa ({remaining})</button>}</div>
      {upNext.length ? <div className="up-next">{upNext.map((item, index) => <button className="up-next-row" key={`${item.id}-${index}`} onClick={() => onPlay(item)}><span className="up-next-art" style={coverStyle(item, index)}>{item.coverUrl ? null : <Music2 size={13} />}</span><span><strong>{item.title}</strong><small>{item.artist}</small></span><span className="up-next-duration">{formatDuration(item.durationSeconds)}</span></button>)}</div> : <p className="now-panel-empty">No hay más canciones en la cola.</p>}
    </> : <div className="now-panel-idle"><Disc3 size={44} strokeWidth={1.1} /><p>Elige una canción y aquí verás su portada y lo que sigue.</p></div>}
  </aside>
}
