package main

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"math"
	"testing"

	"github.com/moov-io/iso8583"
	"github.com/moov-io/iso8583/encoding"
	"github.com/moov-io/iso8583/field"
	"github.com/moov-io/iso8583/prefix"
	moovsort "github.com/moov-io/iso8583/sort"
	"github.com/moov-io/iso8583/specs"
	"github.com/stretchr/testify/require"
)

// composedSpecYAML has a positional composite (3) and a BER-TLV composite (55),
// with an 8-byte bitmap that extends when bit 1 is set.
const composedSpecYAML = `name: Spec with composites
fields:
  "0": {type: String, length: 4, description: Message Type Indicator, enc: ASCII, prefix: ASCII.Fixed}
  "1": {type: Bitmap, length: 8, description: Bitmap, enc: HexToASCII, prefix: Hex.Fixed}
  "2": {type: String, length: 19, description: Primary Account Number, enc: ASCII, prefix: ASCII.LL}
  "3":
    type: Composite
    length: 6
    description: Processing Code
    prefix: ASCII.Fixed
    tag: {sort: StringsByInt}
    subfields:
      "1": {type: String, length: 2, description: Transaction Type, enc: ASCII, prefix: ASCII.Fixed}
      "2": {type: String, length: 2, description: From Account, enc: ASCII, prefix: ASCII.Fixed}
      "3": {type: String, length: 2, description: To Account, enc: ASCII, prefix: ASCII.Fixed}
  "4": {type: Numeric, length: 12, description: Transaction Amount, enc: ASCII, prefix: ASCII.Fixed, padding: {type: Left, pad: "0"}}
  "11": {type: Numeric, length: 6, description: STAN, enc: BCD, prefix: BCD.Fixed}
  "55":
    type: Composite
    length: 999
    description: ICC Data
    prefix: ASCII.LLL
    tag: {enc: BerTLVTag, sort: StringsByHex}
    subfields:
      "9F02": {type: Hex, description: "Amount, Authorized", enc: Binary, prefix: BerTLV}
      "9A": {type: Hex, description: Transaction Date, enc: Binary, prefix: BerTLV}
`

func readView(t *testing.T, out string) specView {
	t.Helper()
	var view specView
	require.NoError(t, json.Unmarshal([]byte(out), &view))
	return view
}

func rowByPath(t *testing.T, view specView, path string) specRow {
	t.Helper()
	for _, row := range view.Rows {
		if row.Path == path {
			return row
		}
	}
	t.Fatalf("no row %q", path)
	return specRow{}
}

func TestSpecViewBuiltin87ASCII(t *testing.T) {
	out, err := toSpecView("87ascii", "", "", false)
	require.NoError(t, err)
	view := readView(t, out)

	require.Equal(t, "0", view.Rows[0].Path)
	require.Equal(t, "1", view.Rows[1].Path)
	require.Equal(t, "2", view.Rows[2].Path)

	bitmap := rowByPath(t, view, "1")
	require.Equal(t, "Bitmap", bitmap.Type)
	require.Equal(t, "16 bytes (128 bits)", bitmap.Length)
	require.Equal(t, "when bit 1 is set, another bitmap of the same length follows", bitmap.Layout)

	pan := rowByPath(t, view, "2")
	require.Equal(t, "up to 19 characters", pan.Length)
	require.Equal(t, "ASCII.LL", pan.Prefix)
	require.Equal(t, "2 ASCII digits before the value give its length.", pan.PrefixHint)

	stan := rowByPath(t, view, "11")
	require.Equal(t, "6 characters", stan.Length)
	require.Equal(t, "No length on the wire: the value always has the declared length.", stan.PrefixHint)

	require.Empty(t, view.Present)
	require.Empty(t, view.MessageError)
}

