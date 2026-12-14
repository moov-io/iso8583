package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestRunExitCodes(t *testing.T) {
	good := packedTestMessage(t)
	bad := filepath.Join(t.TempDir(), "bad.bin")
	require.NoError(t, os.WriteFile(bad, []byte("garbage"), 0o644))
	specFile := filepath.Join("..", "..", "examples", "specs", "spec87ascii.json")

	tests := []struct {
		name string
		args []string
		want int
	}{
		{"no arguments", nil, exitError},
		{"version", []string{"-version"}, exitOK},
		{"help", []string{"-h"}, exitOK},
		{"unknown flag", []string{"-bogus"}, exitError},
		{"unknown command", []string{"bogus"}, exitError},
		{"describe without files", []string{"describe"}, exitError},
		{"describe help", []string{"describe", "-h"}, exitOK},
		{"describe unknown flag", []string{"describe", "-bogus", good}, exitError},
		{"describe unknown spec", []string{"describe", "-spec", "bogus", good}, exitError},
		{"describe bad spec file", []string{"describe", "-spec-file", filepath.Join(t.TempDir(), "missing.json"), good}, exitError},
		{"describe missing file", []string{"describe", filepath.Join(t.TempDir(), "missing.bin")}, exitError},
		{"describe good file", []string{"describe", good}, exitOK},
		{"describe good file with spec file", []string{"describe", "-spec-file", specFile, good}, exitOK},
		{"describe partial parse", []string{"describe", bad}, exitPartialParse},
		{"describe good and partial", []string{"describe", good, bad}, exitPartialParse},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			require.Equal(t, tt.want, run(tt.args, &stdout, &stderr), "stdout: %s\nstderr: %s", stdout.String(), stderr.String())
		})
	}
}

func TestRunPartialParseOutput(t *testing.T) {
	bad := filepath.Join(t.TempDir(), "bad.bin")
	require.NoError(t, os.WriteFile(bad, []byte("garbage"), 0o644))

	var stdout, stderr bytes.Buffer
	require.Equal(t, exitPartialParse, run([]string{"describe", bad}, &stdout, &stderr))

	require.Contains(t, stdout.String(), "MTI")
	require.NotContains(t, stdout.String(), "Failed")
	require.Contains(t, stderr.String(), "Failed to create message from file")
	require.Contains(t, stderr.String(), "Error describing files")
}
