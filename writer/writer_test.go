package writer

import (
	"bytes"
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

func TestWriteFormatting(t *testing.T) {
	tests := []struct {
		name   string
		blocks []parser.SpeakerBlock
		want   string
	}{
		{
			name:   "no blocks writes nothing",
			blocks: nil,
			want:   "",
		},
		{
			name: "single block ends with one newline and no separator",
			blocks: []parser.SpeakerBlock{
				{Speaker: "Alice", Start: mustTimestamp(t, "00:00:01.000"), End: mustTimestamp(t, "00:00:02.000"), Text: "hello"},
			},
			want: "Alice (00:00:01 - 00:00:02):\nhello\n",
		},
		{
			name: "blank line separator only between blocks",
			blocks: []parser.SpeakerBlock{
				{Speaker: "Alice", Start: mustTimestamp(t, "00:00:01.000"), End: mustTimestamp(t, "00:00:02.000"), Text: "hello"},
				{Speaker: "Bob", Start: mustTimestamp(t, "00:00:03.000"), End: mustTimestamp(t, "00:00:04.000"), Text: "world"},
			},
			want: "Alice (00:00:01 - 00:00:02):\nhello\n\nBob (00:00:03 - 00:00:04):\nworld\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			if err := NewWriter(&buf).Write(tt.blocks); err != nil {
				t.Fatalf("Write() error: %v", err)
			}
			if got := buf.String(); got != tt.want {
				t.Errorf("output = %q, want %q", got, tt.want)
			}
		})
	}
}
