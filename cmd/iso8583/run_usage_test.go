package main

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestRunUsageStream(t *testing.T) {
	good := packedTestMessage(t)

	// help goes to stdout
	var stdout, stderr bytes.Buffer
	require.Equal(t, exitOK, run([]string{"describe", "-h"}, &stdout, &stderr))
	require.Contains(t, stdout.String(), "Usage:")
	require.Empty(t, stderr.String())

	stdout.Reset()
	stderr.Reset()
	require.Equal(t, exitOK, run([]string{"-h"}, &stdout, &stderr))
	require.Contains(t, stdout.String(), "Usage:")

	// usage after an error goes to stderr
	for _, args := range [][]string{
		nil,
		{"bogus"},
		{"-bogus"},
		{"describe"},
		{"describe", "-bogus", good},
		{"describe", "-spec", "87ascii"},
	} {
		stdout.Reset()
		stderr.Reset()
		require.Equal(t, exitError, run(args, &stdout, &stderr), "args: %v", args)
		require.Empty(t, stdout.String(), "args: %v", args)
		require.Contains(t, stderr.String(), "Usage:", "args: %v", args)
	}
}
