// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package automation

import (
	"context"
	"net/url"
)

// Callers must sanitize values (SanitizeVar): a leading slash would run a moderation verb.
type Message struct {
	User    string
	Sender  string
	Words   []string
	Touser  string
	Channel string
	UserID  string
	Login   string
	Command string
}

var messageFields = map[string]func(Message) string{
	"user":        func(m Message) string { return m.User },
	"sender":      func(m Message) string { return m.Sender },
	"args":        func(m Message) string { return Words(m.Words).From(1) },
	"touser":      func(m Message) string { return m.Touser },
	"target":      func(m Message) string { return m.Touser },
	"channel":     func(m Message) string { return m.Channel },
	"user.id":     func(m Message) string { return m.UserID },
	"user.login":  func(m Message) string { return m.Login },
	"command":     func(m Message) string { return m.Command },
	"querystring": func(m Message) string { return url.QueryEscape(Words(m.Words).From(1)) },
}

var messageAliases = map[string]string{
	"userid": "user.id",
}

func MessageFieldNames() []string {
	names := make([]string, 0, len(messageFields))
	for name := range messageFields {
		names = append(names, name)
	}
	return names
}

func MessageAliasNames() []string {
	names := make([]string, 0, len(messageAliases))
	for alias := range messageAliases {
		names = append(names, alias)
	}
	return names
}

func canonicalName(name string) string {
	if canon, ok := messageAliases[name]; ok {
		return canon
	}
	return name
}

func (Message) Owns(v Var) bool {
	name := v.Name
	if _, ok := positionalIndex(name); ok {
		return true
	}
	if name == "" {
		return true
	}
	_, ok := messageFields[canonicalName(name)]
	return ok
}

func (m Message) Plan(context.Context, []Var) (Values, error) {
	return m, nil
}

func (m Message) Get(v Var) (string, bool) {
	if n, ok := positionalIndex(v.Name); ok {
		return m.positional(n, v)
	}
	if v.Name == "" {
		return m.leadingSlice(v)
	}
	if v.HasPayload {
		return "", false
	}
	field, ok := messageFields[canonicalName(v.Name)]
	if !ok {
		return "", false
	}
	return field(m), true
}

func (m Message) positional(n int, v Var) (string, bool) {
	words := Words(m.Words)
	switch {
	case !v.HasPayload:
		return words.At(n), true
	case v.Payload == "":
		return words.From(n), true
	default:
		return m.boundedSlice(n, v.Payload)
	}
}

func (m Message) leadingSlice(v Var) (string, bool) {
	if !v.HasPayload {
		return "", false
	}
	end, ok := positionalIndex(v.Payload)
	if !ok {
		return "", false
	}
	return Words(m.Words).Range(1, end), true
}

func (m Message) boundedSlice(n int, payload string) (string, bool) {
	end, ok := positionalIndex(payload)
	if !ok || end < n {
		return "", false
	}
	return Words(m.Words).Range(n, end), true
}
