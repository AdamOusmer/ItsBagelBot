// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package streamelements

import (
	"regexp"
	"strconv"
	"strings"

	"ItsBagelBot/pkg/importer"
)

var httpURLRe = regexp.MustCompile(`(?i)^https?://`)

type fetchSlots struct {
	state    *parseState
	baseSlug string
	byArgs   map[string]string
	slots    int
}

type fetchRequest struct {
	url      string
	jsonPath []string
}

func (s *parseState) fetchSlotsFor(d *commandDraft) *fetchSlots {
	return &fetchSlots{state: s, baseSlug: importer.FetchDefSlug(importer.FetchSlugSE, d.name), byArgs: map[string]string{}}
}

func (r fetchRequest) argsKey() string {
	if len(r.jsonPath) == 0 {
		return r.url
	}
	return r.url + " " + strings.Join(r.jsonPath, ".")
}

func (f *fetchSlots) acquire(req fetchRequest) (string, bool) {
	if existing, known := f.byArgs[req.argsKey()]; known {
		return existing, true
	}
	key := f.baseSlug
	if f.slots > 0 {
		key = f.baseSlug + "_" + strconv.Itoa(f.slots+1)
	}
	def := importer.ManifestFetch{Name: key, URL: req.url, JSONPath: req.jsonPath, Source: importer.SourceStreamElements}
	if !f.state.fetchDefs.Register(def, &f.state.diags) {
		return "", false
	}
	f.slots++
	f.byArgs[req.argsKey()] = key
	return key, true
}

func parseUrlfetchArgs(body string) (fetchRequest, bool) {
	words := importer.FieldsJS(body)
	if len(words) == 0 {
		return fetchRequest{}, false
	}
	url := words[0]
	if !httpURLRe.MatchString(url) || len(url) > importer.MaxFetchURLBytes {
		return fetchRequest{}, false
	}
	return fetchRequest{url: url, jsonPath: jsonSegments(words[1:])}, true
}

func jsonSegments(words []string) []string {
	var segments []string
	for _, part := range strings.Split(strings.Join(words, "."), ".") {
		if w := importer.TrimJS(part); w != "" {
			segments = append(segments, w)
		}
	}
	return segments
}
