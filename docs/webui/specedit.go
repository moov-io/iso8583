package main

import (
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/moov-io/iso8583"
	"github.com/moov-io/iso8583/specs"
)

// exportSpec returns a built-in spec as YAML, so it can be copied into the
// spec box and edited there. The edit lives in the box only. A spec document
// is returned as its file is written.
func exportSpec(specName, _, _ string, _ bool) (string, error) {
	if text, ok := specFileText[specName]; ok {
		return text, nil
	}
	spec, ok := builtinSpecs[specName]
	if !ok {
		return "", fmt.Errorf("unknown spec %q", specName)
	}
	out, err := specs.ExportYAML(spec)
	if err != nil {
		return "", fmt.Errorf("exporting spec: %w", err)
	}
	return string(out), nil
}

// specCheck is what the editor shows about the spec being edited.
type specCheck struct {
	OK     bool   `json:"ok"`
	Name   string `json:"name,omitempty"`
	Fields int    `json:"fields,omitempty"`
	Error  string `json:"error,omitempty"`
}

// checkSpec reads the spec in the editor as the library would, and returns
// a specCheck as JSON. It never returns an error, so the page can tell a
// result from a message.
func checkSpec(_, specText, _ string, _ bool) (string, error) {
	out, err := json.Marshal(readSpecCheck(specText))
	return string(out), err
}

// readSpecCheck reads the spec text. The library can panic on a spec that it
// cannot build, for example a field that is null: that is a result of the
// check, not a crash.
func readSpecCheck(specText string) (check specCheck) {
	defer func() {
		if rec := recover(); rec != nil {
			check = specCheck{Error: fmt.Sprintf("the library cannot build this spec: %v", rec)}
		}
	}()
	switch spec, err := loadSpec(customSpecName, specText); {
	case strings.TrimSpace(specText) == "":
		check.Error = "The spec is empty."
	case err != nil:
		check.Error = err.Error()
	default:
		if err := spec.Validate(); err != nil {
			check.Error = err.Error()
		} else {
			check = specCheck{OK: true, Name: spec.Name, Fields: len(spec.Fields)}
		}
	}
	return check
}

// diffSpec compares the spec in the box with the selected built-in spec. Both
// are exported by the library first, so the result shows what the library
// reads differently, not how the text is formatted.
func diffSpec(specName, specText, _ string, _ bool) (string, error) {
	base, ok := builtinSpecs[specName]
	if !ok {
		return "", fmt.Errorf("unknown spec %q", specName)
	}
	if strings.TrimSpace(specText) == "" {
		return "", fmt.Errorf("the spec box is empty")
	}
	edited, err := loadSpec(specName, specText)
	if err != nil {
		return "", fmt.Errorf("reading the spec box: %w", err)
	}
	lines, err := specChanges(base, edited)
	if err != nil {
		return "", err
	}
	if len(lines) == 0 {
		return "No changes.", nil
	}
	return strings.Join(lines, "\n"), nil
}

// specChanges lists the differences between two specs, one line each:
// fields added or removed, and each value that changed.
func specChanges(base, edited *iso8583.MessageSpec) ([]string, error) {
	a, err := exportedTree(base)
	if err != nil {
		return nil, err
	}
	b, err := exportedTree(edited)
	if err != nil {
		return nil, err
	}

	var lines []string
	if a["name"] != b["name"] {
		lines = append(lines, fmt.Sprintf("name: %s -> %s", valueText(a["name"]), valueText(b["name"])))
	}
	af, _ := a["fields"].(map[string]any)
	bf, _ := b["fields"].(map[string]any)
	for _, id := range unionKeys(af, bf) {
		av, inA := af[id]
		bv, inB := bf[id]
		switch {
		case !inA:
			lines = append(lines, fmt.Sprintf("field %s: added", id))
		case !inB:
			lines = append(lines, fmt.Sprintf("field %s: removed", id))
		default:
			lines = append(lines, valueChanges(id, nil, av, bv)...)
		}
	}
	return lines, nil
}

// exportedTree is the spec as the library exports it, read back as plain values.
func exportedTree(spec *iso8583.MessageSpec) (map[string]any, error) {
	raw, err := specs.ExportJSON(spec)
	if err != nil {
		return nil, fmt.Errorf("exporting spec: %w", err)
	}
	var tree map[string]any
	if err := json.Unmarshal(raw, &tree); err != nil {
		return nil, fmt.Errorf("reading exported spec: %w", err)
	}
	return tree, nil
}

// valueChanges compares two values of a field and lists each leaf that
// differs. A leaf is named as "field 55 subfields.9F02.length".
func valueChanges(field string, path []string, a, b any) []string {
	name := "field " + field
	if len(path) > 0 {
		name += " " + strings.Join(path, ".")
	}
	am, aIsMap := a.(map[string]any)
	bm, bIsMap := b.(map[string]any)
	if aIsMap && bIsMap {
		var lines []string
		for _, k := range unionKeys(am, bm) {
			av, inA := am[k]
			bv, inB := bm[k]
			sub := append(append([]string{}, path...), k)
			subName := "field " + field + " " + strings.Join(sub, ".")
			switch {
			case !inA:
				lines = append(lines, fmt.Sprintf("%s: added %s", subName, valueText(bv)))
			case !inB:
				lines = append(lines, fmt.Sprintf("%s: removed (was %s)", subName, valueText(av)))
			default:
				lines = append(lines, valueChanges(field, sub, av, bv)...)
			}
		}
		return lines
	}
	if valueText(a) == valueText(b) {
		return nil
	}
	return []string{fmt.Sprintf("%s: %s -> %s", name, valueText(a), valueText(b))}
}

func valueText(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		return fmt.Sprintf("%v", v)
	}
	return string(b)
}

// unionKeys returns the keys of both maps, numbers in numeric order first.
func unionKeys(a, b map[string]any) []string {
	seen := map[string]bool{}
	var keys []string
	for _, m := range []map[string]any{a, b} {
		for k := range m {
			if !seen[k] {
				seen[k] = true
				keys = append(keys, k)
			}
		}
	}
	sort.Slice(keys, func(i, j int) bool {
		ni, ei := strconv.Atoi(keys[i])
		nj, ej := strconv.Atoi(keys[j])
		switch {
		case ei == nil && ej == nil:
			return ni < nj
		case ei == nil:
			return true
		case ej == nil:
			return false
		}
		return keys[i] < keys[j]
	})
	return keys
}
