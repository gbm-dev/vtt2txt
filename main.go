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

// action enumerates what the program was asked to do based on its arguments.
type action int

const (
	actionConvert action = iota
	actionHelp
	actionVersion
)

// plan is the resolved intent derived from command-line arguments.
type plan struct {
	action     action
	inputPath  string
	outputPath string
	useStdout  bool
}

// parseArgs resolves command-line arguments (excluding the program name) into a
// plan. outputPiped reports whether stdout is redirected/piped, which decides
// whether a single-argument invocation writes to stdout or to an auto-named file.
func parseArgs(args []string, outputPiped bool) (plan, error) {
	if len(args) == 0 {
		return plan{action: actionHelp}, nil
	}

	switch args[0] {
	case "-h", "--help", "help":
		return plan{action: actionHelp}, nil
	case "-v", "--version", "version":
		return plan{action: actionVersion}, nil
	}

	switch len(args) {
	case 1:
		p := plan{action: actionConvert, inputPath: args[0]}
		if outputPiped {
			p.useStdout = true
		} else {
			p.outputPath = strings.TrimSuffix(args[0], filepath.Ext(args[0])) + ".txt"
		}
		return p, nil
	case 2:
		return plan{action: actionConvert, inputPath: args[0], outputPath: args[1]}, nil
	default:
		return plan{}, fmt.Errorf("incorrect number of arguments\n\nUsage: vtt2txt <input.vtt> [output.txt]\n\nRun 'vtt2txt --help' for more information")
	}
}

func run() error {
	pl, err := parseArgs(os.Args[1:], isOutputPiped())
	if err != nil {
		return err
	}

	switch pl.action {
	case actionHelp:
		printHelp()
		return nil
	case actionVersion:
		fmt.Printf("vtt2txt version %s\n", version)
		return nil
	}

	inputPath := pl.inputPath
	outputPath := pl.outputPath
	useStdout := pl.useStdout

	// Open input file
	inFile, err := os.Open(inputPath)
	if err != nil {
		return fmt.Errorf("failed to open input file: %w", err)
	}
	defer inFile.Close()

	// Parse VTT
	p := parser.NewParser(inFile)
	cues, err := p.Parse()
	if err != nil {
		return fmt.Errorf("failed to parse VTT: %w", err)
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
		fmt.Fprintf(os.Stderr, "Successfully converted %d cues to %d speaker blocks\n",
			len(cues), len(blocks))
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
    vtt2txt <input.vtt> [output.txt]

DESCRIPTION:
    Converts WebVTT subtitle files to readable text format.
    Removes metadata, combines consecutive speaker entries, and
    simplifies timestamps to HH:MM:SS format.

OPTIONS:
    -h, --help       Show this help message
    -v, --version    Show version information

EXAMPLES:
    vtt2txt recording.vtt transcript.txt    # Explicit output file
    vtt2txt recording.vtt                   # Creates recording.txt
    vtt2txt recording.vtt | less            # Pipe to view
    vtt2txt recording.vtt | grep "Speaker"  # Pipe to search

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