func TestSpecViewBuiltin87Hex(t *testing.T) {
	out, err := toSpecView("87hex", "", "", false)
	require.NoError(t, err)
	view := readView(t, out)

	// The builtin hex spec leaves the bitmap length to the field's default.
	require.Equal(t, "8 bytes (64 bits), the default", rowByPath(t, view, "1").Length)

	pan := rowByPath(t, view, "2")
	require.Equal(t, "HexToASCII", pan.Enc)
	require.Equal(t, "Bytes in the value, hex characters on the wire.", pan.EncHint)
	require.Equal(t, "The length as a 2-byte number written in hex (4 characters) before the value.", pan.PrefixHint)
}

func TestSpecViewComposites(t *testing.T) {
	out, err := toSpecView("87ascii", composedSpecYAML, "", false)
	require.NoError(t, err)
	view := readView(t, out)
	require.Equal(t, "Spec with composites", view.Name)

	var paths []string
	for _, row := range view.Rows {
		paths = append(paths, row.Path)
	}
	require.Equal(t, []string{"0", "1", "2", "3", "3.1", "3.2", "3.3", "4", "11", "55", "55.9A", "55.9F02"}, paths)

	pc := rowByPath(t, view, "3")
	require.Equal(t, 3, pc.Children)
	require.Equal(t, "positional: subfields follow each other in order", pc.Layout)
	require.Equal(t, 1, rowByPath(t, view, "3.2").Depth)

	icc := rowByPath(t, view, "55")
	require.Equal(t, "BER-TLV: each subfield carries its tag and length", icc.Layout)
	require.Equal(t, "up to 999 bytes", icc.Length)
	amount := rowByPath(t, view, "55.9F02")
	require.Equal(t, "Amount, Authorized", amount.Description)
	require.Equal(t, "BerTLV", amount.Prefix)
	require.Equal(t, "given by its BER length", amount.Length)

	require.Equal(t, "6 digits (3 bytes on the wire)", rowByPath(t, view, "11").Length)
	require.Equal(t, `left, "0"`, rowByPath(t, view, "4").Padding)
	require.Equal(t, "8 bytes (64 bits)", rowByPath(t, view, "1").Length)
}

func TestSpecViewMarksFieldsInMessage(t *testing.T) {
	packed, err := toPacked("87ascii", composedSpecYAML,
		`{"0":"0100","2":"4242424242424242","3":{"1":"00","2":"00","3":"00"},"4":1000}`, false)
	require.NoError(t, err)

	out, err := toSpecView("87ascii", composedSpecYAML, packed, false)
	require.NoError(t, err)
	view := readView(t, out)
	require.Empty(t, view.MessageError)
	require.Equal(t, []string{"0", "1", "2", "3", "3.1", "3.2", "3.3", "4"}, view.Present)

	// The JSON of a message to pack marks the same fields.
	out, err = toSpecView("87ascii", composedSpecYAML, `{"0":"0100","2":"4242424242424242"}`, false)
	require.NoError(t, err)
	require.Equal(t, []string{"0", "1", "2"}, readView(t, out).Present)
}

// The page shows each value as the human-readable output does, masks included.
func TestSpecViewShowsValuesMaskedLikeReadable(t *testing.T) {
	packed, err := toPacked("87ascii", composedSpecYAML,
		`{"0":"0100","2":"4242424242424242","3":{"1":"00","2":"10","3":"20"},"4":1000,"11":123456,"55":{"9A":"261222","9F02":"000000001000"}}`, true)
	require.NoError(t, err)

	out, err := toSpecView("87ascii", composedSpecYAML, packed, true)
	require.NoError(t, err)
	view := readView(t, out)
	require.Empty(t, view.MessageError)

	require.Equal(t, "0100", view.Values["0"])
	require.Equal(t, "4242****4242", view.Values["2"])
	require.Equal(t, "10", view.Values["3.2"])
	require.Equal(t, "1000", view.Values["4"])
	require.Equal(t, "123456", view.Values["11"])
	require.Equal(t, "261222", view.Values["55.9A"])
	require.NotEmpty(t, view.Values["1"])
	// A composite has no value of its own.
	require.NotContains(t, view.Values, "3")
	require.NotContains(t, view.Values, "55")

	// Every value appears in the human-readable output, so the page shows
	// nothing that output hides.
	readable, err := toReadable("87ascii", composedSpecYAML, packed, true)
	require.NoError(t, err)
	require.NotContains(t, readable, "4242424242424242")
	for path, value := range view.Values {
		if path == "1" {
			continue // the readable output shows the bitmap in its own form
		}
		require.Contains(t, readable, value, "field %s", path)
	}
}

