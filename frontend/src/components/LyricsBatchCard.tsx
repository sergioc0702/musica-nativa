import { useEffect, useState } from 'react'
import { MicVocal, RefreshCw, X } from 'lucide-react'
import { LibraryService } from '../../bindings/musica-nativa/internal/core'
import type { LyricsBatchProgress } from '../../bindings/musica-nativa/internal/core/models'

export function LyricsBatchCard({ online, songs, scanning }: { online: boolean; songs: number; scanning: boolean }) {
  const [progress, setProgress] = useState<LyricsBatchProgress | null>(null)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  const running = progress?.phase === 'running' || progress?.phase === 'cancelling'

  useEffect(() => {
    let active = true
    const read = () => LibraryService.LyricsBatchStatus()
      .then((value) => { if (active) setProgress(value) })
      .catch(() => { if (active) setError('No se pudo consultar el progreso.') })
    void read()
    // The task is owned by Go, not this settings page. Returning here restores
    // progress even when the listener navigates away.
    const timer = running ? window.setInterval(read, 1000) : undefined
    return () => { active = false; if (timer !== undefined) window.clearInterval(timer) }
  }, [running])

  const start = async () => {
    if (busy || !online || scanning || songs === 0) return
    setBusy(true)
    setError('')
    try { setProgress(await LibraryService.StartLyricsBatch()) }
    catch (err) { setError(String(err)) }
    finally { setBusy(false) }
  }
  const cancel = async () => {
    setBusy(true)
    try { setProgress(await LibraryService.CancelLyricsBatch()) }
    catch (err) { setError(String(err)) }
    finally { setBusy(false) }
  }

  const percent = progress && progress.total > 0 ? Math.min(100, Math.round(100 * progress.processed / progress.total)) : 0
  const labels: Record<string, string> = {
    running: 'Buscando letras sincronizadas…',
    cancelling: 'Cancelando…',
    complete: 'Búsqueda terminada',
    cancelled: 'Búsqueda cancelada; los resultados guardados se conservan.',
    error: 'Búsqueda detenida',
  }
  return <section className="settings-subsection" aria-label="Letras de la biblioteca">
    <h3><MicVocal size={16} aria-hidden="true" /> Letras de toda la biblioteca</h3>
    <p className="settings-note">Busca letras sincronizadas en LRCLIB, canción por canción, mientras sigues escuchando música. Se envían solo los datos de identificación de cada canción, nunca el audio. No cambia tus archivos ni reemplaza letras manuales.</p>
    <div className="output-setting">
      <div><strong>{running ? 'Búsqueda en segundo plano' : 'Buscar letras sincronizadas'}</strong><small>Conserva las letras existentes y deja pendientes las coincidencias dudosas o no disponibles.</small></div>
      {running
        ? <button className="secondary-button compact-button" disabled={busy || progress?.phase === 'cancelling'} onClick={() => void cancel()}><X size={14} /> Cancelar</button>
        : <button className="primary-button compact-button" disabled={!online || songs === 0 || scanning || busy} onClick={() => void start()}><RefreshCw size={14} /> Buscar en toda la biblioteca</button>}
    </div>
    {progress && progress.phase !== 'idle' && <div className="update-panel" role="status" aria-live="polite">
      <div className="update-copy">
        <strong>{labels[progress.phase] ?? progress.phase}</strong>
        <p>{progress.processed} / {progress.total} canciones · {progress.synced} sincronizadas · {progress.kept} conservadas · {progress.pending} pendientes · {progress.errors} errores</p>
        <div className="update-progress" role="progressbar" aria-label="Progreso de búsqueda de letras" aria-valuemin={0} aria-valuemax={100} aria-valuenow={percent}><span style={{ width: percent + '%' }} /></div>
        {progress.message && <p>{progress.message}</p>}
      </div>
    </div>}
    {error && <p className="audio-message" role="alert">{error}</p>}
  </section>
}
