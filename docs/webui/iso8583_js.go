//go:build js

package main

import (
	"fmt"
	"runtime/debug"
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

// jsResult wraps fn for the functions that the spec and message views call.
// It returns {ok: true, value} or {ok: false, error}, so the page can never
// take an error message for a result.
func jsResult(fn func(specName, specText, input string, isHex bool) (string, error)) js.Func {
	return js.FuncOf(func(_ js.Value, args []js.Value) (result any) {
		fail := func(msg string) any {
			return map[string]any{"ok": false, "error": msg}
		}
		defer func() {
			if rec := recover(); rec != nil {
				result = fail(fmt.Sprintf("%v", rec))
			}
		}()
		if len(args) != 4 {
			return fail(fmt.Sprintf("expected 4 arguments, got %d", len(args)))
		}
		out, err := fn(args[0].String(), args[1].String(), args[2].String(), args[3].Bool())
		if err != nil {
			return fail(err.Error())
		}
		return map[string]any{"ok": true, "value": out}
	})
}

// currentVersion is the version of this build.
func currentVersion() buildVersion {
	var settings []debug.BuildSetting
	if info, ok := debug.ReadBuildInfo(); ok {
		settings = info.Settings
	}
	return versionOf(iso8583.Version, settings)
}

func main() {
	js.Global().Set("parseISO", jsFunc(toJSON))
	js.Global().Set("parseReadable", jsFunc(toReadable))
	js.Global().Set("packISO", jsFunc(toPacked))
	js.Global().Set("describeSpec", jsResult(toSpecView))
	js.Global().Set("exportSpec", jsResult(exportSpec))
	js.Global().Set("diffSpec", jsResult(diffSpec))
	js.Global().Set("checkSpec", jsResult(checkSpec))
	js.Global().Set("sampleText", jsResult(sampleText))
	js.Global().Set("listSamples", jsResult(func(_, _, _ string, _ bool) (string, error) {
		return sampleList()
	}))

	// The page shows the version with a link to the release; a page without
	// showVersion gets the text only.
	version := currentVersion()
	if show := js.Global().Get("showVersion"); show.Truthy() {
		show.Invoke(version.Text, version.URL, version.Title)
	} else if el := js.Global().Get("document").Call("querySelector", "#version"); el.Truthy() {
		el.Set("textContent", "Version: "+version.Text)
	}

	if ready := js.Global().Get("webuiReady"); ready.Truthy() {
		ready.Invoke()
	}

	<-make(chan bool)
}