func TestSpecViewReportsMessageThatDoesNotRead(t *testing.T) {
	// The spec is still described, with the reason the message did not read.
	out, err := toSpecView("87ascii", composedSpecYAML, "0100ZZ", false)
	require.NoError(t, err)
	view := readView(t, out)
	require.NotEmpty(t, view.Rows)
	require.NotEmpty(t, view.MessageError)
}

func TestSpecViewInvalidSpec(t *testing.T) {
	_, err := toSpecView("87ascii", `fields: {"2": {type: Nope, length: 3}}`, "", false)
	require.Error(t, err)
}

// The view states the default bitmap length the field package applies. This
// fails if that default changes and the view is not updated with it.
func TestSpecViewDefaultBitmapLengthMatchesField(t *testing.T) {
	bitmap := field.NewBitmap(&field.Spec{
		Enc:  encoding.BytesToASCIIHex,
		Pref: prefix.Hex.Fixed,
	})
	bitmap.Set(2)
	packed, err := bitmap.Pack()
	require.NoError(t, err)
	require.Len(t, packed, defaultBitmapLength*2)
}

func TestSpecViewPositionsAndLayouts(t *testing.T) {
	out, err := toSpecView("87ascii", composedSpecYAML, "", false)
	require.NoError(t, err)
	view := readView(t, out)

	require.Equal(t, "positional", rowByPath(t, view, "3").LayoutKey)
	require.Equal(t, "1-2", rowByPath(t, view, "3.1").Positions)
	require.Equal(t, "3-4", rowByPath(t, view, "3.2").Positions)
	require.Equal(t, "5-6", rowByPath(t, view, "3.3").Positions)

	// TLV subfields have no position: their order is the message's.
	require.Equal(t, "BER-TLV", rowByPath(t, view, "55").LayoutKey)
	require.Empty(t, rowByPath(t, view, "55.9F02").Positions)
	// Top-level fields are placed by the bitmap, not by position.
	require.Empty(t, rowByPath(t, view, "2").Positions)
}

func TestSpecViewPositionsStopAtVariableLength(t *testing.T) {
	spec := `fields:
  "0": {type: String, length: 4, enc: ASCII, prefix: ASCII.Fixed}
  "1": {type: Bitmap, length: 8, enc: HexToASCII, prefix: Hex.Fixed}
  "48":
    type: Composite
    length: 99
    prefix: ASCII.LL
    tag: {sort: StringsByInt}
    subfields:
      "1": {type: String, length: 2, enc: ASCII, prefix: ASCII.Fixed}
      "2": {type: String, length: 10, enc: ASCII, prefix: ASCII.LL}
      "3": {type: String, length: 3, enc: ASCII, prefix: ASCII.Fixed}
`
	out, err := toSpecView("87ascii", spec, "", false)
	require.NoError(t, err)
	view := readView(t, out)
	require.Equal(t, "1-2", rowByPath(t, view, "48.1").Positions)
	require.Empty(t, rowByPath(t, view, "48.2").Positions)
	require.Empty(t, rowByPath(t, view, "48.3").Positions)
}

