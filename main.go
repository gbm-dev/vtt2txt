package main

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"vtt2txt/parser"
	"vtt2txt/processor"
	"vtt2txt/writer"
)

const version = "1.0.2"

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	// Parse arguments
	if len(os.Args) < 2 {
		printHelp()
		return nil
	}

	// Handle flags
	switch os.Args[1] {
	case "-h", "--help", "help":
		printHelp()
		return nil
	case "-v", "--version", "version":
		fmt.Printf("vtt2txt version %s\n", version)
		return nil
	}

	// Determine input and output
	var inputPath, outputPath string
	var useStdout bool

	if len(os.Args) == 2 {
		inputPath = os.Args[1]
		if inputPath == "-" || isOutputPiped() {
			// Stdin input has no filename to derive an output from
			useStdout = true
		} else {
			// Auto-generate output filename
			outputPath = strings.TrimSuffix(inputPath, filepath.Ext(inputPath)) + ".txt"
		}
	} else if len(os.Args) == 3 {
		// Two arguments: explicit output file ("-" forces stdout)
		inputPath = os.Args[1]
		outputPath = os.Args[2]
		if outputPath == "-" {
			useStdout = true
			outputPath = ""
		}
	} else {
		return fmt.Errorf("incorrect number of arguments\n\nUsage: vtt2txt <input.vtt|-> [output.txt|-]\n\nRun 'vtt2txt --help' for more information")
	}

	// Open input: "-" reads from stdin
	var input io.Reader
	if inputPath == "-" {
		input = os.Stdin
	} else {
		inFile, err := os.Open(inputPath)
		if err != nil {
			return fmt.Errorf("failed to open input file: %w", err)
		}
		defer inFile.Close()
		input = inFile
	}

	// Parse VTT
	p := parser.NewParser(input)
	cues, err := p.Parse()
	if err != nil {
		return fmt.Errorf("failed to parse VTT: %w", err)
	}

	warnings := p.Warnings()
	for _, w := range warnings {
		fmt.Fprintln(os.Stderr, "Warning:", w)
	}

	if len(cues) == 0 {
		return fmt.Errorf("no cues found in input file")
	}

	// Process (sort and group)
	proc := processor.NewProcessor(cues)
	blocks := proc.Process()

	// Determine output destination
	var outWriter io.Writer
	var shouldClose bool

	if useStdout {
		outWriter = os.Stdout
	} else {
		outFile, err := os.Create(outputPath)
		if err != nil {
			return fmt.Errorf("failed to create output file: %w", err)
		}
		defer outFile.Close()
		outWriter = outFile
		shouldClose = true
	}

	// Write output
	w := writer.NewWriter(outWriter)
	if err := w.Write(blocks); err != nil {
		return fmt.Errorf("failed to write output: %w", err)
	}

	// Only print success message to stderr if not using stdout (to avoid mixing output)
	if !useStdout {
		if len(warnings) > 0 {
			fmt.Fprintf(os.Stderr, "Converted %d cues to %d speaker blocks (%d cue lines dropped, see warnings above)\n",
				len(cues), len(blocks), len(warnings))
		} else {
			fmt.Fprintf(os.Stderr, "Successfully converted %d cues to %d speaker blocks\n",
				len(cues), len(blocks))
		}
		suggestInstallation()
	}

	_ = shouldClose // Suppress unused variable warning

	return nil
}

// isOutputPiped checks if stdout is being redirected/piped
func isOutputPiped() bool {
	stat, err := os.Stdout.Stat()
	if err != nil {
		return false
	}
	// Check if stdout is a character device (terminal)
	// If not, it's likely piped or redirected
	return (stat.Mode() & os.ModeCharDevice) == 0
}

func printHelp() {
	help := `vtt2txt - Convert WebVTT files to simplified text format

USAGE:
    vtt2txt <input.vtt|-> [output.txt|-]

DESCRIPTION:
    Converts WebVTT subtitle files to readable text format.
    Removes metadata, combines consecutive speaker entries, and
    simplifies timestamps to HH:MM:SS format.

    Use "-" as the input to read from stdin (output then defaults to
    stdout) and "-" as the output to force stdout.

OPTIONS:
    -h, --help       Show this help message
    -v, --version    Show version information

EXAMPLES:
    vtt2txt recording.vtt transcript.txt    # Explicit output file
    vtt2txt recording.vtt                   # Creates recording.txt
    vtt2txt recording.vtt | less            # Pipe to view
    vtt2txt recording.vtt | grep "Speaker"  # Pipe to search
    cat recording.vtt | vtt2txt -           # Read stdin, write stdout
    vtt2txt - transcript.txt < recording.vtt # Read stdin, write file
    vtt2txt recording.vtt -                 # Force output to stdout

INSTALLATION:
    sudo cp vtt2txt /usr/local/bin/

For more information: https://github.com/gbm-dev/vtt2txt
`
	fmt.Print(help)
}

func suggestInstallation() {
	// Check if the executable is in PATH
	execPath, err := os.Executable()
	if err != nil {
		return
	}

	execPath, err = filepath.Abs(execPath)
	if err != nil {
		return
	}

	// Check if 'vtt2txt' command is available in PATH
	_, err = exec.LookPath("vtt2txt")
	if err != nil {
		// Not in PATH, provide suggestion
		execDir := filepath.Dir(execPath)

		// Don't suggest if already in a standard location
		if strings.HasPrefix(execDir, "/usr/local/bin") ||
			strings.HasPrefix(execDir, "/usr/bin") ||
			strings.Contains(os.Getenv("PATH"), execDir) {
			return
		}

		fmt.Fprintf(os.Stderr, "\nTip: To use 'vtt2txt' from anywhere:\n")
		fmt.Fprintf(os.Stderr, "  sudo cp %s /usr/local/bin/vtt2txt\n", execPath)
	}
}
