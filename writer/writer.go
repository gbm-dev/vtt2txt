package writer

import (
	"bufio"
	"fmt"
	"io"
	"vtt2txt/parser"
)

// Writer handles output formatting
type Writer struct {
	w io.Writer
}

// NewWriter creates a new writer
func NewWriter(w io.Writer) *Writer {
	return &Writer{w: w}
}

// Write outputs the speaker blocks in the specified format
func (wr *Writer) Write(blocks []parser.SpeakerBlock) error {
	writer := bufio.NewWriter(wr.w)
	defer writer.Flush()

	for i, block := range blocks {
		// Format: "Speaker Name (HH:MM:SS - HH:MM:SS):"
		_, err := fmt.Fprintf(writer, "%s (%s - %s):\n",
			block.Speaker,
			block.Start.String(),
			block.End.String(),
		)
		if err != nil {
			return fmt.Errorf("failed to write speaker header: %w", err)
		}

		// Write the text content
		_, err = fmt.Fprintf(writer, "%s\n", block.Text)
		if err != nil {
			return fmt.Errorf("failed to write text: %w", err)
		}

		// Blank line between blocks (except after last)
		if i < len(blocks)-1 {
			_, err = writer.WriteString("\n")
			if err != nil {
				return fmt.Errorf("failed to write separator: %w", err)
			}
		}
	}

	return writer.Flush()
}
