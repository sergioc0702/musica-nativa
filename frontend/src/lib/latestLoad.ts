type LoadCallbacks<T> = {
  success: (value: T) => void
  error: (error: unknown) => void
  settled: () => void
}

// Only the newest request may change the visible result, error or loading state.
export function createLatestLoad<T>() {
  let generation = 0
  const snapshot = () => {
    const own = generation
    return () => own === generation
  }
  const invalidate = () => { generation++ }

  const run = async (fetch: () => Promise<T>, callbacks: LoadCallbacks<T>) => {
    invalidate()
    const isCurrent = snapshot()
    try {
      const value = await fetch()
      if (isCurrent()) callbacks.success(value)
    } catch (error) {
      if (isCurrent()) callbacks.error(error)
    } finally {
      if (isCurrent()) callbacks.settled()
    }
  }

  return { run, invalidate, snapshot }
}
