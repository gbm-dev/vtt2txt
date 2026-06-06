package processor

import (
	"testing"
	"vtt2txt/parser"
)

func ts(h, m, s int) parser.Timestamp {
	return parser.Timestamp{Hours: h, Minutes: m, Seconds: s}
}

func TestProcess_Empty(t *testing.T) {
	if got := NewProcessor(nil).Process(); got != nil {
		t.Errorf("Process(nil) = %v, want nil", got)
	}
	if got := NewProcessor([]parser.Cue{}).Process(); got != nil {
		t.Errorf("Process(empty) = %v, want nil", got)
	}
}

func TestProcess_SortsByTimestamp(t *testing.T) {
	cues := []parser.Cue{
		{Start: ts(0, 0, 30), End: ts(0, 0, 35), Speaker: "C", Text: "third"},
		{Start: ts(0, 0, 10), End: ts(0, 0, 15), Speaker: "A", Text: "first"},
		{Start: ts(0, 0, 20), End: ts(0, 0, 25), Speaker: "B", Text: "second"},
	}
	blocks := NewProcessor(cues).Process()
	if len(blocks) != 3 {
		t.Fatalf("got %d blocks, want 3", len(blocks))
	}
	wantOrder := []string{"A", "B", "C"}
	for i, w := range wantOrder {
		if blocks[i].Speaker != w {
			t.Errorf("block[%d].Speaker = %q, want %q", i, blocks[i].Speaker, w)
		}
	}
}

func TestProcess_GroupsConsecutiveSpeaker(t *testing.T) {
	cues := []parser.Cue{
		{Start: ts(0, 0, 1), End: ts(0, 0, 2), Speaker: "Alice", Text: "Hello"},
		{Start: ts(0, 0, 2), End: ts(0, 0, 3), Speaker: "Alice", Text: "world"},
		{Start: ts(0, 0, 3), End: ts(0, 0, 4), Speaker: "Bob", Text: "Hi"},
	}
	blocks := NewProcessor(cues).Process()
	if len(blocks) != 2 {
		t.Fatalf("got %d blocks, want 2", len(blocks))
	}
	if blocks[0].Speaker != "Alice" || blocks[0].Text != "Hello world" {
		t.Errorf("block[0] = %+v", blocks[0])
	}
	// Merged block should span from the first cue's start to the last cue's end.
	if blocks[0].Start != ts(0, 0, 1) || blocks[0].End != ts(0, 0, 3) {
		t.Errorf("block[0] span = %v -> %v, want 00:00:01 -> 00:00:03", blocks[0].Start, blocks[0].End)
	}
	if blocks[1].Speaker != "Bob" || blocks[1].Text != "Hi" {
		t.Errorf("block[1] = %+v", blocks[1])
	}
}

func TestProcess_AlternatingSpeakersNotMerged(t *testing.T) {
	cues := []parser.Cue{
		{Start: ts(0, 0, 1), End: ts(0, 0, 2), Speaker: "Alice", Text: "a"},
		{Start: ts(0, 0, 2), End: ts(0, 0, 3), Speaker: "Bob", Text: "b"},
		{Start: ts(0, 0, 3), End: ts(0, 0, 4), Speaker: "Alice", Text: "c"},
	}
	blocks := NewProcessor(cues).Process()
	if len(blocks) != 3 {
		t.Fatalf("got %d blocks, want 3 (alternating speakers must not merge)", len(blocks))
	}
}

// TestProcess_StableOrderWithinSameSecond verifies that cues sharing the same
// (second-precise) start timestamp keep their original input order, so the
// grouped output is deterministic.
func TestProcess_StableOrderWithinSameSecond(t *testing.T) {
	cues := []parser.Cue{
		{Start: ts(0, 0, 5), End: ts(0, 0, 6), Speaker: "First", Text: "1"},
		{Start: ts(0, 0, 5), End: ts(0, 0, 6), Speaker: "Second", Text: "2"},
		{Start: ts(0, 0, 5), End: ts(0, 0, 6), Speaker: "Third", Text: "3"},
	}
	blocks := NewProcessor(cues).Process()
	if len(blocks) != 3 {
		t.Fatalf("got %d blocks, want 3", len(blocks))
	}
	want := []string{"First", "Second", "Third"}
	for i, w := range want {
		if blocks[i].Speaker != w {
			t.Errorf("block[%d].Speaker = %q, want %q", i, blocks[i].Speaker, w)
		}
	}
}

func TestProcess_SingleCue(t *testing.T) {
	cues := []parser.Cue{
		{Start: ts(0, 0, 1), End: ts(0, 0, 2), Speaker: "Solo", Text: "only"},
	}
	blocks := NewProcessor(cues).Process()
	if len(blocks) != 1 || blocks[0].Speaker != "Solo" || blocks[0].Text != "only" {
		t.Fatalf("got %+v, want single Solo block", blocks)
	}
}

func TestProcess_DoesNotMutateInput(t *testing.T) {
	cues := []parser.Cue{
		{Start: ts(0, 0, 30), Speaker: "C"},
		{Start: ts(0, 0, 10), Speaker: "A"},
	}
	NewProcessor(cues).Process()
	if cues[0].Speaker != "C" || cues[1].Speaker != "A" {
		t.Errorf("Process mutated the input slice: %+v", cues)
	}
}
