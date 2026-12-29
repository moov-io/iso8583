package prefix

import (
	"bytes"
	"fmt"
	"io"
	"math"
	"math/big"
	"math/bits"
)

// BerTLV encodes and decodes the length of BER-TLV fields based on the
// following rules:
//
// Short Form: When the most-significant bit is off, the length field consists
// of only one byte in which the right-most 7 bits contain the number of bytes
// in the Value field, as an unsigned binary integer. This form of the Length
// field supports data lengths of 127 bytes.  For example, a Length value of
// 126 can be encoded as binary 01111110 (hexadecimal equivalent of 7E).
//
// Long Form: When the most-significant bit is on, the Length field consists of
// an initial byte and one or more subsequent bytes. The right-most 7 bits of
// the initial byte contain the number of subsequent bytes in the Length field,
// as an unsigned binary integer. All bits of the subsequent bytes contain an
// unsigned big-endian binary integer equal to the number of bytes in the Value
// field.  For example, a Length value of 254 can be encoded as binary 10000001
// 11111110 (hexadecimal equivalent of 81FE).
var BerTLV = &berTLVPrefixer{}

type berTLVPrefixer struct{}

// EncodeLength encodes the data length provided into a slice of bytes
// according to the rules defined above. If you want to avoid the max length
// check (e.g. for backwards compatibility), you can pass in 0 for maxLen (just
// don't specify it in the `Length` field of the spec)
func (p *berTLVPrefixer) EncodeLength(maxLen, dataLen int) ([]byte, error) {
	// checking maxLen for a 0 is a way to disable check and also support
	// backwards compatibility with the old contract that didn't have maxLen
	if maxLen != 0 && dataLen > maxLen {
		return nil, fmt.Errorf(fieldLengthIsLargerThanMax, dataLen, maxLen)
	}

	buf := big.NewInt(int64(dataLen)).Bytes()
	if dataLen <= 127 {
		return buf, nil
	}

	if len(buf) > 127 { // the maximum length of the long form
		return nil, fmt.Errorf("data length %d exceeds maximum length of 127 bytes to store it", dataLen)
	}

	// set the most significant bit to indicate that this is a long form
	// #nosec G115 -- length of `buf` is validated above
	return append([]byte{setMSB(uint8(len(buf)))}, buf...), nil
}

// DecodeLength takes in a byte array and dynamically decodes its length based
// on the rules described above. On success, both the length of the TLV value
// as well as the number bytes read to decode the length are returned.  If you
// want to avoid the max length check (e.g. for backwards compatibility), you
// can pass in 0 for maxLen (just don't specify it in the `Length` field of the
// spec)
func (p *berTLVPrefixer) DecodeLength(maxLen int, data []byte) (int, int, error) {
	r := bytes.NewReader(data)

	firstByte, err := r.ReadByte()
	if err != nil {
		return 0, 0, fmt.Errorf("failed to decode TLV length: %w", err)
	}

	read := 1
	if bits.LeadingZeros8(firstByte) > 0 {
		dataLen := int(firstByte)

		// checking maxLen for a 0 is a way to disable check and also support
		// backwards compatibility with the old contract that didn't have maxLen
		if maxLen != 0 && dataLen > maxLen {
			return 0, read, fmt.Errorf(fieldLengthIsLargerThanMax, dataLen, maxLen)
		}

		return dataLen, read, nil
	}

	lengthBytes := clearMSB(firstByte)
	if lengthBytes == 0 {
		return 0, read, fmt.Errorf("indefinite TLV length is not supported")
	}

	length := make([]byte, lengthBytes)
	_, err = io.ReadFull(r, length)
	if err != nil {
		return 0, read, fmt.Errorf("failed to read long form TLV length: %w", err)
	}
	read += len(length)

	rawLen := new(big.Int).SetBytes(length)
	if !rawLen.IsInt64() || rawLen.Int64() > int64(math.MaxInt) {
		return 0, read, fmt.Errorf("data length %s exceeds maximum int value", rawLen.String())
	}
	// #nosec G115 -- rawLen is validated to be within [0, math.MaxInt] above
	dataLen := int(rawLen.Int64())

	// checking maxLen for a 0 is a way to disable check and also support
	// backwards compatibility with the old contract that didn't have maxLen
	if maxLen != 0 && dataLen > maxLen {
		return 0, read, fmt.Errorf(fieldLengthIsLargerThanMax, dataLen, maxLen)
	}

	return dataLen, read, nil
}

// Inspect returns human readable information about length prefixer.
func (p *berTLVPrefixer) Inspect() string {
	return "BerTLV"
}

// clearMSB clears the most significant bit at pos in 8. We shift set bit 7
// times (so it becomes 0b10000000). We then flip every bit in the mask with
// the ^ operator (so 0b10000000 becomes 0b01111111). Finally, we use a bitwise
// AND, which doesn't touch the numbers AND'ed with 1, but which will unset the
// value in the mask which is set to 0.
func clearMSB(n uint8) uint8 {
	return n &^ (1 << 7)
}

// setMSB sets the most significant bit of n.
func setMSB(n uint8) uint8 {
	return n | (1 << 7)
}