func TestSpecViewTermsAndSource(t *testing.T) {
	out, err := toSpecView("87ascii", composedSpecYAML, "", false)
	require.NoError(t, err)
	view := readView(t, out)

	groups := map[string][]string{}
	for _, term := range view.Terms {
		require.NotEmpty(t, term.Long, term.Key)
		groups[term.Group] = append(groups[term.Group], term.Key)
	}
	require.Equal(t, []string{"Bitmap", "Composite", "Hex", "Numeric", "String"}, groups["Wire types"])
	require.Contains(t, groups["Encodings"], "BCD")
	require.Contains(t, groups["Length prefixes"], "ASCII.LL")
	require.Equal(t, []string{"BER-TLV", "positional"}, groups["Composite layouts"])
	// Groups come in a fixed order, so the Help tab reads the same every time.
	require.Equal(t, "Wire types", view.Terms[0].Group)

	require.Contains(t, view.Source, `"name": "Spec with composites"`)
}

// A composite that keeps unknown TLV tags reports them as present, with a
// value, so the message view can show them although the spec has no row.
func TestSpecViewKeepsUnknownTLVTags(t *testing.T) {
	tlv := func(withAmountOther, keep bool) *iso8583.MessageSpec {
		subfields := map[string]field.Field{
			"9F02": field.NewHex(&field.Spec{Description: "Amount", Enc: encoding.Binary, Pref: prefix.BerTLV}),
		}
		if withAmountOther {
			subfields["9F03"] = field.NewHex(&field.Spec{Description: "Amount, other", Enc: encoding.Binary, Pref: prefix.BerTLV})
		}
		return &iso8583.MessageSpec{
			Name: "TLV test",
			Fields: map[int]field.Field{
				0: field.NewString(&field.Spec{Length: 4, Description: "MTI", Enc: encoding.ASCII, Pref: prefix.ASCII.Fixed}),
				1: field.NewBitmap(&field.Spec{Length: 8, Description: "Bitmap", Enc: encoding.Binary, Pref: prefix.Binary.Fixed}),
				55: field.NewComposite(&field.Spec{
					Length:      999,
					Description: "ICC data",
					Pref:        prefix.ASCII.LLL,
					Tag: &field.TagSpec{
						Enc:                 encoding.BerTLVTag,
						Sort:                moovsort.StringsByHex,
						SkipUnknownTLVTags:  keep,
						StoreUnknownTLVTags: keep,
					},
					Subfields: subfields,
				}),
			},
		}
	}
	type icc struct {
		Amount      *field.Hex `iso8583:"9F02"`
		AmountOther *field.Hex `iso8583:"9F03"`
	}
	type data struct {
		MTI *field.String `iso8583:"0"`
		ICC *icc          `iso8583:"55"`
	}
	msg := iso8583.NewMessage(tlv(true, false))
	require.NoError(t, msg.Marshal(&data{
		MTI: field.NewStringValue("0100"),
		ICC: &icc{Amount: field.NewHexValue("000000001000"), AmountOther: field.NewHexValue("000000000500")},
	}))
	packed, err := msg.Pack()
	require.NoError(t, err)

	specText, err := specs.ExportJSON(tlv(false, true))
	require.NoError(t, err)
	present, values, err := presentFields(nil, customSpecName, string(specText), hex.EncodeToString(packed), true)
	require.NoError(t, err)
	require.Contains(t, present, "55.9F03")
	require.Contains(t, values, "55.9F03")
}

