package iso8583

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestSpec87PINData(t *testing.T) {
	pin := []byte{0x1A, 0x2B, 0x3C, 0x4D, 0x5E, 0x6F, 0x70, 0x81}

	msg := NewMessage(Spec87)
	msg.MTI("0100")
	require.NoError(t, msg.BinaryField(52, pin))

	packed, err := msg.Pack()
	require.NoError(t, err)
	require.Equal(t, "1A2B3C4D5E6F7081", string(packed[len(packed)-16:]))

	unpacked := NewMessage(Spec87)
	require.NoError(t, unpacked.Unpack(packed))

	got, err := unpacked.GetBytes(52)
	require.NoError(t, err)
	require.Equal(t, pin, got)

	str, err := unpacked.GetString(52)
	require.NoError(t, err)
	require.Equal(t, "1A2B3C4D5E6F7081", str)
}
