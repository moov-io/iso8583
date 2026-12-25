package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"
	"testing"

	"github.com/moov-io/iso8583"
	"github.com/stretchr/testify/require"
)

func TestExportSpecRoundTrip(t *testing.T) {
	for name := range builtinSpecs {
		t.Run(name, func(t *testing.T) {
			text, err := exportSpec(name, "", "", false)
			require.NoError(t, err)

			// An unedited copy reads as the same spec.
			out, err := diffSpec(name, text, "", false)
			require.NoError(t, err)
			require.Equal(t, "No changes.", out)
		})
	}
}

func TestDiffSpec(t *testing.T) {
	text, err := exportSpec("87ascii", "", "", false)
	require.NoError(t, err)

	// Field 2 gets a longer length, and field 90, the last one, is removed.
	edited := strings.Replace(text, "length: 19\n", "length: 20\n", 1)
	require.NotEqual(t, text, edited)
	start := strings.Index(edited, "\n    \"90\":")
	require.Positive(t, start)
	edited = edited[:start+1]

	out, err := diffSpec("87ascii", edited, "", false)
	require.NoError(t, err)
	require.Contains(t, out, "field 2 length: 19 -> 20")
	require.Contains(t, out, "field 90: removed")
	require.NotContains(t, out, "field 3")
}

func TestDiffSpecErrors(t *testing.T) {
	_, err := diffSpec("87ascii", "  ", "", false)
	require.ErrorContains(t, err, "empty")

	_, err = diffSpec("nope", "name: x", "", false)
	require.ErrorContains(t, err, "unknown spec")

	_, err = exportSpec("nope", "", "", false)
	require.ErrorContains(t, err, "unknown spec")
}

func TestCheckSpec(t *testing.T) {
	read := func(text string) specCheck {
		t.Helper()
		out, err := checkSpec("", text, "", false)
		require.NoError(t, err)
		var check specCheck
		require.NoError(t, json.Unmarshal([]byte(out), &check))
		return check
	}

	text, err := exportSpec("87ascii", "", "", false)
	require.NoError(t, err)
	check := read(text)
	require.True(t, check.OK)
	require.Equal(t, "ISO 8583 v1987 ASCII", check.Name)
	require.Equal(t, len(builtinSpecs["87ascii"].Fields), check.Fields)

	require.Equal(t, "The spec is empty.", read(" \n").Error)
	require.False(t, read("fields: [").OK)
	require.NotEmpty(t, read("fields: [").Error)
}

func TestCustomSpecWithoutText(t *testing.T) {
	_, err := loadSpec(customSpecName, "")
	require.ErrorContains(t, err, "no custom spec")
}

// A copy of a built-in spec, as the editor makes it, reads every sample as
// the built-in spec does.
func TestSpecCopyReadsSamples(t *testing.T) {
	for name := range builtinSpecs {
		text, err := exportSpec(name, "", "", false)
		require.NoError(t, err)
		for _, s := range samples {
			data, err := os.ReadFile(filepath.Join("..", "..", "test", "testdata", s.File))
			require.NoError(t, err)
			want, wantErr := toJSON(name, "", string(data), false)
			got, gotErr := toJSON(customSpecName, text, string(data), false)
			require.Equal(t, wantErr == nil, gotErr == nil, "%s %s", name, s.File)
			require.Equal(t, want, got, "%s %s", name, s.File)
		}
	}
}

// Each built-in spec names the file that defines it, and only a built-in
// spec does.
func TestBuiltinFiles(t *testing.T) {
	require.Len(t, builtinFiles, len(builtinSpecs))
	for name, spec := range builtinSpecs {
		file, ok := builtinFiles[name]
		require.True(t, ok, "no file for %s", name)
		_, err := os.Stat(filepath.Join("..", "..", file))
		require.NoError(t, err)

		out, err := toSpecView(name, "", "", false)
		require.NoError(t, err)
		var view specView
		require.NoError(t, json.Unmarshal([]byte(out), &view))
		require.Equal(t, file, view.File)
		require.Equal(t, repoFileURL()+file, view.FileURL)
		require.Equal(t, spec.Name, view.Name)

		text, err := exportSpec(name, "", "", false)
		require.NoError(t, err)
		out, err = toSpecView(customSpecName, text, "", false)
		require.NoError(t, err)
		view = specView{}
		require.NoError(t, json.Unmarshal([]byte(out), &view))
		require.Empty(t, view.File)
	}
}

func TestCheckSpecPanic(t *testing.T) {
	out, err := checkSpec("", `{"fields":{"0":null}}`, "", false)
	require.NoError(t, err)
	var check specCheck
	require.NoError(t, json.Unmarshal([]byte(out), &check))
	require.False(t, check.OK)
	require.Contains(t, check.Error, "cannot build this spec")
}

func TestDiffSpecNested(t *testing.T) {
	base := `name: Base
fields:
  "0": {type: String, length: 4, description: MTI, enc: ASCII, prefix: ASCII.Fixed}
  "1": {type: Bitmap, length: 8, description: Bitmap, enc: HexToASCII, prefix: Hex.Fixed}
  "55":
    type: Composite
    length: 999
    description: ICC Data
    prefix: ASCII.LLL
    tag: {enc: BerTLVTag, sort: StringsByHex}
    subfields:
      "9F02": {type: Hex, description: Amount, enc: Binary, prefix: BerTLV}
`
	baseSpec, err := loadSpec(customSpecName, base)
	require.NoError(t, err)

	edited := strings.Replace(base, "description: Amount", `description: "Amount, authorised"`, 1)
	edited = strings.Replace(edited, `"9F02": {type: Hex`, `"9A": {type: Hex, description: Date, enc: Binary, prefix: BerTLV}
      "9F02": {type: Hex`, 1)
	edited = strings.Replace(edited, `"0": {type: String`, `"0": {type: Numeric`, 1)
	editedSpec, err := loadSpec(customSpecName, edited)
	require.NoError(t, err)

	lines, err := specChanges(baseSpec, editedSpec)
	require.NoError(t, err)
	out := strings.Join(lines, "\n")
	require.Contains(t, out, `field 55 subfields.9F02.description: "Amount" -> "Amount, authorised"`)
	require.Contains(t, out, "field 55 subfields.9A: added")
	require.Contains(t, out, `field 0 type: "String" -> "Numeric"`)
}

func TestRepoFileURL(t *testing.T) {
	old := iso8583.Version
	t.Cleanup(func() { iso8583.Version = old })

	iso8583.Version = "v0.27.0"
	require.Equal(t, "https://github.com/moov-io/iso8583/blob/v0.27.0/", repoFileURL())
	for _, v := range []string{"", "dev", "v0.27.0-4-g46dc88c"} {
		iso8583.Version = v
		require.Equal(t, "https://github.com/moov-io/iso8583/blob/master/", repoFileURL(), v)
	}

	// A release tag built with uncommitted changes is not the release.
	modified := []debug.BuildSetting{{Key: "vcs.revision", Value: "13b80a0e"}, {Key: "vcs.modified", Value: "true"}}
	require.Equal(t, "https://github.com/moov-io/iso8583/blob/master/", repoFileURLFor(versionOf("v0.27.0", modified)))
	clean := []debug.BuildSetting{{Key: "vcs.revision", Value: "13b80a0e"}, {Key: "vcs.modified", Value: "false"}}
	require.Equal(t, "https://github.com/moov-io/iso8583/blob/v0.27.0/", repoFileURLFor(versionOf("v0.27.0", clean)))
}
