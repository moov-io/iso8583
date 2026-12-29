package prefix

import (
	"math"
	"math/big"
	"math/bits"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestBerTLVPrefixer(t *testing.T) {
	tests := []struct {
		desc     string
		numBytes int
		length   int
		data     []byte
	}{
		{"single byte prefix", 1, 126, []byte{0b01111110}},
		{"two byte prefix", 2, 131, []byte{0b10000001, 0b10000011}},
		{"three byte prefix", 3, 65039, []byte{0b10000010, 0b11111110, 0b00001111}},
	}

	// test encoding
	for _, tt := range tests {
		t.Run(tt.desc+"_EncodeLength", func(t *testing.T) {
			got, err := BerTLV.EncodeLength(0, tt.length)
			require.NoError(t, err)
			require.Equal(t, tt.data, got)
		})
	}

	// test decoding
	for _, tt := range tests {
		t.Run(tt.desc+"_DecodeLength", func(t *testing.T) {
			got, read, err := BerTLV.DecodeLength(0, tt.data)
			require.NoError(t, err)
			require.Equal(t, tt.length, got)
			require.Equal(t, tt.numBytes, read)
		})
	}

	t.Run("when maxLen is set EncodeLength returns error if length is larger than maxLen", func(t *testing.T) {
		_, err := BerTLV.EncodeLength(2, 3)
		require.EqualError(t, err, "field length: 3 is larger than maximum: 2")
	})

	t.Run("when maxLen is set DecodeLength returns error if length is larger than maxLen", func(t *testing.T) {
		_, _, err := BerTLV.DecodeLength(2, []byte{0b10000010, 0b11111110, 0b00001111})
		require.EqualError(t, err, "field length: 65039 is larger than maximum: 2")
	})
}

func TestBerTLVPrefixer_DecodeReturnsErrOnIncorrectInput(t *testing.T) {
	t.Run("if initial byte larger than number of subsequent bytes", func(t *testing.T) {
		// First byte indicates that there should be 3 additional bytes to follow
		// However, there are only 2.
		_, _, err := BerTLV.DecodeLength(0, []byte{0b10000011, 0b11111110, 0b00001111})
		require.EqualError(t, err, "failed to read long form TLV length: unexpected EOF")
	})

	t.Run("if input is empty", func(t *testing.T) {
		_, _, err := BerTLV.DecodeLength(0, []byte{})
		require.EqualError(t, err, "failed to decode TLV length: EOF")
	})

	t.Run("if indefinite length form 0x80 is given", func(t *testing.T) {
		_, read, err := BerTLV.DecodeLength(100, []byte{0x80})
		require.EqualError(t, err, "indefinite TLV length is not supported")
		require.Equal(t, 1, read)
	})

	t.Run("if long form length equals math.MaxInt", func(t *testing.T) {
		maxBytes := big.NewInt(int64(math.MaxInt)).Bytes()
		data := append([]byte{setMSB(bits.UintSize / 8)}, maxBytes...)
		got, read, err := BerTLV.DecodeLength(0, data)
		require.NoError(t, err)
		require.Equal(t, math.MaxInt, got)
		require.Equal(t, len(data), read)
	})

	t.Run("if long form length exceeds math.MaxInt by 1", func(t *testing.T) {
		overMax := new(big.Int).Add(big.NewInt(int64(math.MaxInt)), big.NewInt(1))
		overBytes := overMax.Bytes()
		data := append([]byte{setMSB(bits.UintSize / 8)}, overBytes...)
		_, read, err := BerTLV.DecodeLength(0, data)
		require.EqualError(t, err, "data length "+overMax.String()+" exceeds maximum int value")
		require.Equal(t, len(data), read)
	})

	t.Run("if long form length overflows int64 to negative", func(t *testing.T) {
		// 0x88 + 8 bytes of 0xff = 2^64 - 1, which previously wrapped to -1.
		data := []byte{0x88, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff}
		_, read, err := BerTLV.DecodeLength(100, data)
		require.EqualError(t, err, "data length 18446744073709551615 exceeds maximum int value")
		require.Equal(t, 9, read)
	})

	t.Run("if long form length wraps past 2^64 to a small positive value", func(t *testing.T) {
		// 0x89 + 0x01 0x00..0x01 = 2^64 + 1, which previously wrapped to 1 and bypassed maxLen.
		data := []byte{0x89, 0x01, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x01}
		_, read, err := BerTLV.DecodeLength(100, data)
		require.EqualError(t, err, "data length 18446744073709551617 exceeds maximum int value")
		require.Equal(t, 10, read)
	})
}
