// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package kit_test

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"ItsBagelBot/pkg/catalog"
	"ItsBagelBot/web/dashboard/kit"
)

func TestDetectLocale(t *testing.T) {
	cases := []struct {
		name, cookie, accept string
		want                 kit.Locale
	}{
		{"cookie wins", "fr", "de", "fr"},
		{"bad cookie falls to header", "xx", "de-DE,de;q=0.9", "de"},
		{"quality order", "", "en;q=0.5,es;q=0.9", "es"},
		{"regional tag maps to base", "", "pt-PT", "pt-br"},
		{"explicit regional tag", "", "pt-BR", "pt-br"},
		{"q=0 is refused", "", "fr;q=0,ru", "ru"},
		{"nothing matches", "", "ja", "en"},
		{"empty", "", "", "en"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := kit.DetectLocale(c.cookie, c.accept); got != c.want {
				t.Fatalf("DetectLocale(%q, %q) = %q, want %q", c.cookie, c.accept, got, c.want)
			}
		})
	}
}

func TestSafeReturnPath(t *testing.T) {
	cases := []struct{ in, want string }{
		{"/commands", "/commands"},
		{"/modules?x=1#cat", "/modules?x=1#cat"},
		{"//evil.com", ""},
		{"https://evil.com", ""},
		{"/\\evil.com", ""},
		{"/a b", ""},
		{"commands", ""},
		{"", ""},
		{"/ok\n", ""},
	}
	for _, c := range cases {
		if got := kit.SafeReturnPath(c.in); got != c.want {
			t.Errorf("SafeReturnPath(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestDelegatePaths(t *testing.T) {
	cases := []struct {
		name     string
		sections []string
		path     string
		want     bool
	}{
		{"granted section", []string{"commands"}, "/commands", true},
		{"nested under granted", []string{"commands"}, "/commands/edit", true},
		{"ungranted section", []string{"commands"}, "/billing", false},
		{"module page needs a delegate section", []string{"commands"}, "/modules/govee", false},
		{"module page with the section", []string{"modules"}, "/modules/govee", true},
		{"module href follows its delegate sections", []string{"commands"}, "/quotes", true},
		{"no sections", nil, "/commands", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			allowed := kit.DelegateAllowedPaths(c.sections)
			if got := kit.PathnameAllowed(c.path, allowed, c.sections); got != c.want {
				t.Fatalf("PathnameAllowed(%q, %v) = %v, want %v (allowed %v)", c.path, c.sections, got, c.want, allowed)
			}
		})
	}
}

func TestNeedsTerms(t *testing.T) {
	cases := []struct {
		version   string
		onboarded bool
		want      bool
	}{
		{"", false, true},
		{"", true, false},
		{"2026-10", true, false},
		{kit.TermsVersion, false, false},
		{"2027-01", false, false},
	}
	for _, c := range cases {
		if got := kit.NeedsTerms(c.version, c.onboarded); got != c.want {
			t.Errorf("NeedsTerms(%q, %v) = %v, want %v", c.version, c.onboarded, got, c.want)
		}
	}
}

func TestTwitchScopeGap(t *testing.T) {
	all := kit.TwitchScopes(nil)
	cases := []struct {
		name    string
		granted []string
		want    bool
	}{
		{"unknown grant is not a gap", nil, false},
		{"full grant", all, false},
		{"missing scope", all[:len(all)-1], true},
		{"openid is not counted", slices.DeleteFunc(slices.Clone(all), func(s string) bool { return s == "openid" }), false},
	}
	for _, c := range cases {
		if got := kit.TwitchScopeGap(nil, c.granted); got != c.want {
			t.Errorf("%s: gap = %v, want %v", c.name, got, c.want)
		}
	}
	if got := kit.TwitchScopes([]string{"a", "b"}); !slices.Equal(got, []string{"a", "b"}) {
		t.Errorf("override ignored: %v", got)
	}
}

func TestModuleSectionLinksPointAtTheCategoryAnchors(t *testing.T) {
	links := kit.ModuleSectionLinks(func(key string) string { return key })
	order := catalog.CategoryOrder()
	if len(links) != len(order) {
		t.Fatalf("got %d links for %d categories", len(links), len(order))
	}
	for i, name := range order {
		if want := "/modules#cat-" + strings.ToLower(name); links[i].Href != want {
			t.Errorf("link %d href %q, want %q", i, links[i].Href, want)
		}
	}
}

func TestCatalogFallsBackToEnglish(t *testing.T) {
	dir := t.TempDir()
	write := func(locale, name, body string) {
		path := filepath.Join(dir, locale, "console", name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("en", "lang.json", `{"name":"English","hello":"Hi {who}"}`)
	write("fr", "lang.json", `{"name":"Francais"}`)
	write("en", "nav/index.json", `{"overview":"Overview"}`)

	catalog, err := kit.LoadCatalog(dir)
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		locale    kit.Locale
		key, want string
	}{
		{"fr", "lang.name", "Francais"},
		{"fr", "lang.hello", "Hi Bob"},
		{"fr", "nav.overview", "Overview"},
		{"de", "lang.name", "English"},
		{"en", "missing.key", "missing.key"},
	}
	for _, c := range cases {
		if got := catalog.Translate(c.locale, c.key, map[string]string{"who": "Bob"}); got != c.want {
			t.Errorf("Translate(%s, %s) = %q, want %q", c.locale, c.key, got, c.want)
		}
	}
}
