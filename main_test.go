package main

import (
	"os"
	"strings"
	"testing"
	"vtt2txt/parser"
	"vtt2txt/processor"
	"vtt2txt/writer"
)

func TestParseArgs(t *testing.T) {
	tests := []struct {
		name        string
		args        []string
		outputPiped bool
		want        plan
		wantErr     bool
	}{
		{
			name: "no args shows help",
			args: nil,
			want: plan{action: actionHelp},
		},
		{
			name: "help flag short",
			args: []string{"-h"},
			want: plan{action: actionHelp},
		},
		{
			name: "help flag long",
			args: []string{"--help"},
			want: plan{action: actionHelp},
		},
		{
			name: "help word",
			args: []string{"help"},
			want: plan{action: actionHelp},
		},
		{
			name: "version flag short",
			args: []string{"-v"},
			want: plan{action: actionVersion},
		},
		{
			name: "version flag long",
			args: []string{"--version"},
			want: plan{action: actionVersion},
		},
		{
			name: "single arg not piped auto-names output",
			args: []string{"recording.vtt"},
			want: plan{action: actionConvert, inputPath: "recording.vtt", outputPath: "recording.txt"},
		},
		{
			name: "single arg with path auto-names output",
			args: []string{"/tmp/a/recording.vtt"},
			want: plan{action: actionConvert, inputPath: "/tmp/a/recording.vtt", outputPath: "/tmp/a/recording.txt"},
		},
		{
			name:        "single arg piped uses stdout",
			args:        []string{"recording.vtt"},
			outputPiped: true,
			want:        plan{action: actionConvert, inputPath: "recording.vtt", useStdout: true},
		},
		{
			name: "two args explicit output",
			args: []string{"in.vtt", "out.txt"},
			want: plan{action: actionConvert, inputPath: "in.vtt", outputPath: "out.txt"},
		},
		{
			name:    "too many args errors",
			args:    []string{"a", "b", "c"},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseArgs(tt.args, tt.outputPiped)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("parseArgs(%v) = %+v, want error", tt.args, got)
				}
				return
			}
			if err != nil {
				t.Fatalf("parseArgs(%v) unexpected error: %v", tt.args, err)
			}
			if got != tt.want {
				t.Errorf("parseArgs(%v, piped=%v) = %+v, want %+v", tt.args, tt.outputPiped, got, tt.want)
			}
		})
	}
}

// TestPipeline_EndToEnd runs a fixture through the full parse -> process ->
// write pipeline and compares against a golden file.
func TestPipeline_EndToEnd(t *testing.T) {
	in, err := os.Open("testdata/sample.vtt")
	if err != nil {
		t.Fatalf("open fixture: %v", err)
	}
	defer in.Close()

	cues, err := parser.NewParser(in).Parse()
	if err != nil {
		t.Fatalf("parse: %v", err)
	}

	blocks := processor.NewProcessor(cues).Process()

	var out strings.Builder
	if err := writer.NewWriter(&out).Write(blocks); err != nil {
		t.Fatalf("write: %v", err)
	}

	want, err := os.ReadFile("testdata/sample.golden.txt")
	if err != nil {
		t.Fatalf("read golden: %v", err)
	}

	if out.String() != string(want) {
		t.Errorf("pipeline output mismatch.\n--- got ---\n%s\n--- want ---\n%s", out.String(), want)
	}
}
