package iso8583

import (
	"bytes"
	"strings"
	"testing"

	"github.com/moov-io/iso8583/encoding"
	"github.com/moov-io/iso8583/field"
	"github.com/moov-io/iso8583/prefix"
	"github.com/moov-io/iso8583/sort"
	"github.com/stretchr/testify/require"
)

func filterPathTestMessage(t *testing.T) *Message {
	t.Helper()

	spec := &MessageSpec{
		Name: "Filter Path Test",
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
			2: field.NewString(&field.Spec{
				Length:      19,
				Description: "Primary Account Number",
				Enc:         encoding.ASCII,
				Pref:        prefix.ASCII.LL,
			}),
			43: field.NewComposite(&field.Spec{
				Length:      99,
				Description: "Card Acceptor Name/Location",
				Pref:        prefix.ASCII.LL,
				Tag: &field.TagSpec{
					Sort: sort.StringsByInt,
				},
				Subfields: map[string]field.Field{
					"1": field.NewString(&field.Spec{
						Length:      25,
						Description: "Name",
						Enc:         encoding.ASCII,
						Pref:        prefix.ASCII.LL,
					}),
					"2": field.NewString(&field.Spec{
						Length:      25,
						Description: "City",
						Enc:         encoding.ASCII,
						Pref:        prefix.ASCII.LL,
					}),
				},
			}),
		},
	}

	type acceptor struct {
		Name string `iso8583:"1"`
		City string `iso8583:"2"`
	}
	type data struct {
		PAN      string    `iso8583:"2"`
		Acceptor *acceptor `iso8583:"43"`
	}

	message := NewMessage(spec)
	message.MTI("0100")
	require.NoError(t, message.Marshal(&data{
		PAN:      "4242424242424242",
		Acceptor: &acceptor{Name: "ACME Store", City: "New York"},
	}))

	return message
}

func TestDescribeDefaultFiltersApplyToTopLevelFieldsOnly(t *testing.T) {
	message := filterPathTestMessage(t)

	var out bytes.Buffer
	require.NoError(t, Describe(message, &out))

	require.Contains(t, out.String(), "4242****4242")
	require.Contains(t, out.String(), ": New York\n")
	require.NotContains(t, out.String(), "****York")
}

func TestDescribeFilterSubfieldByPath(t *testing.T) {
	message := filterPathTestMessage(t)

	filterAll := func(in string, _ field.Field) string {
		return strings.Repeat("*", len(in))
	}

	var out bytes.Buffer
	filters := append(DefaultFilters(), FilterField("43.2", filterAll))
	require.NoError(t, Describe(message, &out, filters...))

	require.Contains(t, out.String(), "4242****4242")
	require.Contains(t, out.String(), ": ********\n")
	require.Contains(t, out.String(), ": ACME Store\n")
	require.NotContains(t, out.String(), "New York")
}

func TestDescribeFieldContainerFiltersSubfieldsByID(t *testing.T) {
	// When a composite field is described directly, its subfields are
	// the top level, so a filter uses the subfield ID.
	message := filterPathTestMessage(t)
	composite, ok := message.GetField(43).(*field.Composite)
	require.True(t, ok)

	filterAll := func(in string, _ field.Field) string {
		return strings.Repeat("*", len(in))
	}

	var out bytes.Buffer
	require.NoError(t, DescribeFieldContainer(composite, &out, FilterField("2", filterAll)))
	require.Contains(t, out.String(), ": ********\n")
	require.NotContains(t, out.String(), "New York")
}

func TestDescribeFilterByIDDoesNotMatchSubfield(t *testing.T) {
	message := filterPathTestMessage(t)

	filterAll := func(in string, _ field.Field) string {
		return strings.Repeat("*", len(in))
	}

	var out bytes.Buffer
	require.NoError(t, Describe(message, &out, FilterField("2", filterAll)))

	require.Contains(t, out.String(), ": ****************\n")
	require.Contains(t, out.String(), ": New York\n")
}
