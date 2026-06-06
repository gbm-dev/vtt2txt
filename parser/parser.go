package parser

import (
	"bufio"
	"fmt"
	"html"
	"io"
	"os"
	"regexp"
	"strings"
)

var (
	// Matches: "00:00:03.768 --> 00:00:10.711" with optional trailing cue settings
	// (e.g. "align:start position:50%"), which are valid WebVTT and must not cause
	// the cue to be dropped.
	timestampRegex = regexp.MustCompile(`^(\d{2}:\d{2}:\d{2}\.\d{3})\s+-->\s+(\d{2}:\d{2}:\d{2}\.\d{3})(?:\s+.*)?$`)

	// Matches UUID-style cue IDs to skip
	cueIDRegex = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}/\d+-\d+$`)

	// Matches: "<v Speaker Name>text" or just the opening tag
	speakerOpenRegex = regexp.MustCompile(`^<v\s+([^>]+)>(.*)$`)
)

// Parser handles VTT file parsing
type Parser struct {
	scanner *bufio.Scanner
	lineNum int
}

// NewParser creates a new VTT parser
func NewParser(r io.Reader) *Parser {
	return &Parser{
		scanner: bufio.NewScanner(r),
		lineNum: 0,
	}
}

// Parse reads and parses the entire VTT file
func (p *Parser) Parse() ([]Cue, error) {
	var cues []Cue
	var warnings []string

	// Skip WEBVTT header
	if !p.nextLine() {
		return nil, fmt.Errorf("empty file or failed to read")
	}
	line := strings.TrimSpace(p.scanner.Text())
	if !strings.HasPrefix(line, "WEBVTT") {
		return nil, fmt.Errorf("missing WEBVTT header")
	}

	// Parse cues
	for p.nextLine() {
		line := strings.TrimSpace(p.scanner.Text())

		// Skip blank lines
		if line == "" {
			continue
		}

		// Skip UUID-style cue identifiers
		if cueIDRegex.MatchString(line) {
			continue
		}

		// Check if this is a timestamp line
		if timestampRegex.MatchString(line) {
			cue, err := p.parseCue(line)
			if err != nil {
				warnings = append(warnings, fmt.Sprintf("Line %d: %v", p.lineNum, err))
				continue
			}
			cues = append(cues, *cue)
		}
	}

	// Print warnings to stderr
	for _, w := range warnings {
		fmt.Fprintln(os.Stderr, "Warning:", w)
	}

	if err := p.scanner.Err(); err != nil {
		return nil, fmt.Errorf("error reading file: %w", err)
	}

	return cues, nil
}

// nextLine advances to the next line and returns true if successful
func (p *Parser) nextLine() bool {
	if p.scanner.Scan() {
		p.lineNum++
		return true
	}
	return false
}

// parseCue parses a single cue starting from the timestamp line
func (p *Parser) parseCue(timestampLine string) (*Cue, error) {
	// Parse timestamps
	matches := timestampRegex.FindStringSubmatch(timestampLine)
	if len(matches) != 3 {
		return nil, fmt.Errorf("malformed timestamp line: %s", timestampLine)
	}

	start, err := ParseTimestamp(matches[1])
	if err != nil {
		return nil, fmt.Errorf("invalid start timestamp: %w", err)
	}

	end, err := ParseTimestamp(matches[2])
	if err != nil {
		return nil, fmt.Errorf("invalid end timestamp: %w", err)
	}

	// Read text lines until blank line or EOF
	var textLines []string
	for p.nextLine() {
		line := p.scanner.Text()
		trimmed := strings.TrimSpace(line)

		// Blank line marks end of cue
		if trimmed == "" {
			break
		}

		textLines = append(textLines, line)
	}

	if len(textLines) == 0 {
		return nil, fmt.Errorf("cue has no text content")
	}

	// Extract speaker and text
	speaker, text := extractSpeakerAndText(textLines)
	if speaker == "" {
		speaker = "Unknown Speaker"
	}

	// Decode HTML entities
	text = html.UnescapeString(text)

	return &Cue{
		Start:   start,
		End:     end,
		Speaker: speaker,
		Text:    text,
	}, nil
}

// extractSpeakerAndText extracts speaker name from <v> tags and returns cleaned text
func extractSpeakerAndText(lines []string) (speaker, text string) {
	if len(lines) == 0 {
		return "", ""
	}

	// Join all lines into one string
	fullText := strings.Join(lines, " ")

	// Look for <v Speaker>text</v> pattern
	matches := speakerOpenRegex.FindStringSubmatch(lines[0])
	if len(matches) < 3 {
		// No speaker tag found
		return "", fullText
	}

	speaker = strings.TrimSpace(matches[1])

	// Get text after speaker tag
	textStart := matches[2]
	if len(lines) > 1 {
		// Multiline: join with the rest
		fullText = textStart + " " + strings.Join(lines[1:], " ")
	} else {
		fullText = textStart
	}

	// Remove closing </v> tag
	fullText = strings.TrimSpace(fullText)
	fullText = strings.TrimSuffix(fullText, "</v>")
	fullText = strings.TrimSpace(fullText)

	return speaker, fullText
}
