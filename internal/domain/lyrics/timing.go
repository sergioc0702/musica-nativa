package lyrics

import (
	"fmt"
	"strings"
	"unicode"
)

// -1 denotes an unmarked timestamp, unlike the valid mark at 0 ms.
const Unmarked int64 = -1
const maxTime int64 = 999*60000 + 59999

// Draft contains editable lines. Unsynchronized lines and words start unmarked.
type Draft []Line

func TimeLimit(duration int64) int64 {
	if duration > 0 {
		return min(duration, maxTime)
	}
	return maxTime
}

func TimeLabel(ms int64) string {
	if ms < 0 {
		return "Sin marca"
	}
	return fmt.Sprintf("%02d:%02d.%03d", ms/60000, (ms/1000)%60, ms%1000)
}

func NewDraft(text string) Draft {
	lines, synced := Parse(text)
	if synced {
		return Draft(lines)
	}
	draft := make(Draft, 0, len(lines))
	for _, line := range lines {
		if line.Text != "" {
			draft = append(draft, Line{Text: line.Text, TimeMs: Unmarked})
		}
	}
	return draft
}

func SplitWords(text string) []Word {
	var out []Word
	start := 0
	whitespace := false
	for i, r := range text {
		if unicode.IsSpace(r) {
			whitespace = true
			continue
		}
		if whitespace && i > start {
			out = append(out, Word{Text: text[start:i], TimeMs: Unmarked})
			start = i
		}
		whitespace = false
	}
	if start < len(text) {
		out = append(out, Word{Text: text[start:], TimeMs: Unmarked})
	}
	return out
}

func (d Draft) Mark(li, wi int, word bool, at, duration int64) error {
	if li < 0 || li >= len(d) {
		return fmt.Errorf("Selecciona una línea")
	}
	limit := TimeLimit(duration)
	if at < 0 || at > limit {
		return fmt.Errorf("Marca fuera de duración")
	}
	l := &d[li]
	if word {
		words := l.Words
		if len(words) == 0 {
			words = SplitWords(l.Text)
		}
		if wi < 0 || wi >= len(words) {
			return fmt.Errorf("Selecciona una palabra")
		}
		l.Words = words
		l.Words[wi].TimeMs = at
		if l.TimeMs == Unmarked {
			l.TimeMs = at
		}
	} else {
		if l.TimeMs != Unmarked {
			delta := at - l.TimeMs
			for _, w := range l.Words {
				if w.TimeMs >= 0 && (w.TimeMs+delta < 0 || w.TimeMs+delta > limit) {
					return fmt.Errorf("El desplazamiento dejaría palabras fuera de duración")
				}
			}
			for i := range l.Words {
				if l.Words[i].TimeMs >= 0 {
					l.Words[i].TimeMs += delta
				}
			}
		}
		l.TimeMs = at
	}
	return nil
}

func (d Draft) Shift(delta, duration int64) {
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
		consider(l.TimeMs)
		for _, w := range l.Words {
			consider(w.TimeMs)
		}
	}
	if earliest < 0 {
		return
	}
	lo, hi := -earliest, TimeLimit(duration)-latest
	if lo > hi {
		return
	}
	delta = min(hi, max(lo, delta))
	for i := range d {
		if d[i].TimeMs >= 0 {
			d[i].TimeMs += delta
		}
		for j := range d[i].Words {
			if d[i].Words[j].TimeMs >= 0 {
				d[i].Words[j].TimeMs += delta
			}
		}
	}
}

func (d Draft) Serialize(duration int64) (string, error) {
	if len(d) == 0 {
		return "", fmt.Errorf("Añade al menos una línea")
	}
	limit := TimeLimit(duration)
	previous := int64(-1)
	visible := false
	var out strings.Builder
	for i, l := range d {
		if l.TimeMs < 0 || l.TimeMs > limit {
			return "", fmt.Errorf("Falta un tiempo válido en la línea %d", i+1)
		}
		if l.TimeMs < previous {
			return "", fmt.Errorf("La línea %d está fuera de orden", i+1)
		}
		previous = l.TimeMs
		if strings.ContainsAny(l.Text, "\r\n") || lrcTimeTag.MatchString(l.Text) || lrcWordTag.MatchString(l.Text) {
			return "", fmt.Errorf("Revisa marcas incrustadas en la línea %d", i+1)
		}
		if strings.TrimSpace(l.Text) != "" {
			visible = true
		}
		if i > 0 {
			out.WriteByte('\n')
		}
		out.WriteString("[" + TimeLabel(l.TimeMs) + "]")
		hasWords := false
		for _, w := range l.Words {
			if w.TimeMs >= 0 {
				hasWords = true
				break
			}
		}
		if hasWords {
			last, next := l.TimeMs, limit
			if i+1 < len(d) && d[i+1].TimeMs >= 0 {
				next = d[i+1].TimeMs
			}
			var plain strings.Builder
			for _, w := range l.Words {
				if w.TimeMs < last || w.TimeMs > next || w.TimeMs > limit {
					return "", fmt.Errorf("Completa y ordena las palabras de la línea %d", i+1)
				}
				last = w.TimeMs
				plain.WriteString(w.Text)
				out.WriteString("<" + TimeLabel(w.TimeMs) + ">" + w.Text)
			}
			if strings.TrimSpace(plain.String()) != strings.TrimSpace(l.Text) {
				return "", fmt.Errorf("Revisa las palabras de la línea %d", i+1)
			}
		} else {
			out.WriteString(l.Text)
		}
	}
	if !visible {
		return "", fmt.Errorf("No hay texto visible")
	}
	text := out.String()
	if err := ValidateExport(text); err != nil {
		return "", err
	}
	return text, nil
}

// An LRC paste may not silently drop unmarked lines. Metadata and empty
// lines are allowed alongside timed lines.
func ValidateInput(text string) error {
	if !anyTimestamp.MatchString(text) {
		return nil
	}
	text = strings.ReplaceAll(strings.ReplaceAll(text, "\r\n", "\n"), "\r", "\n")
	for i, raw := range strings.Split(text, "\n") {
		raw = strings.TrimSpace(raw)
		if raw == "" || lrcInfoTag.MatchString(raw) {
			continue
		}
		if !lrcTimeTag.MatchString(raw) {
			return fmt.Errorf("La línea %d no tiene tiempo; pega texto sin marcas o un LRC completo", i+1)
		}
	}
	return nil
}
