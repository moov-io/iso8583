// Licensed to The Moov Authors under one or more contributor
// license agreements. See the NOTICE file distributed with
// this work for additional information regarding copyright
// ownership. The Moov Authors licenses this file to you under
// the Apache License, Version 2.0 (the "License"); you may
// not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing,
// software distributed under the License is distributed on an
// "AS IS" BASIS, WITHOUT WARRANTIES OR CONDITIONS OF ANY
// KIND, either express or implied.  See the License for the
// specific language governing permissions and limitations
// under the License.

package field

import (
	"testing"

	"github.com/moov-io/iso8583/encoding"
	"github.com/moov-io/iso8583/padding"
	"github.com/moov-io/iso8583/prefix"
	"github.com/stretchr/testify/require"
)

type fuzzFieldCase struct {
	build func() Field
	seed  []byte
}

func fuzzFieldCases() []fuzzFieldCase {
	return []fuzzFieldCase{
		{
			build: func() Field {
				return NewString(&Spec{Length: 6, Enc: encoding.ASCII, Pref: prefix.ASCII.Fixed})
			},
			seed: []byte("abcdef"),
		},
		{
			build: func() Field {
				return NewString(&Spec{Length: 20, Enc: encoding.ASCII, Pref: prefix.ASCII.LL})
			},
			seed: []byte("05hello"),
		},
		{
			build: func() Field {
				return NewString(&Spec{Length: 20, Enc: encoding.EBCDIC, Pref: prefix.EBCDIC.LL})
			},
			seed: []byte{0xf0, 0xf5, 0x88, 0x85, 0x93, 0x93, 0x96},
		},
		{
			build: func() Field {
				return NewString(&Spec{Length: 20, Enc: encoding.EBCDIC1047, Pref: prefix.EBCDIC1047.LL})
			},
			seed: []byte{0xf0, 0xf5, 0x88, 0x85, 0x93, 0x93, 0x96},
		},
		{
			build: func() Field {
				return NewString(&Spec{Length: 6, Enc: encoding.BytesToASCIIHex, Pref: prefix.Hex.LL})
			},
			seed: []byte("00020a0b"),
		},
		{
			build: func() Field {
				return NewNumeric(&Spec{Length: 6, Enc: encoding.ASCII, Pref: prefix.ASCII.Fixed, Pad: padding.Left('0')})
			},
			seed: []byte("000123"),
		},
		{
			build: func() Field {
				return NewNumeric(&Spec{Length: 10, Enc: encoding.ASCII, Pref: prefix.ASCII.LL})
			},
			seed: []byte("0212"),
		},
		{
			build: func() Field {
				return NewNumeric(&Spec{Length: 6, Enc: encoding.BCD, Pref: prefix.BCD.Fixed})
			},
			seed: []byte{0x12, 0x34, 0x56},
		},
		{
			build: func() Field {
				return NewNumeric(&Spec{Length: 10, Enc: encoding.LBCD, Pref: prefix.BCD.LL})
			},
			seed: []byte{0x04, 0x01, 0x23},
		},
		{
			build: func() Field {
				return NewBinary(&Spec{Length: 4, Enc: encoding.Binary, Pref: prefix.Binary.Fixed})
			},
			seed: []byte{0x01, 0x02, 0x03, 0x04},
		},
		{
			build: func() Field {
				return NewBinary(&Spec{Length: 16, Enc: encoding.Binary, Pref: prefix.Binary.LL})
			},
			seed: []byte{0x00, 0x03, 0x01, 0x02, 0x03},
		},
		{
			build: func() Field {
				return NewBinary(&Spec{Length: 16, Enc: encoding.BytesToASCIIHex, Pref: prefix.Hex.LL})
			},
			seed: []byte("00020102"),
		},
		{
			build: func() Field {
				return NewString(&Spec{Length: 20, Enc: encoding.ASCII, Pref: prefix.BerTLV})
			},
			seed: []byte("\x05hello"),
		},
		{
			build: func() Field {
				return NewBinary(&Spec{Length: 200, Enc: encoding.Binary, Pref: prefix.BerTLV})
			},
			seed: []byte{0x03, 0x01, 0x02, 0x03},
		},
		{
			build: func() Field {
				return NewHex(&Spec{Length: 5, Enc: encoding.Binary, Pref: prefix.ASCII.Fixed})
			},
			seed: []byte{0xaa, 0xbb, 0xcc, 0xdd, 0xee},
		},
		{
			build: func() Field {
				return NewHex(&Spec{Length: 5, Enc: encoding.Binary, Pref: prefix.Binary.LL})
			},
			seed: []byte{0x00, 0x05, 0xaa, 0xbb, 0xcc, 0xdd, 0xee},
		},
		{
			build: func() Field {
				return NewTrack1(&Spec{Length: 76, Enc: encoding.ASCII, Pref: prefix.ASCII.LL})
			},
			seed: []byte("76B1234567890123445^PADILLA/L.                ^99011200000000000000**XXX******"),
		},
		{
			build: func() Field {
				return NewTrack2(&Spec{Length: 37, Enc: encoding.ASCII, Pref: prefix.ASCII.LL})
			},
			seed: []byte("364000340000000506=2512111123400001230"),
		},
		{
			build: func() Field {
				return NewTrack3(&Spec{Length: 104, Enc: encoding.ASCII, Pref: prefix.ASCII.LLL})
			},
			seed: []byte("0364000340000000506=2512111123400001230"),
		},
		{build: func() Field { return NewComposite(compositeTestSpec) }, seed: []byte("ABCD12")},
		{
			build: func() Field { return NewComposite(compositeTestSpecWithTagPadding) },
			seed:  []byte("180202CD0302120102AB11060102YZ"),
		},
		{
			build: func() Field { return NewComposite(compositeTestSpecWithoutTagPadding) },
			seed:  []byte("120202CD0102AB"),
		},
		{
			build: func() Field { return NewComposite(compositeTestSpecWithDefaultBitmap) },
			seed:  []byte("36E02000000000000002AB02CD0212060102YZ"),
		},
		{
			build: func() Field { return NewComposite(compositeTestSpecWithSizedBitmap) },
			seed:  []byte("26E0200002AB02CD0212060102YZ"),
		},
		{
			build: func() Field { return NewComposite(tlvTestSpec) },
			seed: []byte{
				0x30, 0x31, 0x34, 0x9a, 0x3, 0x21, 0x7, 0x20,
				0x9f, 0x2, 0x6, 0x0, 0x0, 0x0, 0x0, 0x5, 0x1,
			},
		},
	}
}

func FuzzFieldUnpackPack(f *testing.F) {
	cases := fuzzFieldCases()

	for i, c := range cases {
		_, err := c.build().Unpack(c.seed)
		if err != nil {
			f.Fatalf("seed %d is not valid: %v", i, err)
		}
		f.Add(uint8(i), c.seed)
	}

	f.Fuzz(func(t *testing.T, idx uint8, data []byte) {
		if len(data) > 64*1024 {
			t.Skip()
		}

		build := cases[int(idx)%len(cases)].build

		fd := build()
		read, err := fd.Unpack(data)
		if err != nil {
			return
		}
		require.GreaterOrEqual(t, read, 0)
		require.LessOrEqual(t, read, len(data))

		packed, err := fd.Pack()
		if err != nil {
			return
		}

		_, _ = build().Unpack(packed)
	})
}
