// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package kit_test

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"ItsBagelBot/web/dashboard/kit"
)

func layoutCatalog(t *testing.T) *kit.Catalog {
	t.Helper()
	dir := t.TempDir()
	for locale, body := range map[string]string{
		"en": `{"test":{"empty":"fallback","nested":"English"},"lang.name":"English","nav.overview":"Overview","nav.beta":"Beta","modules.catModeration":"Moderation"}`,
		"fr": `{"test.empty":"","lang.name":"Français","nav.overview":"Vue d'ensemble","modules.catModeration":"Modération"}`,
	} {
		path := filepath.Join(dir, locale, "console")
		if err := os.MkdirAll(path, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(path, "index.json"), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	catalog, err := kit.LoadCatalog(dir)
	if err != nil {
		t.Fatal(err)
	}

	return catalog
}

func TestCatalogTranslationFallback(t *testing.T) {
	catalog := layoutCatalog(t)
	if got := catalog.Translate("fr", "test.empty", nil); got != "" {
		t.Fatalf("explicit empty translation = %q", got)
	}
	if got := catalog.Translate("fr", "test.nested", nil); got != "English" {
		t.Fatalf("nested fallback = %q", got)
	}

}

func TestCatalogLayoutPropsAreLocalizedAndIsolated(t *testing.T) {
	catalog := layoutCatalog(t)
	catalog.NavLabels("fr")["nav.overview"] = "changed"
	clear(catalog.ModuleNav("fr"))
	catalog.LocaleNames()["fr"] = "changed"

	for _, tc := range []struct {
		locale   kit.Locale
		overview string
		module   string
	}{
		{"en", "Overview", "Moderation"},
		{"fr", "Vue d'ensemble", "Modération"},
		{"unknown", "Overview", "Moderation"},
	} {
		labels := catalog.NavLabels(tc.locale)
		if labels["nav.overview"] != tc.overview || labels["nav.beta"] != "Beta" {
			t.Errorf("NavLabels(%q) = %v", tc.locale, labels)
		}
		links := catalog.ModuleNav(tc.locale)
		if !slices.ContainsFunc(links, func(link kit.NavChild) bool {
			return link.Href == "/modules#cat-moderation" && link.Label == tc.module
		}) {
			t.Errorf("ModuleNav(%q) is missing the localized moderation link: %v", tc.locale, links)
		}
	}
	if got := catalog.LocaleNames()["fr"]; got != "Français" {
		t.Errorf("French locale name = %q", got)
	}
}
