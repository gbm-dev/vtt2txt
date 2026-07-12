package parser

import (
	"bufio"
	"fmt"
	"html"
	"io"
	"regexp"
	"strings"
)

var (
	// Matches: "00:00:03.768 --> 00:00:10.711" or hourless "00:03.768 --> 00:10.711"
	timestampRegex = regexp.MustCompile(`^((?:\d{2,}:)?\d{2}:\d{2}\.\d{3})\s+-->\s+((?:\d{2,}:)?\d{2}:\d{2}\.\d{3})$`)

	// Matches UUID-style cue IDs to skip
	cueIDRegex = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}/\d+-\d+$`)

	// Matches a voice tag anywhere in the cue text, with optional class
	// annotations: "<v Speaker Name>" or "<v.loud Speaker Name>"
	voiceTagRegex = regexp.MustCompile(`<v(?:\.[^ \t>]*)?[ \t]+([^>]+)>`)

	// Matches any VTT inline tag: <c.yellow>, </c>, <00:00:03.000>, <v ...>, </v>
	vttTagRegex = regexp.MustCompile(`<[^>]*>`)
)

// Parser handles VTT file parsing
type Parser struct {
	scanner  *bufio.Scanner
	lineNum  int
	warnings []string
}

// NewParser creates a new VTT parser
func NewParser(r io.Reader) *Parser {
	return &Parser{
		scanner: bufio.NewScanner(r),
		lineNum: 0,
	}
}

// Warnings returns per-line diagnostics for cue timing lines that could
// not be parsed (and were therefore dropped) during the last Parse.
func (p *Parser) Warnings() []string {
	return p.warnings
}

// Parse reads and parses the entire VTT file
func (p *Parser) Parse() ([]Cue, error) {
	var cues []Cue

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
				p.warnings = append(p.warnings, fmt.Sprintf("Line %d: %v", p.lineNum, err))
				continue
			}
			cues = append(cues, *cue)
		} else if strings.Contains(line, "-->") {
			// Looks like a cue timing line but doesn't parse: warn
			// instead of silently dropping the cue.
			p.warnings = append(p.warnings, fmt.Sprintf("Line %d: unparseable cue timing line: %s", p.lineNum, line))
		}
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

	// Decode HTML entities (after tag stripping, so escaped brackets survive)
	speaker = html.UnescapeString(speaker)
	text = html.UnescapeString(text)

	if speaker == "" {
		speaker = "Unknown Speaker"
	}

	return &Cue{
		Start:   start,
		End:     end,
		Speaker: speaker,
		Text:    text,
	}, nil
}

// extractSpeakerAndText takes the speaker from the first voice tag found
// anywhere in the cue and strips all VTT inline tags from the text.
// Neither value is HTML-unescaped here: stripping must happen before
// unescaping so literal &lt;...&gt; content survives.
func extractSpeakerAndText(lines []string) (speaker, text string) {
	fullText := strings.Join(lines, " ")

	if matches := voiceTagRegex.FindStringSubmatch(fullText); matches != nil {
		speaker = strings.TrimSpace(matches[1])
	}

	text = strings.TrimSpace(vttTagRegex.ReplaceAllString(fullText, ""))
	return speaker, text
}
