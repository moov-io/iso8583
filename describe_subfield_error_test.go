package iso8583

import (
	"bytes"
	"errors"
	"testing"

	"github.com/moov-io/iso8583/encoding"
	"github.com/moov-io/iso8583/field"
	"github.com/moov-io/iso8583/prefix"
	"github.com/stretchr/testify/require"
)

// failingField is a field that cannot be displayed.
type failingField struct {
	field.Field
}

func (f *failingField) String() (string, error) {
	return "", errors.New("subfield display failed")
}

// containerField is a field with subfields. It returns the same instance,
// so that the test can set its subfields.
type containerField struct {
	field.Field
	subfields map[string]field.Field
}

func (f *containerField) GetSubfields() map[string]field.Field {
	return f.subfields
}

func (f *containerField) NewInstance() field.Field {
	return f
}

func TestDescribeReturnsSubfieldErrorAndKeepsOutput(t *testing.T) {
	asciiSpec := func(desc string) *field.Spec {
		return &field.Spec{
			Length:      10,
			Description: desc,
			Enc:         encoding.ASCII,
			Pref:        prefix.ASCII.LL,
		}
	}

	container := &containerField{
		Field: field.NewString(asciiSpec("Container")),
		subfields: map[string]field.Field{
			"1": &failingField{Field: field.NewString(asciiSpec("Failing Subfield"))},
			"2": field.NewStringValue("OK"),
		},
	}
	container.subfields["2"].SetSpec(asciiSpec("Good Subfield"))

	spec := &MessageSpec{
		Name: "Subfield Error Test",
		Fields: map[int]field.Field{
			0: field.NewString(&field.Spec{
				Length:      4,
				Description: "Message Type Indicator",
				Enc:         encoding.ASCII,
				Pref:        prefix.ASCII.Fixed,
			}),
			1: field.NewBitmap(&field.Spec{
				Description: "Bitmap",
				Enc:         encoding.BytesToASCIIHex,
				Pref:        prefix.Hex.Fixed,
			}),
			3: container,
			4: field.NewString(asciiSpec("Field After Container")),
		},
	}

	message := NewMessage(spec)
	message.MTI("0100")
	require.NoError(t, message.Field(3, "x"))
	require.NoError(t, message.Field(4, "END"))

	var out bytes.Buffer
	err := Describe(message, &out, DoNotFilterFields()...)
	require.Error(t, err)
	require.Contains(t, err.Error(), "field 3")
	require.Contains(t, err.Error(), "subfield display failed")

	// the output has the fields that could be displayed, including the
	// field after the container
	require.Contains(t, out.String(), "Unpacking Errors")
	require.Contains(t, out.String(), ": OK\n")
	require.Contains(t, out.String(), ": END\n")
}
