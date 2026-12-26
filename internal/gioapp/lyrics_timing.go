//go:build !wails

package gioapp

import (
	"fmt"
	"musica-nativa/internal/core"
	"strings"
	"unicode"
)

// -1 denotes an unmarked timestamp, unlike the valid mark at 0 ms.
const unmarkedNativeTime int64 = -1
const maxNativeLyricTime int64 = 999*60000 + 59999

type nativeTimingWord struct {
	text string
	at   int64
}
type nativeTimingLine struct {
	text  string
	at    int64
	words []nativeTimingWord
}
type nativeTimingDraft []nativeTimingLine

func nativeTimeLimit(duration int64) int64 {
	if duration > 0 {
		return min(duration, maxNativeLyricTime)
	}
	return maxNativeLyricTime
}
func nativeTimeLabel(ms int64) string {
	if ms < 0 {
		return "Sin marca"
	}
	return fmt.Sprintf("%02d:%02d.%03d", ms/60000, (ms/1000)%60, ms%1000)
}
func draftNativeTiming(text string) nativeTimingDraft {
	lines, synced := core.NativeParseLyrics(text)
	d := make(nativeTimingDraft, 0, len(lines))
	for _, l := range lines {
		if !synced && strings.TrimSpace(l.Text) == "" {
			continue
		}
		at := unmarkedNativeTime
		if synced {
			at = l.TimeMs
		}
		n := nativeTimingLine{text: l.Text, at: at}
		if synced {
			for _, w := range l.Words {
				n.words = append(n.words, nativeTimingWord{w.Text, w.TimeMs})
			}
		}
		d = append(d, n)
	}
	return d
}
func nativeSplitTimingWords(text string) []nativeTimingWord {
	var out []nativeTimingWord
	start := 0
	whitespace := false
	for i, r := range text {
		if unicode.IsSpace(r) {
			whitespace = true
			continue
		}
		if whitespace && i > start {
			out = append(out, nativeTimingWord{text[start:i], unmarkedNativeTime})
			start = i
		}
		whitespace = false
	}
	if start < len(text) {
		out = append(out, nativeTimingWord{text[start:], unmarkedNativeTime})
	}
	return out
}
func (d nativeTimingDraft) mark(li, wi int, word bool, at, duration int64) error {
	if li < 0 || li >= len(d) {
		return fmt.Errorf("Selecciona una línea")
	}
	limit := nativeTimeLimit(duration)
	if at < 0 || at > limit {
		return fmt.Errorf("Marca fuera de duración")
	}
	l := &d[li]
	if word {
		words := l.words
		if len(words) == 0 {
			words = nativeSplitTimingWords(l.text)
		}
		if wi < 0 || wi >= len(words) {
			return fmt.Errorf("Selecciona una palabra")
		}
		l.words = words
		l.words[wi].at = at
		if l.at == unmarkedNativeTime {
			l.at = at
		}
	} else {
		if l.at != unmarkedNativeTime {
			delta := at - l.at
			for _, w := range l.words {
				if w.at >= 0 && (w.at+delta < 0 || w.at+delta > limit) {
					return fmt.Errorf("El desplazamiento dejaría palabras fuera de duración")
				}
			}
			for i := range l.words {
				if l.words[i].at >= 0 {
					l.words[i].at += delta
				}
			}
		}
		l.at = at
	}
	return nil
}
func (d nativeTimingDraft) shift(delta, duration int64) {
	earliest, latest := int64(-1), int64(-1)
	consider := func(at int64) {
		if at < 0 {
			return
		}
		if earliest < 0 || at < earliest {
			earliest = at
		}
		if at > latest {
			latest = at
		}
	}
	for _, l := range d {
		consider(l.at)
		for _, w := range l.words {
			consider(w.at)
		}
	}
	if earliest < 0 {
		return
	}
	lo, hi := -earliest, nativeTimeLimit(duration)-latest
	if lo > hi {
		return
	}
	delta = min(hi, max(lo, delta))
	for i := range d {
		if d[i].at >= 0 {
			d[i].at += delta
		}
		for j := range d[i].words {
			if d[i].words[j].at >= 0 {
				d[i].words[j].at += delta
			}
		}
	}
}
func (d nativeTimingDraft) serialize(duration int64) (string, error) {
	if len(d) == 0 {
		return "", fmt.Errorf("Añade al menos una línea")
	}
	limit := nativeTimeLimit(duration)
	previous := int64(-1)
	visible := false
	var out strings.Builder
	for i, l := range d {
		if l.at < 0 || l.at > limit {
			return "", fmt.Errorf("Falta un tiempo válido en la línea %d", i+1)
		}
		if l.at < previous {
			return "", fmt.Errorf("La línea %d está fuera de orden", i+1)
		}
		previous = l.at
		if strings.ContainsAny(l.text, "\r\n") || core.NativeLineTimestamp(l.text) || core.NativeWordTimestamp(l.text) {
			return "", fmt.Errorf("Revisa marcas incrustadas en la línea %d", i+1)
		}
		if strings.TrimSpace(l.text) != "" {
			visible = true
		}
		if i > 0 {
			out.WriteByte('\n')
		}
		out.WriteString("[" + nativeTimeLabel(l.at) + "]")
		hasWords := false
		for _, w := range l.words {
			if w.at >= 0 {
				hasWords = true
				break
			}
		}
		if hasWords {
			last, next := l.at, limit
			if i+1 < len(d) && d[i+1].at >= 0 {
				next = d[i+1].at
			}
			var plain strings.Builder
			for _, w := range l.words {
				if w.at < last || w.at > next || w.at > limit {
					return "", fmt.Errorf("Completa y ordena las palabras de la línea %d", i+1)
				}
				last = w.at
				plain.WriteString(w.text)
				out.WriteString("<" + nativeTimeLabel(w.at) + ">" + w.text)
			}
			if strings.TrimSpace(plain.String()) != strings.TrimSpace(l.text) {
				return "", fmt.Errorf("Revisa las palabras de la línea %d", i+1)
			}
		} else {
			out.WriteString(l.text)
		}
	}
	if !visible {
		return "", fmt.Errorf("No hay texto visible")
	}
	text := out.String()
	if err := core.NativeValidateLyricsExport(text); err != nil {
		return "", err
	}
	return text, nil
}

// An LRC paste may not silently drop unmarked lines. Metadata and empty
// lines are allowed alongside timed lines.
func validateNativeTimingInput(text string) error {
	if !core.NativeHasTimestamp(text) {
		return nil
	}
	text = strings.ReplaceAll(strings.ReplaceAll(text, "\r\n", "\n"), "\r", "\n")
	for i, raw := range strings.Split(text, "\n") {
		raw = strings.TrimSpace(raw)
		if raw == "" || core.NativeInfoLine(raw) {
			continue
		}
		if !core.NativeLineTimestamp(raw) {
			return fmt.Errorf("La línea %d no tiene tiempo; pega texto sin marcas o un LRC completo", i+1)
		}
	}
	return nil
}
