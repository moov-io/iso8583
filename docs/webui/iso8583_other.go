//go:build !js

package main

// main is a no-op outside the browser so `go build ./...` succeeds.
// The web UI lives in iso8583_js.go and is built with GOOS=js GOARCH=wasm.
func main() {}
