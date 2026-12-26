import { useCallback, useEffect, useState, type Dispatch, type SetStateAction } from 'react'
import { Events } from '@wailsio/runtime'
import { LibraryService } from '../../bindings/musica-nativa/internal/core'
import type { AppState, PlaybackState, ScanProgress } from '../../bindings/musica-nativa/internal/core/models'
import { eqBands } from '../lib/equalizer'
import { displayError } from '../lib/errors'
import { setPlayback } from '../lib/playback'

const emptyState: AppState = {
  version: '', tracks: [], folders: [], playlists: [], themes: [], outputDevices: [], activeTheme: 'nocturno', animationsDisabled: false,
  playback: { path: '', isPlaying: false, positionMs: 0, durationMs: 0, volume: 72, outputMode: 'shared', deviceID: '', outputReady: false, equalizerOn: false, equalizer: eqBands.map(() => 0) },
  scanning: false,
}

// useLibrary keeps the library state in sync with the Go backend: it loads
// the initial state, listens to player and scan events, and owns the app's
// single toast.
export function useLibrary() {
  const [state, setState] = useState<AppState>(emptyState)
  const [toast, setToast] = useState('')

  const notify = useCallback((message: string) => setToast(message), [])

  const refreshState = useCallback(async () => {
    try {
      const next = await LibraryService.AppState()
      setState(next)
      setPlayback(next.playback)
    } catch (error) {
      setToast(displayError(error))
    }
  }, [])

  useEffect(() => {
    let mounted = true
    const stopPlayer = Events.On('player:state', (event) => {
      if (!mounted) return
      setPlayback(event.data as PlaybackState)
    })
    const stopScan = Events.On('library:scan-progress', (event) => {
      if (!mounted) return
      const progress = event.data as ScanProgress
      const scanning = progress.phase === 'scanning'
      setState((current) => current.scanning === scanning ? current : { ...current, scanning })
      if (progress.phase === 'done') {
        void refreshState()
        setToast(progress.issues?.[0] || progress.message)
      } else if (progress.phase === 'cancelled') {
        void refreshState()
      }
    })
    const stopDevices = Events.On('audio:devices', () => { void refreshState() })
    void refreshState()
    return () => {
      mounted = false
      stopPlayer()
      stopScan()
      stopDevices()
    }
  }, [refreshState])

  useEffect(() => {
    if (!toast) return
    const timeout = window.setTimeout(() => setToast(''), 4200)
    return () => window.clearTimeout(timeout)
  }, [toast])

  return { state, setState: setState as Dispatch<SetStateAction<AppState>>, refreshState, notify, toast, setToast }
}
