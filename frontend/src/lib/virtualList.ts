import { useCallback, useLayoutEffect, useRef, useState, type FocusEventHandler, type RefObject } from 'react'

export type VirtualListRange = {
  start: number
  end: number
  before: number
  after: number
  rowHeight: number
}

export function computeVirtualRange(itemCount: number, scrollOffset: number, viewportHeight: number, rowHeight: number, overscan: number): VirtualListRange {
  if (itemCount <= 0) return { start: 0, end: 0, before: 0, after: 0, rowHeight }

  const safeRowHeight = Math.max(1, rowHeight)
  const visibleCount = Math.max(1, Math.ceil(Math.max(0, viewportHeight) / safeRowHeight))
  const firstVisible = Math.floor(Math.max(0, scrollOffset) / safeRowHeight)
  const start = Math.max(0, Math.min(itemCount - visibleCount, firstVisible - overscan))
  const end = Math.min(itemCount, Math.max(start + 1, firstVisible + visibleCount + overscan))
  return {
    start,
    end,
    before: start * safeRowHeight,
    after: (itemCount - end) * safeRowHeight,
    rowHeight: safeRowHeight,
  }
}

export function useVirtualList<T extends HTMLElement>(itemCount: number, estimatedRowHeight: number, overscan = 10) {
  const listRef = useRef<T>(null)
  const [range, setRange] = useState<VirtualListRange>(() => ({
    start: 0,
    end: Math.min(itemCount, 40),
    before: 0,
    after: Math.max(0, itemCount - 40) * estimatedRowHeight,
    rowHeight: estimatedRowHeight,
  }))

  useLayoutEffect(() => {
    const list = listRef.current
    if (!list) return
    const root = list.closest<HTMLElement>('.floating-body, .scroll-area')
    if (!root) {
      setRange({ start: 0, end: itemCount, before: 0, after: 0, rowHeight: estimatedRowHeight })
      return
    }

    let frame = 0
    const update = () => {
      const row = list.querySelector<HTMLElement>('[data-virtual-item]')
      const rowHeight = row?.getBoundingClientRect().height || estimatedRowHeight
      const listTop = list.getBoundingClientRect().top - root.getBoundingClientRect().top + root.scrollTop
      const next = computeVirtualRange(itemCount, root.scrollTop - listTop, root.clientHeight, rowHeight, overscan)
      setRange((current) => current.start === next.start && current.end === next.end && current.before === next.before && current.after === next.after && current.rowHeight === next.rowHeight ? current : next)
    }
    const scheduleUpdate = () => {
      cancelAnimationFrame(frame)
      frame = requestAnimationFrame(update)
    }

    update()
    root.addEventListener('scroll', scheduleUpdate, { passive: true })
    window.addEventListener('resize', scheduleUpdate)
    const observer = new ResizeObserver(scheduleUpdate)
    observer.observe(root)
    observer.observe(list)
    return () => {
      cancelAnimationFrame(frame)
      root.removeEventListener('scroll', scheduleUpdate)
      window.removeEventListener('resize', scheduleUpdate)
      observer.disconnect()
    }
  }, [estimatedRowHeight, itemCount, overscan])

  const onFocusCapture: FocusEventHandler<T> = useCallback((event) => {
    if (!(event.target instanceof HTMLElement)) return
    const item = event.target.closest<HTMLElement>('[data-virtual-index]')
    const index = Number(item?.dataset.virtualIndex)
    if (!Number.isInteger(index)) return

    // Keep an extra keyboard traversal window mounted before focus reaches its edge.
    setRange((current) => {
      const beforeOverscan = Math.min(overscan, current.start)
      const afterOverscan = Math.min(overscan, itemCount - current.end)
      const windowSize = Math.max(1, current.end - current.start - beforeOverscan - afterOverscan)
      if (index >= current.end - overscan && current.end < itemCount) {
        const end = Math.min(itemCount, current.end + windowSize)
        return { ...current, end, after: (itemCount - end) * current.rowHeight }
      }
      if (index <= current.start + overscan && current.start > 0) {
        const start = Math.max(0, current.start - windowSize)
        return { ...current, start, before: start * current.rowHeight }
      }
      return current
    })
  }, [itemCount, overscan])

  return {
    listRef: listRef as RefObject<T>,
    range,
    onFocusCapture,
  }
}
