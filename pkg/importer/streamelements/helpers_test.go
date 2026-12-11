// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package streamelements

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"ItsBagelBot/pkg/codec"
	"ItsBagelBot/pkg/importer"
)

type check struct {
	name string
	got  any
	want any
}

func runChecks(t *testing.T, checks []check) {
	t.Helper()
	for _, c := range checks {
		t.Run(c.name, func(t *testing.T) {
			if !reflect.DeepEqual(c.got, c.want) {
				t.Fatalf("got %#v, want %#v", c.got, c.want)
			}
		})
	}
}

func readTestdata(t *testing.T, name string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "testdata", name))
	if err != nil {
		t.Fatalf("read testdata %s: %v", name, err)
	}
	return data
}

func parseDoc(t *testing.T, raw string) importer.ParseResult {
	t.Helper()
	res, err := Parse([]byte(raw))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	return res
}

func toJSON(t *testing.T, v any) string {
	t.Helper()
	b, err := codec.Marshal(v)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	return string(b)
}

func hasDiag(diags []importer.Diagnostic, code, fragment string) bool {
	for _, d := range diags {
		if d.Code == code && strings.Contains(d.Message, fragment) {
			return true
		}
	}
	return false
}

func diagsWithCode(diags []importer.Diagnostic, code string) []importer.Diagnostic {
	var out []importer.Diagnostic
	for _, d := range diags {
		if d.Code == code {
			out = append(out, d)
		}
	}
	return out
}

func commandsDoc(t *testing.T, commands ...map[string]any) string {
	t.Helper()
	list := make([]any, len(commands))
	for i, c := range commands {
		list[i] = c
	}
	return toJSON(t, map[string]any{"commands": list, "timers": []any{}})
}
