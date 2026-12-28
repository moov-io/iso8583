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

package examples_test

import (
	"testing"

	"github.com/moov-io/iso8583"
	"github.com/moov-io/iso8583/encoding"
	"github.com/moov-io/iso8583/field"
	"github.com/moov-io/iso8583/prefix"
	"github.com/moov-io/iso8583/sort"
	"github.com/stretchr/testify/require"
)

func TestCompositeProcessingCode(t *testing.T) {
	twoDigits := func(description string) field.Field {
		return field.NewString(&field.Spec{
			Length:      2,
			Description: description,
			Enc:         encoding.ASCII,
			Pref:        prefix.ASCII.Fixed,
		})
	}

	spec := &iso8583.MessageSpec{
		Name: "Composite processing code example",
		Fields: map[int]field.Field{
			0: field.NewString(&field.Spec{
				Length: 4,
				Enc:    encoding.ASCII,
				Pref:   prefix.ASCII.Fixed,
			}),
			1: field.NewBitmap(&field.Spec{
				Length: 8,
				Enc:    encoding.BytesToASCIIHex,
				Pref:   prefix.Hex.Fixed,
			}),
			3: field.NewComposite(&field.Spec{
				Length:      6,
				Description: "Processing Code",
				Pref:        prefix.ASCII.Fixed,
				// The keys determine the order but do not appear on the wire.
				Tag: &field.TagSpec{Sort: sort.StringsByInt},
				Subfields: map[string]field.Field{
					"01": twoDigits("Transaction Type"),
					"02": twoDigits("From Account"),
					"03": twoDigits("To Account"),
				},
			}),
		},
	}

	const header = "0100" + "2000000000000000" // MTI and primary bitmap with only field 3 set.
	wire := []byte(header + "002030")
	msg := iso8583.NewMessage(spec)
	require.NoError(t, msg.Unpack(wire))

	var transactionType string
	require.NoError(t, msg.UnmarshalPath("3.01", &transactionType))
	require.Equal(t, "00", transactionType)
	packed, err := msg.Pack()
	require.NoError(t, err)
	require.Equal(t, wire, packed)

	require.NoError(t, msg.MarshalPath("3.01", "10"))
	packed, err = msg.Pack()
	require.NoError(t, err)
	require.Equal(t, []byte(header+"102030"), packed)
}
