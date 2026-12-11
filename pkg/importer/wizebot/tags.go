// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package wizebot

import (
	"regexp"
	"slices"
	"strconv"
	"strings"

	"ItsBagelBot/pkg/importer"
)

var (
	argTag       = regexp.MustCompile(`^[0-9]+$`)
	argsRangeTag = regexp.MustCompile(`^([0-9]+)-$`)
	tagPattern   = regexp.MustCompile(`\$([A-Za-z_]*)\(([^()]*)\)`)
	boldPattern  = regexp.MustCompile(`(?i)\[/?b\]`)
)

var simpleConcepts = map[string]importer.Concept{
	"nick":           "user",
	"display_name":   "user",
	"channel_name":   "channel",
	"message_clear":  "args",
	"uptime":         "uptime",
	"current_game":   "game",
	"current_status": "title",
	"cmd_count":      "count",
}

var simpleTags = buildSimpleTags()

type tagTranslation struct {
	text          string
	warns         []string
	countRemapped bool
}

func buildSimpleTags() map[string]string {
	tags := make(map[string]string, len(simpleConcepts))
	for name, concept := range simpleConcepts {
		tags[name], _ = importer.Emit(concept, nil)
	}
	return tags
}

func mapTag(head, body string) (string, bool) {
	trimmed := importer.TrimJS(body)
	switch importer.LowerJS(head) {
	case "":
		span, ok := simpleTags[importer.LowerJS(trimmed)]
		return span, ok
	case "arg":
		return positionalTag(trimmed)
	case "args":
		return sliceTag(trimmed)
	}
	return "", false
}

func positionalTag(trimmed string) (string, bool) {
	if !argTag.MatchString(trimmed) {
		return "", false
	}
	n, err := strconv.Atoi(trimmed)
	if err != nil {
		return "", false
	}
	return importer.Positional(n, nil)
}

func sliceTag(trimmed string) (string, bool) {
	m := argsRangeTag.FindStringSubmatch(trimmed)
	if m == nil {
		return "", false
	}
	n, err := strconv.Atoi(m[1])
	if err != nil {
		return "", false
	}
	return importer.Slice(&n, nil, nil)
}

func isCmdCount(head, body string) bool {
	return head == "" && importer.LowerJS(importer.TrimJS(body)) == "cmd_count"
}

func translateTags(input string) tagTranslation {
	text := boldPattern.ReplaceAllString(input, "")
	res := tagTranslation{}
	var out strings.Builder
	last := 0
	for _, m := range tagPattern.FindAllStringSubmatchIndex(text, -1) {
		out.WriteString(text[last:m[0]])
		last = m[1]
		raw, head, body := text[m[0]:m[1]], text[m[2]:m[3]], text[m[4]:m[5]]
		mapped, ok := mapTag(head, body)
		if ok {
			res.countRemapped = res.countRemapped || isCmdCount(head, body)
			out.WriteString(mapped)
			continue
		}
		if !slices.Contains(res.warns, raw) {
			res.warns = append(res.warns, raw)
		}
		out.WriteString(raw)
	}
	out.WriteString(text[last:])
	res.text = out.String()
	return res
}
