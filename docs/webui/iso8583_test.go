package main

import (
	"encoding/json"
	"testing"

	"github.com/moov-io/iso8583"
	"github.com/moov-io/iso8583/encoding"
	"github.com/moov-io/iso8583/field"
	"github.com/moov-io/iso8583/prefix"
	"github.com/stretchr/testify/require"
)

func TestDecodeInputPreservesTrailingBytes(t *testing.T) {
	got, err := decodeInput("ABC\n", false)
	require.NoError(t, err)
	require.Equal(t, []byte("ABC\n"), got)
}

func TestPackedOutputRejectsInvalidUTF8(t *testing.T) {
	_, err := packedOutput([]byte{0xFF}, false)
	require.EqualError(t, err, "packed message is not valid UTF-8; enable hex output")

	got, err := packedOutput([]byte{0xFF}, true)
	require.NoError(t, err)
	require.Equal(t, "FF", got)

	got, err = packedOutput([]byte("0100"), false)
	require.NoError(t, err)
	require.Equal(t, "0100", got)
}

func TestMessageFromSpecRequiresBitmap(t *testing.T) {
	spec := &iso8583.MessageSpec{
		Fields: map[int]field.Field{
			0: field.NewString(&field.Spec{
				Length: 4,
				Enc:    encoding.ASCII,
				Pref:   prefix.ASCII.Fixed,
			}),
		},
	}
	_, err := messageFromSpec(spec)
	require.Error(t, err)
	require.Contains(t, err.Error(), "Bitmap")
}

func TestToJSONPreservesTrailingNewline(t *testing.T) {
	packed, err := toPacked("87ascii", "", `{"0":"0200","48":"A\n"}`, false)
	require.NoError(t, err)

	out, err := toJSON("87ascii", "", packed, false)
	require.NoError(t, err)

	var msg map[string]any
	require.NoError(t, json.Unmarshal([]byte(out), &msg))
	require.Equal(t, "A\n", msg["48"])
}

func TestLoadSpecNilFieldPanics(t *testing.T) {
	require.Panics(t, func() {
		_, _ = loadSpec("87ascii", `{"fields":{"0":null}}`)
	})
}
