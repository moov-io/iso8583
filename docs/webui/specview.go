package main

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"

	"github.com/moov-io/iso8583"
	"github.com/moov-io/iso8583/field"
	"github.com/moov-io/iso8583/specs"
)

// specDoc mirrors the document written by specs.ExportJSON. The builder's own
// types are unexported, and reading the export keeps the view honest: it shows
// what the library holds after importing a spec, not what the user typed.
type specDoc struct {
	Name   string               `json:"name"`
	Fields map[string]*fieldDoc `json:"fields"`
}

type fieldDoc struct {
	Type              string               `json:"type"`
	Length            int                  `json:"length"`
	Description       string               `json:"description"`
	Enc               string               `json:"enc"`
	Prefix            string               `json:"prefix"`
	Padding           *paddingDoc          `json:"padding"`
	Tag               *tagDoc              `json:"tag"`
	Subfields         map[string]*fieldDoc `json:"subfields"`
	Bitmap            *fieldDoc            `json:"bitmap"`
	DisableAutoExpand bool                 `json:"disableAutoExpand"`
}

type paddingDoc struct {
	Type string `json:"type"`
	Pad  string `json:"pad"`
}

type tagDoc struct {
	Length              int         `json:"length"`
	Enc                 string      `json:"enc"`
	Padding             *paddingDoc `json:"padding"`
	Sort                string      `json:"sort"`
	SkipUnknownTLVTags  bool        `json:"skipUnknownTLVTags"`
	StoreUnknownTLVTags bool        `json:"storeUnknownTLVTags"`
	PrefUnknownTLV      string      `json:"prefUnknownTLV"`
}

// specRow is one line of the spec view. Subfields follow their parent with a
// greater depth, so the page can fold them without rebuilding a tree.
type specRow struct {
	Path        string `json:"path"`
	Key         string `json:"key"`
	Depth       int    `json:"depth"`
	Description string `json:"description,omitempty"`
	Type        string `json:"type,omitempty"`
	TypeHint    string `json:"typeHint,omitempty"`
	Length      string `json:"length,omitempty"`
	Prefix      string `json:"prefix,omitempty"`
	PrefixHint  string `json:"prefixHint,omitempty"`
	Enc         string `json:"enc,omitempty"`
	EncHint     string `json:"encHint,omitempty"`
	Padding     string `json:"padding,omitempty"`
	// Layout says in words how a bitmap grows or how a composite finds its
	// subfields. LayoutKey names the same layout as a glossary term.
	Layout    string `json:"layout,omitempty"`
	LayoutKey string `json:"layoutKey,omitempty"`
	// Positions is where a subfield of a positional composite sits inside its
	// parent, as "1-2". It is empty when an earlier subfield has a variable
	// length, because the position then depends on the message.
	Positions string `json:"positions,omitempty"`
	Children  int    `json:"children,omitempty"`
}

// term is one word the view uses, explained once on the Help tab.
type term struct {
	Key   string `json:"key"`
	Group string `json:"group"`
	Short string `json:"short"`
	Long  string `json:"long"`
}

type specView struct {
	Name string    `json:"name,omitempty"`
	Rows []specRow `json:"rows"`
	// Present lists the paths of the fields the message in the input box
	// carries, when there is one and it reads with this spec.
	Present []string `json:"present,omitempty"`
	// Values holds the value of each field the message carries, by path, read
	// and masked as the human-readable output does. A composite has no value of
	// its own; its subfields do.
	Values map[string]string `json:"values,omitempty"`
	// MessageError says why the input box did not read with this spec.
	MessageError string `json:"messageError,omitempty"`
	// Terms are the glossary entries for the words this spec uses, in the
	// order of their groups.
	Terms []term `json:"terms"`
	// Source is the spec as the library exports it, which is what an import
	// kept, not what was typed.
	Source string `json:"source"`
	// File and FileURL name the file in this repository that defines a
	// built-in spec. They are empty for a custom spec.
	File    string `json:"file,omitempty"`
	FileURL string `json:"fileURL,omitempty"`
}

// toSpecView describes the selected or pasted spec as rows for the spec view.
// When the input box holds a packed message or its JSON, the fields it carries
// are listed too, so a reader can see which rows the message used.
func toSpecView(specName, specText, input string, isHex bool) (string, error) {
	spec, err := loadSpec(specName, specText)
	if err != nil {
		return "", fmt.Errorf("loading spec: %w", err)
	}
	view, err := describeSpec(spec)
	if err != nil {
		return "", err
	}
	if file, ok := builtinFiles[specName]; ok && strings.TrimSpace(specText) == "" {
		view.File = file
		view.FileURL = repoFileURL() + file
	}
	if strings.TrimSpace(input) != "" {
		present, values, err := presentFields(spec, specName, specText, input, isHex)
		if err != nil {
			view.MessageError = err.Error()
		}
		view.Present = present
		view.Values = values
	}
	out, err := json.Marshal(view)
	return string(out), err
}