// Positions follow the sort function of the composite: with Strings, "10"
// comes before "2".
func TestSpecViewPositionsFollowSort(t *testing.T) {
	spec := `{"name":"Sorted","fields":{
		"0":{"type":"String","length":4,"description":"MTI","enc":"ASCII","prefix":"ASCII.Fixed"},
		"1":{"type":"Bitmap","length":8,"description":"Bitmap","enc":"Binary","prefix":"Binary.Fixed"},
		"48":{"type":"Composite","length":3,"description":"Data","prefix":"ASCII.Fixed","tag":{"sort":"Strings"},
			"subfields":{
				"2":{"type":"String","length":1,"description":"Two","enc":"ASCII","prefix":"ASCII.Fixed"},
				"10":{"type":"String","length":2,"description":"Ten","enc":"ASCII","prefix":"ASCII.Fixed"}}}}}`
	out, err := toSpecView(customSpecName, spec, "", false)
	require.NoError(t, err)
	var view specView
	require.NoError(t, json.Unmarshal([]byte(out), &view))
	positions := map[string]string{}
	for _, row := range view.Rows {
		positions[row.Path] = row.Positions
	}
	require.Equal(t, "1-2", positions["48.10"])
	require.Equal(t, "3-3", positions["48.2"])
}

// Positions count bytes on the wire: 4 BCD digits take 2 bytes.
func TestSpecViewPositionsUseWireSize(t *testing.T) {
	spec := `{"name":"Mixed","fields":{
		"0":{"type":"String","length":4,"description":"MTI","enc":"ASCII","prefix":"ASCII.Fixed"},
		"1":{"type":"Bitmap","length":8,"description":"Bitmap","enc":"Binary","prefix":"Binary.Fixed"},
		"48":{"type":"Composite","length":4,"description":"Data","prefix":"Binary.Fixed","tag":{"sort":"StringsByInt"},
			"subfields":{
				"1":{"type":"Numeric","length":4,"description":"Digits","enc":"BCD","prefix":"BCD.Fixed"},
				"2":{"type":"String","length":2,"description":"Text","enc":"ASCII","prefix":"ASCII.Fixed"}}}}}`
	out, err := toSpecView(customSpecName, spec, "", false)
	require.NoError(t, err)
	var view specView
	require.NoError(t, json.Unmarshal([]byte(out), &view))
	positions := map[string]string{}
	for _, row := range view.Rows {
		positions[row.Path] = row.Positions
	}
	require.Equal(t, "1-2", positions["48.1"])
	require.Equal(t, "3-4", positions["48.2"])
}

// The computed sizes match what the encoders write.
func TestWireSizeMatchesEncoders(t *testing.T) {
	for name, enc := range specs.EncodingsExtToInt {
		for n := 1; n <= 9; n++ {
			size, ok := wireSize(&fieldDoc{Length: n, Enc: name, Prefix: "ASCII.Fixed"})
			out, err := enc.Encode(bytes.Repeat([]byte("0"), n))
			if name == "BerTLVTag" || err != nil {
				require.False(t, ok, "%s %d", name, n)
				continue
			}
			require.True(t, ok, "%s %d", name, n)
			require.Equal(t, len(out), size, "%s %d", name, n)
		}
	}
}

// A huge declared length gives no positions and allocates nothing.
func TestWireSizeHugeLength(t *testing.T) {
	size, ok := wireSize(&fieldDoc{Length: 1 << 30, Enc: "ASCII", Prefix: "ASCII.Fixed"})
	require.True(t, ok)
	require.Equal(t, 1<<30, size)
	_, ok = wireSize(&fieldDoc{Length: math.MaxInt, Enc: "HexToASCII", Prefix: "ASCII.Fixed"})
	require.False(t, ok)
	allocs := testing.AllocsPerRun(10, func() {
		wireSize(&fieldDoc{Length: 1 << 30, Enc: "BCD", Prefix: "BCD.Fixed"})
	})
	require.Zero(t, allocs)
}

// A bitmap that expands has no fixed size; one that does not expand has.
func TestWireSizeBitmap(t *testing.T) {
	_, ok := wireSize(&fieldDoc{Type: "Bitmap", Length: 8, Enc: "Binary", Prefix: "Binary.Fixed"})
	require.False(t, ok)
	size, ok := wireSize(&fieldDoc{Type: "Bitmap", Length: 8, Enc: "Binary", Prefix: "Binary.Fixed", DisableAutoExpand: true})
	require.True(t, ok)
	require.Equal(t, 8, size)
}
