package httpapi

import (
	"fmt"
	"slices"
	"testing"

	appdb "lrc-translate/backend/internal/db"
)

func times(lines []LineDTO) []string {
	var out []string
	for _, l := range lines {
		out = append(out, fmt.Sprintf("%s=%d", l.Timestamp, l.TimeMs))
	}
	return out
}

func TestEditingATimestampMovesTheTime(t *testing.T) {
	_, h := newTestServer(t, nil,
		appdb.Line{LineIndex: 0, Original: "a", Timestamp: "[00:01.00]", TimeMs: 1000},
		appdb.Line{LineIndex: 1, Original: "b", Timestamp: "[00:05.00]", TimeMs: 5000})

	// A time sent by the client is not used.
	got := call[LineDTO](t, h, "PUT", "/api/tracks/t1/lines/1", `{"timestamp":"02:00","time_ms":7}`, 200)
	if got.Timestamp != "[02:00.00]" || got.TimeMs != 120000 {
		t.Fatalf("got %s at %d", got.Timestamp, got.TimeMs)
	}
	if only := call[LineDTO](t, h, "PUT", "/api/tracks/t1/lines/2", `{"time_ms":7}`, 200); only.TimeMs != 5000 {
		t.Errorf("time_ms alone moved the line to %d", only.TimeMs)
	}

	// What an export sorts by.
	lines := call[TrackDTO](t, h, "GET", "/api/tracks/t1", "", 200).Lines
	slices.SortStableFunc(lines, func(a, b LineDTO) int { return int(a.TimeMs - b.TimeMs) })
	if order := times(lines); !slices.Equal(order, []string{"[00:05.00]=5000", "[02:00.00]=120000"}) {
		t.Errorf("order = %v", order)
	}
}

func TestABadTimestampIsRefused(t *testing.T) {
	_, h := newTestServer(t, nil, appdb.Line{Original: "a", Timestamp: "[00:01.00]", TimeMs: 1000})
	for _, bad := range []string{"banana", "", "[00:61.00]", "[00:01.00]x"} {
		body := fmt.Sprintf(`{"timestamp":%q,"translation":"mine"}`, bad)
		got := call[map[string]string](t, h, "PUT", "/api/tracks/t1/lines/1", body, 400)
		if got["reason"] != "invalid_timestamp" || got["error"] == "" {
			t.Errorf("%q: %v", bad, got)
		}
	}
	line := call[TrackDTO](t, h, "GET", "/api/tracks/t1", "", 200).Lines[0]
	if line.Timestamp != "[00:01.00]" || line.TimeMs != 1000 || line.Translation != "" {
		t.Errorf("a refused request changed the line: %+v", line)
	}
}
