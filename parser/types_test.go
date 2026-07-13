package parser

import "testing"

func TestParseTimestampMilliseconds(t *testing.T) {
	tests := []struct {
		name   string
		in     string
		wantMs int
	}{
		{"millis preserved", "00:00:12.900", 12900},
		{"millis with hours", "01:02:03.045", 3723045},
		{"zero millis", "00:00:05.000", 5000},
		{"hourless form", "05:30.250", 330250},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ts, err := ParseTimestamp(tt.in)
			if err != nil {
				t.Fatalf("ParseTimestamp(%q) error: %v", tt.in, err)
			}
			if got := ts.ToMilliseconds(); got != tt.wantMs {
				t.Errorf("ParseTimestamp(%q).ToMilliseconds() = %d, want %d", tt.in, got, tt.wantMs)
			}
		})
	}
}

func TestParseTimestampRejectsInvalid(t *testing.T) {
	tests := []struct {
		name string
		in   string
	}{
		{"minutes over 59", "00:60:00.000"},
		{"seconds over 59", "00:00:60.000"},
		{"negative minutes", "00:-1:00.000"},
		{"one-digit fraction", "00:00:05.5"},
		{"two-digit fraction", "00:00:05.55"},
		{"four-digit fraction", "00:00:05.5555"},
		{"non-digit fraction", "00:00:05.ab3"},
		{"signed fraction", "00:00:05.+12"},
		{"multiple dots", "00:00:05.1.2"},
		{"too many colon fields", "01:02:03:04.000"},
		{"missing minutes field", "05.000"},
		{"non-numeric hours", "aa:00:00.000"},
		{"empty string", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if ts, err := ParseTimestamp(tt.in); err == nil {
				t.Errorf("ParseTimestamp(%q) = %+v, want error", tt.in, ts)
			}
		})
	}
}

func TestTimestampStringOmitsMilliseconds(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"millis dropped from output", "00:00:12.900", "00:00:12"},
		{"hours kept", "01:02:03.045", "01:02:03"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ts, err := ParseTimestamp(tt.in)
			if err != nil {
				t.Fatalf("ParseTimestamp(%q) error: %v", tt.in, err)
			}
			if got := ts.String(); got != tt.want {
				t.Errorf("ParseTimestamp(%q).String() = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}
