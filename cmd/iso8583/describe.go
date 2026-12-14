package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/moov-io/iso8583"
	"github.com/moov-io/iso8583/specs"
)

var availableSpecs = map[string]*iso8583.MessageSpec{
	"87ascii": specs.Spec87ASCII,
	"87hex":   specs.Spec87Hex,
}

// errPartialParse tells that at least one file was only partly parsed.
// The CLI exits with exitPartialParse for this error.
var errPartialParse = errors.New("one or more files were only partly parsed")

const (
	exitOK           = 0
	exitError        = 1
	exitPartialParse = 2
)

// exitCode returns the exit code of the CLI for the error.
func exitCode(err error) int {
	switch {
	case err == nil:
		return exitOK
	case errors.Is(err, errPartialParse):
		return exitPartialParse
	default:
		return exitError
	}
}

func describeMessage(paths []string, spec *iso8583.MessageSpec) error {
	return describeMessageTo(paths, spec, os.Stdout, os.Stderr)
}

// describeMessageTo writes the description of each file to stdout and the
// diagnostics to stderr. If a file is only partly parsed, it describes the
// fields that it could read, continues with the next file, and returns
// errPartialParse at the end.
func describeMessageTo(paths []string, spec *iso8583.MessageSpec, stdout, stderr io.Writer) error {
	partial := false

	for _, path := range paths {
		message, err := createMessageFromFile(path, spec)
		if err != nil {
			if message == nil {
				return fmt.Errorf("creating message from file: %w", err)
			}

			partial = true
			fmt.Fprintf(stderr, "Failed to create message from file %s: %v\n", path, err)
			fmt.Fprintf(stderr, "Trying to describe file anyway...\n")
		}

		err = iso8583.Describe(message, stdout)
		if err != nil {
			partial = true
			fmt.Fprintf(stderr, "Failed to describe message from file %s: %v\n", path, err)
		}
	}

	if partial {
		return errPartialParse
	}

	return nil
}

func Describe(paths []string, specName string) error {
	spec := availableSpecs[specName]
	if spec == nil {
		return fmt.Errorf("unknown built-in spec %s", specName)
	}

	return describeMessage(paths, spec)
}

func DescribeWithSpecFile(paths []string, specFileName string) error {
	return describeWithSpecFileTo(paths, specFileName, os.Stdout, os.Stderr)
}

func describeWithSpecFileTo(paths []string, specFileName string, stdout, stderr io.Writer) error {
	spec, err := createSpecFromFile(specFileName)
	if err != nil || spec == nil {
		return fmt.Errorf("creating spec from file: %w", err)
	}

	return describeMessageTo(paths, spec, stdout, stderr)
}

func createMessageFromFile(path string, spec *iso8583.MessageSpec) (*iso8583.Message, error) {
	fd, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("opening file %s: %w", path, err)
	}
	defer fd.Close()

	raw, err := io.ReadAll(fd)
	if err != nil {
		return nil, fmt.Errorf("reading file %s: %w", path, err)
	}

	message := iso8583.NewMessage(spec)
	err = message.Unpack(raw)
	if err != nil {
		return message, fmt.Errorf("unpacking message: %w", err)
	}

	return message, nil
}

func createSpecFromFile(path string) (*iso8583.MessageSpec, error) {
	fd, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("opening file %s: %w", path, err)
	}
	defer fd.Close()

	raw, err := io.ReadAll(fd)
	if err != nil {
		return nil, fmt.Errorf("reading file %s: %w", path, err)
	}

	switch strings.ToLower(filepath.Ext(path)) {
	case ".yaml", ".yml":
		return specs.ImportYAML(raw)
	default:
		return specs.ImportJSON(raw)
	}
}
