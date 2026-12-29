package field

import (
	"testing"

	"github.com/moov-io/iso8583/encoding"
	"github.com/moov-io/iso8583/prefix"
	"github.com/moov-io/iso8583/sort"
	"github.com/stretchr/testify/require"
)

func TestSkipUnknownTLVTagsMalformedLength(t *testing.T) {
	spec := &Spec{
		Length:      999,
		Description: "TLV skip-only",
		Pref:        prefix.ASCII.LLL,
		Tag: &TagSpec{
			Enc:                 encoding.BerTLVTag,
			Sort:                sort.StringsByHex,
			SkipUnknownTLVTags:  true,
			StoreUnknownTLVTags: false,
		},
		Subfields: map[string]Field{
			"9F02": NewHex(&Spec{
				Description: "Amount, Authorized (Numeric)",
				Enc:         encoding.Binary,
				Pref:        prefix.BerTLV,
			}),
		},
	}

	composite := NewComposite(spec)

	// 8A is an unknown tag. Its BER-TLV length uses the long form with 8
	// length bytes encoding 2^63, which overflows int and must be rejected
	// by prefix.BerTLV.DecodeLength instead of wrapping negative.
	overflowData := []byte{
		0x30, 0x31, 0x30, // ASCII "010" length prefix
		0x8A,                                           // unknown tag (1 byte)
		0x88,                                           // long form: 8 length bytes follow
		0x80, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, // 2^63
	}

	_, err := composite.Unpack(overflowData)
	require.ErrorContains(t, err, "exceeds maximum int value")

	// A definite length that exceeds the remaining bytes in the skip-only
	// path must still fail with "not enough data to unpack unknown TLV tag".
	truncatedData := []byte{
		0x30, 0x30, 0x33, // ASCII "003" length prefix
		0x8A,       // unknown tag (1 byte)
		0x81, 0x80, // long form: 128 bytes declared, 0 remaining
	}

	_, err = composite.Unpack(truncatedData)
	require.ErrorContains(t, err, "not enough data to unpack unknown TLV tag")
}
