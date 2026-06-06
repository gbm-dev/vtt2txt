package writer

import (
	"errors"
	"strings"
	"testing"
	"vtt2txt/parser"
)

func ts(h, m, s int) parser.Timestamp {
	return parser.Timestamp{Hours: h, Minutes: m, Seconds: s}
}

func TestWrite_SingleBlock(t *testing.T) {
	blocks := []parser.SpeakerBlock{
		{Speaker: "John Doe", Start: ts(0, 0, 10), End: ts(0, 0, 20), Text: "Hello there."},
	}
	var sb strings.Builder
	if err := NewWriter(&sb).Write(blocks); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := "John Doe (00:00:10 - 00:00:20):\nHello there.\n"
	if sb.String() != want {
		t.Errorf("got %q, want %q", sb.String(), want)
	}
}

func TestWrite_MultipleBlocksSeparatedByBlankLine(t *testing.T) {
	blocks := []parser.SpeakerBlock{
		{Speaker: "A", Start: ts(0, 0, 1), End: ts(0, 0, 2), Text: "first"},
		{Speaker: "B", Start: ts(0, 0, 3), End: ts(0, 0, 4), Text: "second"},
	}
	var sb strings.Builder
	if err := NewWriter(&sb).Write(blocks); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := "A (00:00:01 - 00:00:02):\nfirst\n\nB (00:00:03 - 00:00:04):\nsecond\n"
	if sb.String() != want {
		t.Errorf("got %q, want %q", sb.String(), want)
	}
}

func TestWrite_NoTrailingBlankLineAfterLastBlock(t *testing.T) {
	blocks := []parser.SpeakerBlock{
		{Speaker: "A", Start: ts(0, 0, 1), End: ts(0, 0, 2), Text: "only"},
	}
	var sb strings.Builder
	if err := NewWriter(&sb).Write(blocks); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if strings.HasSuffix(sb.String(), "\n\n") {
		t.Errorf("output ends with a blank line: %q", sb.String())
	}
}

func TestWrite_EmptyBlocks(t *testing.T) {
	var sb strings.Builder
	if err := NewWriter(&sb).Write(nil); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if sb.String() != "" {
		t.Errorf("got %q, want empty output", sb.String())
	}
}

// failWriter fails after allowing failAfter bytes to be written, used to
// exercise the writer's error-propagation paths.
type failWriter struct {
	written   int
	failAfter int
}

func (f *failWriter) Write(p []byte) (int, error) {
	if f.written >= f.failAfter {
		return 0, errors.New("simulated write failure")
	}
	f.written += len(p)
	return len(p), nil
}

func TestWrite_PropagatesWriteError(t *testing.T) {
	blocks := []parser.SpeakerBlock{
		{Speaker: "A", Start: ts(0, 0, 1), End: ts(0, 0, 2), Text: "text"},
	}
	// failAfter 0 forces the underlying writer to error on the first flush.
	err := NewWriter(&failWriter{failAfter: 0}).Write(blocks)
	if err == nil {
		t.Fatal("expected an error to be propagated from the underlying writer")
	}
}
