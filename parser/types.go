package parser

import (
	"fmt"
	"strconv"
	"strings"
)

// Timestamp represents a point in time with HH:MM:SS precision
type Timestamp struct {
	Hours   int
	Minutes int
	Seconds int
}

// ParseTimestamp parses a timestamp in "HH:MM:SS.mmm" format
func ParseTimestamp(s string) (Timestamp, error) {
	// Remove milliseconds if present
	parts := strings.Split(s, ".")
	timeStr := parts[0]

	// Split into HH:MM:SS
	timeParts := strings.Split(timeStr, ":")
	if len(timeParts) != 3 {
		return Timestamp{}, fmt.Errorf("invalid timestamp format: %s", s)
	}

	hours, err := strconv.Atoi(timeParts[0])
	if err != nil {
		return Timestamp{}, fmt.Errorf("invalid hours in timestamp: %s", s)
	}

	minutes, err := strconv.Atoi(timeParts[1])
	if err != nil {
		return Timestamp{}, fmt.Errorf("invalid minutes in timestamp: %s", s)
	}

	seconds, err := strconv.Atoi(timeParts[2])
	if err != nil {
		return Timestamp{}, fmt.Errorf("invalid seconds in timestamp: %s", s)
	}

	return Timestamp{
		Hours:   hours,
		Minutes: minutes,
		Seconds: seconds,
	}, nil
}

// String returns the timestamp in "HH:MM:SS" format
func (t Timestamp) String() string {
	return fmt.Sprintf("%02d:%02d:%02d", t.Hours, t.Minutes, t.Seconds)
}

// ToMilliseconds converts the timestamp to total milliseconds for sorting
func (t Timestamp) ToMilliseconds() int {
	return (t.Hours*3600 + t.Minutes*60 + t.Seconds) * 1000
}

// Cue represents a single VTT cue entry
type Cue struct {
	ID      string
	Start   Timestamp
	End     Timestamp
	Speaker string
	Text    string
}

// SpeakerBlock represents combined cues from the same consecutive speaker
type SpeakerBlock struct {
	Speaker string
	Start   Timestamp
	End     Timestamp
	Text    string
}
