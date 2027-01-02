// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package importer_test

import (
	"strings"
	"testing"

	"ItsBagelBot/pkg/importer"
)

func TestIsSource(t *testing.T) {
	cases := []struct {
		in   string
		want bool
	}{
		{"streamelements", true},
		{"fossabot", true},
		{"moobot", true},
		{"nightbot", true},
		{"streamlabs_desktop", true},
		{"wizebot", true},
		{"", false},
		{"hasOwnProperty", false},
		{"Moobot", false},
	}
	for _, c := range cases {
		if got := importer.IsSource(c.in); got != c.want {
			t.Errorf("IsSource(%q) = %v, want %v", c.in, got, c.want)
		}
	}
}

func TestStrategiesCoverEverySource(t *testing.T) {
	if len(importer.Strategies()) != len(importer.Sources()) {
		t.Fatalf("%d strategies for %d sources", len(importer.Strategies()), len(importer.Sources()))
	}
	for i, s := range importer.Strategies() {
		if !strategyOK(s, importer.Sources()[i]) {
			t.Errorf("strategy %d = %+v", i, s)
		}
	}
}

func strategyOK(s importer.Strategy, id importer.Source) bool {
	if s.ID != id {
		return false
	}
	return s.Available && s.Label != ""
}

func TestAcceptInput(t *testing.T) {
	jwt := "aaa.bbb.ccc"
	cases := []struct {
		name string
		src  importer.Source
		in   importer.SourceInput
		want string
	}{
		{"se empty", importer.SourceStreamElements, importer.SourceInput{}, "Paste your StreamElements JWT first."},
		{"se jwt", importer.SourceStreamElements, importer.SourceInput{Credential: jwt}, ""},
		{"se bad shape", importer.SourceStreamElements, importer.SourceInput{Credential: "no spaces allowed"}, "That does not look like a StreamElements JWT. Copy the whole token: three segments separated by dots, no spaces."},
		{"se overlong", importer.SourceStreamElements, importer.SourceInput{Credential: strings.Repeat("a", 4097) + ".b.c"}, "That does not look like a StreamElements JWT. Copy the whole token: three segments separated by dots, no spaces."},
		{"se pre-manifest only", importer.SourceStreamElements, importer.SourceInput{PreManifest: &importer.Manifest{}}, ""},
		{"moobot empty", importer.SourceMoobot, importer.SourceInput{}, "Choose a file to upload."},
		{"moobot file", importer.SourceMoobot, importer.SourceInput{FileB64: "e30="}, ""},
		{"slcb empty", importer.SourceStreamlabs, importer.SourceInput{}, "Choose a file to upload."},
		{"nightbot always", importer.SourceNightbot, importer.SourceInput{}, ""},
		{"fossabot empty", importer.SourceFossabot, importer.SourceInput{Credential: "  "}, "Enter your Fossabot channel name first."},
		{"fossabot handle", importer.SourceFossabot, importer.SourceInput{Credential: " my.channel_1 "}, ""},
		{"fossabot bad", importer.SourceFossabot, importer.SourceInput{Credential: "no spaces"}, "That does not look like a Fossabot channel name."},
		{"fossabot too long", importer.SourceFossabot, importer.SourceInput{Credential: strings.Repeat("a", 65)}, "That does not look like a Fossabot channel name."},
		{"wizebot empty", importer.SourceWizebot, importer.SourceInput{}, "Enter your Wizebot channel name first."},
		{"wizebot handle", importer.SourceWizebot, importer.SourceInput{Credential: " my-channel "}, ""},
		{"wizebot bad start", importer.SourceWizebot, importer.SourceInput{Credential: "-bad"}, "That does not look like a Wizebot channel name."},
		{"wizebot pre-manifest empty handle", importer.SourceWizebot, importer.SourceInput{PreManifest: &importer.Manifest{}}, "That does not look like a Wizebot channel name."},
	}
	for _, c := range cases {
		got := importer.AcceptInput(c.src, c.in)
		switch {
		case c.want == "" && got != nil:
			t.Errorf("%s: unexpected refusal %+v", c.name, got)
		case c.want != "" && (got == nil || got.Status != 400 || got.Error != c.want):
			t.Errorf("%s: got %+v, want 400 %q", c.name, got, c.want)
		}
	}
}
