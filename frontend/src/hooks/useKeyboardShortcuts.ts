import { useEffect, useRef } from 'react'

export type ShortcutHandlers = {
  isBlocked: () => boolean
  onSearch: () => void
  onTogglePlay: () => void
  onNext: () => void
  onPrevious: () => void
  onSeekBy: (deltaMs: number) => void
  onVolumeBy: (delta: number) => void
  onToggleShuffle: () => void
  onCycleRepeat: () => void
  onToggleEqualizer: () => void
  onToggleLyrics: () => void
  onToggleQueue: () => void
  onShowShortcuts: () => void
}

const typingSelector = 'input, textarea, select, [contenteditable="true"]'
// Controls that already use Space for their own action keep it.
const spaceUsers = 'button, a[href], summary, [role="button"], [role="switch"], [role="menuitem"], [role="option"], [role="checkbox"], [role="radio"]'

// useKeyboardShortcuts listens once on window and always calls the latest
// handlers. Shortcuts stay quiet while a dialog is open or the focus is on a
// field, so they never steal Space from a focused button or a slider.
export function useKeyboardShortcuts(handlers: ShortcutHandlers) {
  const latest = useRef(handlers)
  latest.current = handlers

  useEffect(() => {
    const listener = (event: KeyboardEvent) => {
      const current = latest.current
      const command = event.ctrlKey || event.metaKey
      const target = event.target instanceof HTMLElement ? event.target : null
      const typing = !!target?.closest(typingSelector)
      if (command && event.key.toLowerCase() === 'k') {
        event.preventDefault()
        if (!current.isBlocked()) current.onSearch()
        return
      }
      if (event.altKey || typing || current.isBlocked()) return
      const key = event.key.toLowerCase()
      if (event.code === 'Space' && !command) {
        if (target?.closest(spaceUsers)) return
        event.preventDefault()
        if (!event.repeat) current.onTogglePlay()
      } else if (key === 'arrowright' || key === 'arrowleft') {
        event.preventDefault()
        const forward = key === 'arrowright'
        if (command) { if (!event.repeat) (forward ? current.onNext() : current.onPrevious()) }
        else current.onSeekBy(forward ? 5000 : -5000)
      } else if (command && (key === 'arrowup' || key === 'arrowdown')) {
        event.preventDefault()
        current.onVolumeBy(key === 'arrowup' ? 5 : -5)
      } else if (!command && !event.repeat && key === 's') {
        current.onToggleShuffle()
      } else if (!command && !event.repeat && key === 'r') {
        current.onCycleRepeat()
      } else if (!command && !event.repeat && key === 'e') {
        current.onToggleEqualizer()
      } else if (!command && !event.repeat && key === 'l') {
        current.onToggleLyrics()
      } else if (!command && !event.repeat && key === 'c') {
        current.onToggleQueue()
      } else if (!command && !event.repeat && event.key === '?') {
        event.preventDefault()
        current.onShowShortcuts()
      }
    }
    window.addEventListener('keydown', listener)
    return () => window.removeEventListener('keydown', listener)
  }, [])
}
