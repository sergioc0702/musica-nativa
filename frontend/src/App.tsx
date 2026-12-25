import { useCallback, useEffect, useMemo, useRef, useState, type CSSProperties, type FormEvent, type ReactNode } from 'react'
import { AnimatePresence, motion, useReducedMotion } from 'motion/react'
import { Events } from '@wailsio/runtime'
import { FolderPlus, Keyboard, ListOrdered, MicVocal, Search, SlidersVertical } from 'lucide-react'
import { LibraryService } from '../bindings/musica-nativa/internal/core'
import type { ListeningHistory, PlayMode, Playlist, Theme } from '../bindings/musica-nativa/internal/core/models'
import type { Track } from '../bindings/musica-nativa/internal/library/models'
import '../bindings/events'
import type { View } from './types'
import { getPlayback, setPlayback, usePlayback } from './lib/playback'
import { albumKey, groupAlbums, nameKey, type AlbumGroup } from './lib/albums'
import { displayError } from './lib/errors'
import { createLatestLoad } from './lib/latestLoad'
import { defaultTheme } from './lib/theme'
import { HomePage } from './pages/Home'
import { AlbumView, AlbumsPage } from './pages/AlbumPages'
import { ArtistView, ArtistsPage } from './pages/ArtistPages'
import { FavoritesView } from './pages/FavoritesPage'
import { FloatingPanel } from './components/FloatingPanel'
import { raisePanel, togglePanel, type PanelID, type Rect, type Size } from './lib/floating'
import { artistAlbums, topArtists, type ArtistSummary } from './lib/homeSections'
import { EqualizerPanel } from './components/EqualizerPanel'
import { LyricsView } from './components/LyricsView'
import { AppSidebar } from './components/AppSidebar'
import { NowPlayingPanel } from './components/NowPlayingPanel'
import { PlayerBar } from './components/PlayerBar'
import { PlaylistDetail, PlaylistPage } from './components/PlaylistPages'
import { QueuePage } from './components/QueuePage'
import { ScanStatus } from './components/ScanStatus'
import { SettingsPage } from './components/SettingsPage'
import { TrackPage } from './components/TrackPage'
import { Toast } from './components/Toast'
import { PlaybackAnnouncer } from './components/PlaybackAnnouncer'
import { CreatePlaylistDialog, PlaylistPickerDialog } from './components/PlaylistDialogs'
import { ConfirmDialog } from './components/ConfirmDialog'
import { ShortcutsDialog } from './components/ShortcutsDialog'
import { useLibrary } from './hooks/useLibrary'
import { useUpdater } from './hooks/useUpdater'
import { useThemeEditor } from './hooks/useThemeEditor'
import { useKeyboardShortcuts } from './hooks/useKeyboardShortcuts'

const panelTitles: Record<PanelID, string> = { equalizer: 'Ecualizador', queue: 'Cola', lyrics: 'Letra' }
const panelIcons: Record<PanelID, ReactNode> = {
  equalizer: <SlidersVertical size={15} />,
  queue: <ListOrdered size={15} />,
  lyrics: <MicVocal size={15} />,
}
const panelMin: Record<PanelID, Size> = {
  equalizer: { width: 520, height: 360 },
  queue: { width: 300, height: 240 },
  lyrics: { width: 320, height: 280 },
}
// Where each panel opens the first time: the equalizer above the player bar,
// the queue on the right and the lyrics on the left.
const panelStart: Record<PanelID, (window: Size) => Rect> = {
  equalizer: (window) => ({ x: window.width - 690, y: window.height - 580, width: 660, height: 470 }),
  queue: (window) => ({ x: window.width - 440, y: 84, width: 400, height: Math.min(560, window.height - 220) }),
  lyrics: (window) => ({ x: 260, y: 84, width: 520, height: Math.min(620, window.height - 220) }),
}

