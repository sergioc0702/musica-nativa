import { useEffect, useState, type ReactNode } from 'react'
import {
  ArrowUpRight, AudioLines, Check, Disc3, FolderPlus, Info, Keyboard, Library, MicVocal, Palette, Pencil, Plus, RefreshCw, SlidersVertical, Trash2, X,
} from 'lucide-react'
import { LibraryService } from '../../bindings/musica-nativa/internal/core'
import type { AppState, Theme } from '../../bindings/musica-nativa/internal/core/models'
import type { SettingsTab } from '../types'
import type { UpdateInfo, UpdatePhase } from '../hooks/useUpdater'
import { usePlayback } from '../lib/playback'
import { coverStyle } from '../lib/format'
import { LyricsBatchCard } from './LyricsBatchCard'
import { PageHeading } from './PageHeading'
import { ShortcutList } from './ShortcutList'

const settingsTabs: { id: SettingsTab; label: string; icon: typeof Library }[] = [
  { id: 'library', label: 'Biblioteca', icon: Library },
  { id: 'sound', label: 'Sonido', icon: AudioLines },
  { id: 'look', label: 'Apariencia', icon: Palette },
  { id: 'lyrics', label: 'Letras', icon: MicVocal },
  { id: 'keys', label: 'Atajos', icon: Keyboard },
  { id: 'about', label: 'Acerca de', icon: Info },
]

type SettingsPageProps = {
  state: AppState
  activeTheme: Theme
  editor: Theme
  editorOpen: boolean
  imagePreview: string
  update: UpdateInfo
  updateRunning: boolean
  onUpdate: () => void
  onTheme: (id: string) => void
  onEdit: (theme: Theme) => void
  onEditTheme: (theme: Theme) => void
  onNewTheme: () => void
  onCloseEditor: () => void
  onSave: () => void
  onImage: (file?: File) => void
  onClearImage: () => void
  onRequestDeleteTheme: (theme: Theme) => void
  onAudio: (mode: string, deviceID: string) => void
  onChooseFolders: () => void
  onRemoveFolder: (path: string) => void
  onRefresh: () => void
  onEqualizer: () => void
}