func describeSpec(spec *iso8583.MessageSpec) (*specView, error) {
	if spec == nil {
		return nil, fmt.Errorf("spec is required")
	}
	raw, err := specs.ExportJSON(spec)
	if err != nil {
		return nil, fmt.Errorf("describing spec: %w", err)
	}
	var doc specDoc
	if err := json.Unmarshal(raw, &doc); err != nil {
		return nil, fmt.Errorf("describing spec: %w", err)
	}
	view := &specView{Name: doc.Name, Rows: []specRow{}, Source: string(raw)}
	appendRows(&view.Rows, doc.Fields, "", 0, false, "")
	view.Terms = termsFor(view.Rows)
	return view, nil
}

// appendRows lists the fields in the order the library packs them: the
// subfields of a composite follow the sort function of its tag.
func appendRows(rows *[]specRow, fields map[string]*fieldDoc, parent string, depth int, positional bool, sortName string) {
	// In a positional composite each subfield starts where the previous one
	// ended, so the positions follow from the fixed lengths. A variable-length
	// subfield makes every later position depend on the message.
	next, known := 1, positional
	for _, key := range sortedKeys(fields, sortName) {
		f := fields[key]
		if f == nil {
			continue
		}
		path := key
		if parent != "" {
			path = parent + "." + key
		}
		positions := ""
		if known {
			if size, ok := wireSize(f); ok && size <= math.MaxInt-next {
				positions = fmt.Sprintf("%d-%d", next, next+size-1)
				next += size
			} else {
				known = false
			}
		}
		*rows = append(*rows, specRow{
			Path:        path,
			Key:         key,
			Depth:       depth,
			Description: f.Description,
			Type:        f.Type,
			TypeHint:    typeHints[f.Type],
			Length:      lengthText(f),
			Prefix:      f.Prefix,
			PrefixHint:  prefixHint(f.Prefix),
			Enc:         f.Enc,
			EncHint:     encHints[f.Enc],
			Padding:     paddingText(f.Padding),
			Layout:      layoutText(f),
			LayoutKey:   layoutKey(f),
			Positions:   positions,
			Children:    len(f.Subfields),
		})
		sortName := ""
		if f.Tag != nil {
			sortName = f.Tag.Sort
		}
		appendRows(rows, f.Subfields, path, depth+1, layoutKey(f) == "positional", sortName)
	}
}

// wireSize is the number of bytes that a fixed-length field takes on the
// wire. The length of a field counts its value before encoding, so the
// encoding sets the size: 4 BCD digits take 2 bytes, and 4 bytes in
// HexToASCII take 8 characters. The size is computed, not measured, because
// a spec may declare any length.
func wireSize(f *fieldDoc) (int, bool) {
	if f.Length <= 0 || (f.Prefix != "" && !strings.HasSuffix(f.Prefix, ".Fixed")) {
		return 0, false
	}
	// A bitmap that expands takes more bytes when bit 1 is set, so its size
	// depends on the message.
	if f.Type == "Bitmap" && !f.DisableAutoExpand {
		return 0, false
	}
	n := f.Length
	switch f.Enc {
	case "", "ASCII", "Binary", "EBCDIC", "EBCDIC1047":
		return n, true
	case "BCD", "LBCD":
		return n/2 + n%2, true
	case "HexToASCII":
		if n > math.MaxInt/2 {
			return 0, false
		}
		return 2 * n, true
	case "ASCIIToHex":
		if n%2 != 0 {
			return 0, false
		}
		return n / 2, true
	}
	return 0, false
}

// sortedKeys orders the keys with the named sort function of the library,
// when there is one. Otherwise it orders field numbers as numbers and tags
// as text, so 2 comes before 10 and 9F02 before 9F03.
func sortedKeys(fields map[string]*fieldDoc, sortName string) []string {
	keys := make([]string, 0, len(fields))
	numeric := true
	for k := range fields {
		keys = append(keys, k)
		if _, err := strconv.Atoi(k); err != nil {
			numeric = false
		}
	}
	if sortFn, ok := specs.SortExtToInt[sortName]; ok && sortFn != nil {
		sortFn(keys)
		return keys
	}
	sort.Slice(keys, func(i, j int) bool {
		if numeric {
			a, _ := strconv.Atoi(keys[i])
			b, _ := strconv.Atoi(keys[j])
			return a < b
		}
		return keys[i] < keys[j]
	})
	return keys
}

