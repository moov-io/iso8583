package main

import (
	"runtime/debug"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestVersionOf(t *testing.T) {
	vcs := []debug.BuildSetting{{Key: "vcs.revision", Value: "13b80a0c7e5d"}, {Key: "vcs.modified", Value: "false"}}

	v := versionOf("v0.27.0", vcs)
	require.Equal(t, "v0.27.0", v.Text)
	require.Equal(t, "https://github.com/moov-io/iso8583/releases/tag/v0.27.0", v.URL)

	v = versionOf("", vcs)
	require.Equal(t, "development build 13b80a0", v.Text)
	require.Empty(t, v.URL)
	require.Contains(t, v.Title, "13b80a0c7e5d")

	v = versionOf("v0.27.0-4-g13b80a0", []debug.BuildSetting{{Key: "vcs.revision", Value: "13b80a0c7e5d"}, {Key: "vcs.modified", Value: "true"}})
	require.Equal(t, "v0.27.0-4-g13b80a0+ (development build)", v.Text)
	require.Contains(t, v.Title, "not committed")

	v = versionOf("v0.27.0", []debug.BuildSetting{{Key: "vcs.revision", Value: "13b80a0c7e5d"}, {Key: "vcs.modified", Value: "true"}})
	require.Equal(t, "v0.27.0+ (development build)", v.Text)
	require.Empty(t, v.URL)

	v = versionOf("dev", nil)
	require.Equal(t, "development build", v.Text)
}
