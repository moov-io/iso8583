package main

import (
	"embed"
	"encoding/json"
	"fmt"
)

// sampleFiles are copies of messages from test/testdata. A copy is needed
// because embed cannot read files outside this directory, and an embedded
// file works offline and matches the wasm. TestSampleCopies checks that each
// copy is the same as its original, and "go generate ./docs/webui" refreshes
// the copies.
//
//go:generate go run copyfiles.go
//go:embed samples/*.dat
var sampleFiles embed.FS

// sample is a message from test/testdata and the built-in spec that reads it.
type sample struct {
	File string `json:"file"`
	Spec string `json:"spec"`
}

// samples lists the files in test/testdata that a built-in spec reads as a
// message. The other files there were written for older test specs.
var samples = []sample{
	{File: "financial_transaction_message.dat", Spec: "87"},
	{File: "financial_transaction_message_response.dat", Spec: "87"},
	{File: "iso_reversal_message.dat", Spec: "87"},
	{File: "iso_reversal_message_advice.dat", Spec: "87"},
	{File: "iso_reversal_message_advice_missing_field.dat", Spec: "87"},
	{File: "iso_reversal_message_advice_unexpected_field.dat", Spec: "87"},
	{File: "iso_reversal_message_error_date.dat", Spec: "87"},
	{File: "iso_reversal_message_response.dat", Spec: "87"},
	{File: "iso_reversal_repeat_message.dat", Spec: "87"},
	{File: "iso_reversal_repeat_message_response.dat", Spec: "87"},
	{File: "network_management_message.dat", Spec: "87"},
}

// sampleList is the JSON the page reads to fill the sample list.
func sampleList() (string, error) {
	b, err := json.Marshal(struct {
		FileURL string   `json:"fileURL"`
		Samples []sample `json:"samples"`
	}{repoFileURL() + "test/testdata/", samples})
	return string(b), err
}

// sampleText returns the message of a listed sample.
func sampleText(file, _, _ string, _ bool) (string, error) {
	for _, s := range samples {
		if s.File == file {
			b, err := sampleFiles.ReadFile("samples/" + file)
			if err != nil {
				return "", fmt.Errorf("reading sample %s: %w", file, err)
			}
			return string(b), nil
		}
	}
	return "", fmt.Errorf("unknown sample %q", file)
}
