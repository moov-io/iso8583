package main

import (
	"os"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestSpecFileCopies(t *testing.T) {
	entries, err := specFileCopies.ReadDir("specfiles")
	require.NoError(t, err)
	require.Len(t, entries, len(specFiles))
	for _, f := range specFiles {
		original, err := os.ReadFile("../../" + f.Path)
		require.NoError(t, err)
		text, err := exportSpec(f.Name, "", "", false)
		require.NoError(t, err)
		require.Equal(t, string(original), text, "the copy of %s in docs/webui/specfiles differs from it: run go generate ./docs/webui", f.Path)
	}
}

func TestSpecFiles(t *testing.T) {
	for _, f := range specFiles {
		spec, ok := builtinSpecs[f.Name]
		require.True(t, ok, "%s is in the spec list", f.Path)
		require.Equal(t, f.Path, builtinFiles[f.Name])
		require.NoError(t, spec.Validate(), f.Path)
	}
}
