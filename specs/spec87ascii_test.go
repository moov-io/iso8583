package specs_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/moov-io/iso8583"
	"github.com/moov-io/iso8583/specs"
)

// A message that sets only primary fields must pack a 16 hex character primary
// bitmap, with bit 1 clear, and unpack the same way. See
// https://github.com/moov-io/iso8583/issues/487
func TestSpec87ASCIIPacksPrimaryBitmapOnly(t *testing.T) {
	msg := iso8583.NewMessage(specs.Spec87ASCII)
	msg.MTI("0100")
	require.NoError(t, msg.Field(2, "4111111111111111"))
	require.NoError(t, msg.Field(11, "123456"))

	packed, err := msg.Pack()
	require.NoError(t, err)

	// MTI, then the 16 hex character primary bitmap for fields 2 and 11.
	require.Equal(t, "0100"+"4020000000000000", string(packed[:20]))

	unpacked := iso8583.NewMessage(specs.Spec87ASCII)
	require.NoError(t, unpacked.Unpack(packed))

	field2, err := unpacked.GetString(2)
	require.NoError(t, err)
	require.Equal(t, "4111111111111111", field2)

	field11, err := unpacked.GetString(11)
	require.NoError(t, err)
	require.Equal(t, "123456", field11)
}

// A standard ISO 8583:1987 ASCII message carries a 16 hex character primary
// bitmap; it has to unpack.
func TestSpec87ASCIIUnpacksStandardPrimaryBitmap(t *testing.T) {
	wire := "0100" + "7000000000800000" + "164111111111111111" + "000000" + "000000001000" + "TERM0001"

	msg := iso8583.NewMessage(specs.Spec87ASCII)
	require.NoError(t, msg.Unpack([]byte(wire)))

	mti, err := msg.GetMTI()
	require.NoError(t, err)
	require.Equal(t, "0100", mti)

	// Numeric fields are normalised: leading zeros are not kept.
	field3, err := msg.GetString(3)
	require.NoError(t, err)
	require.Equal(t, "0", field3)

	field4, err := msg.GetString(4)
	require.NoError(t, err)
	require.Equal(t, "1000", field4)

	field41, err := msg.GetString(41)
	require.NoError(t, err)
	require.Equal(t, "TERM0001", field41)
}

// A field above 64 adds a secondary bitmap and sets bit 1 of the primary one.
func TestSpec87ASCIIAddsSecondaryBitmap(t *testing.T) {
	msg := iso8583.NewMessage(specs.Spec87ASCII)
	msg.MTI("0100")
	require.NoError(t, msg.Field(2, "4111111111111111"))
	require.NoError(t, msg.Field(90, "010000000000000000000000000000000000000000"))

	packed, err := msg.Pack()
	require.NoError(t, err)

	// 32 hex characters: the primary bitmap with bit 1 set, then the secondary
	// bitmap with the bit for field 90 set.
	require.Equal(t, "0100"+"C000000000000000"+"0000004000000000", string(packed[:36]))

	unpacked := iso8583.NewMessage(specs.Spec87ASCII)
	require.NoError(t, unpacked.Unpack(packed))

	field90, err := unpacked.GetString(90)
	require.NoError(t, err)
	require.Equal(t, "010000000000000000000000000000000000000000", field90)
}
