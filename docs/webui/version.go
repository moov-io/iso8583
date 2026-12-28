package main

import (
	"runtime/debug"

	"github.com/moov-io/iso8583"
)

// buildVersion says which library the page runs. A release build names its
// tag and links the release. Another build is a development build: it names
// the version it was given, if any, and the commit that it was built from.
type buildVersion struct {
	// Release is true for a build of a release tag with no uncommitted
	// changes. Only such a build links the release and the files at its tag.
	Release bool   `json:"release"`
	Text    string `json:"text"`
	URL     string `json:"url,omitempty"`
	Title   string `json:"title"`
}

func versionOf(version string, settings []debug.BuildSetting) buildVersion {
	var revision, modified string
	for _, s := range settings {
		switch s.Key {
		case "vcs.revision":
			revision = s.Value
		case "vcs.modified":
			modified = s.Value
		}
	}
	// A tree with changes that are not committed is not the release, even
	// at its tag: git describe gives the tag for both.
	if releaseTag.MatchString(version) && modified != "true" {
		return buildVersion{
			Release: true,
			Text:    version,
			URL:     "https://github.com/moov-io/iso8583/releases/tag/" + version,
			Title:   "The page runs release " + version + " of the library.",
		}
	}
	// A version such as v0.27.0-4-g13b80a0 from git describe already names
	// the commit. Without one, the commit comes from the build information.
	plus := ""
	if modified == "true" {
		plus = "+"
	}
	text := version + plus + " (development build)"
	if version == "" || version == "dev" {
		text = "development build"
		if len(revision) >= 7 {
			text += " " + revision[:7] + plus
		}
	}
	title := "This build is not a release."
	if revision != "" {
		title += " It was built from commit " + revision
		if modified == "true" {
			title += ", with changes that are not committed"
		}
		title += "."
	}
	return buildVersion{Text: text, Title: title}
}

// sourceModified is "true" or "false" when make sets it. The build writes
// its own output to docs/webui/assets, which git tracks, so Go would see a
// modified tree on a clean release checkout. make checks the tree without
// that folder and sets this value, and it replaces vcs.modified.
var sourceModified string

// currentVersion is the version of this build.
func currentVersion() buildVersion {
	var settings []debug.BuildSetting
	if info, ok := debug.ReadBuildInfo(); ok {
		settings = info.Settings
	}
	return versionOf(iso8583.Version, withSourceModified(settings, sourceModified))
}

// withSourceModified gives the settings with vcs.modified set to modified,
// or the settings unchanged when modified is empty.
func withSourceModified(settings []debug.BuildSetting, modified string) []debug.BuildSetting {
	if modified == "" {
		return settings
	}
	out := make([]debug.BuildSetting, 0, len(settings)+1)
	for _, s := range settings {
		if s.Key != "vcs.modified" {
			out = append(out, s)
		}
	}
	return append(out, debug.BuildSetting{Key: "vcs.modified", Value: modified})
}
