import { useEffect, useRef, useState, type CSSProperties } from 'react'
import { Disc3, Heart, MicVocal, PanelRight, Pause, Play, Repeat, Repeat1, Shuffle, SkipBack, SkipForward, SlidersVertical, TriangleAlert, Volume1, Volume2, VolumeX } from 'lucide-react'
import type { Track } from '../../bindings/musica-nativa/internal/library/models'
import type { PlayMode } from '../../bindings/musica-nativa/internal/core/models'
import { useCoverColor } from '../lib/coverColor'
import { coverStyle, formatTime } from '../lib/format'
import { usePlayback } from '../lib/playback'

type PlayerBarProps = {
  track?: Track
  onToggle: () => void
  onNext: () => void
  onPrevious: () => void
  onSeek: (value: number) => Promise<unknown>
  onVolume: (value: number) => void
  onFavorite?: () => void
  onArtist: (track: Track) => void
  onAlbum: (track: Track) => void
  lyricsOpen: boolean
  onLyrics: () => void
  eqOpen: boolean
  onEqualizer: () => void
  panelOpen: boolean
  onTogglePanel: () => void
  playMode: PlayMode
  onShuffle: () => void
  onRepeat: () => void
}

// PlayerBar is the bar at the bottom: what plays now, transport controls, and
// the shortcuts to the lyrics, equalizer and now-playing panel.
export function PlayerBar({ track, onToggle, onNext, onPrevious, onSeek, onVolume, onFavorite, onArtist, onAlbum, lyricsOpen, onLyrics, eqOpen, onEqualizer, panelOpen, onTogglePanel, playMode, onShuffle, onRepeat }: PlayerBarProps) {
  const repeatLabel = playMode.repeat === 'one' ? 'Repetir: esta canción' : playMode.repeat === 'all' ? 'Repetir: toda la cola' : 'Repetir: desactivado'
  const playback = usePlayback((current) => current)
  const tint = useCoverColor(track?.coverUrl)
  // The volume to go back to when the sound is turned on again.
  const unmuted = useRef(playback.volume > 0 ? playback.volume : 60)
  if (playback.volume > 0) unmuted.current = playback.volume
  const VolumeIcon = playback.volume === 0 ? VolumeX : playback.volume < 50 ? Volume1 : Volume2
  return <footer className={`player-bar ${playback.isPlaying ? 'is-playing' : ''}`} style={tint ? { '--tint': tint } as CSSProperties : undefined}>
    <span className="player-glow" aria-hidden="true" />
    <div className="now-playing">
      <button className="player-cover" style={coverStyle(track, 0)} onClick={onTogglePanel} aria-label="Ver lo que suena y lo que sigue" title="Reproduciendo y cola">{track?.coverUrl ? null : <Disc3 size={24} strokeWidth={1.2} />}</button>
      <span className="now-playing-text">
        <strong title={track?.title}>{track?.title || 'Elige lo que quieres escuchar'}</strong>
        {track ? <span className="now-playing-meta">
          <button className="meta-link" onClick={() => onArtist(track)} title={`Ver ${track.artist}`}>{track.artist}</button>
          <span aria-hidden="true">·</span>
          <button className="meta-link" onClick={() => onAlbum(track)} title={`Ver ${track.album}`}>{track.album}</button>
        </span> : <small>Pulsa reproducir y empieza tu música</small>}
      </span>
      {onFavorite && <button className={`player-heart ${track?.favorite ? 'liked' : ''}`} onClick={onFavorite} aria-label={track?.favorite ? 'Quitar de favoritos' : 'Añadir a favoritos'} title={track?.favorite ? 'Quitar de favoritos' : 'Añadir a favoritos'}><Heart size={17} fill={track?.favorite ? 'currentColor' : 'none'} /></button>}
    </div>
    <div className="player-center">
      <div className="transport-controls">
        <button className={`transport-subtle mode-button ${playMode.shuffle ? 'active' : ''}`} onClick={onShuffle} aria-pressed={playMode.shuffle} aria-label="Aleatorio" title="Aleatorio (S)"><Shuffle size={17} /></button>
        <button className="transport-subtle transport-skip" onClick={onPrevious} aria-label="Canción anterior" title="Anterior (Ctrl+←)"><SkipBack size={20} fill="currentColor" /></button>
        <button className="play-button" onClick={onToggle} aria-label={playback.isPlaying ? 'Pausar' : 'Reproducir'} title={`${playback.isPlaying ? 'Pausar' : 'Reproducir'} (Espacio)`}>{playback.isPlaying ? <Pause size={21} fill="currentColor" /> : <Play size={21} fill="currentColor" className="play-icon" />}</button>
        <button className="transport-subtle transport-skip" onClick={onNext} aria-label="Siguiente canción" title="Siguiente (Ctrl+→)"><SkipForward size={20} fill="currentColor" /></button>
        <button className={`transport-subtle mode-button ${playMode.repeat !== 'off' ? 'active' : ''}`} onClick={onRepeat} aria-label={repeatLabel} title={`${repeatLabel} (R)`}>{playMode.repeat === 'one' ? <Repeat1 size={17} /> : <Repeat size={17} />}</button>
      </div>
      <SeekBar positionMs={playback.positionMs} durationMs={playback.durationMs} disabled={!playback.path} onSeek={onSeek} />
    </div>
    <div className="player-tools">
      {!playback.outputReady && <span className="output-warning" title="No hay salida de audio: revisa el dispositivo en Ajustes, Sonido" role="status" aria-label="No hay salida de audio"><TriangleAlert size={16} /></span>}
      <div className="tool-group">
        <button className={`tool-button ${lyricsOpen ? 'active' : ''}`} onClick={onLyrics} aria-pressed={lyricsOpen} aria-label="Letra" title="Letra (L)"><MicVocal size={17} /></button>
        <button className={`tool-button ${panelOpen ? 'active' : ''}`} onClick={onTogglePanel} aria-pressed={panelOpen} aria-label="Reproduciendo y cola" title="Reproduciendo y cola"><PanelRight size={17} /></button>
        <button className={`tool-button mode-button eq-toggle ${playback.equalizerOn ? 'active' : ''}`} onClick={onEqualizer} aria-expanded={eqOpen} aria-label={playback.equalizerOn ? 'Ecualizador, activado' : 'Ecualizador'} title="Ecualizador (E)"><SlidersVertical size={17} /></button>
      </div>
      <div className="volume-control">
        <button className="tool-button" onClick={() => onVolume(playback.volume > 0 ? 0 : unmuted.current)} aria-label={playback.volume > 0 ? 'Silenciar' : 'Activar el sonido'} title={playback.volume > 0 ? 'Silenciar' : 'Activar el sonido'}><VolumeIcon size={18} /></button>
        <input aria-label="Volumen" className="player-range volume-range" type="range" min={0} max={100} value={playback.volume} onChange={(event) => onVolume(Number(event.target.value))} style={{ '--fill': `${playback.volume}%` } as CSSProperties} />
      </div>
    </div>
  </footer>
}

