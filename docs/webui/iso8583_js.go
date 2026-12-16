package main

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
	"syscall/js"

	"github.com/moov-io/iso8583"
	"github.com/moov-io/iso8583/specs"
)

var builtinSpecs = map[string]*iso8583.MessageSpec{
	"87ascii": specs.Spec87ASCII,
	"87hex":   specs.Spec87Hex,
}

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
	return nil, fmt.Errorf("unknown spec %q", name)
}

// decodeInput converts pasted text into raw message bytes, hex-decoding when asked.
func decodeInput(input string, isHex bool) ([]byte, error) {
	if !isHex {
		return []byte(strings.TrimRight(input, "\r\n")), nil
	}
	clean := strings.Join(strings.Fields(input), "")
	return hex.DecodeString(clean)
}

func unpack(args []js.Value) (*iso8583.Message, error) {
	spec, err := loadSpec(args[0].String(), args[1].String())
	if err != nil {
		return nil, fmt.Errorf("loading spec: %w", err)
	}
	raw, err := decodeInput(args[2].String(), args[3].Bool())
	if err != nil {
		return nil, fmt.Errorf("decoding input: %w", err)
	}
	msg := iso8583.NewMessage(spec)
	if err := msg.Unpack(raw); err != nil {
		return nil, fmt.Errorf("unpacking message: %w", err)
	}
	return msg, nil
}

// jsFunc wraps fn as a JS function taking (specName, specText, input, isHex).
// Errors are returned as strings so they appear in the output box.
func jsFunc(fn func(args []js.Value) (string, error)) js.Func {
	return js.FuncOf(func(_ js.Value, args []js.Value) any {
		if len(args) != 4 {
			return fmt.Sprintf("expected 4 arguments, got %d", len(args))
		}
		out, err := fn(args)
		if err != nil {
			return err.Error()
		}
		return out
	})
}

func toJSON(args []js.Value) (string, error) {
	msg, err := unpack(args)
	if err != nil {
		return "", err
	}
	out, err := json.MarshalIndent(msg, "", "  ")
	return string(out), err
}

func toReadable(args []js.Value) (string, error) {
	msg, err := unpack(args)
	if err != nil {
		return "", err
	}
	var buf bytes.Buffer
	err = iso8583.Describe(msg, &buf)
	return buf.String(), err
}

// toPacked packs a JSON message (as produced by toJSON) with the chosen spec.
func toPacked(args []js.Value) (string, error) {
	spec, err := loadSpec(args[0].String(), args[1].String())
	if err != nil {
		return "", fmt.Errorf("loading spec: %w", err)
	}
	msg := iso8583.NewMessage(spec)
	if err := json.Unmarshal([]byte(args[2].String()), msg); err != nil {
		return "", fmt.Errorf("reading JSON message: %w", err)
	}
	packed, err := msg.Pack()
	if err != nil {
		return "", fmt.Errorf("packing message: %w", err)
	}
	if args[3].Bool() {
		return strings.ToUpper(hex.EncodeToString(packed)), nil
	}
	return string(packed), nil
}

func main() {
	js.Global().Set("parseISO", jsFunc(toJSON))
	js.Global().Set("parseReadable", jsFunc(toReadable))
	js.Global().Set("packISO", jsFunc(toPacked))

	version := iso8583.Version
	if version == "" {
		version = "dev"
	}
	versionElement := js.Global().Get("document").Call("querySelector", "#version")
	if versionElement.Truthy() {
		versionElement.Set("innerHTML", "Version: "+version)
	}

	<-make(chan bool)
}
