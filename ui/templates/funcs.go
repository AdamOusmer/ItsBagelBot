// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package uitemplates

import (
	"fmt"
	"html"
	"html/template"
	"reflect"
	"sort"
	"strings"
	"sync"
	texttemplate "text/template"
	"unicode"

	"ItsBagelBot/pkg/codec"
)

func loadData[T any](name string) func() T {
	return sync.OnceValue(func() T {
		var out T
		raw, err := embedded.ReadFile("data/" + name)
		if err == nil {
			err = codec.Unmarshal(raw, &out)
		}
		if err != nil {
			panic(err)
		}
		return out
	})
}

var (
	iconBodies = loadData[map[string]string]("icons.json")
	flagBodies = loadData[map[string]string]("flags.json")
	crewSizes  = loadData[[]float64]("crew.json")
)

type toneLook struct{ variant, special, other string }

var (
	tonedButtons = map[string]bool{"primary": true, "secondary": true, "ghost": true}
	toneLooks    = map[string]toneLook{
		"success": {"primary", "bb-btn--go-solid", "bb-btn--go"},
		"danger":  {"ghost", "bb-btn--ghost bb-btn--danger-hover", "bb-btn--danger"},
	}
)

func Funcs() template.FuncMap {
	return template.FuncMap{
		"bbDict":        dict,
		"bbClass":       joinClass,
		"bbIf":          ifText,
		"bbUnless":      unless,
		"bbAttrs":       attrs,
		"bbStyleAttr":   styleAttr,
		"bbHas":         has,
		"bbGet":         get,
		"bbSame":        same,
		"bbBool":        boolText,
		"bbLE":          lessOrEqual,
		"bbIcon":        iconBody,
		"bbFlag":        flagBody,
		"bbJSON":        jsonScript,
		"bbWordmark":    wordmark,
		"bbGlyphs":      glyphs,
		"bbTabs":        items,
		"bbTabStop":     tabStop,
		"bbCurrent":     current,
		"bbButtonClass": buttonClass,
		"bbAlertClass":  alertClass,
		"bbCrew":        crewSizes,
	}
}

func text(v any) string {
	switch s := v.(type) {
	case nil:
		return ""
	case string:
		return s
	}
	return fmt.Sprint(v)
}

func textOr(v any, fallback string) string {
	if s := text(v); s != "" {
		return s
	}
	return fallback
}

func truthy(v any) bool {
	ok, _ := texttemplate.IsTrue(v)
	return ok
}

func dict(kv ...any) (map[string]any, error) {
	if len(kv)%2 != 0 {
		return nil, fmt.Errorf("bbDict: odd argument count %d", len(kv))
	}
	out := make(map[string]any, len(kv)/2)
	for i := 0; i < len(kv); i += 2 {
		key, ok := kv[i].(string)
		if !ok {
			return nil, fmt.Errorf("bbDict: key %v is not a string", kv[i])
		}
		out[key] = kv[i+1]
	}
	return out, nil
}

func joinClass(parts ...any) string {
	kept := make([]string, 0, len(parts))
	for _, part := range parts {
		if s := text(part); s != "" {
			kept = append(kept, s)
		}
	}
	return strings.Join(kept, " ")
}

func ifText(cond any, value any) string {
	if truthy(cond) {
		return text(value)
	}
	return ""
}

func unless(cond any, value any) any {
	if truthy(cond) {
		return nil
	}
	return value
}

func attr(key string, v any) string {
	if b, isBool := v.(bool); isBool {
		return ifText(b, " "+key)
	}
	if v == nil || strings.ContainsAny(key, " \t\n\"'<>/=") {
		return ""
	}
	return fmt.Sprintf(` %s="%s"`, key, html.EscapeString(text(v)))
}

func attrs(v any) template.HTMLAttr {
	rv := reflect.ValueOf(v)
	if rv.Kind() != reflect.Map {
		return ""
	}
	keys := rv.MapKeys()
	sort.Slice(keys, func(i, j int) bool { return keys[i].String() < keys[j].String() })
	var b strings.Builder
	for _, key := range keys {
		b.WriteString(attr(key.String(), rv.MapIndex(key).Interface()))
	}
	return template.HTMLAttr(b.String())
}

