package parser

import (
	"strings"
	"testing"
)

func TestParseHourlessTimestamps(t *testing.T) {
	input := `WEBVTT

00:03.500 --> 00:07.000
<v Alice>Hi there.</v>
`
	p := NewParser(strings.NewReader(input))
	cues, err := p.Parse()
	if err != nil {
		t.Fatalf("Parse() error: %v", err)
	}
	if len(cues) != 1 {
		t.Fatalf("got %d cues, want 1", len(cues))
	}
	if got := cues[0].Start.ToMilliseconds(); got != 3500 {
		t.Errorf("cues[0].Start.ToMilliseconds() = %d, want 3500", got)
	}
	if got := cues[0].End.ToMilliseconds(); got != 7000 {
		t.Errorf("cues[0].End.ToMilliseconds() = %d, want 7000", got)
	}
	if cues[0].Speaker != "Alice" {
		t.Errorf("cues[0].Speaker = %q, want %q", cues[0].Speaker, "Alice")
	}
}

func TestParseCueTagHandling(t *testing.T) {
	tests := []struct {
		name        string
		cueLines    string
		wantSpeaker string
		wantText    string
	}{
		{
			name:        "voice tag on second line of multi-line cue",
			cueLines:    "first line\n<v Alice>second line</v>",
			wantSpeaker: "Alice",
			wantText:    "first line second line",
		},
		{
			name:        "inline styling and timestamp tags stripped",
			cueLines:    "<v Bob>this is <c.yellow>highlighted</c> and <00:00:03.000>timed</v>",
			wantSpeaker: "Bob",
			wantText:    "this is highlighted and timed",
		},
		{
			name:        "speaker name HTML-unescaped",
			cueLines:    "<v John &amp; Jane>hello</v>",
			wantSpeaker: "John & Jane",
			wantText:    "hello",
		},
		{
			name:        "escaped angle brackets in text survive tag stripping",
			cueLines:    "<v Carol>x &lt;y&gt; z</v>",
			wantSpeaker: "Carol",
			wantText:    "x <y> z",
		},
		{
			name:        "voice tag with class annotation",
			cueLines:    "<v.loud Esme>That's awesome!</v>",
			wantSpeaker: "Esme",
			wantText:    "That's awesome!",
		},
		{
			name:        "no voice tag falls back to unknown speaker",
			cueLines:    "plain text only",
			wantSpeaker: "Unknown Speaker",
			wantText:    "plain text only",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			input := "WEBVTT\n\n00:00:01.000 --> 00:00:02.000\n" + tt.cueLines + "\n"
			p := NewParser(strings.NewReader(input))
			cues, err := p.Parse()
			if err != nil {
				t.Fatalf("Parse() error: %v", err)
			}
			if len(cues) != 1 {
				t.Fatalf("got %d cues, want 1", len(cues))
			}
			if cues[0].Speaker != tt.wantSpeaker {
				t.Errorf("Speaker = %q, want %q", cues[0].Speaker, tt.wantSpeaker)
			}
			if cues[0].Text != tt.wantText {
				t.Errorf("Text = %q, want %q", cues[0].Text, tt.wantText)
			}
		})
	}
}

func TestParseWarnsOnMalformedTimingLine(t *testing.T) {
	tests := []struct {
		name         string
		input        string
		wantCues     int
		wantWarnings int
		wantInWarn   string
	}{
		{
			name: "malformed arrow line warns instead of vanishing",
			input: `WEBVTT

00:00:01.000 --> 00:00:02.000
<v Alice>ok</v>

bogus --> not a timestamp
some text under it

00:00:03.000 --> 00:00:04.000
<v Bob>fine</v>
`,
			wantCues:     2,
			wantWarnings: 1,
			wantInWarn:   "Line 6",
		},
		{
			name: "well-formed file has no warnings",
			input: `WEBVTT

00:00:01.000 --> 00:00:02.000
<v Alice>ok</v>
`,
			wantCues:     1,
			wantWarnings: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := NewParser(strings.NewReader(tt.input))
			cues, err := p.Parse()
			if err != nil {
				t.Fatalf("Parse() error: %v", err)
			}
			if len(cues) != tt.wantCues {
				t.Errorf("got %d cues, want %d", len(cues), tt.wantCues)
			}
			warnings := p.Warnings()
			if len(warnings) != tt.wantWarnings {
				t.Fatalf("got %d warnings %v, want %d", len(warnings), warnings, tt.wantWarnings)
			}
			if tt.wantInWarn != "" && !strings.Contains(warnings[0], tt.wantInWarn) {
				t.Errorf("warning %q does not contain %q", warnings[0], tt.wantInWarn)
			}
		})
	}
}