// SeekBar is the position slider. Dragging shows the target time right away
// and seeks once, when the drag ends (or a key is pressed).
function SeekBar({ positionMs, durationMs, disabled, onSeek }: { positionMs: number; durationMs: number; disabled: boolean; onSeek: (value: number) => Promise<unknown> }) {
  const input = useRef<HTMLInputElement>(null)
  const [draggedMs, setDraggedMs] = useState<number | null>(null)
  const seek = useRef(onSeek)
  useEffect(() => { seek.current = onSeek })
  useEffect(() => {
    const element = input.current
    if (!element) return
    // The native change event fires when the value is committed (pointer
    // released or key pressed); React's onChange fires on every movement.
    const commit = () => { void seek.current(Number(element.value)).finally(() => setDraggedMs(null)) }
    element.addEventListener('change', commit)
    return () => element.removeEventListener('change', commit)
  }, [])
  const shownMs = draggedMs ?? Math.min(positionMs, durationMs || 1)
  const fill = durationMs > 0 ? Math.min(100, (shownMs / durationMs) * 100) : 0
  return <div className="seek-row"><span>{formatTime(shownMs)}</span><input ref={input} className="player-range" aria-label="Posición de la canción" aria-valuetext={`${formatTime(shownMs)} de ${formatTime(durationMs)}`} type="range" min={0} max={Math.max(1, durationMs)} value={shownMs} onChange={(event) => setDraggedMs(Number(event.target.value))} style={{ '--fill': `${fill}%` } as CSSProperties} disabled={disabled} /><span>{formatTime(durationMs)}</span></div>
}
