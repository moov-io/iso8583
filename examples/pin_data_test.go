package examples_test

import (
	"testing"

	"github.com/moov-io/iso8583"
	"github.com/moov-io/iso8583/examples"
	"github.com/stretchr/testify/require"
)

func TestSpecPINData(t *testing.T) {
	pin := []byte{0x1A, 0x2B, 0x3C, 0x4D, 0x5E, 0x6F, 0x70, 0x81}

	msg := iso8583.NewMessage(examples.Spec)
	msg.MTI("0100")
	require.NoError(t, msg.BinaryField(52, pin))

	packed, err := msg.Pack()
	require.NoError(t, err)
	require.Equal(t, "1A2B3C4D5E6F7081", string(packed[len(packed)-16:]))

	unpacked := iso8583.NewMessage(examples.Spec)
	require.NoError(t, unpacked.Unpack(packed))

	got, err := unpacked.GetBytes(52)
	require.NoError(t, err)
	require.Equal(t, pin, got)
}
