import { useEffect, useState, type KeyboardEvent } from 'react'
import { Check, Clock3, Download, MicVocal, Pause, Play, RotateCcw, X } from 'lucide-react'
import { LibraryService } from '../../bindings/musica-nativa/internal/core'
import type { Lyrics } from '../../bindings/musica-nativa/internal/core/models'
import type { Track } from '../../bindings/musica-nativa/internal/library/models'
import { getPlayback, positionNow, setPlayback, usePlayback } from '../lib/playback'
import { draftFromLyrics, draftFromText, formatTimestamp, markLine, markWord, serializeLRC, shiftTiming, splitWords, type TimingLine } from '../lib/lyricsTiming'

type EditorProps = {
  track: Track; lyrics?: Lyrics; onSeek: (at: number) => void
  onSave: (text: string) => Promise<void>; onClose: () => void
}
const draftStorageKey = (id: string) => 'mn-timing-draft:' + id
function readDraft(id: string, lyrics?: Lyrics): TimingLine[] {
  try {
    const raw = sessionStorage.getItem(draftStorageKey(id))
    if (raw) {
      const value = JSON.parse(raw) as TimingLine[]
      const validTime = (time: unknown) => time === null || (typeof time === 'number' && Number.isFinite(time))
      if (Array.isArray(value) && value.every(line => typeof line.text === 'string' && validTime(line.timeMs) && Array.isArray(line.words) && line.words.every(word => typeof word.text === 'string' && validTime(word.timeMs)))) return value
    }
  } catch { /* session storage may be unavailable */ }
  return draftFromLyrics(lyrics)
}
function clearDraft(id: string) { try { sessionStorage.removeItem(draftStorageKey(id)) } catch { /* private window */ } }

