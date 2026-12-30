package examples_test

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/moov-io/iso8583"
	"github.com/moov-io/iso8583/specs"
	"github.com/stretchr/testify/require"
)

func readReadme(t *testing.T) string {
	t.Helper()

	raw, err := os.ReadFile(filepath.Join("..", "README.md"))
	require.NoError(t, err)
	// a Windows checkout can have CRLF line endings
	return strings.ReplaceAll(string(raw), "\r\n", "\n")
}

// TestReadmeInspectingFieldsSample makes sure that the sample output in the
// "Inspecting Message Fields" section of the README is the real output of
// iso8583.Describe.
func TestReadmeInspectingFieldsSample(t *testing.T) {
	message := iso8583.NewMessage(specs.Spec87ASCII)
	message.MTI("0100")
	for id, value := range map[int]string{
		2:  "4242424242424242",
		3:  "123456",
		4:  "100",
		20: "840",
		35: "4000340000000506=2512111123400001230",
		36: "011234567890123445=724724000000000000030000000020200099010=000000000000000000000==1=100000000000000000",
		45: "B4815881002861896^YATES/EUGENE L^^^356858      00998000000",
		55: "9F2608C3E1D6A5B4A3F2E19F2701809F10120110A0000F040000000000000000000000FF",
	} {
		require.NoError(t, message.Field(id, value))
	}
	_, err := message.Pack() // to generate the bitmap
	require.NoError(t, err)

	var out bytes.Buffer
	require.NoError(t, iso8583.Describe(message, &out))

	require.Contains(t, readReadme(t), "```\n"+out.String()+"```\n", "the README sample does not match the output of Describe")
}

// TestReadmeJSONSample makes sure that the sample JSON in the "JSON Encoding
// and Decoding" section of the README is the real output of json.Marshal.
func TestReadmeJSONSample(t *testing.T) {
	message := iso8583.NewMessage(iso8583.Spec87)
	message.MTI("0100")
	require.NoError(t, message.Field(2, "4242424242424242"))
	require.NoError(t, message.Field(3, "123456"))
	require.NoError(t, message.Field(4, "100"))

	got, err := json.MarshalIndent(message, "", "   ")
	require.NoError(t, err)

	readme := readReadme(t)
	start := strings.Index(readme, "```json\n")
	require.NotEqual(t, -1, start)
	sample := readme[start+len("```json\n"):]
	sample = sample[:strings.Index(sample, "```")]

	require.JSONEq(t, sample, string(got))
}
