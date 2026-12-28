package main

import (
	"embed"
	"encoding/json"
	"strings"

	"github.com/moov-io/iso8583/specs"
)

// specFileCopies are copies of the spec documents in examples/specs. A copy
// is needed because embed cannot read files outside this directory.
// TestSpecFileCopies checks that each copy is the same as its original.
//
//go:embed specfiles/*
var specFileCopies embed.FS

// specFile is a spec document of this repository that the spec list offers
// next to the specs that are defined in Go.
type specFile struct {
	Name string // the spec list entry
	Path string // the file in this repository
}

var specFiles = []specFile{
	{Name: "87ascii.json", Path: "examples/specs/spec87ascii.json"},
	{Name: "87ascii.yaml", Path: "examples/specs/spec87ascii.yaml"},
}

// specFileText holds the text of each spec document, so the editor can start
// from the file as it is written.
var specFileText = map[string]string{}

// The spec documents are imported once and then work as the other entries in
// the spec list. A document that does not import is left out of the list,
// and TestSpecFiles fails.
func init() {
	for _, f := range specFiles {
		b, err := specFileCopies.ReadFile("specfiles/" + f.Path[strings.LastIndex(f.Path, "/")+1:])
		if err != nil {
			continue
		}
		importer := specs.ImportYAML
		if json.Valid(b) {
			importer = specs.ImportJSON
		}
		spec, err := importer(b)
		if err != nil {
			continue
		}
		builtinSpecs[f.Name] = spec
		builtinFiles[f.Name] = f.Path
		specFileText[f.Name] = string(b)
	}
}
