import { test } from 'node:test'
import assert from 'node:assert/strict'
import { draftFromText, formatTimestamp, markLine, markWord, shiftTiming, serializeLRC, draftFromLyrics } from './lyricsTiming.ts'

test('marking lines uses exact millisecond timestamps and preserves accents', () => {
  let lines = draftFromText('Primera línea\nSegunda línea')
  lines = markLine(lines, 0, 1234)
  lines = markLine(lines, 1, 6250)
  assert.equal(serializeLRC(lines, 10000), '[00:01.234]Primera línea\n[00:06.250]Segunda línea')
  assert.equal(formatTimestamp(60123), '01:00.123')
})
test('word timing uses enhanced LRC and preserves spaces', () => {
  let lines = draftFromText('Una frase de prueba')
  for (const [index, time] of [1000, 1250, 1500, 1760].entries()) lines = markWord(lines, 0, index, time)
  assert.equal(serializeLRC(lines, 5000), '[00:01.000]<00:01.000>Una <00:01.250>frase <00:01.500>de <00:01.760>prueba')
})
test('incomplete, unordered or outside-track timestamps cannot be saved', () => {
  let lines = draftFromText('A\nB')
  assert.throws(() => serializeLRC(lines, 5000))
  lines = markLine(lines, 0, 3000)
  lines = markLine(lines, 1, 2000)
  assert.throws(() => serializeLRC(lines, 5000))
  lines = markLine(lines, 1, 6000)
  assert.throws(() => serializeLRC(lines, 5000))
})
test('global shift clamps without compressing intervals and retains word times', () => {
  let lines = draftFromText('Hola mundo')
  lines = markWord(lines, 0, 0, 500)
  lines = markWord(lines, 0, 1, 900)
  lines = shiftTiming(lines, -1000, 5000)
  assert.equal(serializeLRC(lines, 5000), '[00:00.000]<00:00.000>Hola <00:00.400>mundo')
  lines = shiftTiming(lines, 10000, 5000)
  assert.equal(lines[0].words[1].timeMs, 5000)
  assert.equal(lines[0].timeMs, 4600)
})
test('word timing must be complete and cannot go beyond the next line', () => {
  let lines = draftFromText('Uno dos\nTres')
  lines = markWord(lines, 0, 0, 1000)
  lines = markLine(lines, 1, 2000)
  assert.throws(() => serializeLRC(lines, 5000))
  lines = markWord(lines, 0, 1, 2500)
  assert.throws(() => serializeLRC(lines, 5000))
})
test('existing enhanced lyrics and timed instrumental pause round trip', () => {
  const lines = draftFromLyrics({ synced: true, lines: [
    {timeMs: 1000, text:'Un ejemplo', words:[{timeMs:1000,text:'Un '},{timeMs:1400,text:'ejemplo'}]},
    {timeMs: 3000, text:'', words:[]},
  ]})
  assert.equal(serializeLRC(lines, 5000), '[00:01.000]<00:01.000>Un <00:01.400>ejemplo\n[00:03.000]')
})
