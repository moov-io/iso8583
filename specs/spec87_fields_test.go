package specs

import (
	"testing"

	"github.com/moov-io/iso8583"
	"github.com/stretchr/testify/require"
)

func TestSpec87ASCIIPINData(t *testing.T) {
	pin := []byte{0x1A, 0x2B, 0x3C, 0x4D, 0x5E, 0x6F, 0x70, 0x81}

	msg := iso8583.NewMessage(Spec87ASCII)
	msg.MTI("0100")
	require.NoError(t, msg.BinaryField(52, pin))

	packed, err := msg.Pack()
	require.NoError(t, err)

	// field 52 is the last field: 8 bytes as 16 ASCII hex characters
	require.Contains(t, string(packed), "1A2B3C4D5E6F7081")
	require.Equal(t, "1A2B3C4D5E6F7081", string(packed[len(packed)-16:]))

	unpacked := iso8583.NewMessage(Spec87ASCII)
	require.NoError(t, unpacked.Unpack(packed))

	got, err := unpacked.GetBytes(52)
	require.NoError(t, err)
	require.Equal(t, pin, got)
}

func TestSpec87ASCIIPINDataLength(t *testing.T) {
	msg := iso8583.NewMessage(Spec87ASCII)
	msg.MTI("0100")
	require.NoError(t, msg.BinaryField(52, []byte{0x1A, 0x2B, 0x3C, 0x4D}))

	_, err := msg.Pack()
	require.ErrorContains(t, err, "failed to pack field 52")
}

func TestSpec87HexPackAndUnpack(t *testing.T) {
	msg := iso8583.NewMessage(Spec87Hex)
	msg.MTI("0100")
	require.NoError(t, msg.Field(2, "4242424242424242"))
	require.NoError(t, msg.Field(3, "123456"))
	require.NoError(t, msg.Field(4, "100"))
	require.NoError(t, msg.Field(52, "1A2B3C4D5E6F7081"))

	packed, err := msg.Pack()
	require.NoError(t, err)

	expected := "30313030" + // MTI 0100
		"7000000000001000" + // bitmap: fields 2, 3, 4 and 52
		"0010" + "34323432343234323432343234323432" + // field 2 (LL prefix)
		"313233343536" + // field 3
		"303030303030303030313030" + // field 4 (padded to 12 digits)
		"31413242334334443545364637303831" // field 52 (16 characters)
	require.Equal(t, expected, string(packed))

	unpacked := iso8583.NewMessage(Spec87Hex)
	require.NoError(t, unpacked.Unpack(packed))

	mti, err := unpacked.GetMTI()
	require.NoError(t, err)
	require.Equal(t, "0100", mti)

	for id, want := range map[int]string{
		2:  "4242424242424242",
		3:  "123456",
		4:  "100",
		52: "1A2B3C4D5E6F7081",
	} {
		got, err := unpacked.GetString(id)
		require.NoError(t, err)
		require.Equal(t, want, got, "field %d", id)
	}
}