func styleAttr(parts ...any) template.HTMLAttr {
	style := joinClass(parts...)
	if style == "" {
		return ""
	}
	return template.HTMLAttr(` style="` + html.EscapeString(style) + `"`)
}

func get(m any, key string) any {
	props, _ := m.(map[string]any)
	return props[key]
}

func has(m any, key string) bool {
	return get(m, key) != nil
}

func same(a any, b any) bool {
	return text(a) == text(b)
}

func boolText(v any) string {
	return fmt.Sprint(truthy(v))
}

func number(v any) float64 {
	rv := reflect.ValueOf(v)
	switch {
	case rv.CanInt():
		return float64(rv.Int())
	case rv.CanFloat():
		return rv.Float()
	}
	return 0
}

func lessOrEqual(a any, b any) bool {
	return number(a) <= number(b)
}

func iconBody(name any) template.HTML {
	return template.HTML(iconBodies()[text(name)])
}

func flagBody(code any) template.HTML {
	return template.HTML(flagBodies()[text(code)])
}

func jsonScript(v any) (template.JS, error) {
	props, _ := v.(map[string]any)
	kept := make(map[string]any, len(props))
	for key, value := range props {
		if truthy(value) {
			kept[key] = value
		}
	}
	raw, err := codec.Marshal(kept)
	return template.JS(raw), err
}

func wordmark(enabled any, logo any, title any) []string {
	if !truthy(enabled) || !truthy(logo) {
		return nil
	}
	runes := []rune(text(title))
	for i := len(runes) - 1; i >= 0; i-- {
		if unicode.ToLower(runes[i]) == 'o' {
			return []string{string(runes[:i]), string(runes[i+1:])}
		}
	}
	return nil
}

func glyphs(label any) []string {
	var out []string
	for _, r := range text(label) {
		out = append(out, string(r))
	}
	return out
}

func items(v any) []map[string]any {
	rv := reflect.ValueOf(v)
	if rv.Kind() != reflect.Slice && rv.Kind() != reflect.Array {
		return nil
	}
	out := make([]map[string]any, 0, rv.Len())
	for i := 0; i < rv.Len(); i++ {
		switch entry := rv.Index(i).Interface().(type) {
		case map[string]any:
			out = append(out, entry)
		case string:
			out = append(out, map[string]any{"Value": entry, "Label": entry})
		}
	}
	return out
}

func tabStop(options []map[string]any, value any) string {
	for _, option := range options {
		if same(option["Value"], value) {
			return text(value)
		}
	}
	if len(options) > 0 {
		return text(options[0]["Value"])
	}
	return ""
}

func current(options any) map[string]any {
	list := items(options)
	for _, option := range list {
		if truthy(option["Current"]) {
			return option
		}
	}
	if len(list) > 0 {
		return list[0]
	}
	return nil
}

func buttonLook(variant string, tone string) string {
	look, toned := toneLooks[tone]
	if !tonedButtons[variant] || !toned {
		return "bb-btn--" + variant
	}
	if variant == look.variant {
		return look.special
	}
	return look.other
}

func buttonClass(p map[string]any) string {
	return joinClass(
		"bb-btn",
		buttonLook(textOr(p["Variant"], "primary"), textOr(p["Tone"], "neutral")),
		ifText(p["Block"], "bb-btn--block"),
		ifText(same(p["Size"], "sm"), "bb-btn--sm"),
		ifText(p["Busy"], "is-loading"),
		ifText(p["Done"], "is-done"),
		ifText(p["Pressed"], "is-pressed"),
	)
}

func alertClass(p map[string]any) string {
	return joinClass(
		"bb-alert",
		"bb-alert--"+textOr(p["Tone"], "danger"),
		ifText(same(p["Variant"], "callout"), "bb-alert--callout"),
		ifText(same(p["Placement"], "top"), "bb-alert--top"),
		ifText(same(p["Row"], 2), "bb-alert--row-2"),
		ifText(p["Flush"], "bb-alert--flush"),
		ifText(p["Stack"], "bb-alert--stack"),
		ifText(p["Strong"], "bb-alert--strong"),
	)
}
