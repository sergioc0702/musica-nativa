import { test } from 'node:test'
import assert from 'node:assert/strict'
import { createLatestLoad } from './latestLoad.ts'

function deferred<T>() {
  let resolve!: (value: T) => void
  let reject!: (error: Error) => void
  const promise = new Promise<T>((ok, fail) => { resolve = ok; reject = fail })
  return { promise, resolve, reject }
}

function setup() {
  const loader = createLatestLoad<string[]>()
  const events: string[] = []
  const callbacks = {
    success: (tracks: string[]) => events.push(tracks.join(',')),
    error: (error: unknown) => events.push(String(error)),
    settled: () => events.push('finished'),
  }
  return { loader, events, callbacks }
}

test('a late playlist response cannot replace the latest selection', async () => {
  const { loader, events, callbacks } = setup()
  const first = deferred<string[]>()
  const second = deferred<string[]>()
  const a = loader.run(() => first.promise, callbacks)
  const b = loader.run(() => second.promise, callbacks)
  second.resolve(['B'])
  await b
  first.resolve(['A'])
  await a
  assert.deepEqual(events, ['B', 'finished'])
})

test('an obsolete error cannot clear tracks or end the current loading state', async () => {
  const { loader, events, callbacks } = setup()
  const first = deferred<string[]>()
  const second = deferred<string[]>()
  const a = loader.run(() => first.promise, callbacks)
  const b = loader.run(() => second.promise, callbacks)
  first.reject(new Error('old failure'))
  await a
  assert.deepEqual(events, [])
  second.resolve(['B'])
  await b
  assert.deepEqual(events, ['B', 'finished'])
})

test('the latest failure is reported and loading completes', async () => {
  const { loader, events, callbacks } = setup()
  await loader.run(() => Promise.reject(new Error('current failure')), callbacks)
  assert.deepEqual(events, ['Error: current failure', 'finished'])
})

test('invalidated playlist requests cannot update state after deletion', async () => {
  const { loader, events, callbacks } = setup()
  const pending = deferred<string[]>()
  const run = loader.run(() => pending.promise, callbacks)
  const isCurrent = loader.snapshot()
  loader.invalidate()
  assert.equal(isCurrent(), false)
  pending.resolve(['A'])
  await run
  assert.deepEqual(events, [])
})
