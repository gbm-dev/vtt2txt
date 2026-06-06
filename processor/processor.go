package processor

import (
	"sort"
	"vtt2txt/parser"
)

// Processor handles sorting and grouping of cues
type Processor struct {
	cues []parser.Cue
}

// NewProcessor creates a new processor with the given cues
func NewProcessor(cues []parser.Cue) *Processor {
	return &Processor{cues: cues}
}

// Process sorts cues by timestamp and groups consecutive speakers
func (p *Processor) Process() []parser.SpeakerBlock {
	if len(p.cues) == 0 {
		return nil
	}

	// Step 1: Sort cues by start timestamp
	sorted := p.sortByTimestamp()

	// Step 2: Group consecutive cues by speaker
	return p.groupBySpeaker(sorted)
}

// sortByTimestamp sorts cues by their start timestamp
func (p *Processor) sortByTimestamp() []parser.Cue {
	sorted := make([]parser.Cue, len(p.cues))
	copy(sorted, p.cues)

	// Use a stable sort so that cues sharing the same start timestamp (timestamps
	// are only second-precise, so same-second cues compare equal) retain their
	// original file order instead of being reordered non-deterministically.
	sort.SliceStable(sorted, func(i, j int) bool {
		return sorted[i].Start.ToMilliseconds() < sorted[j].Start.ToMilliseconds()
	})

	return sorted
}

// groupBySpeaker combines consecutive cues from the same speaker
func (p *Processor) groupBySpeaker(cues []parser.Cue) []parser.SpeakerBlock {
	if len(cues) == 0 {
		return nil
	}

	var blocks []parser.SpeakerBlock

	// Start with the first cue
	current := parser.SpeakerBlock{
		Speaker: cues[0].Speaker,
		Start:   cues[0].Start,
		End:     cues[0].End,
		Text:    cues[0].Text,
	}

	// Process remaining cues
	for i := 1; i < len(cues); i++ {
		if cues[i].Speaker == current.Speaker {
			// Same speaker - extend the block
			current.End = cues[i].End
			current.Text += " " + cues[i].Text
		} else {
			// Different speaker - save current block and start new one
			blocks = append(blocks, current)
			current = parser.SpeakerBlock{
				Speaker: cues[i].Speaker,
				Start:   cues[i].Start,
				End:     cues[i].End,
				Text:    cues[i].Text,
			}
		}
	}

	// Don't forget the last block
	blocks = append(blocks, current)

	return blocks
}
