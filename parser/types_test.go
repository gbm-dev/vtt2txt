package parser

import "testing"

func TestParseTimestamp(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    Timestamp
		wantErr bool
	}{
		{name: "full with milliseconds", input: "01:02:03.768", want: Timestamp{1, 2, 3}},
		{name: "zero", input: "00:00:00.000", want: Timestamp{0, 0, 0}},
		{name: "without milliseconds", input: "01:02:03", want: Timestamp{1, 2, 3}},
		{name: "large hours", input: "100:00:00.000", want: Timestamp{100, 0, 0}},
		{name: "too few parts", input: "01:02", wantErr: true},
		{name: "too many parts", input: "01:02:03:04.000", wantErr: true},
		{name: "non-numeric hours", input: "aa:02:03.000", wantErr: true},
		{name: "non-numeric minutes", input: "01:bb:03.000", wantErr: true},
		{name: "non-numeric seconds", input: "01:02:cc.000", wantErr: true},
		{name: "empty", input: "", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseTimestamp(tt.input)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("ParseTimestamp(%q) = %v, want error", tt.input, got)
				}
				return
			}
			if err != nil {
				t.Fatalf("ParseTimestamp(%q) unexpected error: %v", tt.input, err)
			}
			if got != tt.want {
				t.Errorf("ParseTimestamp(%q) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}

// TestParseTimestampDoesNotValidateRanges documents that the parser currently
// accepts out-of-range field values (minutes/seconds > 59). If range validation
// is added later, update this test to expect an error.
func TestParseTimestampDoesNotValidateRanges(t *testing.T) {
	got, err := ParseTimestamp("00:99:99.000")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != (Timestamp{0, 99, 99}) {
		t.Errorf("got %v, want {0 99 99}", got)
	}
}

func TestTimestampString(t *testing.T) {
	tests := []struct {
		ts   Timestamp
		want string
	}{
		{Timestamp{0, 0, 0}, "00:00:00"},
		{Timestamp{1, 2, 3}, "01:02:03"},
		{Timestamp{12, 34, 56}, "12:34:56"},
		{Timestamp{100, 0, 0}, "100:00:00"},
	}
	for _, tt := range tests {
		if got := tt.ts.String(); got != tt.want {
			t.Errorf("Timestamp%v.String() = %q, want %q", tt.ts, got, tt.want)
		}
	}
}

func TestTimestampToMilliseconds(t *testing.T) {
	tests := []struct {
		ts   Timestamp
		want int
	}{
		{Timestamp{0, 0, 0}, 0},
		{Timestamp{0, 0, 1}, 1000},
		{Timestamp{0, 1, 0}, 60000},
		{Timestamp{1, 0, 0}, 3600000},
		{Timestamp{1, 2, 3}, 3723000},
	}
	for _, tt := range tests {
		if got := tt.ts.ToMilliseconds(); got != tt.want {
			t.Errorf("Timestamp%v.ToMilliseconds() = %d, want %d", tt.ts, got, tt.want)
		}
	}
}

// TestToMillisecondsDropsSubSecond documents that timestamps are only
// second-precise: the millisecond component is discarded by ParseTimestamp, so
// two cues within the same second are indistinguishable for ordering purposes.
func TestToMillisecondsDropsSubSecond(t *testing.T) {
	a, _ := ParseTimestamp("00:00:01.100")
	b, _ := ParseTimestamp("00:00:01.900")
	if a.ToMilliseconds() != b.ToMilliseconds() {
		t.Errorf("expected sub-second precision to be dropped, got %d and %d",
			a.ToMilliseconds(), b.ToMilliseconds())
	}
}
