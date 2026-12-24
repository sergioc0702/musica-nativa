export type TimingWord = { text: string; timeMs: number | null }
export type TimingLine = { text: string; timeMs: number | null; words: TimingWord[] }
type SourceLyrics = { synced: boolean; lines: { text: string; timeMs: number; words?: { text: string; timeMs: number }[] }[] }

export function draftFromText(text: string): TimingLine[] {
  return text.replace(/\r\n?/g, '\n').split('\n').map(line => line.trim()).filter(Boolean)
    .map(text => ({ text, timeMs: null, words: [] }))
}

export function draftFromLyrics(lyrics?: SourceLyrics): TimingLine[] {
  if (!lyrics) return []
  if (!lyrics.synced) return draftFromText(lyrics.lines.map(line => line.text).join('\n'))
  return lyrics.lines.map(line => ({
    text: line.text, timeMs: line.timeMs,
    words: line.words?.map(word => ({ ...word })) ?? [],
  }))
}

export function splitWords(text: string): TimingWord[] {
  return (text.match(/\S+\s*/gu) ?? []).map(text => ({ text, timeMs: null }))
}

export function formatTimestamp(value: number): string {
  const ms = Math.max(0, Math.round(value))
  const pad = (n: number, len = 2) => String(n).padStart(len, '0')
  return pad(Math.floor(ms / 60000)) + ':' + pad(Math.floor(ms / 1000) % 60) + '.' + pad(ms % 1000, 3)
}

export function markLine(lines: TimingLine[], index: number, at: number): TimingLine[] {
  if (!Number.isFinite(at) || at < 0) return lines
  const timeMs = Math.round(at)
  return lines.map((line, i) => {
    if (i !== index) return line
    const delta = line.timeMs === null ? 0 : timeMs - line.timeMs
    return { ...line, timeMs, words: line.words.map(word => ({ ...word, timeMs: word.timeMs === null ? null : word.timeMs + delta })) }
  })
}

export function markWord(lines: TimingLine[], lineIndex: number, wordIndex: number, at: number): TimingLine[] {
  if (!Number.isFinite(at) || at < 0) return lines
  const timeMs = Math.round(at)
  return lines.map((line, index) => {
    if (index !== lineIndex) return line
    const words = line.words.length ? line.words : splitWords(line.text)
    if (!words[wordIndex]) return line
    const updated = words.map((word, i) => i === wordIndex ? { ...word, timeMs } : word)
    return { ...line, timeMs: line.timeMs === null ? timeMs : line.timeMs, words: updated }
  })
}

export function shiftTiming(lines: TimingLine[], delta: number, durationMs: number): TimingLine[] {
  if (!Number.isFinite(delta)) return lines
  let earliest = Infinity, latest = -Infinity
  for (const line of lines) {
    for (const time of [line.timeMs, ...line.words.map(word => word.timeMs)]) {
      if (time === null) continue
      earliest = Math.min(earliest, time)
      latest = Math.max(latest, time)
    }
  }
  if (!Number.isFinite(earliest)) return lines
  const maxDelta = durationMs > 0 ? durationMs - latest : Infinity
  const shift = Math.round(Math.min(maxDelta, Math.max(-earliest, delta)))
  return lines.map(line => ({ ...line,
    timeMs: line.timeMs === null ? null : line.timeMs + shift,
    words: line.words.map(word => ({ ...word, timeMs: word.timeMs === null ? null : word.timeMs + shift })),
  }))
}

// Stop invalid or partially timed drafts from replacing a good lyric.
// Ordered lines, absolute word start times, and UTF-8 text remain compatible
// with the existing Go parser for LRC and enhanced LRC.
export function serializeLRC(lines: TimingLine[], durationMs: number): string {
  if (!lines.length) throw new Error('Añade al menos una línea.')
  const inBounds = (at: number | null): at is number => at !== null && Number.isFinite(at) && at >= 0 && (durationMs <= 0 || at <= durationMs)
  let previous = -1
  return lines.map((line, index) => {
    if (!inBounds(line.timeMs)) throw new Error('Falta un tiempo válido en la línea ' + (index + 1) + '.')
    if (line.timeMs < previous) throw new Error('La línea ' + (index + 1) + ' está fuera de orden.')
    previous = line.timeMs
    let content = line.text
    if (line.words.some(word => word.timeMs !== null)) {
      if (line.words.map(word => word.text).join('').trim() !== line.text.trim()) throw new Error('Revisa las palabras de la línea ' + (index + 1) + '.')
      let previousWord = line.timeMs
      const nextLine = lines[index + 1]?.timeMs ?? Infinity
      content = line.words.map(word => {
        if (!inBounds(word.timeMs) || word.timeMs < previousWord || word.timeMs > nextLine) throw new Error('Completa y ordena las palabras de la línea ' + (index + 1) + '.')
        previousWord = word.timeMs
        return '<' + formatTimestamp(word.timeMs) + '>' + word.text
      }).join('')
    }
    return '[' + formatTimestamp(line.timeMs) + ']' + content
  }).join('\n')
}
