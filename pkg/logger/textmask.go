// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package logger

import (
	"net/url"
	"regexp"
	"strings"
)

const (
	hidden         = "[hidden]"
	shortestUserID = 5
	shortestSecret = 30
)

// JSON decode errors quote the raw document after a blank line.
var documentExcerpt = regexp.MustCompile(`(?s)(?:\\n|\n){2}.*`)

var word = regexp.MustCompile(`[A-Za-z0-9]+`)

var identifying = regexp.MustCompile(strings.Join([]string{
	`\w+://[^\s"'\\]+`,
	`(?i:bearer\s+[^\s"]+)`,
	`eyJ[\w-]+\.[\w.-]+`,
	`[\w.+-]+@[\w-]+\.[\w.-]+`,
	`(?i:\w*(?:login|user_?name|display_?name|nick(?:name)?)[\\"]*\s*[=:]\s*[\\"]*[^\\"&\s,}]+)`,
	`(?i:entry '[^']*')`,
	`[0-9a-fA-F]{8}-(?:[0-9a-fA-F]{4}-){3}[0-9a-fA-F]{12}`,
	`[\w-]{60,}`,
	word.String(),
}, "|"))

type textMask struct{ names *regexp.Regexp }

func newTextMask(names []string) textMask {
	if len(names) == 0 {
		return textMask{}
	}
	quoted := make([]string, len(names))
	for i, name := range names {
		quoted[i] = regexp.QuoteMeta(name)
	}
	return textMask{regexp.MustCompile(`(?i:` + strings.Join(quoted, "|") + `)`)}
}

func (m textMask) value(key, text string) string {
	if requestText[key] {
		return text
	}
	if m.names != nil {
		text = m.names.ReplaceAllString(text, hidden)
	}
	if strings.HasSuffix(key, "_id") {
		return word.ReplaceAllStringFunc(text, maskUserID)
	}
	return identifying.ReplaceAllStringFunc(documentExcerpt.ReplaceAllString(text, ""), maskPart)
}

func maskPart(part string) string {
	if strings.Contains(part, "://") {
		return hostOnly(part)
	}
	if word.FindString(part) != part || len(part) >= shortestSecret {
		return hidden
	}
	return maskUserID(part)
}

func maskUserID(part string) string {
	if len(part) >= shortestUserID && strings.Trim(part, "0123456789") == "" {
		return hidden
	}
	return part
}

func hostOnly(link string) string {
	u, err := url.Parse(link)
	if err != nil {
		return hidden
	}
	return u.Scheme + "://" + u.Host
}