function App() {
  const reducedMotion = useReducedMotion()
  const { state, setState, refreshState, notify, toast, setToast } = useLibrary()
  const { update, updateRunning, updateNow } = useUpdater(state.version)
  const { editor, setEditor, imagePreview, editorOpen, newTheme, editTheme, closeEditor, clearBackground, selectTheme, saveTheme, deleteTheme, readBackground } = useThemeEditor({ setState, notify })

  const [view, setView] = useState<View>('home')
  const [query, setQuery] = useState('')
  const searchInput = useRef<HTMLInputElement>(null)
  const [selectedPlaylist, setSelectedPlaylist] = useState('')
  const [playlistTracks, setPlaylistTracks] = useState<Track[]>([])
  const [playlistLoading, setPlaylistLoading] = useState(false)
  const playlistRequests = useRef(createLatestLoad<Track[]>()).current
  const [busy, setBusy] = useState(false)
  // The floating panels that are open, from the one at the back to the one in front.
  const [panels, setPanels] = useState<PanelID[]>([])
  const showQueue = panels.includes('queue')
  const showEqualizer = panels.includes('equalizer')
  const showLyrics = panels.includes('lyrics')
  const toggle = (id: PanelID) => setPanels((open) => togglePanel(open, id))
  const bringUp = (id: PanelID) => setPanels((open) => (open.includes(id) ? raisePanel(open, id) : [...open, id]))
  const [openAlbumKey, setOpenAlbumKey] = useState('')
  const [sidebarCollapsed, setSidebarCollapsed] = useState(() => {
    try { return localStorage.getItem('mn-sidebar') === 'collapsed' } catch { return false }
  })
  useEffect(() => {
    try { localStorage.setItem('mn-sidebar', sidebarCollapsed ? 'collapsed' : 'open') } catch { /* private window */ }
  }, [sidebarCollapsed])
  const [openArtistName, setOpenArtistName] = useState('')
  // Below 1100 px the side panel does not fit (style.css hides it).
  const [narrow, setNarrow] = useState(() => window.matchMedia('(max-width: 1100px)').matches)
  const [showNowPlaying, setShowNowPlaying] = useState(() => {
    try { return localStorage.getItem('mn-now-panel') !== 'off' } catch { return true }
  })
  const [playQueue, setPlayQueue] = useState<Track[]>([])
  const [playMode, setPlayMode] = useState<PlayMode>({ shuffle: false, repeat: 'off' })
  const [history, setHistory] = useState<ListeningHistory>({ recent: [], top: [], lastPlayed: {} })
  const [showPlaylistForm, setShowPlaylistForm] = useState(false)
  const [playlistTarget, setPlaylistTarget] = useState<Track | null>(null)
  const [playlistName, setPlaylistName] = useState('')
  const [shortcutsOpen, setShortcutsOpen] = useState(false)
  const [themeToDelete, setThemeToDelete] = useState<Theme | null>(null)
  const [playlistToDelete, setPlaylistToDelete] = useState<Playlist | null>(null)

  const activeTheme = useMemo(
    () => state.themes.find((theme) => theme.id === state.activeTheme) || defaultTheme,
    [state.activeTheme, state.themes],
  )
  const playbackPath = usePlayback((playback) => playback.path)
  const isPlaying = usePlayback((playback) => playback.isPlaying)

  useEffect(() => {
    try { localStorage.setItem('mn-now-panel', showNowPlaying ? 'on' : 'off') } catch { /* private window */ }
  }, [showNowPlaying])

  // The play queue lives in the backend; reload it when the song changes and
  // after every action that changes the queue.
  const loadPlayQueue = useCallback(async () => {
    try { setPlayQueue(await LibraryService.Queue()) } catch { setPlayQueue([]) }
  }, [])
  useEffect(() => {
    if (playbackPath) void loadPlayQueue()
  }, [playbackPath, loadPlayQueue])

  useEffect(() => {
    LibraryService.PlayMode().then(setPlayMode).catch(() => { /* keep the defaults */ })
  }, [])
  // The backend sends the history again each time a song counts as listened.
  useEffect(() => {
    LibraryService.ListeningHistory().then(setHistory).catch(() => { /* the home page works without it */ })
    return Events.On('history:changed', (event) => setHistory(event.data as ListeningHistory))
  }, [])

  const currentTrack = playbackPath
    ? state.tracks.find((track) => track.path === playbackPath) ?? playlistTracks.find((track) => track.path === playbackPath) ?? playQueue.find((track) => track.path === playbackPath)
    : undefined
  const normalizedQuery = query.trim().toLocaleLowerCase()
  const searchedTracks = useMemo(() => state.tracks.filter((track) => {
    if (!normalizedQuery) return true
    return `${track.title} ${track.artist} ${track.album}`.toLocaleLowerCase().includes(normalizedQuery)
  }), [normalizedQuery, state.tracks])
  const favoriteTracks = useMemo(() => searchedTracks.filter((track) => track.favorite), [searchedTracks])
  const albums = useMemo(() => groupAlbums(state.tracks), [state.tracks])

  const clearSearch = () => {
    setQuery('')
    searchInput.current?.focus()
  }
  const openNewPlaylist = () => {
    setPlaylistName('')
    setPlaylistTarget(null)
    setShowPlaylistForm(true)
  }
  const closePlaylistForm = () => {
    setShowPlaylistForm(false)
    setPlaylistTarget(null)
    setPlaylistName('')
  }

  const loadPlaylist = async (playlistID: string) => {
    setSelectedPlaylist(playlistID)
    setView('playlist')
    setPlaylistLoading(true)
    setPlaylistTracks([])
    await playlistRequests.run(() => LibraryService.GetPlaylistTracks(playlistID), {
      success: setPlaylistTracks,
      error: (error) => {
        setPlaylistTracks([])
        notify(displayError(error))
      },
      settled: () => setPlaylistLoading(false),
    })
  }

  const playTrack = async (track: Track, list = searchedTracks) => {
    try {
      const playable = list.filter((item) => item.available)
      const index = playable.findIndex((item) => item.id === track.id)
      await LibraryService.SetQueue(playable.map((item) => item.id), Math.max(0, index))
      await LibraryService.PlayTrack(track.id)
      await loadPlayQueue()
    } catch (error) { notify(displayError(error)) }
  }

  const togglePlay = async () => {
    if (!getPlayback().path) {
      const first = searchedTracks.find((track) => track.available)
      if (first) await playTrack(first)
      return
    }
    try {
      setPlayback(await LibraryService.TogglePlayback())
    } catch (error) { notify(displayError(error)) }
  }

  const playNext = async () => {
    try { await LibraryService.NextTrack() } catch (error) { notify(displayError(error)) }
  }

  const playPrevious = async () => {
    try { await LibraryService.PreviousTrack() } catch (error) { notify(displayError(error)) }
  }

  useEffect(() => {
    const media = window.matchMedia('(max-width: 1100px)')
    const onChange = () => setNarrow(media.matches)
    media.addEventListener('change', onChange)
    return () => media.removeEventListener('change', onChange)
  }, [])

  // One button shows what plays next: the side panel when the window is wide
  // enough, the floating queue when it is not.
  const togglePlayingView = () => {
    if (!narrow) {
      setShowNowPlaying((open) => !open)
      return
    }
    toggle('queue')
    void loadPlayQueue()
  }

  const toggleLyrics = () => toggle('lyrics')
  const seekLyrics = useCallback((positionMs: number) => {
    void LibraryService.SeekTo(positionMs).then(setPlayback)
  }, [])

  const toggleEqualizer = () => toggle('equalizer')

  const openedAlbum = view === 'album' ? albums.find((album) => album.key === openAlbumKey) : undefined
  const openAlbum = (album: AlbumGroup) => {
    setOpenAlbumKey(album.key)
    setView('album')
  }
  const playAlbum = (album: AlbumGroup) => {
    const first = album.tracks.find((track) => track.available)
    if (first) void playTrack(first, album.tracks)
  }
  // Every artist with their songs (album by album) and how much they were heard.
  const artistSummaries = useMemo(() => topArtists(state.tracks, history.top ?? [], Infinity), [state.tracks, history.top])
  const favoriteCount = state.tracks.filter((track) => track.favorite).length
  const navCounts: Partial<Record<View, number>> = { tracks: state.tracks.length, albums: albums.length, artists: artistSummaries.length, favorites: favoriteCount, playlists: state.playlists.length }
  const openedArtist = view === 'artist' ? artistSummaries.find((artist) => artist.key === openArtistName) : undefined
  const openArtist = (name: string) => {
    setOpenArtistName(name)
    setView('artist')
  }
  const playArtist = (artist: ArtistSummary) => {
    const first = artist.tracks.find((track) => track.available)
    if (first) void playTrack(first, artist.tracks)
  }

  const resumeListening = async () => {
    try {
      await LibraryService.ResumeListening()
      await loadPlayQueue()
    } catch (error) { notify(displayError(error)) }
  }

  // shufflePlay turns shuffle on and plays list from a random song.
  const shufflePlay = async (list: Track[]) => {
    const playable = list.filter((track) => track.available)
    if (!playable.length) return
    try {
      if (!playMode.shuffle) setPlayMode(await LibraryService.SetShuffle(true))
      await playTrack(playable[Math.floor(Math.random() * playable.length)], playable)
    } catch (error) { notify(displayError(error)) }
  }

  const toggleShuffle = async () => {
    try {
      setPlayMode(await LibraryService.SetShuffle(!playMode.shuffle))
      void loadPlayQueue()
    } catch (error) { notify(displayError(error)) }
  }

  const cycleRepeat = async () => {
    const next = playMode.repeat === 'off' ? 'all' : playMode.repeat === 'all' ? 'one' : 'off'
    try { setPlayMode(await LibraryService.SetRepeat(next)) } catch (error) { notify(displayError(error)) }
  }

  const seekBy = (deltaMs: number) => {
    const playback = getPlayback()
    if (!playback.path) return
    const target = Math.min(Math.max(playback.positionMs + deltaMs, 0), playback.durationMs || Number.MAX_SAFE_INTEGER)
    void LibraryService.SeekTo(target).then(setPlayback)
  }

  const changeVolumeBy = (delta: number) => {
    const volume = Math.min(Math.max(getPlayback().volume + delta, 0), 100)
    void LibraryService.SetVolume(volume).then(setPlayback)
  }

  const toggleFavorite = async (track: Track) => {
    try {
      await LibraryService.ToggleFavorite(track.id)
      await refreshState()
    } catch (error) { notify(displayError(error)) }
  }

  const chooseFolders = async () => {
    try {
      setBusy(true)
      const folders = await LibraryService.ChooseMusicFolders()
      if (folders.length) await refreshState()
    } catch (error) { notify(displayError(error)) }
    finally { setBusy(false) }
  }

  const startScan = async () => {
    if (state.folders.length === 0) {
      await chooseFolders()
      return
    }
    try {
      setBusy(true)
      const started = await LibraryService.RefreshLibrary()
      if (!started) notify('El escaneo ya está en curso.')
    } catch (error) { notify(displayError(error)) }
    finally { setBusy(false) }
  }

  const removeFolder = async (path: string) => {
    try {
      await LibraryService.RemoveMusicFolder(path)
      await refreshState()
    } catch (error) { notify(displayError(error)) }
  }

  const createPlaylist = async (event: FormEvent) => {
    event.preventDefault()
    const name = playlistName.trim()
    if (!name) return
    try {
      const created = await LibraryService.CreatePlaylist(name)
      const addedTrack = playlistTarget
      if (addedTrack) await LibraryService.AddTrackToPlaylist(created.id, addedTrack.id)
      setPlaylistTarget(null)
      setPlaylistName('')
      setShowPlaylistForm(false)
      await refreshState()
      notify(addedTrack ? 'Playlist creada y canción añadida.' : 'Playlist creada.')
    } catch (error) { notify(displayError(error)) }
  }

  const deletePlaylist = async (playlistID: string) => {
    try {
      await LibraryService.DeletePlaylist(playlistID)
      if (selectedPlaylist === playlistID) {
        playlistRequests.invalidate()
        setSelectedPlaylist('')
        setPlaylistTracks([])
        setPlaylistLoading(false)
      }
      setView('playlists')
      await refreshState()
      notify('Playlist eliminada.')
    } catch (error) { notify(displayError(error)) }
  }

  const removeFromPlaylist = async (track: Track) => {
    if (!selectedPlaylist) return
    const isCurrent = playlistRequests.snapshot()
    try {
      await LibraryService.RemoveTrackFromPlaylist(selectedPlaylist, track.id)
      if (isCurrent()) setPlaylistTracks((current) => current.filter((item) => item.id !== track.id))
      await refreshState()
      notify(`“${track.title}” se quitó de la playlist.`)
    } catch (error) { notify(displayError(error)) }
  }

  const addToQueue = async (track: Track) => {
    try {
      await LibraryService.AddToQueue(track.id)
      await loadPlayQueue()
      notify(`“${track.title}” se añadió a la cola.`)
    } catch (error) { notify(displayError(error)) }
  }

  const addToPlaylist = (track: Track) => {
    setPlaylistTarget(track)
    if (!state.playlists.length) {
      setPlaylistName('')
      setShowPlaylistForm(true)
      notify('Crea una playlist para guardar esta canción.')
    }
  }

  const choosePlaylist = async (playlistID: string) => {
    const track = playlistTarget
    if (!track) return
    try {
      await LibraryService.AddTrackToPlaylist(playlistID, track.id)
      const playlist = state.playlists.find((item) => item.id === playlistID)
      await refreshState()
      setPlaylistTarget(null)
      notify(playlist ? `Añadida a “${playlist.name}”.` : 'Canción añadida a la playlist.')
    } catch (error) { notify(displayError(error)) }
  }

  const setAudioOptions = async (mode: string, deviceID: string) => {
    try {
      const next = await LibraryService.SetAudioOptions(mode, deviceID)
      setPlayback(next)
      if (next.error) notify(next.error)
    } catch (error) { notify(displayError(error)) }
  }

  const pickerOpen = !!playlistTarget && state.playlists.length > 0 && !showPlaylistForm
  const dialogOpen = showPlaylistForm || pickerOpen || shortcutsOpen || !!themeToDelete || !!playlistToDelete

  // Global keyboard shortcuts. They stay quiet while a dialog is open, and the
  // ? key opens the list of every shortcut from anywhere.
  useKeyboardShortcuts({
    isBlocked: () => dialogOpen,
    onSearch: () => searchInput.current?.focus(),
    onTogglePlay: () => { void togglePlay() },
    onNext: () => { void playNext() },
    onPrevious: () => { void playPrevious() },
    onSeekBy: seekBy,
    onVolumeBy: changeVolumeBy,
    onToggleShuffle: () => { void toggleShuffle() },
    onCycleRepeat: () => { void cycleRepeat() },
    onToggleEqualizer: toggleEqualizer,
    onToggleLyrics: toggleLyrics,
    onToggleQueue: () => { toggle('queue'); void loadPlayQueue() },
    onShowShortcuts: () => setShortcutsOpen(true),
  })

  const themeVariables = {
    '--app-bg': activeTheme.background,
    '--accent': activeTheme.accent,
    '--surface': activeTheme.surface,
    '--text': activeTheme.text,
    '--muted': activeTheme.muted,
  } as CSSProperties

  const selectedPlaylistItem = state.playlists.find((playlist) => playlist.id === selectedPlaylist)
  const visibleTracks = view === 'favorites' ? favoriteTracks : searchedTracks
  const title = view === 'home' ? 'Inicio' : view === 'tracks' ? 'Canciones' : view === 'albums' ? 'Álbumes' : view === 'artists' ? 'Artistas' : view === 'favorites' ? 'Tus favoritos' : view === 'settings' ? 'Ajustes' : view === 'playlist' ? selectedPlaylistItem?.name || 'Playlist' : 'Tus playlists'

  return (
    <div className={`app-shell ${showNowPlaying && currentTrack ? 'with-panel' : ''} ${sidebarCollapsed ? 'sidebar-collapsed' : ''}`} style={themeVariables}>
      {activeTheme.backgroundImage && <div className="theme-backdrop" style={{ backgroundImage: `linear-gradient(90deg, var(--app-bg) 0%, color-mix(in srgb, var(--app-bg) 86%, transparent) 58%, color-mix(in srgb, var(--app-bg) 66%, transparent) 100%), linear-gradient(180deg, color-mix(in srgb, var(--app-bg) 72%, transparent), var(--app-bg)), url("${activeTheme.backgroundImage}")` }} />}

      <AppSidebar
        view={view}
        sidebarCollapsed={sidebarCollapsed}
        onToggleCollapsed={() => setSidebarCollapsed((current) => !current)}
        navCounts={navCounts}
        playlists={state.playlists}
        selectedPlaylist={selectedPlaylist}
        updateAvailable={update.phase === 'available'}
        onNavigate={setView}
        onOpenPlaylist={(id) => void loadPlaylist(id)}
        onCreatePlaylist={openNewPlaylist}
      />

      <main className="main-column">
        <header className="topbar">
          <label className="search-box"><Search size={17} /><input ref={searchInput} value={query} onChange={(event) => setQuery(event.target.value)} placeholder="Busca canciones, artistas, álbumes…" aria-label="Buscar en tu biblioteca" /><kbd>Ctrl K</kbd></label>
          <div className="topbar-actions">
            <button type="button" className="icon-button topbar-shortcuts" onClick={() => setShortcutsOpen(true)} aria-label="Atajos de teclado" title="Atajos de teclado (?)" aria-keyshortcuts="?"><Keyboard size={17} /></button>
            <button className="topbar-library-button" disabled={busy} onClick={() => void chooseFolders()}><FolderPlus size={16} /><span>Añadir música</span></button>
          </div>
        </header>

        <div className="scroll-area">
          <AnimatePresence mode="wait" initial={!reducedMotion}>
            <motion.section key={`${view}-${selectedPlaylist}`} className="page-content" initial={reducedMotion ? false : { opacity: 0, y: 8 }} animate={{ opacity: 1, y: 0 }} exit={reducedMotion ? undefined : { opacity: 0, y: -5 }} transition={{ duration: reducedMotion ? 0 : 0.2, ease: 'easeOut' }}>
              {view === 'home' && <HomePage tracks={state.tracks} albums={albums} history={history} currentTrack={currentTrack} scanning={state.scanning} onPlay={(track, list) => void playTrack(track, list)} onPlayAlbum={playAlbum} onOpenAlbum={openAlbum} onOpenArtist={openArtist} onToggle={() => void togglePlay()} onResume={() => void resumeListening()} onShuffleAll={() => void shufflePlay(state.tracks)} onFavorites={() => void shufflePlay(state.tracks.filter((track) => track.favorite))} onBrowse={() => void chooseFolders()} onViewAlbums={() => setView('albums')} />}
              {view === 'tracks' && <TrackPage manageLibrary title={title} tracks={visibleTracks} currentPath={playbackPath} isPlaying={isPlaying} onPlay={(track, list) => void playTrack(track, list)} onShuffle={(list) => void shufflePlay(list)} onFavorite={(track) => void toggleFavorite(track)} onQueue={(track) => void addToQueue(track)} onPlaylist={(track) => addToPlaylist(track)} onRefresh={() => void startScan()} onChooseFolders={() => void chooseFolders()} scanning={state.scanning} searching={normalizedQuery ? query.trim() : ''} onClearSearch={clearSearch} />}
              {view === 'favorites' && <FavoritesView tracks={visibleTracks} searching={!!normalizedQuery} onPlay={() => { const first = visibleTracks.find((track) => track.available); if (first) void playTrack(first, visibleTracks) }} onShuffle={() => void shufflePlay(visibleTracks)} onBrowse={() => setView('tracks')} onClearSearch={clearSearch}><TrackPage title={title} tracks={visibleTracks} currentPath={playbackPath} isPlaying={isPlaying} onPlay={(track, list) => void playTrack(track, list)} onFavorite={(track) => void toggleFavorite(track)} onQueue={(track) => void addToQueue(track)} onPlaylist={(track) => addToPlaylist(track)} onRefresh={() => {}} onChooseFolders={() => {}} scanning={false} showHeading={false} toolbar={false} /></FavoritesView>}
              {view === 'albums' && <AlbumsPage albums={albums.filter((album) => !normalizedQuery || `${album.name} ${album.artist}`.toLocaleLowerCase().includes(normalizedQuery))} searching={!!normalizedQuery} onClearSearch={clearSearch} onOpen={openAlbum} onPlay={playAlbum} />}
              {view === 'album' && openedAlbum && <AlbumView album={openedAlbum} onBack={() => setView('albums')} onPlay={() => playAlbum(openedAlbum)} onShuffle={() => void shufflePlay(openedAlbum.tracks)}><TrackPage title={openedAlbum.name} tracks={openedAlbum.tracks} currentPath={playbackPath} isPlaying={isPlaying} onPlay={(track, list) => void playTrack(track, list)} onFavorite={(track) => void toggleFavorite(track)} onQueue={(track) => void addToQueue(track)} onPlaylist={(track) => addToPlaylist(track)} onRefresh={() => {}} onChooseFolders={() => {}} scanning={false} showHeading={false} toolbar={false} albumView defaultSort="order" /></AlbumView>}
              {view === 'artists' && <ArtistsPage artists={artistSummaries.filter((artist) => !normalizedQuery || artist.name.toLocaleLowerCase().includes(normalizedQuery))} searching={!!normalizedQuery} onClearSearch={clearSearch} onOpen={(artist) => openArtist(artist.key)} onPlay={playArtist} />}
              {view === 'artist' && openedArtist && <ArtistView artist={openedArtist} albums={artistAlbums(openedArtist.key, albums)} onBack={() => setView('artists')} onPlay={() => playArtist(openedArtist)} onShuffle={() => void shufflePlay(openedArtist.tracks)} onOpenAlbum={openAlbum} onPlayAlbum={playAlbum}><TrackPage title={openedArtist.name} tracks={openedArtist.tracks} currentPath={playbackPath} isPlaying={isPlaying} onPlay={(track, list) => void playTrack(track, list)} onFavorite={(track) => void toggleFavorite(track)} onQueue={(track) => void addToQueue(track)} onPlaylist={(track) => addToPlaylist(track)} onRefresh={() => {}} onChooseFolders={() => {}} scanning={false} showHeading={false} toolbar={false} defaultSort="order" /></ArtistView>}
              {view === 'playlists' && <PlaylistPage playlists={state.playlists} onOpen={(id) => void loadPlaylist(id)} onCreate={openNewPlaylist} />}
              {view === 'playlist' && (selectedPlaylistItem
                ? <PlaylistDetail playlist={selectedPlaylistItem} tracks={playlistTracks} loading={playlistLoading} currentPath={playbackPath} isPlaying={isPlaying} onPlay={(track, list) => void playTrack(track, list)} onFavorite={(track) => void toggleFavorite(track)} onQueue={(track) => void addToQueue(track)} onPlaylist={(track) => addToPlaylist(track)} onRemove={(track) => void removeFromPlaylist(track)} onDelete={setPlaylistToDelete} onBrowse={() => setView('tracks')} onRefresh={() => { if (selectedPlaylist) void loadPlaylist(selectedPlaylist) }} />
                : <PlaylistPage playlists={state.playlists} onOpen={(id) => void loadPlaylist(id)} onCreate={openNewPlaylist} />)}
              {view === 'settings' && <SettingsPage state={state} activeTheme={activeTheme} editor={editor} editorOpen={editorOpen} imagePreview={imagePreview} update={update} updateRunning={updateRunning} onUpdate={() => void updateNow()} onTheme={(theme) => void selectTheme(theme)} onEdit={setEditor} onEditTheme={editTheme} onNewTheme={newTheme} onCloseEditor={closeEditor} onSave={() => void saveTheme()} onImage={readBackground} onClearImage={clearBackground} onRequestDeleteTheme={setThemeToDelete} onAudio={setAudioOptions} onEqualizer={() => bringUp('equalizer')} onChooseFolders={() => void chooseFolders()} onRemoveFolder={(path) => void removeFolder(path)} onRefresh={() => void startScan()} />}
            </motion.section>
          </AnimatePresence>
        </div>
      </main>

      {showNowPlaying && currentTrack && <NowPlayingPanel onShowQueue={() => { bringUp('queue'); void loadPlayQueue() }} track={currentTrack} queue={playQueue} onPlay={(track) => void playTrack(track, playQueue)} onFavorite={() => void toggleFavorite(currentTrack)} onClose={() => setShowNowPlaying(false)} />}
      <PlayerBar track={currentTrack} onToggle={() => void togglePlay()} onNext={() => void playNext()} onPrevious={() => void playPrevious()} onSeek={(value) => LibraryService.SeekTo(value).then(setPlayback)} onVolume={(value) => { void LibraryService.SetVolume(value).then(setPlayback) }} onFavorite={currentTrack ? () => void toggleFavorite(currentTrack) : undefined} lyricsOpen={showLyrics} onLyrics={toggleLyrics} eqOpen={showEqualizer} onEqualizer={toggleEqualizer} panelOpen={narrow ? showQueue : showNowPlaying} onTogglePanel={togglePlayingView} playMode={playMode} onShuffle={() => void toggleShuffle()} onRepeat={() => void cycleRepeat()} onArtist={(track) => openArtist(nameKey(track.artist))} onAlbum={(track) => { const album = albums.find((item) => item.key === albumKey(track)); if (album) openAlbum(album) }} />

      {panels.map((id, layer) => <FloatingPanel key={id} id={id} layer={layer} title={panelTitles[id]} icon={panelIcons[id]} initial={panelStart[id]} min={panelMin[id]}
        onFocus={() => setPanels((open) => raisePanel(open, id))} onClose={() => setPanels((open) => open.filter((panel) => panel !== id))}>
        {id === 'equalizer' ? <EqualizerPanel onError={(error) => notify(displayError(error))} />
          : id === 'queue' ? <QueuePage tracks={playQueue} currentPath={playbackPath} onPlay={(track) => void playTrack(track, playQueue)} />
            : <LyricsView track={currentTrack} reducedMotion={!!reducedMotion} onSeek={seekLyrics} onError={(error) => notify(displayError(error))} />}
      </FloatingPanel>)}

      <ScanStatus onViewLibrary={() => setView('tracks')} />
      <PlaybackAnnouncer track={currentTrack} isPlaying={isPlaying} />
      <Toast message={toast} reducedMotion={!!reducedMotion} onDismiss={() => setToast('')} />

      <PlaylistPickerDialog open={pickerOpen} trackTitle={playlistTarget?.title || ''} playlists={state.playlists} onChoose={(id) => void choosePlaylist(id)} onCreateNew={() => { setPlaylistName(''); setShowPlaylistForm(true) }} onClose={() => setPlaylistTarget(null)} />
      <CreatePlaylistDialog open={showPlaylistForm} name={playlistName} targetTitle={playlistTarget?.title} onName={setPlaylistName} onSubmit={createPlaylist} onClose={closePlaylistForm} />
      <ShortcutsDialog open={shortcutsOpen} onClose={() => setShortcutsOpen(false)} />
      <ConfirmDialog
        open={!!themeToDelete}
        title="¿Eliminar este tema?"
        description={themeToDelete ? `“${themeToDelete.name}” se quitará de tus temas guardados.${themeToDelete.id === state.activeTheme ? ' Como está en uso, la app volverá a Nocturno.' : ''}` : ''}
        confirmLabel="Eliminar tema"
        onConfirm={async () => { if (themeToDelete) await deleteTheme(themeToDelete.id) }}
        onClose={() => setThemeToDelete(null)}
      />
      <ConfirmDialog
        open={!!playlistToDelete}
        title="¿Eliminar esta playlist?"
        description={playlistToDelete ? `“${playlistToDelete.name}” y su lista de canciones se borrarán. Tus archivos de música no se tocan.` : ''}
        confirmLabel="Eliminar playlist"
        onConfirm={async () => { if (playlistToDelete) await deletePlaylist(playlistToDelete.id) }}
        onClose={() => setPlaylistToDelete(null)}
      />
    </div>
  )
}

export default App
