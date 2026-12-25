// Package lrc parses and formats LRC (synced lyrics) text.
//
// This is a pure, side-effect-free package by design so it can be
// unit tested without any network or DB access.
package lrc

import (
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// Line is one synced lyric line.
type Line struct {
	TimeMs    int64
	Timestamp string // formatted as "[mm:ss.xx]"
	Text      string
}

var timeTagRe = regexp.MustCompile(`\[(\d{1,3}):(\d{2})(?:[.:](\d{1,3}))?\]`)

// timestampRe is one timestamp typed by a person, without its brackets.
var timestampRe = regexp.MustCompile(`^(\d{1,3}):([0-5]\d)(?:[.:](\d{1,3}))?$`)

// ParseTimestamp reads "[mm:ss.xx]", with or without the brackets and with up
// to three decimals. It returns the stored form and the time that form stands
// for, so the two always agree (ADR-031).
func ParseTimestamp(s string) (timestamp string, timeMs int64, ok bool) {
	s = strings.TrimSpace(s)
	if len(s) > 1 && s[0] == '[' && s[len(s)-1] == ']' {
		s = s[1 : len(s)-1]
	}
	m := timestampRe.FindStringSubmatch(s)
	if m == nil {
		return "", 0, false
	}
	ms, err := toMs(m[1], m[2], m[3])
	if err != nil {
		return "", 0, false
	}
	return formatTimestamp(ms), ms - ms%10, true
}

// wordTagRe matches the per-word tags of enhanced LRC, e.g. "<00:12.34>".
var wordTagRe = regexp.MustCompile(`<\d{1,3}:\d{2}(?:[.:]\d{1,3})?>`)

// metaTagRe matches the metadata tags this app uses, one per line.
var metaTagRe = regexp.MustCompile(`(?im)^[\s\x{FEFF}]*\[(ti|ar|al|offset):([^\]\r\n]*)\]`)

// Meta holds song details from LRC metadata tags; missing tags are empty.
type Meta struct {
	Title, Artist, Album string
	// OffsetMs shifts every line: positive means lyrics appear sooner.
	OffsetMs int64
}

// ParseMeta reads the [ti:], [ar:], [al:] and [offset:] tags of raw LRC text.
func ParseMeta(raw string) Meta {
	var meta Meta
	for _, m := range metaTagRe.FindAllStringSubmatch(raw, -1) {
		value := strings.TrimSpace(m[2])
		switch strings.ToLower(m[1]) {
		case "ti":
			meta.Title = value
		case "ar":
			meta.Artist = value
		case "al":
			meta.Album = value
		case "offset":
			meta.OffsetMs, _ = strconv.ParseInt(value, 10, 64)
		}
	}
	return meta
}

// Parse reads raw LRC text and returns synced lines ordered by time.
// The [offset:] tag is applied to every timestamp, and per-word tags are
// removed. Other metadata tags and blank lines are ignored. A line carrying multiple timestamps (e.g. "[00:01.00][00:05.00]
// text") expands into one Line per timestamp.
func Parse(raw string) ([]Line, error) {
	var lines []Line
	offsetMs := ParseMeta(raw).OffsetMs

	for _, rawLine := range strings.Split(strings.ReplaceAll(raw, "\r\n", "\n"), "\n") {
		rawLine = strings.TrimRight(rawLine, "\r")
		if strings.TrimSpace(rawLine) == "" {
			continue
		}

		matches := timeTagRe.FindAllStringSubmatchIndex(rawLine, -1)
		if len(matches) == 0 {
			continue // metadata tag or stray text, not a synced line
		}

		// Text is everything after the last timestamp tag.
		lastEnd := matches[len(matches)-1][1]
		text := strings.TrimSpace(rawLine[lastEnd:])
		if wordTagRe.MatchString(text) {
			// Tags often have a space on both sides, which would be left doubled.
			text = strings.Join(strings.Fields(wordTagRe.ReplaceAllString(text, "")), " ")
		}

		for _, m := range matches {
			minStr := rawLine[m[2]:m[3]]
			secStr := rawLine[m[4]:m[5]]
			fracStr := ""
			if m[6] != -1 {
				fracStr = rawLine[m[6]:m[7]]
			}

			timeMs, err := toMs(minStr, secStr, fracStr)
			if err != nil {
				return nil, fmt.Errorf("parse timestamp %q: %w", rawLine[m[0]:m[1]], err)
			}

			timeMs = max(timeMs-offsetMs, 0)

			lines = append(lines, Line{
				TimeMs:    timeMs,
				Timestamp: formatTimestamp(timeMs),
				Text:      text,
			})
		}
	}

	sort.SliceStable(lines, func(i, j int) bool { return lines[i].TimeMs < lines[j].TimeMs })
	// Only now: the timestamp keeps hundredths, and the time must agree with it.
	for i := range lines {
		lines[i].TimeMs -= lines[i].TimeMs % 10
	}
	return lines, nil
}

// Format renders lines back into LRC text, one "[mm:ss.xx]text" per line,
// sorted by time.
func Format(lines []Line) string {
	sorted := make([]Line, len(lines))
	copy(sorted, lines)
	sort.SliceStable(sorted, func(i, j int) bool { return sorted[i].TimeMs < sorted[j].TimeMs })

	var b strings.Builder
	for _, l := range sorted {
		ts := l.Timestamp
		if ts == "" {
			ts = formatTimestamp(l.TimeMs)
		}
		b.WriteString(ts)
		b.WriteString(l.Text)
		b.WriteByte('\n')
	}
	return b.String()
}

func toMs(minStr, secStr, fracStr string) (int64, error) {
	min, err := strconv.Atoi(minStr)
	if err != nil {
		return 0, err
	}
	sec, err := strconv.Atoi(secStr)
	if err != nil {
		return 0, err
	}

	frac := 0
	if fracStr != "" {
		// Normalize 1-3 digit fractional part to milliseconds (pad/truncate to 3 digits).
		padded := (fracStr + "000")[:3]
		frac, err = strconv.Atoi(padded)
		if err != nil {
			return 0, err
		}
	}

	return int64(min)*60_000 + int64(sec)*1_000 + int64(frac), nil
}

func formatTimestamp(timeMs int64) string {
	if timeMs < 0 {
		timeMs = 0
	}
	totalCentis := timeMs / 10
	min := totalCentis / 100 / 60
	sec := (totalCentis / 100) % 60
	centis := totalCentis % 100
	return fmt.Sprintf("[%02d:%02d.%02d]", min, sec, centis)
}
