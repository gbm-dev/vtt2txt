package processor

import (
	"fmt"
	"testing"
	"vtt2txt/parser"
)

func mustTimestamp(t *testing.T, s string) parser.Timestamp {
	t.Helper()
	ts, err := parser.ParseTimestamp(s)
	if err != nil {
		t.Fatalf("ParseTimestamp(%q) error: %v", s, err)
	}
	return ts
}

func TestProcessSortOrder(t *testing.T) {
	tests := []struct {
		name         string
		cues         []parser.Cue
		wantSpeakers []string
	}{
		{
			name: "same-second cues sort by milliseconds",
			cues: []parser.Cue{
				{Start: mustTimestamp(t, "00:00:12.900"), End: mustTimestamp(t, "00:00:13.000"), Speaker: "Bob", Text: "second"},
				{Start: mustTimestamp(t, "00:00:12.100"), End: mustTimestamp(t, "00:00:12.500"), Speaker: "Alice", Text: "first"},
			},
			wantSpeakers: []string{"Alice", "Bob"},
		},
		{
			name: "equal timestamps preserve input order",
			cues: []parser.Cue{
				{Start: mustTimestamp(t, "00:00:05.000"), End: mustTimestamp(t, "00:00:06.000"), Speaker: "Alice", Text: "one"},
				{Start: mustTimestamp(t, "00:00:05.000"), End: mustTimestamp(t, "00:00:06.000"), Speaker: "Bob", Text: "two"},
				{Start: mustTimestamp(t, "00:00:05.000"), End: mustTimestamp(t, "00:00:06.000"), Speaker: "Carol", Text: "three"},
			},
			wantSpeakers: []string{"Alice", "Bob", "Carol"},
		},
		{
			name: "distinct seconds sort chronologically",
			cues: []parser.Cue{
				{Start: mustTimestamp(t, "00:01:00.000"), End: mustTimestamp(t, "00:01:01.000"), Speaker: "Bob", Text: "later"},
				{Start: mustTimestamp(t, "00:00:30.000"), End: mustTimestamp(t, "00:00:31.000"), Speaker: "Alice", Text: "earlier"},
			},
			wantSpeakers: []string{"Alice", "Bob"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			blocks := NewProcessor(tt.cues).Process()
			if len(blocks) != len(tt.wantSpeakers) {
				t.Fatalf("got %d blocks, want %d", len(blocks), len(tt.wantSpeakers))
			}
			for i, want := range tt.wantSpeakers {
				if blocks[i].Speaker != want {
					t.Errorf("blocks[%d].Speaker = %q, want %q", i, blocks[i].Speaker, want)
				}
			}
		})
	}
}

// TestProcessSortStabilityWithDuplicateKeys guards the sort.SliceStable in
// sortByTimestamp with an input large enough to matter: a handful of equal
// keys stays stable under sort.Slice too (pdqsort falls back to insertion
// sort below its partitioning threshold), so a small test cannot catch a
// regression to the unstable sort. 90 cues cycling through 3 duplicate-heavy
// keys force real partitioning, which scrambles equal keys under sort.Slice.
func TestProcessSortStabilityWithDuplicateKeys(t *testing.T) {
	const n = 90
	cues := make([]parser.Cue, n)
	for i := range cues {
		// Start keys cycle 0s, 1s, 2s — 30 duplicates of each, interleaved.
		start := mustTimestamp(t, fmt.Sprintf("00:00:0%d.000", i%3))
		end := mustTimestamp(t, fmt.Sprintf("00:00:0%d.500", i%3))
		cues[i] = parser.Cue{
			Start: start,
			End:   end,
			// Unique speakers prevent grouping, so blocks mirror sort order.
			Speaker: fmt.Sprintf("S%02d", i),
			// Sequence tag makes stability violations visible in the output.
			Text: fmt.Sprintf("seq-%02d", i),
		}
	}

	// Stable sort by key: all key-0 cues in input order, then key-1, then key-2.
	var wantTexts []string
	for key := 0; key < 3; key++ {
		for i := key; i < n; i += 3 {
			wantTexts = append(wantTexts, fmt.Sprintf("seq-%02d", i))
		}
	}

	blocks := NewProcessor(cues).Process()
	if len(blocks) != n {
		t.Fatalf("got %d blocks, want %d", len(blocks), n)
	}
	for i, want := range wantTexts {
		if blocks[i].Text != want {
			t.Errorf("blocks[%d].Text = %q, want %q (equal-key input order not preserved)", i, blocks[i].Text, want)
		}
	}
}

func TestProcessGroupsConsecutiveSameSpeaker(t *testing.T) {
	cues := []parser.Cue{
		{Start: mustTimestamp(t, "00:00:10.500"), End: mustTimestamp(t, "00:00:15.750"), Speaker: "John Doe", Text: "Hello everyone, welcome to the meeting."},
		{Start: mustTimestamp(t, "00:00:15.750"), End: mustTimestamp(t, "00:00:20.100"), Speaker: "John Doe", Text: "Today we'll discuss the project timeline."},
	}

	blocks := NewProcessor(cues).Process()
	if len(blocks) != 1 {
		t.Fatalf("got %d blocks, want 1", len(blocks))
	}
	want := "Hello everyone, welcome to the meeting. Today we'll discuss the project timeline."
	if blocks[0].Text != want {
		t.Errorf("blocks[0].Text = %q, want %q", blocks[0].Text, want)
	}
	if got := blocks[0].Start.String(); got != "00:00:10" {
		t.Errorf("blocks[0].Start = %q, want %q", got, "00:00:10")
	}
	if got := blocks[0].End.String(); got != "00:00:20" {
		t.Errorf("blocks[0].End = %q, want %q", got, "00:00:20")
	}
}
