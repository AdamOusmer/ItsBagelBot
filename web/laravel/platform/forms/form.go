// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package forms

import (
	"bytes"
	"io"
	"math"
	"mime"
	"net/url"
	"strconv"
	"strings"

	"go.laravel.com/web"
)

type Form map[string]any

func ReadForm(r *web.Request) (Form, error) {
	input, err := r.Bind[map[string]any]()
	form := Form(input)
	if err != nil || form == nil {
		return form, err
	}
	for key, values := range repeatedFields(r) {
		if len(values) > 1 && !strings.HasSuffix(key, "]") {
			form[key] = toAnyList(values)
		}
	}
	return form, err
}

func repeatedFields(r *web.Request) url.Values {
	mediaType, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if mediaType != "application/x-www-form-urlencoded" || r.Body == nil {
		return nil
	}
	raw, err := io.ReadAll(r.Body)
	r.Body = io.NopCloser(bytes.NewReader(raw))
	if err != nil {
		return nil
	}
	values, _ := url.ParseQuery(string(raw))
	return values
}

func toAnyList(values []string) []any {
	list := make([]any, len(values))
	for i, value := range values {
		list[i] = value
	}
	return list
}

func scalarText(value any) string {
	switch v := value.(type) {
	case string:
		return v
	case float64:
		return strconv.FormatFloat(v, 'f', -1, 64)
	case bool:
		return strconv.FormatBool(v)
	}
	return ""
}

func (f Form) Text(key string) string {
	if list, ok := f[key].([]any); ok {
		if len(list) == 0 {
			return ""
		}
		return scalarText(list[0])
	}
	return scalarText(f[key])
}

func (f Form) All(key string) []string {
	list, ok := f[key].([]any)
	if !ok {
		if text, present := f[key]; present && text != nil {
			return []string{scalarText(text)}
		}
		return nil
	}
	out := make([]string, len(list))
	for i, item := range list {
		out[i] = scalarText(item)
	}
	return out
}

func (f Form) Checked(key string) bool { return f.Text(key) == "on" }

func JSNumber(raw string) (float64, bool) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return 0, true
	}
	if strings.ContainsRune(s, '_') {
		return 0, false
	}
	if n, handled, ok := parsePrefixedInt(s); handled {
		return n, ok
	}
	if s == "Infinity" || s == "+Infinity" {
		return math.Inf(1), true
	}
	if s == "-Infinity" {
		return math.Inf(-1), true
	}
	switch strings.ToLower(s) {
	case "inf", "+inf", "-inf", "infinity", "+infinity", "-infinity", "nan", "+nan", "-nan":
		return 0, false
	}
	n, err := strconv.ParseFloat(s, 64)
	return n, err == nil
}

func parsePrefixedInt(s string) (float64, bool, bool) {
	if len(s) < 2 || s[0] != '0' {
		return 0, false, false
	}
	switch s[1] {
	case 'x', 'X', 'b', 'B', 'o', 'O':
		n, err := strconv.ParseInt(s, 0, 64)
		return float64(n), true, err == nil
	}
	return 0, false, false
}

func JSFinite(raw string) (float64, bool) {
	n, ok := JSNumber(raw)
	if !ok || math.IsNaN(n) {
		return 0, false
	}
	return n, !math.IsInf(n, 0)
}

func (f Form) Seconds(key string) float64 {
	number, ok := JSFinite(f.Text(key))
	if !ok {
		return 0
	}
	return math.Max(0, math.Floor(number))
}