// lengthUnits says what the length of each type counts.
var lengthUnits = map[string]string{
	"String":    "characters",
	"Numeric":   "digits",
	"Binary":    "bytes",
	"Hex":       "bytes",
	"Bitmap":    "bytes",
	"Composite": "bytes",
	"Track1":    "characters",
	"Track2":    "characters",
	"Track3":    "characters",
}

// defaultBitmapLength is the length the field package gives a bitmap whose
// spec does not set one. A spec that leaves it out still has a length, and the
// view says which.
const defaultBitmapLength = 8

// lengthText says the length in words, with its unit and whether it is fixed.
func lengthText(f *fieldDoc) string {
	if f.Type == "Bitmap" {
		if f.Length == 0 {
			return fmt.Sprintf("%d bytes (%d bits), the default", defaultBitmapLength, defaultBitmapLength*8)
		}
		return fmt.Sprintf("%d bytes (%d bits)", f.Length, f.Length*8)
	}
	if f.Length == 0 {
		if f.Prefix == "BerTLV" {
			return "given by its BER length"
		}
		return ""
	}
	n := strconv.Itoa(f.Length)
	if unit, ok := lengthUnits[f.Type]; ok {
		n += " " + unit
	}
	if f.Enc == "BCD" || f.Enc == "LBCD" {
		n += fmt.Sprintf(" (%d bytes on the wire)", (f.Length+1)/2)
	}
	if f.Prefix == "" || strings.HasSuffix(f.Prefix, ".Fixed") {
		return n
	}
	return "up to " + n
}

func paddingText(p *paddingDoc) string {
	if p == nil || p.Type == "" || p.Type == "None" {
		return ""
	}
	if p.Pad == "" {
		return p.Type
	}
	return fmt.Sprintf("%s, %q", strings.ToLower(p.Type), p.Pad)
}

// layoutText says how a bitmap grows and how a composite finds its subfields.
func layoutText(f *fieldDoc) string {
	if f.Type == "Bitmap" {
		if f.DisableAutoExpand {
			return "a single bitmap: bit 1 does not announce another"
		}
		return "when bit 1 is set, another bitmap of the same length follows"
	}
	if f.Type != "Composite" {
		return ""
	}
	var parts []string
	switch {
	case f.Bitmap != nil:
		parts = append(parts, "subfields announced by a bitmap of "+lengthText(f.Bitmap))
	case f.Tag != nil && f.Tag.Enc == "BerTLVTag":
		parts = append(parts, "BER-TLV: each subfield carries its tag and length")
	case f.Tag != nil && f.Tag.Length > 0:
		parts = append(parts, fmt.Sprintf("each subfield starts with a %d-character tag", f.Tag.Length))
	default:
		parts = append(parts, "positional: subfields follow each other in order")
	}
	if f.Tag != nil {
		if f.Tag.SkipUnknownTLVTags {
			parts = append(parts, "unknown tags are skipped")
		}
		if f.Tag.StoreUnknownTLVTags {
			parts = append(parts, "unknown tags are kept")
		}
	}
	return strings.Join(parts, "; ")
}

// layoutKey names how a composite finds its subfields, as a glossary term.
func layoutKey(f *fieldDoc) string {
	if f.Type != "Composite" {
		return ""
	}
	switch {
	case f.Bitmap != nil:
		return "bitmapped"
	case f.Tag != nil && f.Tag.Enc == "BerTLVTag":
		return "BER-TLV"
	case f.Tag != nil && f.Tag.Length > 0:
		return "tagged"
	default:
		return "positional"
	}
}

// Glossary groups, in the order the Help tab shows them.
const (
	groupTypes    = "Wire types"
	groupEnc      = "Encodings"
	groupPrefixes = "Length prefixes"
	groupLayouts  = "Composite layouts"
)

var termGroups = []string{groupTypes, groupEnc, groupPrefixes, groupLayouts}

