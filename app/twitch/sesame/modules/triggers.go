// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package modules

import (
	"context"
	"strings"
	"unicode"
	"unicode/utf8"

	"ItsBagelBot/app/twitch/sesame/confcache"
	"ItsBagelBot/app/twitch/sesame/engine"
	"ItsBagelBot/app/twitch/sesame/module"
	"ItsBagelBot/internal/domain/event/eventsub"
	"ItsBagelBot/internal/domain/outgress"
	"ItsBagelBot/pkg/catalog"
	"ItsBagelBot/pkg/codec"
)

const maxTriggers = 50

type triggersConfig struct {
	Rules string `json:"rules"`
}

type triggerMode string

type triggerWord struct {
	response string
	mode     triggerMode
	lower    string
}

func (r triggerRuleJSON) compile() (triggerWord, bool) {
	if r.Enabled != nil && !*r.Enabled {
		return triggerWord{}, false
	}
	phrase, response := strings.TrimSpace(r.Phrase), strings.TrimSpace(r.Response)
	if phrase == "" || response == "" {
		return triggerWord{}, false
	}
	mode, _ := r.Match.normalized()
	return triggerWord{response: response, mode: mode, lower: strings.ToLower(phrase)}, true
}

type triggerLine struct {
	text    string
	user    string
	locale  string
	channel string
}

func Triggers(_ engine.Deps) module.Module {
	m := module.FromCatalog(catalog.ModTriggers)
	m.On(eventsub.ChatMessage, triggersOnChat)
	return m.Build()
}

func triggersOnChat(ctx context.Context, c *module.Context, emit module.Emit) error {
	text, ok := triggerCandidate(c)
	if !ok {
		return nil
	}
	parsed := triggerRules.Get(c.Config, parseTriggerRules)
	if parsed.err != nil {
		return parsed.err
	}
	line := triggerLine{text: text, user: strings.TrimPrefix(c.Env.ChatterName(), "@"), locale: c.Locale, channel: c.Env.BroadcasterName()}
	response, ok := line.firstResponse(parsed.rules)
	if !ok {
		return nil
	}
	c.EnsureLocale(ctx)
	line.locale = c.Locale
	reply := line.expandReply(response)
	if reply == "" {
		return nil
	}
	emit(&module.Output{
		Type:          outgress.TypeChat,
		BroadcasterID: c.Env.BroadcasterUserID,
		Text:          reply,
	})
	return nil
}

var triggerRules = confcache.New[parsedTriggers]()

type parsedTriggers struct {
	rules []triggerWord
	err   error
}

func parseTriggerRules(raw []byte) parsedTriggers {
	if len(raw) == 0 {
		return parsedTriggers{}
	}
	var cfg triggersConfig
	if err := codec.Unmarshal(raw, &cfg); err != nil {
		return parsedTriggers{err: err}
	}
	return parsedTriggers{rules: cfg.rules()}
}

func triggerCandidate(c *module.Context) (string, bool) {
	text := strings.TrimSpace(c.Env.Text)
	switch {
	case text == "":
		return "", false
	case len(c.Env.Senders) > 0:
		return "", false
	case strings.HasPrefix(text, "!"):
		return "", false
	default:
		return c.FoldedChat(), true
	}
}

type triggerRuleJSON struct {
	Phrase   string      `json:"phrase"`
	Response string      `json:"response"`
	Match    triggerMode `json:"match"`
	Enabled  *bool       `json:"enabled"`
}

func (cfg triggersConfig) rules() []triggerWord {
	s := strings.TrimSpace(cfg.Rules)
	if s == "" {
		return nil
	}
	if s[0] == '[' {
		return jsonRules([]byte(s))
	}
	var out []triggerWord
	for ln := range strings.SplitSeq(cfg.Rules, "\n") {
		tw, ok := parseRuleLine(ln)
		if !ok {
			continue
		}
		out = append(out, tw)
		if len(out) >= maxTriggers {
			break
		}
	}
	return out
}

func jsonRules(s []byte) []triggerWord {
	var raw []triggerRuleJSON
	if err := codec.Unmarshal(s, &raw); err != nil {
		return nil
	}
	var out []triggerWord
	for _, r := range raw {
		rule, ok := r.compile()
		if !ok {
			continue
		}
		out = append(out, rule)
		if len(out) >= maxTriggers {
			break
		}
	}
	return out
}

func (m triggerMode) normalized() (triggerMode, bool) {
	mode := triggerMode(strings.ToLower(strings.TrimSpace(string(m))))
	switch mode {
	case "word", "contains", "exact", "prefix":
		return mode, true
	default:
		return "word", false
	}
}

func parseRuleLine(ln string) (triggerWord, bool) {
	ln = strings.TrimSpace(ln)
	if ln == "" || strings.HasPrefix(ln, "#") {
		return triggerWord{}, false
	}
	left, response, ok := strings.Cut(ln, "=>")
	if !ok {
		return triggerWord{}, false
	}
	rule := triggerRuleJSON{Phrase: left, Response: response}
	prefix, rest, found := strings.Cut(left, ":")
	if !found {
		return rule.compile()
	}
	if mode, known := triggerMode(prefix).normalized(); known {
		rule.Match, rule.Phrase = mode, rest
	}
	return rule.compile()
}

func (l triggerLine) firstResponse(rules []triggerWord) (string, bool) {
	for _, tw := range rules {
		if tw.matches(l.text) {
			return tw.response, true
		}
	}
	return "", false
}
func (l triggerLine) expandReply(response string) string {
	return module.KV("user", l.user, "channel", l.channel).WithNamespace("triggers").WithLocale(module.Locale(l.locale)).ExpandString(response)
}

func (tw triggerWord) matches(text string) bool {
	phrase := tw.lower
	switch tw.mode {
	case "contains":
		return strings.Contains(text, phrase)
	case "exact":
		return text == phrase
	case "prefix":
		return strings.HasPrefix(text, phrase)
	default:
		return containsWord(text, phrase)
	}
}

func containsWord(hay, needle string) bool {
	if needle == "" {
		return false
	}
	for from := 0; from <= len(hay)-len(needle); {
		i := strings.Index(hay[from:], needle)
		if i < 0 {
			return false
		}
		start := from + i
		if wordEdge(hay, start) && wordEdge(hay, start+len(needle)) {
			return true
		}
		from = start + 1
	}
	return false
}

func wordEdge(s string, idx int) bool {
	if idx <= 0 || idx >= len(s) {
		return true
	}
	before, _ := utf8.DecodeLastRuneInString(s[:idx])
	after, _ := utf8.DecodeRuneInString(s[idx:])
	return !isWordRune(before) || !isWordRune(after)
}

func isWordRune(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) }
