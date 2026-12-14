package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/moov-io/iso8583"
	"github.com/moov-io/iso8583/specs"
	"github.com/stretchr/testify/require"
)

// The sample messages in testdata are used in the README and in
// testdata/README.md. These tests make sure that the files agree with
// the documented steps.

func TestSampleMessage87ASCII(t *testing.T) {
	path := filepath.Join("..", "..", "testdata", "msg.bin")
	raw, err := os.ReadFile(path)
	require.NoError(t, err)

	msg := iso8583.NewMessage(specs.Spec87ASCII)
	msg.MTI("0100")
	require.NoError(t, msg.Field(2, "4242424242424242"))
	require.NoError(t, msg.Field(3, "123456"))
	require.NoError(t, msg.Field(4, "100"))
	packed, err := msg.Pack()
	require.NoError(t, err)

	require.Equal(t, string(packed), string(raw), "testdata/msg.bin does not match the documented message")
	require.NoError(t, Describe([]string{path}, "87ascii"))
}

func TestSampleMessage87Hex(t *testing.T) {
	path := filepath.Join("..", "..", "testdata", "msg-87hex.txt")
	raw, err := os.ReadFile(path)
	require.NoError(t, err)

	expected := "30313030" + // MTI 0100
		"7000000000000000" + // bitmap: fields 2, 3 and 4
		"0010" + "34323432343234323432343234323432" + // field 2
		"313233343536" + // field 3
		"303030303030303030313030" // field 4
	require.Equal(t, expected, string(raw), "testdata/msg-87hex.txt does not match testdata/README.md")

	msg := iso8583.NewMessage(specs.Spec87Hex)
	require.NoError(t, msg.Unpack(raw))

	mti, err := msg.GetMTI()
	require.NoError(t, err)
	require.Equal(t, "0100", mti)

	for id, want := range map[int]string{
		2: "4242424242424242",
		3: "123456",
		4: "100", // the spec removes the left padding
	} {
		got, err := msg.GetString(id)
		require.NoError(t, err)
		require.Equal(t, want, got, "field %d", id)
	}

	require.NoError(t, Describe([]string{path}, "87hex"))
}
