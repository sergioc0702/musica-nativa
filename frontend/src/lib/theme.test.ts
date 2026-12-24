import { test } from 'node:test'
import assert from 'node:assert/strict'
import { defaultTheme, newThemeDraft } from './theme.ts'

test('a new theme starts as an unsaved custom copy of the defaults', () => {
  const draft = newThemeDraft()
  assert.equal(draft.id, '')
  assert.equal(draft.name, 'Mi tema')
  assert.equal(draft.builtIn, false)
  assert.equal(draft.backgroundImage, '')
  assert.equal(draft.background, defaultTheme.background)
  draft.accent = '#00ff00'
  assert.notEqual(defaultTheme.accent, '#00ff00', 'the shared default theme was mutated')
  assert.notEqual(newThemeDraft().accent, '#00ff00', 'a draft reused a previous draft')
})