var typeTerms = map[string]term{
	"String": {Short: "Characters in the field's encoding.",
		Long: "Characters in the field's encoding. Most fields are strings, including numeric ones that travel as digits and keep their leading zeros."},
	"Numeric": {Short: "Digits held as a number: leading zeros are not kept in the value.",
		Long: "Digits held as a number. Leading zeros are not kept in the value, so 000000001000 reads as 1000; the padding puts them back when the field is packed."},
	"Binary": {Short: "Raw bytes.",
		Long: "Raw bytes, passed through as they are."},
	"Hex": {Short: "Bytes, written in the value as hex characters.",
		Long: "Bytes, written in the value as hex characters, two for each byte. The length counts bytes."},
	"Bitmap": {Short: "One bit per field, saying which fields the message carries.",
		Long: "One bit per field, saying which fields the message carries. Unless the spec turns it off, a set bit 1 means another bitmap of the same length follows."},
	"Composite": {Short: "A field made of subfields.",
		Long: "A field made of subfields. Its layout says how the subfields are found: by position, by a tag in front of each, or by a bitmap inside the field."},
	"Track1": {Short: "Magnetic stripe track 1, read into its parts.",
		Long: "Track 1 of a magnetic stripe, read into its parts: account number, name, expiration date and the rest."},
	"Track2": {Short: "Magnetic stripe track 2, read into its parts.",
		Long: "Track 2 of a magnetic stripe, read into its parts. A separator divides the account number from the expiration date and service code."},
	"Track3": {Short: "Magnetic stripe track 3, read into its parts.",
		Long: "Track 3 of a magnetic stripe, read into its parts."},
}

var encTerms = map[string]term{
	"ASCII": {Short: "One byte per character.",
		Long: "Characters as ASCII, one byte each. The most common encoding in current interfaces."},
	"EBCDIC": {Short: "IBM mainframe character encoding, one byte per character.",
		Long: "The character encoding of IBM mainframes, one byte per character. It is still in use wherever a mainframe sits at one end of the link."},
	"EBCDIC1047": {Short: "EBCDIC, code page 1047.",
		Long: "EBCDIC as code page 1047, one byte per character."},
	"BCD": {Short: "Two digits in each byte; an odd count gets a leading 0.",
		Long: "Binary-coded decimal: two digits share a byte, so six digits take three bytes. An odd number of digits gets a leading 0."},
	"LBCD": {Short: "Two digits in each byte; an odd count gets a trailing 0.",
		Long: "Binary-coded decimal with the pad at the end: two digits share a byte, and an odd number of digits gets a trailing 0."},
	"Binary": {Short: "Bytes as they are.",
		Long: "Bytes as they are, with no conversion."},
	"HexToASCII": {Short: "Bytes in the value, hex characters on the wire.",
		Long: "The value is bytes. On the wire each byte is written as two hex characters, so 8 bytes take 16 characters."},
	"ASCIIToHex": {Short: "Hex characters in the value, bytes on the wire.",
		Long: "The value is hex characters. On the wire each pair of characters becomes one byte."},
	"BerTLVTag": {Short: "A BER-TLV tag: one byte, or more when the first says the tag continues.",
		Long: "A BER-TLV tag as EMV writes it: one byte, or more when the first byte says the tag continues."},
}

var layoutTerms = map[string]term{
	"positional": {Short: "Subfields follow each other in a fixed order.",
		Long: "The subfields follow each other in a fixed order, each at its own position, with nothing on the wire to name them."},
	"tagged": {Short: "Each subfield starts with a tag that names it.",
		Long: "Each subfield starts with a tag of a fixed length that names it, so subfields can be present or absent."},
	"BER-TLV": {Short: "Each subfield carries its own tag and length.",
		Long: "Each subfield carries a BER-TLV tag and a length, so subfields come in any order and the spec says what to do with tags it does not know."},
	"bitmapped": {Short: "A bitmap inside the field says which subfields are present.",
		Long: "A bitmap at the start of the field says which subfields are present, the same way the message bitmap does for fields."},
}

var typeHints = shortOf(typeTerms)
var encHints = shortOf(encTerms)

func shortOf(terms map[string]term) map[string]string {
	out := make(map[string]string, len(terms))
	for k, t := range terms {
		out[k] = t.Short
	}
	return out
}

// termsFor returns the glossary entries for the words the rows use, grouped
// and in a stable order. A word the glossary does not know is left out.
func termsFor(rows []specRow) []term {
	seen := map[string]term{}
	add := func(key, group string, t term, ok bool) {
		if key == "" || !ok {
			return
		}
		t.Key, t.Group = key, group
		seen[group+"\x00"+key] = t
	}
	for _, r := range rows {
		t, ok := typeTerms[r.Type]
		add(r.Type, groupTypes, t, ok)
		t, ok = encTerms[r.Enc]
		add(r.Enc, groupEnc, t, ok)
		if hint := prefixHint(r.Prefix); hint != "" {
			add(r.Prefix, groupPrefixes, term{Short: hint, Long: hint}, true)
		}
		t, ok = layoutTerms[r.LayoutKey]
		add(r.LayoutKey, groupLayouts, t, ok)
	}
	out := make([]term, 0, len(seen))
	for _, group := range termGroups {
		var keys []string
		for _, t := range seen {
			if t.Group == group {
				keys = append(keys, t.Key)
			}
		}
		sort.Strings(keys)
		for _, k := range keys {
			out = append(out, seen[group+"\x00"+k])
		}
	}
	return out
}

