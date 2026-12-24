// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package campaigns

import (
	"encoding/json"
	"slices"

	"ItsBagelBot/internal/domain/consent"
	"ItsBagelBot/pkg/importer"

	"ItsBagelBot/web/console/kit"

	"ItsBagelBot/web/admin/actions"
)

const (
	nameMax    = 120
	subjectMax = 200
	bodyMax    = 200 << 10
)

var contentLocales = []string{"en", "fr", "es", "pt-br", "ru", "de", "it"}

var contentLimits = map[string]int{"subject": subjectMax, "html": bodyMax, "text": bodyMax}

func parseName(raw string) (string, *actions.Refusal) {
	name := importer.TrimJS(raw)
	if name == "" {
		return "", actions.BadRequest("campaign name required")
	}
	return kit.UTF16Prefix(name, nameMax), nil
}

func acceptable(content map[string]any) bool {
	for part, limit := range contentLimits {
		text, isText := content[part].(string)
		if !isText || importer.UTF16Len(text) > limit {
			return false
		}
	}
	return true
}

func parseContent(raw string) (map[string]consent.CampaignContent, bool) {
	var parsed map[string]map[string]any
	if err := json.Unmarshal([]byte(raw), &parsed); err != nil || parsed == nil {
		return nil, false
	}
	typed := make(map[string]consent.CampaignContent, len(parsed))
	for locale, content := range parsed {
		if !slices.Contains(contentLocales, locale) || !acceptable(content) {
			return nil, false
		}
		typed[locale] = campaignContent(content)
	}
	return typed, true
}

func campaignContent(parts map[string]any) consent.CampaignContent {
	subject, _ := parts["subject"].(string)
	html, _ := parts["html"].(string)
	text, _ := parts["text"].(string)
	return consent.CampaignContent{Subject: subject, HTML: html, Text: text}
}

type draftForm struct {
	Name    string
	Content map[string]consent.CampaignContent
}

func parseDraft(form map[string]string) (draftForm, *actions.Refusal) {
	name, refusal := parseName(form["name"])
	if refusal != nil {
		return draftForm{}, refusal
	}
	raw, present := form["content"]
	if !present {
		raw = "{}"
	}
	content, ok := parseContent(raw)
	if !ok {
		return draftForm{}, actions.BadRequest("campaign content invalid")
	}
	return draftForm{Name: name, Content: content}, nil
}
