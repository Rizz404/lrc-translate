package lrc

import (
	"slices"
	"testing"
)

func TestParse_Basic(t *testing.T) {
	raw := "[ti:Sample]\n[ar:Someone]\n[00:01.00]first line\n[00:12.34]second line\n\n[00:00.50]zero-ish line\n"

	lines, err := Parse(raw)
	if err != nil {
		t.Fatalf("Parse returned error: %v", err)
	}
	if len(lines) != 3 {
		t.Fatalf("expected 3 lines, got %d: %+v", len(lines), lines)
	}

	// Must come back sorted by time.
	want := []Line{
		{TimeMs: 500, Timestamp: "[00:00.50]", Text: "zero-ish line"},
		{TimeMs: 1000, Timestamp: "[00:01.00]", Text: "first line"},
		{TimeMs: 12340, Timestamp: "[00:12.34]", Text: "second line"},
	}
	for i, w := range want {
		if lines[i] != w {
			t.Errorf("line %d: got %+v, want %+v", i, lines[i], w)
		}
	}
}

func TestParse_MultipleTimestampsOnOneLine(t *testing.T) {
	raw := "[00:01.00][00:05.00]repeated chorus"

	lines, err := Parse(raw)
	if err != nil {
		t.Fatalf("Parse returned error: %v", err)
	}
	if len(lines) != 2 {
		t.Fatalf("expected 2 expanded lines, got %d: %+v", len(lines), lines)
	}
	if lines[0].Text != "repeated chorus" || lines[1].Text != "repeated chorus" {
		t.Errorf("expanded lines should share the same text, got %+v", lines)
	}
}

func TestParse_IgnoresBlankAndMetadataOnlyLines(t *testing.T) {
	raw := "[length: 03:45]\n\n   \n[00:02.00]only real line\n"

	lines, err := Parse(raw)
	if err != nil {
		t.Fatalf("Parse returned error: %v", err)
	}
	if len(lines) != 1 {
		t.Fatalf("expected 1 line, got %d: %+v", len(lines), lines)
	}
	if lines[0].Text != "only real line" {
		t.Errorf("got text %q", lines[0].Text)
	}
}

func TestFormat_RoundTripsThroughParse(t *testing.T) {
	original := []Line{
		{TimeMs: 12340, Text: "second"},
		{TimeMs: 1000, Text: "first"},
	}

	formatted := Format(original)
	reparsed, err := Parse(formatted)
	if err != nil {
		t.Fatalf("Parse(Format(...)) returned error: %v", err)
	}

	if len(reparsed) != 2 {
		t.Fatalf("expected 2 lines after round-trip, got %d", len(reparsed))
	}
	if reparsed[0].Text != "first" || reparsed[0].TimeMs != 1000 {
		t.Errorf("round-trip line 0 mismatch: %+v", reparsed[0])
	}
	if reparsed[1].Text != "second" || reparsed[1].TimeMs != 12340 {
		t.Errorf("round-trip line 1 mismatch: %+v", reparsed[1])
	}
}

func TestFormatTimestamp(t *testing.T) {
	cases := map[int64]string{
		0:      "[00:00.00]",
		500:    "[00:00.50]",
		1000:   "[00:01.00]",
		61_230: "[01:01.23]",
	}
	for ms, want := range cases {
		if got := formatTimestamp(ms); got != want {
			t.Errorf("formatTimestamp(%d) = %q, want %q", ms, got, want)
		}
	}
}

func TestParse_AppliesOffsetAndStripsWordTags(t *testing.T) {
	lines, err := Parse("[offset:+500]\n[00:00.20]early\n[00:02.00]<00:02.00> hello <00:02.50> world")
	if err != nil {
		t.Fatal(err)
	}
	want := []Line{
		{TimeMs: 0, Timestamp: "[00:00.00]", Text: "early"},
		{TimeMs: 1500, Timestamp: "[00:01.50]", Text: "hello world"},
	}
	if len(lines) != 2 || lines[0] != want[0] || lines[1] != want[1] {
		t.Errorf("got %+v, want %+v", lines, want)
	}
}

func TestParseMeta(t *testing.T) {
	got := ParseMeta("\ufeff[ti: Song ]\r\n[AR:Singer]\r\n[al:Album]\r\n[00:01.00]text")
	if got != (Meta{Title: "Song", Artist: "Singer", Album: "Album"}) {
		t.Errorf("got %+v", got)
	}
}

func TestParseTimestamp(t *testing.T) {
	for input, want := range map[string]struct {
		timestamp string
		timeMs    int64
	}{
		"[02:00.00]": {"[02:00.00]", 120000}, " 02:00.5 ": {"[02:00.50]", 120500},
		"[0:07]": {"[00:07.00]", 7000}, "[00:12:34]": {"[00:12.34]", 12340},
		"[00:12.349]": {"[00:12.34]", 12340}, "[125:00.00]": {"[125:00.00]", 7500000},
		// Not timestamps.
		"": {}, "banana": {}, "[00:75.00]": {}, "[00:1.00]": {}, "[00:01.00": {}, "00:01.00]": {},
		"[00:01.00][00:02.00]": {}, "[00:01.00] x": {}, "[-1:00.00]": {}, "[1000:00.00]": {},
	} {
		timestamp, timeMs, ok := ParseTimestamp(input)
		if timestamp != want.timestamp || timeMs != want.timeMs || ok != (want.timestamp != "") {
			t.Errorf("%q = %q, %d, %v", input, timestamp, timeMs, ok)
		}
	}
}

func TestParseKeepsTimeInStepWithTimestamp(t *testing.T) {
	lines, err := Parse("[00:12.349]later\n[00:12.341]sooner")
	if err != nil {
		t.Fatal(err)
	}
	// Sorted by the full time, then cut to what the timestamp says.
	want := []Line{{TimeMs: 12340, Timestamp: "[00:12.34]", Text: "sooner"}, {TimeMs: 12340, Timestamp: "[00:12.34]", Text: "later"}}
	if !slices.Equal(lines, want) {
		t.Errorf("got %+v", lines)
	}
}
