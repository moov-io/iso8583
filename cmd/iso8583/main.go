package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/moov-io/iso8583"
)

var (
	programName = filepath.Base(os.Args[0])
	describeCmd = "describe"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// run runs the CLI with the given arguments (without the program name) and
// returns the exit code. It uses flag.ContinueOnError, so that the flag
// package does not exit with code 2, which means a partial parse.
//
// The usage text goes to stdout when the user asks for help with -h, and
// to stderr when an error causes it.
func run(args []string, stdout, stderr io.Writer) int {
	commandLine := flag.NewFlagSet(programName, flag.ContinueOnError)
	commandLine.SetOutput(stderr)
	versionFlag := commandLine.Bool("version", false, "show version")

	describeCommand := flag.NewFlagSet(describeCmd, flag.ContinueOnError)
	describeCommand.SetOutput(stderr)

	usage := func(w io.Writer) {
		fmt.Fprintf(w, "Work seamlessly with ISO 8583 from the command line.\n\nUsage:\n  %s <command> [flags]\n\n", programName)
		fmt.Fprintf(w, "Available commands:\n")

		// TODO: we will print all commands when we have more than one
		fmt.Fprintf(w, "  %s: display ISO 8583 file in a human-readable format\n", describeCmd)
		fmt.Fprintf(w, "\n")
	}

	describeUsage := func(w io.Writer) {
		fmt.Fprintf(w, "Display ISO 8583 file in a human-readable format.\n\nUsage:\n  %s %s [flags] <files> \n\n", programName, describeCmd)
		fmt.Fprintf(w, "Flags: \n")
		describeCommand.SetOutput(w)
		describeCommand.PrintDefaults()
		describeCommand.SetOutput(stderr)
		fmt.Fprintf(w, "\n")
	}

	// The flag package calls Usage before it returns an error and for -h.
	// This code prints the usage after the parse, when it knows the reason.
	commandLine.Usage = func() {}
	describeCommand.Usage = func() {}

	var specNames []string
	for name := range availableSpecs {
		specNames = append(specNames, name)
	}
	availableSpecNames := strings.Join(specNames, ", ")

	specName := describeCommand.String("spec", "87ascii", fmt.Sprintf("name of built-in spec: %s", availableSpecNames))
	specFileName := describeCommand.String("spec-file", "", "path to customized specification file in JSON or YAML format")

	if err := commandLine.Parse(args); err != nil {
		return flagErrorExitCode(err, stdout, stderr, usage)
	}

	if *versionFlag {
		fmt.Fprintf(stdout, "Version: %s\n\n", iso8583.Version)
		return exitOK
	}

	if commandLine.NArg() < 1 {
		usage(stderr)
		return exitError
	}

	command := commandLine.Arg(0)

	switch command {
	case describeCmd:
		describeArgs := commandLine.Args()[1:]
		if len(describeArgs) == 0 {
			describeUsage(stderr)
			return exitError
		}

		if err := describeCommand.Parse(describeArgs); err != nil {
			return flagErrorExitCode(err, stdout, stderr, describeUsage)
		}

		files := describeCommand.Args()
		if len(files) == 0 {
			describeUsage(stderr)
			return exitError
		}

		var err error
		if *specFileName != "" {
			err = describeWithSpecFileTo(files, *specFileName, stdout, stderr)
		} else if spec := availableSpecs[*specName]; spec != nil {
			err = describeMessageTo(files, spec, stdout, stderr)
		} else {
			fmt.Fprintf(stderr, "Unknown spec: %s\n\n", *specName)
			fmt.Fprintf(stderr, "Supported specs: %s\n\n", availableSpecNames)
			return exitError
		}

		if err != nil {
			fmt.Fprintf(stderr, "Error describing files: %s\n", err)
			return exitCode(err)
		}
	default:
		fmt.Fprintf(stderr, "Unknown command: %s\n\n", command)
		usage(stderr)
		return exitError
	}

	return exitOK
}

// flagErrorExitCode prints the usage and returns the exit code for an error
// from flag parsing. A request for help (-h) is not an error: the usage goes
// to stdout and the exit code is 0. For other errors, the flag package
// already wrote the error to stderr, and the usage goes to stderr.
func flagErrorExitCode(err error, stdout, stderr io.Writer, usage func(io.Writer)) int {
	if errors.Is(err, flag.ErrHelp) {
		usage(stdout)
		return exitOK
	}
	usage(stderr)
	return exitError
}
