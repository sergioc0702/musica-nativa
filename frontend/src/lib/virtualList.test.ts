import { test } from 'node:test'
import assert from 'node:assert/strict'
import { computeVirtualRange } from './virtualList.ts'

test('virtual range keeps visible rows and overscan in the list window', () => {
  const range = computeVirtualRange(100, 1000, 300, 50, 2)

  assert.deepEqual(range, { start: 18, end: 28, before: 900, after: 3600, rowHeight: 50 })
})

test('virtual range clamps at the beginning and end of short lists', () => {
  assert.deepEqual(computeVirtualRange(3, -100, 300, 50, 2), {
    start: 0, end: 3, before: 0, after: 0, rowHeight: 50,
  })
  assert.deepEqual(computeVirtualRange(100, 5000, 300, 50, 2), {
    start: 94, end: 100, before: 4700, after: 0, rowHeight: 50,
  })
})
