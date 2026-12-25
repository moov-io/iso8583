package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"testing"

	"github.com/stretchr/testify/require"
)

var mtiPattern = regexp.MustCompile(`^[0-9]{4}$`)

func TestSamples(t *testing.T) {
	for _, s := range samples {
		t.Run(s.File, func(t *testing.T) {
			_, ok := builtinSpecs[s.Spec]
			require.True(t, ok, "unknown spec %q", s.Spec)

			text, err := sampleText(s.File, "", "", false)
			require.NoError(t, err)

			// A spec can unpack bytes that it was not written for without an
			// error, so a valid MTI is the check that the message was read.
			msg, err := unpackMessage(s.Spec, "", text, false)
			require.NoError(t, err)
			mti, err := msg.GetMTI()
			require.NoError(t, err)
			require.Regexp(t, mtiPattern, mti)

			_, err = toSpecView(s.Spec, "", text, false)
			require.NoError(t, err)
		})
	}

	_, err := sampleText("nope.dat", "", "", false)
	require.ErrorContains(t, err, "unknown sample")
}

// Each embedded sample is a copy of a file in test/testdata. If an original
// changes, copy it again into docs/webui/samples.
func TestSampleCopies(t *testing.T) {
	entries, err := sampleFiles.ReadDir("samples")
	require.NoError(t, err)
	require.Len(t, entries, len(samples), "docs/webui/samples must hold exactly the listed samples")
	for _, s := range samples {
		original, err := os.ReadFile(filepath.Join("..", "..", "test", "testdata", s.File))
		require.NoError(t, err)
		copied, err := sampleFiles.ReadFile("samples/" + s.File)
		require.NoError(t, err)
		require.Equal(t, original, copied, "docs/webui/samples/%s differs from test/testdata/%s: run go generate ./docs/webui", s.File, s.File)
	}
}

func TestSampleList(t *testing.T) {
	out, err := sampleList()
	require.NoError(t, err)

	var list struct {
		FileURL string   `json:"fileURL"`
		Samples []sample `json:"samples"`
	}
	require.NoError(t, json.Unmarshal([]byte(out), &list))
	require.Equal(t, repoFileURL()+"test/testdata/", list.FileURL)
	require.Equal(t, samples, list.Samples)
}