// prefixHint explains a length prefix name such as ASCII.LL or Binary.L.
func prefixHint(name string) string {
	if name == "BerTLV" {
		return "A BER length: one byte for short values, or a byte giving how many length bytes follow."
	}
	kind, size, ok := strings.Cut(name, ".")
	if !ok {
		return ""
	}
	if size == "Fixed" {
		return "No length on the wire: the value always has the declared length."
	}
	if strings.Trim(size, "L") != "" {
		return ""
	}
	n := len(size)
	switch kind {
	case "ASCII", "EBCDIC":
		return fmt.Sprintf("%d %s digits before the value give its length.", n, kind)
	case "BCD":
		return fmt.Sprintf("%d digits in BCD (%d bytes) before the value give its length.", n, (n+1)/2)
	case "Hex":
		return fmt.Sprintf("The length as a %d-byte number written in hex (%d characters) before the value.", n, n*2)
	case "Binary":
		return fmt.Sprintf("The length as a %d-byte binary number before the value.", n)
	}
	return ""
}

// presentFields reads the input box with the spec. It lists the paths the
// message sets and the value of each field.
func presentFields(spec *iso8583.MessageSpec, specName, specText, input string, isHex bool) ([]string, map[string]string, error) {
	var msg *iso8583.Message
	if trimmed := strings.TrimSpace(input); strings.HasPrefix(trimmed, "{") && json.Valid([]byte(trimmed)) {
		m, err := messageFromSpec(spec)
		if err != nil {
			return nil, nil, err
		}
		if err := json.Unmarshal([]byte(trimmed), m); err != nil {
			return nil, nil, fmt.Errorf("reading JSON message: %w", err)
		}
		msg = m
	} else {
		m, err := unpackMessage(specName, specText, input, isHex)
		if err != nil {
			return nil, nil, err
		}
		msg = m
	}
	raw, err := json.Marshal(msg)
	if err != nil {
		return nil, nil, fmt.Errorf("reading message fields: %w", err)
	}
	var tree map[string]any
	if err := json.Unmarshal(raw, &tree); err != nil {
		return nil, nil, fmt.Errorf("reading message fields: %w", err)
	}
	var paths []string
	collectPaths(&paths, tree, "")
	sort.Strings(paths)

	values := map[string]string{}
	if err := collectValues(values, &iso8583.MessageWrapper{Message: msg}, "", maskFilters()); err != nil {
		return nil, nil, err
	}
	return paths, values, nil
}

// maskFilters are the masks of the human-readable output (iso8583.Describe),
// by field number: PAN, track, PIN and EMV data.
func maskFilters() map[string]iso8583.FilterFunc {
	filters := map[string]iso8583.FilterFunc{}
	for _, filter := range iso8583.DefaultFilters() {
		filter(filters)
	}
	return filters
}

// collectValues reads each field of a message or composite the way
// iso8583.Describe does, with the same masks, so the spec page never shows
// more than the human-readable output. A bitmap shows as hex.
func collectValues(values map[string]string, container iso8583.FieldContainer, parent string, filters map[string]iso8583.FilterFunc) error {
	var bitmap *field.Bitmap
	if c, ok := container.(iso8583.ContainerWithBitmap); ok {
		bitmap = c.Bitmap()
	}
	for key, f := range container.GetSubfields() {
		path := key
		if parent != "" {
			path = parent + "." + key
		}
		if bitmap != nil && f == bitmap {
			raw, err := bitmap.Bytes()
			if err != nil {
				return fmt.Errorf("reading bitmap: %w", err)
			}
			if len(raw) > 0 {
				values[path] = strings.ToUpper(hex.EncodeToString(raw))
			}
			continue
		}
		if sub, ok := f.(iso8583.FieldContainer); ok {
			if err := collectValues(values, sub, path, filters); err != nil {
				return err
			}
			continue
		}
		str, err := f.String()
		if err != nil {
			return fmt.Errorf("reading field %s: %w", path, err)
		}
		if filter, ok := filters[key]; ok {
			str = filter(str, f)
		}
		values[path] = str
	}
	return nil
}

func collectPaths(paths *[]string, node map[string]any, parent string) {
	for key, value := range node {
		path := key
		if parent != "" {
			path = parent + "." + key
		}
		*paths = append(*paths, path)
		if child, ok := value.(map[string]any); ok {
			collectPaths(paths, child, path)
		}
	}
}
