// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package engine

import (
	"regexp"
	"strings"

	"ItsBagelBot/pkg/codec"
	"ItsBagelBot/pkg/tmpl"
)

var quotedText = regexp.MustCompile(`^"(?:[^"\\]|\\.)*"`)

type postBody string

type bodyField string

type fieldValue string

type bodyParts struct {
	around []postBody
	fields []bodyField
}

func (x *actionExec) expandBody(body postBody) string {
	parts := body.parts()
	texts, ok := parts.jsonTexts()
	if !ok {
		return x.expand(string(body))
	}
	values := x.scoped(textRender{}).expandFields(x.ctx, texts)
	for i, field := range parts.fields {
		values[i] = field.filled(values[i])
	}
	return parts.join(values)
}

func (b postBody) parts() bodyParts {
	var parts bodyParts
	from, i := 0, 0
	for i < len(b) {
		end := i + b[i:].fieldLength()
		if end == i {
			i++
			continue
		}
		parts.around = append(parts.around, b[from:i])
		parts.fields = append(parts.fields, bodyField(b[i:end]))
		from, i = end, end
	}
	parts.around = append(parts.around, b[from:])
	return parts
}

func (b postBody) fieldLength() int {
	if b[0] == '"' {
		return len(quotedText.FindString(string(b)))
	}
	return len(tmpl.LeadingTokenInJSON(string(b)))
}

func (b postBody) objectOrList() bool { return b[0] == '{' || b[0] == '[' }

func (p bodyParts) jsonTexts() ([]string, bool) {
	texts, samples := make([]string, len(p.fields)), make([]string, len(p.fields))
	for i, field := range p.fields {
		texts[i], samples[i] = string(field), field.sample()
		if field.quoted() && codec.UnmarshalFromString(string(field), &texts[i]) != nil {
			return nil, false
		}
	}
	sample := postBody(strings.TrimSpace(p.join(samples)))
	return texts, codec.Valid([]byte(sample)) && sample.objectOrList()
}

func (p bodyParts) join(values []string) string {
	var out strings.Builder
	for i, value := range values {
		out.WriteString(string(p.around[i]))
		out.WriteString(value)
	}
	out.WriteString(string(p.around[len(values)]))
	return out.String()
}

func (f bodyField) quoted() bool { return f[0] == '"' }

func (f bodyField) sample() string {
	if f.quoted() {
		return `""`
	}
	return "1"
}

func (f bodyField) filled(value string) string {
	if !f.quoted() && fieldValue(value).plain() {
		return value
	}
	quoted, _ := codec.MarshalUnescaped(value)
	return string(quoted)
}

func (v fieldValue) plain() bool {
	return !tmpl.HasBrace(string(v)) && codec.Valid([]byte("["+v+"]"))
}
