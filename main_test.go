package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const integrationVTT = `WEBVTT

00:00:10.500 --> 00:00:15.750
<v John Doe>Hello everyone, welcome to the meeting.</v>

00:00:15.750 --> 00:00:20.100
<v John Doe>Today we'll discuss the project timeline.</v>
`

const integrationWant = `John Doe (00:00:10 - 00:00:20):
Hello everyone, welcome to the meeting. Today we'll discuss the project timeline.
`

func buildBinary(t *testing.T) string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "vtt2txt")
	out, err := exec.Command("go", "build", "-o", bin, ".").CombinedOutput()
	if err != nil {
		t.Fatalf("go build failed: %v\n%s", err, out)
	}
	return bin
}

func TestStdinDashReadsStdinWritesStdout(t *testing.T) {
	bin := buildBinary(t)

	cmd := exec.Command(bin, "-")
	cmd.Stdin = strings.NewReader(integrationVTT)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		t.Fatalf("vtt2txt - failed: %v\nstderr: %s", err, stderr.String())
	}
	if got := stdout.String(); got != integrationWant {
		t.Errorf("stdout = %q, want %q", got, integrationWant)
	}
}

func TestOutputDashForcesStdout(t *testing.T) {
	bin := buildBinary(t)

	dir := t.TempDir()
	inputPath := filepath.Join(dir, "meeting.vtt")
	if err := os.WriteFile(inputPath, []byte(integrationVTT), 0o644); err != nil {
		t.Fatalf("writing input file: %v", err)
	}

	cmd := exec.Command(bin, inputPath, "-")
	cmd.Dir = dir
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		t.Fatalf("vtt2txt %s - failed: %v\nstderr: %s", inputPath, err, stderr.String())
	}
	if got := stdout.String(); got != integrationWant {
		t.Errorf("stdout = %q, want %q", got, integrationWant)
	}
	if _, err := os.Stat(filepath.Join(dir, "-")); !os.IsNotExist(err) {
		t.Errorf(`a file literally named "-" was created; output should have gone to stdout`)
	}
}

// malformedVTT is integrationVTT with one unparseable timing line whose cue
// gets dropped; the transcript output must be unaffected.
const malformedVTT = `WEBVTT

00:00:10.500 --> 00:00:15.750
<v John Doe>Hello everyone, welcome to the meeting.</v>

bogus --> not a timestamp
this cue is dropped

00:00:15.750 --> 00:00:20.100
<v John Doe>Today we'll discuss the project timeline.</v>
`

func TestDroppedCueCountReportedOnStderr(t *testing.T) {
	bin := buildBinary(t)

	t.Run("stdout mode keeps stdout clean and reports drops on stderr", func(t *testing.T) {
		cmd := exec.Command(bin, "-")
		cmd.Stdin = strings.NewReader(malformedVTT)
		var stdout, stderr bytes.Buffer
		cmd.Stdout = &stdout
		cmd.Stderr = &stderr

		if err := cmd.Run(); err != nil {
			t.Fatalf("vtt2txt - failed: %v\nstderr: %s", err, stderr.String())
		}
		if got := stdout.String(); got != integrationWant {
			t.Errorf("stdout = %q, want %q", got, integrationWant)
		}
		if !strings.Contains(stderr.String(), "1 cue lines dropped") {
			t.Errorf("stderr = %q, want it to contain the dropped-cue count", stderr.String())
		}
	})

	t.Run("file mode reports drops on stderr", func(t *testing.T) {
		dir := t.TempDir()
		outputPath := filepath.Join(dir, "transcript.txt")

		cmd := exec.Command(bin, "-", outputPath)
		cmd.Stdin = strings.NewReader(malformedVTT)
		var stderr bytes.Buffer
		cmd.Stderr = &stderr

		if err := cmd.Run(); err != nil {
			t.Fatalf("vtt2txt - %s failed: %v\nstderr: %s", outputPath, err, stderr.String())
		}
		got, err := os.ReadFile(outputPath)
		if err != nil {
			t.Fatalf("reading output file: %v", err)
		}
		if string(got) != integrationWant {
			t.Errorf("output file = %q, want %q", got, integrationWant)
		}
		if !strings.Contains(stderr.String(), "1 cue lines dropped") {
			t.Errorf("stderr = %q, want it to contain the dropped-cue count", stderr.String())
		}
	})
}

func TestVersionFlag(t *testing.T) {
	bin := buildBinary(t)
	out, err := exec.Command(bin, "--version").CombinedOutput()
	if err != nil {
		t.Fatalf("vtt2txt --version failed: %v\n%s", err, out)
	}
	want := "vtt2txt version 1.0.3\n"
	if string(out) != want {
		t.Errorf("version output = %q, want %q", out, want)
	}
}

// TestReadmeExample pipes the README's documented example input through
// the binary and asserts the README's documented output, byte for byte.
func TestReadmeExample(t *testing.T) {
	input := `WEBVTT

uuid-identifier-123/0
00:00:10.500 --> 00:00:15.750
<v John Doe>Hello everyone, welcome to the meeting.</v>

uuid-identifier-123/1
00:00:15.750 --> 00:00:20.100
<v John Doe>Today we'll discuss the project timeline.</v>
`
	want := `John Doe (00:00:10 - 00:00:20):
Hello everyone, welcome to the meeting. Today we'll discuss the project timeline.
`

	bin := buildBinary(t)
	cmd := exec.Command(bin, "-")
	cmd.Stdin = strings.NewReader(input)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		t.Fatalf("vtt2txt - failed: %v\nstderr: %s", err, stderr.String())
	}
	if got := stdout.String(); got != want {
		t.Errorf("stdout = %q, want %q", got, want)
	}
}

func TestStdinDashWithOutputFile(t *testing.T) {
	bin := buildBinary(t)

	dir := t.TempDir()
	outputPath := filepath.Join(dir, "transcript.txt")

	cmd := exec.Command(bin, "-", outputPath)
	cmd.Stdin = strings.NewReader(integrationVTT)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		t.Fatalf("vtt2txt - %s failed: %v\nstderr: %s", outputPath, err, stderr.String())
	}
	got, err := os.ReadFile(outputPath)
	if err != nil {
		t.Fatalf("reading output file: %v", err)
	}
	if string(got) != integrationWant {
		t.Errorf("output file = %q, want %q", got, integrationWant)
	}
}
