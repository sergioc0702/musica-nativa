import type { AppState } from '../../bindings/musica-nativa/internal/core/models'
import type { View } from '../types'
import { coverStyle } from '../lib/format'
import { BrandLogo } from './BrandLogo'
import {
  Disc3, Heart, House, ListMusic, Music2, PanelLeftClose, PanelLeftOpen, Plus, Settings, UserRound,
} from 'lucide-react'

// playlistShade picks one of the cover gradients for a playlist, always the same for a name.
export const playlistShade = (name: string) => [...name].reduce((total, letter) => total + letter.charCodeAt(0), 0)

const navItems: { id: View; label: string; icon: typeof House }[] = [
  { id: 'home', label: 'Inicio', icon: House },
  { id: 'tracks', label: 'Canciones', icon: Music2 },
  { id: 'albums', label: 'Álbumes', icon: Disc3 },
  { id: 'artists', label: 'Artistas', icon: UserRound },
  { id: 'favorites', label: 'Favoritos', icon: Heart },
  { id: 'playlists', label: 'Playlists', icon: ListMusic },
]

// PlaylistCover is the little square next to a playlist in the sidebar: a
// four-cover mosaic, the first cover, or the playlist's initial on a gradient.
export function PlaylistCover({ playlist }: { playlist: AppState['playlists'][number] }) {
  const covers = playlist.covers ?? []
  return <span className={`nav-playlist-art ${covers.length >= 4 ? 'four' : ''}`} style={covers.length ? undefined : coverStyle(undefined, playlistShade(playlist.name))}>
    {covers.length ? (covers.length >= 4 ? covers : covers.slice(0, 1)).map((cover) => <span key={cover} style={{ backgroundImage: `url("${cover}")` }} />) : playlist.name.trim().charAt(0).toLocaleUpperCase() || '♪'}
  </span>
}

type AppSidebarProps = {
  view: View
  sidebarCollapsed: boolean
  onToggleCollapsed: () => void
  navCounts: Partial<Record<View, number>>
  playlists: AppState['playlists']
  selectedPlaylist: string
  updateAvailable: boolean
  onNavigate: (view: View) => void
  onOpenPlaylist: (playlistID: string) => void
  onCreatePlaylist: () => void
}

export function AppSidebar({ view, sidebarCollapsed, onToggleCollapsed, navCounts, playlists, selectedPlaylist, updateAvailable, onNavigate, onOpenPlaylist, onCreatePlaylist }: AppSidebarProps) {
  const collapsedLabel = sidebarCollapsed ? 'Mostrar el menú completo' : 'Dejar solo los iconos'
  return <aside className="sidebar">
    <div className="sidebar-top">
      <button className="brand" onClick={() => onNavigate('home')} aria-label="Música Nativa, inicio">
        <BrandLogo />
        <span className="brand-wordmark">música<span>nativa</span></span>
      </button>
      <button className="icon-button sidebar-collapse" onClick={onToggleCollapsed} aria-label={collapsedLabel} title={collapsedLabel}>{sidebarCollapsed ? <PanelLeftOpen size={17} /> : <PanelLeftClose size={17} />}</button>
    </div>

    <div className="sidebar-section-heading"><span>Tu biblioteca</span></div>
    <nav className="primary-nav" aria-label="Biblioteca">
      {navItems.map(({ id, label, icon: Icon }) => {
        const active = view === id || (id === 'albums' && view === 'album') || (id === 'artists' && view === 'artist') || (id === 'playlists' && view === 'playlist')
        const count = navCounts[id]
        return <button key={id} className={`nav-item ${active ? 'active' : ''}`} aria-label={count ? `${label}, ${count}` : label} aria-current={active ? 'page' : undefined} title={label} onClick={() => onNavigate(id)}><span className="nav-chip"><Icon size={17} strokeWidth={1.9} /></span><span className="nav-label">{label}</span>{count ? <small>{count}</small> : null}</button>
      })}
    </nav>

    <div className="sidebar-section-heading"><span>Playlists</span><button className="icon-button tiny" onClick={onCreatePlaylist} aria-label="Crear playlist" title="Crear playlist"><Plus size={16} /></button></div>
    <nav className="playlist-nav" aria-label="Playlists">
      {playlists.map((playlist) => {
        const active = view === 'playlist' && selectedPlaylist === playlist.id
        return <button key={playlist.id} className={`nav-item playlist-link ${active ? 'active' : ''}`} aria-label={`Playlist ${playlist.name}, ${playlist.trackCount} ${playlist.trackCount === 1 ? 'canción' : 'canciones'}`} aria-current={active ? 'page' : undefined} title={playlist.name} onClick={() => onOpenPlaylist(playlist.id)}>
          <PlaylistCover playlist={playlist} />
          <span className="nav-label playlist-text"><strong>{playlist.name}</strong><small>{playlist.trackCount} {playlist.trackCount === 1 ? 'canción' : 'canciones'}</small></span>
        </button>
      })}
      {!playlists.length && <button className="sidebar-create" onClick={onCreatePlaylist} title="Crear playlist"><span className="nav-chip"><Plus size={16} /></span><span className="nav-label">Crea tu primera playlist</span></button>}
    </nav>

    <div className="sidebar-bottom">
      <button className={`nav-item settings-link ${view === 'settings' ? 'active' : ''}`} aria-label={updateAvailable ? 'Ajustes, hay una versión nueva' : 'Ajustes'} aria-current={view === 'settings' ? 'page' : undefined} title={updateAvailable ? 'Ajustes · versión nueva disponible' : 'Ajustes'} onClick={() => onNavigate('settings')}><span className="nav-chip"><Settings size={17} strokeWidth={1.9} /></span><span className="nav-label">Ajustes</span>{updateAvailable && <i className="update-dot" aria-hidden="true" />}</button>
    </div>
  </aside>
}
