// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package importer_test

import (
	"os"
	"strconv"
	"testing"

	"ItsBagelBot/pkg/codec"
	"ItsBagelBot/pkg/importer"
	"ItsBagelBot/pkg/tmpl"
)

type goldenCase struct {
	Manifest *importer.Manifest `json:"manifest"`
}

type goldenFile string

func goldenCases(t *testing.T, file goldenFile) []goldenCase {
	t.Helper()
	raw, err := os.ReadFile("testdata/" + string(file))
	if err != nil {
		t.Fatal(err)
	}
	var many []goldenCase
	if codec.Unmarshal(raw, &many) == nil {
		return many
	}
	var one goldenCase
	if err := codec.Unmarshal(raw, &one); err != nil {
		t.Fatal(err)
	}
	return []goldenCase{one}
}

func mappedText(m *importer.Manifest) []string {
	if m == nil {
		return nil
	}
	var out []string
	for _, c := range m.Commands {
		out = append(out, c.Responses...)
	}
	for _, tm := range m.Timers {
		out = append(out, tm.Message)
	}
	for _, tr := range m.Triggers {
		out = append(out, tr.Response)
	}
	return out
}

func optionalIndex(raw string) *int {
	if n, err := strconv.Atoi(raw); err == nil {
		return &n
	}
	return nil
}

func rebuildSpan(span tmpl.Token) (string, bool) {
	var fallback *string
	if span.HasFallback {
		fallback = new(span.Fallback)
	}
	if n := optionalIndex(span.Name); n != nil && !span.HasPayload {
		return importer.Positional(*n, fallback)
	}
	if span.HasPayload && isSliceSpan(span) {
		return importer.Slice(optionalIndex(span.Name), optionalIndex(span.Payload), fallback)
	}
	var payload *string
	if span.HasPayload {
		payload = new(span.Payload)
	}
	return importer.Emit(importer.Concept(span.Name), payload)
}

func isSliceSpan(span tmpl.Token) bool {
	return span.Name == "" || optionalIndex(span.Name) != nil
}

func isMintedConcept(span tmpl.Token) bool {
	if optionalIndex(span.Name) != nil || span.Name == "" {
		return true
	}
	bare, _ := importer.Emit(importer.Concept(span.Name), nil)
	return bare != "{}"
}

func TestMappedSpansRoundTripThroughLexer(t *testing.T) {
	files := []goldenFile{
		"moobot-golden.json",
		"se-golden.json",
		"fossabot-golden.json",
		"slcb-golden.json",
		"wizebot-golden.json",
		"nightbot-golden.json",
	}
	for _, file := range files {
		texts := goldenTexts(t, file)
		if len(texts) == 0 {
			t.Errorf("%s: no mapped text", file)
		}
		for _, text := range texts {
			checkSpansRoundTrip(t, file, text)
		}
	}
}

func goldenTexts(t *testing.T, file goldenFile) []string {
	t.Helper()
	var texts []string
	for _, c := range goldenCases(t, file) {
		texts = append(texts, mappedText(c.Manifest)...)
	}
	return texts
}

func checkSpansRoundTrip(t *testing.T, file goldenFile, text string) {
	t.Helper()
	for _, span := range importer.MappedSpans(text) {
		if !isMintedConcept(span) {
			continue
		}
		got, ok := rebuildSpan(span)
		if !ok || got != span.Raw {
			t.Errorf("%s: span %q rebuilt as %q (%v)", file, span.Raw, got, ok)
		}
	}
}
