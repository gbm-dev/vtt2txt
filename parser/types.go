package parser

import (
	"fmt"
	"strconv"
	"strings"
)

// Timestamp represents a point in time with millisecond precision.
// String() intentionally renders only HH:MM:SS; Millis exists for
// correct chronological sorting.
type Timestamp struct {
	Hours   int
	Minutes int
	Seconds int
	Millis  int
}

// ParseTimestamp parses a timestamp in "HH:MM:SS.mmm" or hourless
// "MM:SS.mmm" format (hours default to 0, per the WebVTT spec).
func ParseTimestamp(s string) (Timestamp, error) {
	parts := strings.Split(s, ".")
	if len(parts) > 2 {
		return Timestamp{}, fmt.Errorf("invalid timestamp format: %s", s)
	}

	millis := 0
	if len(parts) == 2 {
		frac := parts[1]
		// .mmm is exactly three digits: a shorter fraction like ".5" would
		// otherwise silently parse as 5ms instead of 500ms.
		if len(frac) != 3 {
			return Timestamp{}, fmt.Errorf("invalid milliseconds in timestamp: %s", s)
		}
		for _, r := range frac {
			// Atoi alone would admit signed fractions like "+12".
			if r < '0' || r > '9' {
				return Timestamp{}, fmt.Errorf("invalid milliseconds in timestamp: %s", s)
			}
		}
		m, err := strconv.Atoi(frac)
		if err != nil {
			return Timestamp{}, fmt.Errorf("invalid milliseconds in timestamp: %s", s)
		}
		millis = m
	}

	timeParts := strings.Split(parts[0], ":")
	if len(timeParts) == 2 {
		timeParts = append([]string{"0"}, timeParts...)
	}
	if len(timeParts) != 3 {
		return Timestamp{}, fmt.Errorf("invalid timestamp format: %s", s)
	}

	hours, err := strconv.Atoi(timeParts[0])
	if err != nil || hours < 0 {
		return Timestamp{}, fmt.Errorf("invalid hours in timestamp: %s", s)
	}

	minutes, err := strconv.Atoi(timeParts[1])
	if err != nil || minutes < 0 || minutes > 59 {
		return Timestamp{}, fmt.Errorf("invalid minutes in timestamp: %s", s)
	}

	seconds, err := strconv.Atoi(timeParts[2])
	if err != nil || seconds < 0 || seconds > 59 {
		return Timestamp{}, fmt.Errorf("invalid seconds in timestamp: %s", s)
	}

	return Timestamp{
		Hours:   hours,
		Minutes: minutes,
		Seconds: seconds,
		Millis:  millis,
	}, nil
}

// String returns the timestamp in "HH:MM:SS" format (milliseconds omitted)
func (t Timestamp) String() string {
	return fmt.Sprintf("%02d:%02d:%02d", t.Hours, t.Minutes, t.Seconds)
}

// ToMilliseconds converts the timestamp to total milliseconds for sorting
func (t Timestamp) ToMilliseconds() int {
	return (t.Hours*3600+t.Minutes*60+t.Seconds)*1000 + t.Millis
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
