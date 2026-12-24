import { test } from 'node:test'
import assert from 'node:assert/strict'
import type { Track } from '../../bindings/musica-nativa/internal/library/models'
import { coverStyle, rowCoverStyle } from './format.ts'

test('only small rows use local thumbnail URLs; large art stays unchanged', () => {
  const id = 'a'.repeat(64)
  const track = { coverUrl: '/artwork/' + id } as Track
  assert.equal(coverStyle(track).backgroundImage, 'url("/artwork/' + id + '")')
  assert.equal(rowCoverStyle(track).backgroundImage, 'url("/artwork/thumb/' + id + '")')
  assert.deepEqual(rowCoverStyle(undefined, 2), coverStyle(undefined, 2))
})