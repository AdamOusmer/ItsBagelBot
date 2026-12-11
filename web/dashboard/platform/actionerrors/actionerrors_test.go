// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package actionerrors_test

import (
	"path/filepath"
	"testing"

	"ItsBagelBot/internal/domain/validate"

	"ItsBagelBot/web/dashboard/kit"
	"ItsBagelBot/web/dashboard/platform/actionerrors"
)

func TestTranslateBodyTranslatesNamedStringMaps(t *testing.T) {
	cat, err := kit.LoadCatalog(filepath.Join("..", "..", "..", "..", "locales"))
	if err != nil {
		t.Fatalf("load catalog: %v", err)
	}
	errs := validate.FetchDefErrors{
		"name": "Definition name is required.",
		"url":  "URL must start with https://",
	}
	got := actionerrors.TranslateBody(cat, "fr", map[string]any{
		"ok":     false,
		"error":  errs.First(),
		"errors": errs,
	})
	translated, ok := got["errors"].(map[string]string)
	if !ok {
		t.Fatalf("errors type = %T, want map[string]string", got["errors"])
	}
	for field, english := range errs {
		if translated[field] == "" || translated[field] == english {
			t.Fatalf("field %s was not translated: got %q (english %q)", field, translated[field], english)
		}
	}
}
