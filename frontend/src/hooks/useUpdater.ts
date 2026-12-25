import { useCallback, useEffect, useRef, useState } from 'react'
import { Events } from '@wailsio/runtime'
import { LibraryService } from '../../bindings/musica-nativa/internal/core'
import { displayError } from '../lib/errors'

export type UpdatePhase = 'idle' | 'checking' | 'up-to-date' | 'available' | 'downloading' | 'verifying' | 'installing' | 'ready' | 'restarting' | 'error'
export type UpdateInfo = { phase: UpdatePhase; currentVersion: string; version?: string; name?: string; notes?: string; written: number; total: number; message?: string }

const defaultUpdate: UpdateInfo = { phase: 'idle', currentVersion: '', written: 0, total: 0 }

// useUpdater follows the updater events and runs the whole update (check,
// download, verify, restart) when the listener asks for it.
export function useUpdater(version: string) {
  const [update, setUpdate] = useState<UpdateInfo>(defaultUpdate)
  const [updateRunning, setUpdateRunning] = useState(false)
  // Updater errors are shown only once the listener starts an update, not for
  // the quiet check when the app opens.
  const updateRequested = useRef(false)
  const launchCheckDone = useRef(false)

  useEffect(() => {
    const stopNoUpdate = Events.On('wails:updater:no-update', () => {
      setUpdate((current) => ({ ...current, phase: 'up-to-date', currentVersion: version, version, written: 0, total: 0, message: '' }))
    })
    const stopAvailable = Events.On('wails:updater:update-available', (event) => {
      const release = event.data as { version: string; name?: string; notes?: string }
      setUpdate((current) => ({ ...current, phase: 'available', version: release.version, name: release.name, notes: release.notes, message: '' }))
    })
    const stopDownload = Events.On('wails:updater:download-started', () => {
      setUpdate((current) => ({ ...current, phase: 'downloading', written: 0, total: 0, message: '' }))
    })
    const stopProgress = Events.On('wails:updater:download-progress', (event) => {
      const progress = event.data as { written: number; total: number }
      setUpdate((current) => ({ ...current, phase: 'downloading', written: progress.written, total: progress.total }))
    })
    const stopVerifying = Events.On('wails:updater:verifying', () => {
      setUpdate((current) => ({ ...current, phase: 'verifying' }))
    })
    const stopInstalling = Events.On('wails:updater:installing', () => {
      setUpdate((current) => ({ ...current, phase: 'installing' }))
    })
    const stopReady = Events.On('wails:updater:update-ready', (event) => {
      const release = event.data as { version: string; name?: string; notes?: string }
      setUpdate((current) => ({ ...current, phase: 'ready', version: release.version, name: release.name || current.name, notes: release.notes || current.notes }))
    })
    const stopError = Events.On('wails:updater:error', (event) => {
      if (!updateRequested.current) return
      const error = event.data as { message?: string }
      setUpdate((current) => ({ ...current, phase: 'error', message: error.message || 'No se pudo completar la actualización.' }))
    })
    return () => {
      stopNoUpdate()
      stopAvailable()
      stopDownload()
      stopProgress()
      stopVerifying()
      stopInstalling()
      stopReady()
      stopError()
    }
  }, [version])

  useEffect(() => {
    // Look for a newer version once, quietly, when the app opens.
    if (!version || launchCheckDone.current) return
    launchCheckDone.current = true
    LibraryService.CheckForUpdates().then((result) => {
      if (!result.available) return
      setUpdate((current) => current.phase === 'idle' || current.phase === 'up-to-date' || current.phase === 'available'
        ? { ...current, phase: 'available', version: result.version, name: result.name, notes: result.notes }
        : current)
    }).catch(() => { /* offline or no release yet: the button still works */ })
  }, [version])

  // One click: the backend checks, downloads, verifies and restarts the app.
  const updateNow = useCallback(async () => {
    if (updateRunning) return
    updateRequested.current = true
    setUpdateRunning(true)
    setUpdate((current) => ({ ...current, phase: 'checking', currentVersion: version, written: 0, total: 0, message: '' }))
    try {
      const result = await LibraryService.UpdateNow()
      if (!result.available) {
        setUpdate({ phase: 'up-to-date', currentVersion: result.currentVersion, version: result.version, written: 0, total: 0 })
        setUpdateRunning(false)
        return
      }
      // The app is closing to open again on the new version.
      setUpdate((current) => ({ ...current, phase: 'restarting', version: result.version || current.version, name: result.name || current.name }))
    } catch (error) {
      setUpdate((current) => ({ ...current, phase: 'error', message: displayError(error) }))
      setUpdateRunning(false)
    }
  }, [updateRunning, version])

  return { update, updateRunning, updateNow }
}
