package main

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/moov-io/iso8583/specs"
	"github.com/stretchr/testify/require"
)

func TestDescribePartialParse(t *testing.T) {
	bad := filepath.Join(t.TempDir(), "bad.bin")
	require.NoError(t, os.WriteFile(bad, []byte("garbage"), 0o644))

	var stdout, stderr bytes.Buffer
	err := describeMessageTo([]string{bad}, specs.Spec87ASCII, &stdout, &stderr)
	require.ErrorIs(t, err, errPartialParse)
	require.Equal(t, exitPartialParse, exitCode(err))

	// the diagnostics go to stderr
	require.Contains(t, stderr.String(), "Failed to create message from file")
	require.NotContains(t, stdout.String(), "Failed to create message from file")

	// the best-effort description goes to stdout
	require.Contains(t, stdout.String(), "MTI")
}

func TestDescribePartialParseContinuesWithNextFile(t *testing.T) {
	good := packedTestMessage(t)
	bad := filepath.Join(t.TempDir(), "bad.bin")
	require.NoError(t, os.WriteFile(bad, []byte("garbage"), 0o644))

	var stdout, stderr bytes.Buffer
	err := describeMessageTo([]string{bad, good}, specs.Spec87ASCII, &stdout, &stderr)
	require.ErrorIs(t, err, errPartialParse)
	require.Contains(t, stdout.String(), "4242****4242")
}

func TestDescribeExitCodes(t *testing.T) {
	good := packedTestMessage(t)

	var stdout, stderr bytes.Buffer
	err := describeMessageTo([]string{good}, specs.Spec87ASCII, &stdout, &stderr)
	require.NoError(t, err)
	require.Equal(t, exitOK, exitCode(err))
	require.Empty(t, stderr.String())

	err = describeMessageTo([]string{filepath.Join(t.TempDir(), "missing.bin")}, specs.Spec87ASCII, &stdout, &stderr)
	require.Error(t, err)
	require.Equal(t, exitError, exitCode(err))

	require.Equal(t, exitError, exitCode(errors.New("other error")))
}