export function SyncLyricsEditor({ track, lyrics, onSeek, onSave, onClose }: EditorProps) {
  const [lines, setLines] = useState(() => readDraft(track.id, lyrics))
  const [lineIndex, setLineIndex] = useState(0)
  const [wordIndex, setWordIndex] = useState(0)
  const [mode, setMode] = useState<'line' | 'word'>('line')
  const [showText, setShowText] = useState(lines.length === 0)
  const [text, setText] = useState(lines.map(line => line.text).join('\n'))
  const [position, setPosition] = useState(positionNow)
  const [offset, setOffset] = useState(100)
  const [notice, setNotice] = useState('')
  const [busy, setBusy] = useState(false)
  const [preview, setPreview] = useState(true)
  const playback = usePlayback(state => state)
  const sameTrack = playback.path === track.path
  const duration = sameTrack && playback.durationMs > 0 ? playback.durationMs : track.durationSeconds * 1000
  const selected = lines[lineIndex]
  const words = selected ? (selected.words.length ? selected.words : splitWords(selected.text)) : []
  const selectedTime = mode === 'word' ? words[wordIndex]?.timeMs : selected?.timeMs
  const marked = lines.filter(line => line.timeMs !== null).length
  const active = sameTrack ? lines.reduce((last, line, i) => line.timeMs !== null && line.timeMs <= position ? i : last, -1) : -1

  useEffect(() => {
    const timer = window.setInterval(() => setPosition(positionNow()), 100)
    return () => window.clearInterval(timer)
  }, [])
  useEffect(() => {
    try { sessionStorage.setItem(draftStorageKey(track.id), JSON.stringify(lines)) } catch { /* keep in memory */ }
  }, [track.id, lines])

  const chooseLine = (index: number) => { setLineIndex(index); setWordIndex(0) }
  const applyMark = (at: number, advance = false, preferred = mode) => {
    if (!selected || !Number.isFinite(at) || at < 0) return
    at = duration > 0 ? Math.min(at, duration) : at
    if (preferred === 'word') {
      if (!words[wordIndex]) return
      setLines(current => markWord(current, lineIndex, wordIndex, at))
      if (advance) {
        if (wordIndex + 1 < words.length) setWordIndex(wordIndex + 1)
        else if (lineIndex + 1 < lines.length) chooseLine(lineIndex + 1)
      }
    } else {
      setLines(current => markLine(current, lineIndex, at))
      if (advance && lineIndex + 1 < lines.length) chooseLine(lineIndex + 1)
    }
    setNotice('')
  }
  const capture = (preferred = mode) => {
    if (getPlayback().path !== track.path) { setNotice('Reproduce esta canción antes de marcar sus tiempos.'); return }
    applyMark(positionNow(), true, preferred)
  }
  const shortcut = (event: KeyboardEvent<HTMLElement>) => {
    if (event.repeat || event.ctrlKey || event.metaKey || event.altKey || (event.target as HTMLElement).matches('input, textarea, select')) return
    if (event.key.toLowerCase() === 'm' || event.key.toLowerCase() === 'w') {
      event.preventDefault(); event.stopPropagation()
      const preferred = event.key.toLowerCase() === 'w' ? 'word' : 'line'
      setMode(preferred); capture(preferred)
    }
  }
  const timedText = () => serializeLRC(lines, duration)
  const save = async () => {
    setBusy(true); setNotice('')
    try { await onSave(timedText()); clearDraft(track.id) }
    catch (error) { setNotice(error instanceof Error ? error.message : String(error)) }
    finally { setBusy(false) }
  }
  const exportLRC = async () => {
    setBusy(true); setNotice('')
    try { if (await LibraryService.ExportSyncedLyrics(track.id, timedText())) setNotice('Archivo LRC exportado. Puedes usarlo en otros reproductores.') }
    catch (error) { setNotice(error instanceof Error ? error.message : String(error)) }
    finally { setBusy(false) }
  }
  const adjust = (amount: number) => { setLines(current => shiftTiming(current, amount, duration)); setNotice('') }
  const useText = () => {
    const next = draftFromText(text)
    if (!next.length) { setNotice('Pega primero la letra de la canción.'); return }
    setLines(next); chooseLine(0); setShowText(false); setNotice('')
  }
  const toggle = () => { void LibraryService.TogglePlayback().then(setPlayback).catch(error => setNotice(String(error))) }

  return <section className="timing-editor" tabIndex={0} onKeyDown={shortcut} aria-label="Editor de sincronización">
    <div className="timing-heading">
      <div><h2><Clock3 size={18} /> Sincronizar letra</h2><p>{marked} de {lines.length} líneas marcadas · {formatTimestamp(sameTrack ? position : 0)} / {formatTimestamp(duration)}</p></div>
      <button className="quiet-button compact-button" onClick={onClose} title="Cerrar y conservar borrador"><X size={15} /> Cerrar</button>
    </div>
    <div className="timing-toolbar">
      <button className="secondary-button compact-button" onClick={toggle} disabled={!sameTrack}>{playback.isPlaying ? <Pause size={14} /> : <Play size={14} />}{playback.isPlaying ? 'Pausar' : 'Reproducir'}</button>
      <button className="quiet-button compact-button" onClick={() => setShowText(open => !open)}>{showText ? 'Ocultar texto' : 'Pegar / editar texto base'}</button>
      <button className="quiet-button compact-button" onClick={() => setPreview(open => !open)}>{preview ? 'Ocultar vista previa' : 'Vista previa'}</button>
    </div>
    {showText && <div className="timing-input">
      <textarea value={text} onChange={event => setText(event.target.value)} aria-label="Letra sin tiempos" placeholder="Pega aquí las líneas que vas a sincronizar" />
      <button className="secondary-button compact-button" onClick={useText}>{marked ? 'Reemplazar borrador y tiempos' : 'Preparar líneas'}</button>
    </div>}
    {lines.length > 0 && <>
      <div className="timing-toolbar">
        <div className="mode-switch" aria-label="Modo de sincronización">
          <button className={mode === 'line' ? 'active' : ''} onClick={() => setMode('line')}>Línea</button>
          <button className={mode === 'word' ? 'active' : ''} onClick={() => setMode('word')}>Palabra</button>
        </div>
        <button className="primary-button compact-button" disabled={!sameTrack || (mode === 'word' && !words.length)} onClick={() => capture()}><MicVocal size={15} /> Marcar {mode === 'line' ? 'línea · M' : 'palabra · W'}</button>
      </div>
      <div className="timing-lines" aria-label="Líneas de la letra">
        {lines.map((line, index) => <button key={index} type="button" className={'timing-row' + (index === lineIndex ? ' selected' : '') + (index === active ? ' playing' : '')} onClick={() => chooseLine(index)} aria-pressed={index === lineIndex}><span>{line.timeMs === null ? '—' : formatTimestamp(line.timeMs)}</span><strong>{line.text || '♪ Pausa instrumental'}</strong></button>)}
      </div>
      {mode === 'word' && <div className="timing-words" aria-label="Palabras de la línea seleccionada">
        {words.map((word, index) => <button key={index} className={'timing-word' + (index === wordIndex ? ' selected' : '')} onClick={() => setWordIndex(index)} aria-pressed={index === wordIndex}><strong>{word.text}</strong><small>{word.timeMs === null ? '—' : formatTimestamp(word.timeMs)}</small></button>)}
        {selected?.words.length > 0 && <button className="quiet-button compact-button" onClick={() => setLines(current => current.map((line, index) => index === lineIndex ? { ...line, words: [] } : line))}>Quitar tiempos por palabra</button>}
      </div>}
      <div className="timing-adjust">
        <label>Marca seleccionada (ms)<input type="number" min={0} max={duration || undefined} step={10} value={selectedTime ?? ''} placeholder="Sin marcar" onChange={event => { if (event.target.value !== '') applyMark(Number(event.target.value)) }} /></label>
        {duration > 0 && <input type="range" min={0} max={duration} step={10} value={Math.max(0, Math.min(duration, selectedTime ?? 0))} aria-label="Arrastrar tiempo de la marca" onChange={event => applyMark(Number(event.target.value))} />}
        <div className="timing-toolbar">
          <button className="secondary-button compact-button" disabled={selectedTime == null} onClick={() => applyMark(Math.max(0, (selectedTime ?? 0) - 100))}>−100 ms</button>
          <button className="secondary-button compact-button" disabled={selectedTime == null} onClick={() => applyMark((selectedTime ?? 0) + 100)}>+100 ms</button>
          <button className="quiet-button compact-button" disabled={!sameTrack || selectedTime == null} onClick={() => onSeek(Math.max(0, selectedTime ?? 0))}>Ir a marca</button>
        </div>
      </div>
      <div className="timing-toolbar timing-offset">
        <label>Desfase global <input type="number" min={1} max={60000} step={50} value={offset} onChange={event => setOffset(Math.max(1, Math.min(60000, Number(event.target.value) || 100)))} /> ms</label>
        <button className="secondary-button compact-button" disabled={!marked} onClick={() => adjust(-offset)}>Adelantar</button>
        <button className="secondary-button compact-button" disabled={!marked} onClick={() => adjust(offset)}>Retrasar</button>
      </div>
      {preview && <div className="timing-preview" aria-label="Vista previa de karaoke">
        <small>VISTA PREVIA</small>
        <p>{active < 0 ? 'Reproduce la canción para comprobar las marcas.' : lines[active].words.some(word => word.timeMs !== null) ? lines[active].words.map((word, index) => <span key={index} className={word.timeMs !== null && word.timeMs <= position ? 'sung' : 'unsung'}>{word.text}</span>) : lines[active].text || '♪'}</p>
      </div>}
    </>}
    {notice && <p className="lyrics-note" role="status">{notice}</p>}
    <div className="timing-toolbar timing-footer">
      <button className="primary-button compact-button" disabled={busy || !lines.length} onClick={() => void save()}><Check size={14} /> Guardar sincronización</button>
      <button className="secondary-button compact-button" disabled={busy || !lines.length} onClick={() => void exportLRC()}><Download size={14} /> Exportar .lrc</button>
      <button className="quiet-button compact-button" onClick={() => { clearDraft(track.id); onClose() }}><RotateCcw size={14} /> Descartar borrador</button>
    </div>
  </section>
}
