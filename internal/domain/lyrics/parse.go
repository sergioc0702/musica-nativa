package lyrics

import (
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
)

var (
	lrcTimeTag   = regexp.MustCompile(`^\[(\d{1,3}):(\d{1,2})(?:[.:](\d{1,3}))?\]`)
	lrcInfoTag   = regexp.MustCompile(`^\[([a-zA-Z#]+):([^\]]*)\]\s*$`)
	lrcWordTag   = regexp.MustCompile(`<(\d{1,3}):(\d{1,2})(?:[.:](\d{1,3}))?>`)
	anyTimestamp = regexp.MustCompile(`(?m)^\s*\[\d{1,3}:\d{1,2}(?:[.:]\d{1,3})?\]`)
)

// lrcMillis turns the parts of an LRC timestamp into milliseconds; the
// fraction may be tenths, hundredths or thousandths of a second.
func lrcMillis(minutes, seconds, fraction string) int64 {
	m, _ := strconv.ParseInt(minutes, 10, 64)
	s, _ := strconv.ParseInt(seconds, 10, 64)
	total := (m*60 + s) * 1000
	if fraction != "" {
		f, _ := strconv.ParseInt(fraction, 10, 64)
		switch len(fraction) {
		case 1:
			f *= 100
		case 2:
			f *= 10
		}
		total += f
	}
	return total
}

// Parse reads LRC (synced) or plain lyrics. Synced lines come back in
// time order; plain lyrics keep their lines, blank ones between verses too.
func Parse(text string) ([]Line, bool) {
	text = strings.ReplaceAll(strings.ReplaceAll(text, "\r\n", "\n"), "\r", "\n")
	if !anyTimestamp.MatchString(text) {
		return plainLines(text), false
	}
	var offset int64
	var lines []Line
	for _, raw := range strings.Split(text, "\n") {
		raw = strings.TrimSpace(raw)
		if info := lrcInfoTag.FindStringSubmatch(raw); info != nil && !lrcTimeTag.MatchString(raw) {
			if strings.EqualFold(info[1], "offset") {
				offset, _ = strconv.ParseInt(strings.TrimSpace(info[2]), 10, 64)
			}
			continue
		}
		var times []int64
		for {
			match := lrcTimeTag.FindStringSubmatch(raw)
			if match == nil {
				break
			}
			times = append(times, lrcMillis(match[1], match[2], match[3]))
			raw = raw[len(match[0]):]
		}
		if len(times) == 0 {
			continue // a line without a time cannot be placed
		}
		body, words := lineWords(strings.TrimSpace(raw))
		for i, at := range times {
			if i > 0 {
				words = slices.Clone(words)
			}
			lines = append(lines, Line{TimeMs: at, Text: body, Words: words})
		}
	}
	sort.SliceStable(lines, func(i, j int) bool { return lines[i].TimeMs < lines[j].TimeMs })
	for i := range lines {
		lines[i].TimeMs = max(lines[i].TimeMs-offset, 0)
		for j := range lines[i].Words {
			lines[i].Words[j].TimeMs = max(lines[i].Words[j].TimeMs-offset, 0)
		}
	}
	return lines, true
}

// lineWords splits a line with <mm:ss.xx> word tags into its words. Without
// tags the line has no word timings.
func lineWords(body string) (string, []Word) {
	tags := lrcWordTag.FindAllStringSubmatchIndex(body, -1)
	if len(tags) == 0 {
		return body, nil
	}
	var words []Word
	var text strings.Builder
	text.WriteString(body[:tags[0][0]])
	for i, tag := range tags {
		end := len(body)
		if i+1 < len(tags) {
			end = tags[i+1][0]
		}
		word := body[tag[1]:end]
		if word == "" {
			continue
		}
		at := lrcMillis(body[tag[2]:tag[3]], body[tag[4]:tag[5]], optionalGroup(body, tag[6], tag[7]))
		words = append(words, Word{TimeMs: at, Text: word})
		text.WriteString(word)
	}
	return strings.TrimSpace(text.String()), trimLastWord(words)
}

func optionalGroup(text string, start, end int) string {
	if start < 0 {
		return ""
	}
	return text[start:end]
}

// trimLastWord drops the trailing space of the last word, so the words add
// up to the line's text.
func trimLastWord(words []Word) []Word {
	if len(words) > 0 {
		words[len(words)-1].Text = strings.TrimRight(words[len(words)-1].Text, " \t")
	}
	return words
}

func plainLines(text string) []Line {
	raw := strings.Split(strings.Trim(text, "\n \t"), "\n")
	lines := make([]Line, 0, len(raw))
	for _, line := range raw {
		lines = append(lines, Line{Text: strings.TrimSpace(line)})
	}
	if len(lines) == 1 && lines[0].Text == "" {
		return nil
	}
	return lines
}
