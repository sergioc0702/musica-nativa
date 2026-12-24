import { memo, useCallback, useRef } from 'react'
import { Music2, Shuffle, X } from 'lucide-react'
import type { Track } from '../../bindings/musica-nativa/internal/library/models'
import { rowCoverStyle, formatDuration } from '../lib/format'
import { useVirtualList } from '../lib/virtualList'

// QueuePage is what plays next in this session. It lives in the floating
// panel on narrow windows and can be shown with a close button elsewhere.
export function QueuePage({ tracks, currentPath, onPlay, onClose }: { tracks: Track[]; currentPath: string; onPlay: (track: Track) => void; onClose?: () => void }) {
  const playRef = useRef(onPlay)
  playRef.current = onPlay
  const playTrack = useCallback((track: Track) => playRef.current(track), [])
  const { listRef, range, onFocusCapture } = useVirtualList<HTMLDivElement>(tracks.length, 63)
  return <div className={onClose ? 'queue-panel' : ''}>
    <div className="queue-heading"><h2>Cola de reproducción</h2>{onClose && <button className="icon-button" onClick={onClose} aria-label="Cerrar cola"><X size={17} /></button>}</div>
    <p className="queue-caption">{tracks.length} canciones · solo para esta sesión</p>
    {tracks.length
      ? <div className="queue-list" ref={listRef} onFocusCapture={onFocusCapture}>
        {range.before > 0 && <div aria-hidden="true" style={{ height: range.before }} />}
        {tracks.slice(range.start, range.end).map((track, offset) => {
          const index = range.start + offset
          return <QueueRow key={`${track.id}-${index}`} track={track} index={index} total={tracks.length} current={track.path === currentPath} onPlay={playTrack} />
        })}
        {range.after > 0 && <div aria-hidden="true" style={{ height: range.after }} />}
      </div>
      : <div className="queue-empty"><span className="empty-icon"><Shuffle size={21} /></span><p>Reproduce una canción para empezar a llenar tu cola.</p></div>}
  </div>
}

type QueueRowProps = { track: Track; index: number; total: number; current: boolean; onPlay: (track: Track) => void }

const QueueRow = memo(function QueueRow({ track, index, total, current, onPlay }: QueueRowProps) {
  return <button data-virtual-item="" data-virtual-index={index} className={`queue-row ${current ? 'current' : ''}`} aria-label={`${index + 1} de ${total}: ${track.title}, ${track.artist}`} onClick={() => onPlay(track)}>
    <span className="queue-index">{String(index + 1).padStart(2, '0')}</span>
    <span className="queue-cover" style={rowCoverStyle(track, index)}>{track.coverUrl ? null : <Music2 size={14} />}</span>
    <span><strong>{track.title}</strong><small>{track.artist}</small></span>
    <span className="queue-duration">{formatDuration(track.durationSeconds)}</span>
  </button>
})
