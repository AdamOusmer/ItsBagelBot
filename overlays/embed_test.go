// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package overlays

import (
	"io/fs"
	"regexp"
	"slices"
	"strings"
	"testing"

	overlaysrpc "ItsBagelBot/internal/domain/rpc/overlays"
)

var (
	moduleRef = regexp.MustCompile(`(?:href|src)="/powered/((?:base|kinds)/[^"?]+)\?v=[0-9a-f]+"`)
	styleCall = regexp.MustCompile(`registerStyle\('([a-z]+)'`)
)

func shellModules(t *testing.T) []string {
	t.Helper()
	var refs []string
	for _, match := range moduleRef.FindAllStringSubmatch(string(Page()), -1) {
		refs = append(refs, match[1])
	}
	return refs
}

func embeddedModules(t *testing.T) []string {
	t.Helper()
	var names []string
	for _, root := range []string{"base", "kinds"} {
		err := fs.WalkDir(files, root, func(name string, entry fs.DirEntry, err error) error {
			if err == nil && !entry.IsDir() {
				names = append(names, name)
			}
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	return names
}

func TestShellLinksEveryModuleOnce(t *testing.T) {
	linked := slices.Sorted(slices.Values(shellModules(t)))
	if want := slices.Sorted(slices.Values(embeddedModules(t))); !slices.Equal(linked, want) {
		t.Fatalf("shell links %v, package holds %v", linked, want)
	}
}

func registeredIDs(calls [][]string) []string {
	ids := make([]string, 0, len(calls))
	for _, call := range calls {
		ids = append(ids, call[1])
	}
	return ids
}

func registeredStyles(t *testing.T, script *regexp.Regexp) []string {
	t.Helper()
	var registered []string
	for _, ref := range shellModules(t) {
		match := script.FindStringSubmatch(ref)
		if match == nil {
			continue
		}
		asset, _ := File(ref)
		calls := styleCall.FindAllStringSubmatch(string(asset.Body), -1)
		if !slices.Equal(registeredIDs(calls), []string{match[1]}) {
			t.Fatalf("%s registers %v, want exactly %q", ref, calls, match[1])
		}
		registered = append(registered, match[1])
	}
	return registered
}

func styleNames[S ~string](styles []S) []string {
	names := make([]string, len(styles))
	for i, style := range styles {
		names[i] = string(style)
	}
	return names
}

func TestStyleRegistriesMatchTheStyleContracts(t *testing.T) {
	for kind, contract := range map[string][]string{
		"songs":   styleNames(overlaysrpc.SongStyles()),
		"powered": styleNames(overlaysrpc.PoweredStyles()),
	} {
		script := regexp.MustCompile(`^kinds/` + kind + `/styles/([a-z]+)\.js$`)
		if registered := registeredStyles(t, script); !slices.Equal(registered, contract) {
			t.Fatalf("%s style scripts register %v, contract lists %v", kind, registered, contract)
		}
	}
}

func TestFileServesOnlyModulesAndAssets(t *testing.T) {
	for name, want := range map[string]bool{
		"base/page.js":                  true,
		"kinds/songs/styles/halo.css":   true,
		"assets/spotify-logo-white.svg": true,
		"assets/premium-256.gif":        true,
		"assets/standard-512.gif":       false,
		"kinds/powered/styles/ink.js":   true,
		"shell.html":                    false,
		"embed.go":                      false,
		"../go.mod":                     false,
		"kinds/songs/styles/missing.js": false,
		"kinds/songs/styles":            false,
	} {
		if _, ok := File(name); ok != want {
			t.Errorf("File(%q) served = %v, want %v", name, ok, want)
		}
	}
	if strings.Contains(string(Page()), "__OVERLAY_") {
		t.Fatal("page keeps an unfilled placeholder")
	}
}
