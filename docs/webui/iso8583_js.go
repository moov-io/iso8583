//go:build js

package main

import (
	"fmt"
	"syscall/js"

	"github.com/moov-io/iso8583"
)

// jsFunc wraps fn as a JS function taking (specName, specText, input, isHex).
// Errors and panics are returned as strings so they appear in the output box
// and the WASM instance stays usable.
func jsFunc(fn func(specName, specText, input string, isHex bool) (string, error)) js.Func {
	return js.FuncOf(func(_ js.Value, args []js.Value) (result any) {
		defer func() {
			if rec := recover(); rec != nil {
				result = fmt.Sprintf("%v", rec)
			}
		}()
		if len(args) != 4 {
			return fmt.Sprintf("expected 4 arguments, got %d", len(args))
		}
		out, err := fn(args[0].String(), args[1].String(), args[2].String(), args[3].Bool())
		if err != nil {
			return err.Error()
		}
		return out
	})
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

	if ready := js.Global().Get("webuiReady"); ready.Truthy() {
		ready.Invoke()
	}

	<-make(chan bool)
}