export function SettingsPage({ state, activeTheme, editor, editorOpen, imagePreview, update, updateRunning, onUpdate, onTheme, onEdit, onEditTheme, onNewTheme, onCloseEditor, onSave, onImage, onClearImage, onRequestDeleteTheme, onAudio, onChooseFolders, onRemoveFolder, onRefresh, onEqualizer }: SettingsPageProps) {
  const [lyricsOnline, setLyricsOnline] = useState(true)
  useEffect(() => { LibraryService.LyricsOnline().then(setLyricsOnline).catch(() => { /* keep the default */ }) }, [])
  const playback = usePlayback((current) => current)
  const outputMode = playback.outputMode || 'shared'
  const deviceID = playback.deviceID || ''
  const patchTheme = (key: keyof Theme, value: string) => onEdit({ ...editor, [key]: value })
  const updateBusy = updateRunning
  const updateActionLabel = update.phase === 'checking' ? 'Buscando…'
    : update.phase === 'downloading' ? 'Descargando…'
      : update.phase === 'verifying' ? 'Verificando…'
        : update.phase === 'installing' || update.phase === 'ready' ? 'Preparando…'
          : update.phase === 'restarting' ? 'Reiniciando…'
            : update.phase === 'error' ? 'Intentar de nuevo'
              : update.phase === 'up-to-date' ? 'Buscar de nuevo'
                : update.phase === 'available' ? `Actualizar${update.version ? ` a v${update.version}` : ''}`
                  : 'Buscar actualizaciones'
  const updatePercent = update.total > 0 ? Math.min(100, Math.floor((update.written / update.total) * 100)) : 0
  const updateMessage: Record<UpdatePhase, string> = {
    idle: 'Busca una versión nueva cuando quieras.',
    checking: 'Buscando una versión nueva…',
    'up-to-date': `Música Nativa está al día · v${update.currentVersion}`,
    available: `Hay una versión nueva${update.version ? ` · v${update.version}` : ''}. Al actualizar, la app se reinicia sola.`,
    downloading: 'Descargando la actualización…',
    verifying: 'Verificando el archivo descargado…',
    installing: 'Preparando el reemplazo…',
    ready: 'Preparando el reinicio…',
    restarting: 'Reiniciando Música Nativa con la versión nueva…',
    error: update.message || 'No se pudo completar la actualización.',
  }
  const [tab, setTab] = useState<SettingsTab>(() => (update.phase === 'available' ? 'about' : 'library'))
  const songs = state.tracks.length
  const editorBackground = imagePreview || editor.backgroundImage || ''
  const editingSaved = !!editor.id && state.themes.some((theme) => theme.id === editor.id)
  const head = (title: string, text: string, aside?: ReactNode) => <div className="settings-panel-head"><div><h2>{title}</h2><p>{text}</p></div>{aside}</div>

  return <>
    <PageHeading title="Ajustes" subtitle="Tu biblioteca, el sonido y el aspecto de la app." />
    <div className="settings-layout">
      <nav className="settings-nav" aria-label="Secciones de ajustes">{settingsTabs.map(({ id, label, icon: Icon }) => <button key={id} className={`settings-nav-item ${tab === id ? 'active' : ''}`} aria-current={tab === id ? 'page' : undefined} onClick={() => setTab(id)}>
        <Icon size={17} strokeWidth={1.8} /><span>{label}</span>{id === 'about' && update.phase === 'available' && <span className="update-dot" aria-label="Hay una versión nueva" />}
      </button>)}</nav>
      <div className="settings-panel">
        {tab === 'library' && <>
          {head('Biblioteca', 'Música Nativa lee tus carpetas sin mover, copiar ni cambiar tus archivos.', <button className="secondary-button compact-button" onClick={onRefresh} disabled={state.scanning}><RefreshCw size={14} className={state.scanning ? 'spinning' : ''} /> {state.scanning ? 'Actualizando…' : 'Volver a leer'}</button>)}
          <div className="folder-list">{state.folders.length ? state.folders.map((folder) => <div className="folder-row" key={folder}><span className="folder-mini-icon"><Library size={16} /></span><span><strong>{folder.split(/[\\/]/).pop() || folder}</strong><small>{folder}</small></span><button className="row-icon" onClick={() => onRemoveFolder(folder)} aria-label={`Quitar ${folder}`}><Trash2 size={15} /></button></div>) : <p className="folder-empty">Aún no has añadido carpetas.</p>}<button className="add-folder-row" onClick={onChooseFolders}><Plus size={15} /> Añadir carpeta</button></div>
          <p className="settings-note">{songs} {songs === 1 ? 'canción' : 'canciones'} en {state.folders.length} {state.folders.length === 1 ? 'carpeta' : 'carpetas'}. La biblioteca se actualiza sola cada vez que abres la app.</p>
        </>}

        {tab === 'sound' && <>
          {head('Sonido', 'Por dónde sale la música y cómo suena.', <span className={`output-status ${playback.outputReady ? 'ready' : ''}`}><i />{playback.outputReady ? 'Dispositivo listo' : 'Audio sin conectar'}</span>)}
          <div className="audio-settings">
            <div className="output-setting"><div><strong>Modo de salida</strong><small>Compartido funciona junto a otras aplicaciones. Exclusivo intenta reservar el dispositivo solo para la música.</small></div><div className="mode-switch"><button className={outputMode === 'shared' ? 'active' : ''} onClick={() => onAudio('shared', deviceID)}>Compartido</button><button className={outputMode === 'exclusive' ? 'active' : ''} onClick={() => onAudio('exclusive', deviceID)}>Exclusivo</button></div></div>
            <div className="output-setting device-setting"><div><strong>Dispositivo de salida</strong><small>Predeterminado sigue el dispositivo de audio elegido en Windows.</small></div><select aria-label="Dispositivo de salida" className="device-select" value={deviceID} onChange={(event) => onAudio(outputMode, event.target.value)}><option value="">Predeterminado de Windows</option>{state.outputDevices.map((device) => <option key={device.id} value={device.id}>{device.name}{device.default ? ' · predeterminado' : ''}</option>)}</select></div>
            <div className="output-setting eq-shortcut"><div><strong>Ecualizador</strong><small>10 bandas con preajustes, en vivo. También se abre desde la barra del reproductor o con la tecla E.</small></div><button className="secondary-button compact-button" onClick={onEqualizer}><SlidersVertical size={15} /> Abrir</button></div>
            {playback.error && <p className="audio-message" role="alert"><span />{playback.error}</p>}
          </div>
        </>}

        {tab === 'look' && <>
          {head('Apariencia', 'Elige un tema para toda la app, o crea el tuyo.', editorOpen
            ? <button className="secondary-button compact-button" onClick={onCloseEditor}><X size={14} /> Cerrar editor</button>
            : <button className="primary-button compact-button" onClick={onNewTheme}><Plus size={14} /> Crear un tema</button>)}
          <div className="theme-grid">{state.themes.map((theme, index) => {
            const active = activeTheme.id === theme.id
            return <div key={theme.id} className={`theme-card ${active ? 'selected' : ''}`}>
              <button className={`theme-preview theme-preview-${index % 4}`} style={{ background: theme.background }} onClick={() => onTheme(theme.id)} aria-label={`Usar el tema ${theme.name}`} aria-pressed={active}>
                <span className="theme-preview-window" style={{ background: theme.surface }}><i style={{ background: theme.accent }} /><i /><i /></span>
                {theme.backgroundImage && <span className="theme-photo" style={{ backgroundImage: `url("${theme.backgroundImage}")` }} />}
                {active && <span className="theme-check"><Check size={14} /></span>}
              </button>
              <div className="theme-card-meta">
                <div><strong>{theme.name}</strong><small>{theme.builtIn ? 'Incluido' : 'Creado por ti'}</small></div>
                <button className={`apply-theme-button ${active ? 'applied' : ''}`} onClick={() => onTheme(theme.id)}>{active ? 'En uso' : 'Usar'}</button>
              </div>
              {!theme.builtIn && <div className="theme-card-actions">
                <button type="button" className="theme-card-action" onClick={() => onEditTheme(theme)} aria-label={`Editar el tema ${theme.name}`}><Pencil size={12} /> Editar</button>
                <button type="button" className="theme-card-action danger" onClick={() => onRequestDeleteTheme(theme)} aria-label={`Eliminar el tema ${theme.name}`}><Trash2 size={12} /> Eliminar</button>
              </div>}
            </div>
          })}</div>
          {editorOpen && <div className="settings-subsection">
            <h3>{editingSaved ? 'Editar tema' : 'Tu tema'}</h3>
            <div className="theme-editor">
              <div className="editor-preview" style={{ background: editor.background, backgroundImage: editorBackground ? `linear-gradient(180deg, rgba(0,0,0,.08), ${editor.background}d9), url("${editorBackground}")` : undefined }}>
                <div className="editor-cover" style={coverStyle(undefined, 0)}><Disc3 size={29} /></div>
                <div className="editor-playing"><strong>Una forma propia</strong><small>Tu música, a tu manera</small></div>
                <div className="editor-controls"><span /><span /><span /></div>
              </div>
              <div className="editor-fields">
                <label className="field-label">Nombre del tema<input value={editor.name} onChange={(event) => patchTheme('name', event.target.value)} placeholder="Mi tema" maxLength={32} /></label>
                <div className="color-fields">
                  <ColorField label="Fondo" value={editor.background} onChange={(value) => patchTheme('background', value)} />
                  <ColorField label="Acento" value={editor.accent} onChange={(value) => patchTheme('accent', value)} />
                  <ColorField label="Superficie" value={editor.surface} onChange={(value) => patchTheme('surface', value)} />
                  <ColorField label="Texto" value={editor.text} onChange={(value) => patchTheme('text', value)} />
                </div>
                <label className="image-upload">
                  <input type="file" accept="image/png,image/jpeg,image/webp" onChange={(event) => { onImage(event.target.files?.[0]); event.target.value = '' }} />
                  <span className="upload-icon"><FolderPlus size={16} /></span>
                  <span><strong>Usar imagen de fondo</strong><small>JPG, PNG o WebP · máximo 8 MB</small></span>
                  <ArrowUpRight size={15} />
                </label>
                {editorBackground && <button type="button" className="quiet-button compact-button remove-background-button" onClick={() => { if (editor.backgroundImage) patchTheme('backgroundImage', ''); onClearImage() }}><X size={14} /> Quitar imagen de fondo</button>}
                <button className="primary-button save-theme-button" onClick={onSave} disabled={!editor.name.trim()}><Check size={15} /> {editingSaved ? 'Guardar cambios' : 'Guardar tema'}</button>
              </div>
            </div>
          </div>}
        </>}

        {tab === 'lyrics' && <>
          {head('Letras', 'Primero se buscan en tus archivos: un .lrc con el mismo nombre que la canción, o la letra guardada dentro de ella.')}
          <div className="audio-settings"><div className="output-setting lyrics-setting"><div><strong>Buscar letras en internet</strong><small>Si la canción no trae letra, se busca en LRCLIB, una base de datos libre. Para eso se envían el título, el artista, el álbum y la duración de la canción.</small></div><button role="switch" aria-checked={lyricsOnline} aria-label="Buscar letras en internet" className={`toggle-switch ${lyricsOnline ? 'on' : ''}`} onClick={() => { const next = !lyricsOnline; setLyricsOnline(next); void LibraryService.SetLyricsOnline(next) }}><span /></button></div></div>
          <LyricsBatchCard online={lyricsOnline} songs={songs} scanning={state.scanning} />
          <p className="settings-note">Si una canción no tiene letra en ningún sitio, puedes añadirla tú desde la vista de letras (tecla L).</p>
        </>}

        {tab === 'keys' && <>
          {head('Atajos de teclado', 'Funcionan en toda la app mientras no estés escribiendo ni tengas un diálogo abierto. Pulsa ? para verlos en cualquier momento.')}
          <ShortcutList />
        </>}

        {tab === 'about' && <>
          {head('Acerca de', `Música Nativa ${state.version}. Archivos tuyos, escucha tuya.`)}
          <div className="update-panel"><div className={`update-indicator ${update.phase}`}><span /></div><div className="update-copy"><strong>{update.name || 'Actualizaciones'}</strong><p role="status">{updateMessage[update.phase]}</p>{update.notes && (update.phase === 'available' || update.phase === 'ready' || update.phase === 'restarting') && <pre className="update-notes">{update.notes}</pre>}{update.phase === 'downloading' && <div className="update-progress" role="progressbar" aria-valuemin={0} aria-valuemax={100} aria-valuenow={updatePercent}><span style={{ width: `${updatePercent}%` }} /></div>}</div><div className="update-actions"><button className={`${update.phase === 'available' ? 'primary-button' : 'secondary-button'} compact-button`} onClick={onUpdate} disabled={updateBusy}>{updateBusy ? <span className="update-spinner" /> : <RefreshCw size={14} />}{updateActionLabel}</button></div></div>
          <p className="settings-note">Al actualizar, la app descarga la versión nueva, comprueba que el archivo está bien y se reinicia sola.</p>
        </>}
      </div>
    </div>
  </>
}

function ColorField({ label, value, onChange }: { label: string; value: string; onChange: (value: string) => void }) {
  const hex = /^#[0-9a-f]{6}$/i.test(value) ? value : '#11110f'
  return <label className="color-field"><span>{label}</span><span className="color-picker-wrap"><input type="color" value={hex} onChange={(event) => onChange(event.target.value)} /><i style={{ background: hex }} /></span><code>{value}</code></label>
}
