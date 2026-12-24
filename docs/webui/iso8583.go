package main

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/moov-io/iso8583"
	"github.com/moov-io/iso8583/specs"
)

// builtinSpecs are the specs in the spec list. "87" is iso8583.Spec87, the
// spec that most messages in test/testdata are written for.
var builtinSpecs = map[string]*iso8583.MessageSpec{
	"87ascii": specs.Spec87ASCII,
	"87hex":   specs.Spec87Hex,
	"87":      iso8583.Spec87,
}

// releaseTag matches a release version such as v0.27.0.
var releaseTag = regexp.MustCompile(`^v[0-9]+\.[0-9]+\.[0-9]+$`)

// repoFileURL is where the page links the files of this repository that it
// names: the file that defines a built-in spec, and the file of a sample. A
// release build links the files at its tag, so they match the wasm. Another
// build, a release tag with uncommitted changes included, links master.
func repoFileURL() string {
	return repoFileURLFor(currentVersion())
}

func repoFileURLFor(v buildVersion) string {
	ref := "master"
	if v.Release {
		ref = v.Text
	}
	return "https://github.com/moov-io/iso8583/blob/" + ref + "/"
}

// builtinFiles names the file that defines each built-in spec.
var builtinFiles = map[string]string{
	"87ascii": "specs/spec87ascii.go",
	"87hex":   "specs/spec87hex.go",
	"87":      "spec87.go",
}

// customSpecName is the spec list entry for the spec made in the editor. The
// page keeps that spec and sends it as specText.
const customSpecName = "custom"

// loadSpec returns a built-in spec, or imports a pasted JSON/YAML spec when specText is set.
func loadSpec(name, specText string) (*iso8583.MessageSpec, error) {
	if s := strings.TrimSpace(specText); s != "" {
		if json.Valid([]byte(s)) {
			return specs.ImportJSON([]byte(s))
		}
		return specs.ImportYAML([]byte(s))
	}
	if spec, ok := builtinSpecs[name]; ok {
		return spec, nil
	}
	if name == customSpecName {
		return nil, fmt.Errorf("there is no custom spec yet: choose Edit spec to make one")
	}
	return nil, fmt.Errorf("unknown spec %q", name)
}

// decodeInput converts pasted text into raw message bytes, hex-decoding when asked.
func decodeInput(input string, isHex bool) ([]byte, error) {
	if !isHex {
		return []byte(input), nil
	}
	clean := strings.Join(strings.Fields(input), "")
	return hex.DecodeString(clean)
}

func messageFromSpec(spec *iso8583.MessageSpec) (*iso8583.Message, error) {
	if spec == nil {
		return nil, fmt.Errorf("spec is required")
	}
	if err := spec.Validate(); err != nil {
		return nil, fmt.Errorf("invalid spec: %w", err)
	}
	return iso8583.NewMessage(spec), nil
}

func unpackMessage(specName, specText, input string, isHex bool) (*iso8583.Message, error) {
	spec, err := loadSpec(specName, specText)
	if err != nil {
		return nil, fmt.Errorf("loading spec: %w", err)
	}
	raw, err := decodeInput(input, isHex)
	if err != nil {
		return nil, fmt.Errorf("decoding input: %w", err)
	}
	msg, err := messageFromSpec(spec)
	if err != nil {
		return nil, err
	}
	if err := msg.Unpack(raw); err != nil {
		return nil, fmt.Errorf("unpacking message: %w", err)
	}
	return msg, nil
}

func toJSON(specName, specText, input string, isHex bool) (string, error) {
	msg, err := unpackMessage(specName, specText, input, isHex)
	if err != nil {
		return "", err
	}
	out, err := json.MarshalIndent(msg, "", "  ")
	return string(out), err
}

func toReadable(specName, specText, input string, isHex bool) (string, error) {
	msg, err := unpackMessage(specName, specText, input, isHex)
	if err != nil {
		return "", err
	}
	var buf bytes.Buffer
	err = iso8583.Describe(msg, &buf)
	return buf.String(), err
}

func packedOutput(packed []byte, asHex bool) (string, error) {
	if asHex {
		return strings.ToUpper(hex.EncodeToString(packed)), nil
	}
	if !utf8.Valid(packed) {
		return "", fmt.Errorf("packed message is not valid UTF-8; enable hex output")
	}
	return string(packed), nil
}

// toPacked packs a JSON message (as produced by toJSON) with the chosen spec.
func toPacked(specName, specText, input string, isHex bool) (string, error) {
	spec, err := loadSpec(specName, specText)
	if err != nil {
		return "", fmt.Errorf("loading spec: %w", err)
	}
	msg, err := messageFromSpec(spec)
	if err != nil {
		return "", err
	}
	if err := json.Unmarshal([]byte(input), msg); err != nil {
		return "", fmt.Errorf("reading JSON message: %w", err)
	}
	packed, err := msg.Pack()
	if err != nil {
		return "", fmt.Errorf("packing message: %w", err)
	}
	return packedOutput(packed, isHex)
}
