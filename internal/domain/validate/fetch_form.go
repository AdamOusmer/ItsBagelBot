// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package validate

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
)

var fetchSlugRuns = regexp.MustCompile(`[^a-z0-9_]+`)

type FetchDefFields struct {
	Name     string
	URL      string
	Kind     string
	Path     []string
	KeyLabel string
}

type FetchDefErrors map[string]string

var fetchErrorOrder = []string{"name", "url", "kind", "path", "key_label"}

func (e FetchDefErrors) First() string {
	for _, field := range fetchErrorOrder {
		if message, ok := e[field]; ok {
			return message
		}
	}
	return ""
}

type (
	fetchName   string
	fetchRawURL string
	fetchPath   []string
)

func (name fetchName) message() string {
	err := FetchDefName(string(name))
	switch {
	case err == nil:
		return ""
	case name == "":
		return "Definition name is required."
	case len(name) > 32:
		return "Definition name must be at most 32 characters."
	case !isFetchNameCharset(string(name)):
		return "Use lower-case letters, digits and underscores only."
	}
	return err.Error()
}

func (raw fetchRawURL) message() string {
	err := FetchURL(string(raw))
	switch {
	case err == nil:
		return ""
	case raw == "":
		return "URL is required."
	case len(raw) > MaxFetchURLLength:
		return fmt.Sprintf("URL must be at most %d characters.", MaxFetchURLLength)
	case parsedAbsoluteHTTPS(string(raw)) == nil:
		return "URL must start with https://"
	case errors.Is(err, ErrFetchURL), errors.Is(err, ErrFetchHost):
		return "URL must point at a public https host."
	}
	return err.Error()
}

func (path fetchPath) message() string {
	if len(path) > maxFetchPathDepth {
		return fmt.Sprintf("Path can be at most %d segments deep.", maxFetchPathDepth)
	}
	for _, segment := range path {
		if !validPathSegment(segment) {
			return fmt.Sprintf("%q cannot be used as a path segment: letters, digits, \"-\" and \"_\" only.", segment)
		}
	}
	return ""
}

func fetchKindPath(f FetchDefFields) (field, message string) {
	switch {
	case f.Kind != "plain" && f.Kind != "json":
		return "kind", "Pick plain or json."
	case f.Kind == "plain" && len(f.Path) > 0:
		return "path", "A plain fetch reads the whole body. Clear the path or switch to json."
	case f.Kind == "json":
		return "path", fetchPath(f.Path).message()
	}
	return "", ""
}

func ValidateFetchDefFields(f FetchDefFields) FetchDefErrors {
	errs := FetchDefErrors{}
	if message := fetchName(f.Name).message(); message != "" {
		errs["name"] = message
	}
	if message := fetchRawURL(f.URL).message(); message != "" {
		errs["url"] = message
	}
	if field, message := fetchKindPath(f); message != "" {
		errs[field] = message
	}
	if len(f.KeyLabel) > MaxKeyLabelLength {
		errs["key_label"] = fmt.Sprintf("Key label must be at most %d characters.", MaxKeyLabelLength)
	}
	return errs
}

func SlugifyName(s string) string {
	folded := strings.Trim(fetchSlugRuns.ReplaceAllString(strings.ToLower(strings.TrimSpace(s)), "_"), "_")
	return strings.Trim(folded[:min(len(folded), 32)], "_")
}

func ParseJSONPath(dotted string) (segments []string, ok bool) {
	if dotted == "" {
		return []string{}, true
	}
	segments = strings.Split(dotted, ".")
	if !slices.ContainsFunc(segments, func(segment string) bool { return !validPathSegment(segment) }) {
		return segments, true
	}
	return nil, false
}

func NormName(s string) string {
	return strings.ToLower(strings.TrimSpace(strings.TrimLeft(strings.TrimSpace(s), "!")))
}
