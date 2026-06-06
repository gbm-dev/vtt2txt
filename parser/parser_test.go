package parser

import (
	"strings"
	"testing"
)

func TestParse_Basic(t *testing.T) {
	input := `WEBVTT

00:00:10.500 --> 00:00:15.750
<v John Doe>Hello everyone, welcome to the meeting.</v>

00:00:15.750 --> 00:00:20.100
<v Jane Smith>Thanks for having me.</v>
`
	cues, err := NewParser(strings.NewReader(input)).Parse()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(cues) != 2 {
		t.Fatalf("got %d cues, want 2", len(cues))
	}
	if cues[0].Speaker != "John Doe" || cues[0].Text != "Hello everyone, welcome to the meeting." {
		t.Errorf("cue[0] = %+v", cues[0])
	}
	if cues[0].Start != (Timestamp{0, 0, 10}) || cues[0].End != (Timestamp{0, 0, 15}) {
		t.Errorf("cue[0] timestamps = %v -> %v", cues[0].Start, cues[0].End)
	}
	if cues[1].Speaker != "Jane Smith" {
		t.Errorf("cue[1].Speaker = %q", cues[1].Speaker)
	}
}

func TestParse_SkipsUUIDCueIDs(t *testing.T) {
	input := `WEBVTT

12345678-1234-1234-1234-123456789abc/0-0
00:00:01.000 --> 00:00:02.000
<v Alice>Hi.</v>
`
	cues, err := NewParser(strings.NewReader(input)).Parse()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(cues) != 1 || cues[0].Speaker != "Alice" {
		t.Fatalf("got %+v, want single Alice cue", cues)
	}
}

// TestParse_CueSettings verifies that cues whose timestamp line carries valid
// WebVTT cue settings are not silently dropped.
func TestParse_CueSettings(t *testing.T) {
	input := `WEBVTT

00:00:01.000 --> 00:00:02.000 align:start position:50%
<v Bob>Settings should not break parsing.</v>
`
	cues, err := NewParser(strings.NewReader(input)).Parse()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(cues) != 1 {
		t.Fatalf("got %d cues, want 1 (cue with settings was dropped)", len(cues))
	}
	if cues[0].Text != "Settings should not break parsing." {
		t.Errorf("text = %q", cues[0].Text)
	}
}

func TestParse_NoSpeakerTag(t *testing.T) {
	input := `WEBVTT

00:00:01.000 --> 00:00:02.000
Just some plain text.
`
	cues, err := NewParser(strings.NewReader(input)).Parse()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(cues) != 1 {
		t.Fatalf("got %d cues, want 1", len(cues))
	}
	if cues[0].Speaker != "Unknown Speaker" {
		t.Errorf("speaker = %q, want %q", cues[0].Speaker, "Unknown Speaker")
	}
	if cues[0].Text != "Just some plain text." {
		t.Errorf("text = %q", cues[0].Text)
	}
}

func TestParse_HTMLEntitiesDecoded(t *testing.T) {
	input := `WEBVTT

00:00:01.000 --> 00:00:02.000
<v Carol>Tom &amp; Jerry said &quot;hi&quot;.</v>
`
	cues, err := NewParser(strings.NewReader(input)).Parse()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cues[0].Text != `Tom & Jerry said "hi".` {
		t.Errorf("text = %q", cues[0].Text)
	}
}

func TestParse_MissingHeader(t *testing.T) {
	_, err := NewParser(strings.NewReader("00:00:01.000 --> 00:00:02.000\ntext\n")).Parse()
	if err == nil {
		t.Fatal("expected error for missing WEBVTT header")
	}
}

func TestParse_EmptyInput(t *testing.T) {
	_, err := NewParser(strings.NewReader("")).Parse()
	if err == nil {
		t.Fatal("expected error for empty input")
	}
}

func TestParse_NoCues(t *testing.T) {
	cues, err := NewParser(strings.NewReader("WEBVTT\n\n")).Parse()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(cues) != 0 {
		t.Fatalf("got %d cues, want 0", len(cues))
	}
}

func TestParse_HeaderWithTrailingText(t *testing.T) {
	// "WEBVTT - Some title" is valid; parser checks for the WEBVTT prefix.
	input := `WEBVTT - My Recording

00:00:01.000 --> 00:00:02.000
<v Dave>Works.</v>
`
	cues, err := NewParser(strings.NewReader(input)).Parse()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(cues) != 1 {
		t.Fatalf("got %d cues, want 1", len(cues))
	}
}

func TestExtractSpeakerAndText(t *testing.T) {
	tests := []struct {
		name        string
		lines       []string
		wantSpeaker string
		wantText    string
	}{
		{
			name:        "single line with closing tag",
			lines:       []string{"<v Alice>Hello there.</v>"},
			wantSpeaker: "Alice",
			wantText:    "Hello there.",
		},
		{
			name:        "single line without closing tag",
			lines:       []string{"<v Bob>No closing tag"},
			wantSpeaker: "Bob",
			wantText:    "No closing tag",
		},
		{
			name:        "multiline cue",
			lines:       []string{"<v Carol>First line", "second line</v>"},
			wantSpeaker: "Carol",
			wantText:    "First line second line",
		},
		{
			name:        "no speaker tag",
			lines:       []string{"Plain text only"},
			wantSpeaker: "",
			wantText:    "Plain text only",
		},
		{
			name:        "speaker name is trimmed",
			lines:       []string{"<v   Spaced Name   >text</v>"},
			wantSpeaker: "Spaced Name",
			wantText:    "text",
		},
		{
			name:        "empty input",
			lines:       nil,
			wantSpeaker: "",
			wantText:    "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			speaker, text := extractSpeakerAndText(tt.lines)
			if speaker != tt.wantSpeaker {
				t.Errorf("speaker = %q, want %q", speaker, tt.wantSpeaker)
			}
			if text != tt.wantText {
				t.Errorf("text = %q, want %q", text, tt.wantText)
			}
		})
	}
}
