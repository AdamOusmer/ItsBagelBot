// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package automation

import (
	"context"
	"strings"
	"time"

	domain "ItsBagelBot/internal/domain/automation"
	"ItsBagelBot/internal/domain/i18n"
)

const (
	PointsToken = "points"

	eventTokenPrefix   = "event."
	localTokenName     = "local"
	varTokenName       = "var"
	viewerVarTokenName = "viewervar"
)

type VariableOwner struct {
	BroadcasterID uint64
	ViewerID      uint64
	Scope         string
}

type VariableStore interface {
	VariablesGet(ctx context.Context, owner VariableOwner, names []string) (map[string]string, error)
	VariableSet(ctx context.Context, owner VariableOwner, name, value string) error
	VariableAdd(ctx context.Context, owner VariableOwner, name string, amount int64) error
	VariableDelete(ctx context.Context, owner VariableOwner, name string) error
}

type AutomationScope struct {
	Event  map[string]string
	ArgMap map[string]string
	Locals map[string]string
	Args   string
	Locale string
	Points string

	CooldownEndMS  int64
	CountdownEndMS int64
	Now            func() time.Time
}

func (s AutomationScope) Owns(v Var) bool {
	switch {
	case v.Name == "args":
		return !v.HasPayload
	case v.Name == PointsToken:
		return s.Points != "" && !v.HasPayload
	case v.Name == "arg", v.Name == localTokenName:
		return v.HasPayload
	case domain.IsCountdownLeftToken(v):
		return true
	case v.Name == domain.CooldownTokenName:
		return domain.IsCooldownLeftToken(v)
	default:
		return strings.HasPrefix(v.Name, eventTokenPrefix) && !v.HasPayload
	}
}

func (s AutomationScope) Plan(context.Context, []Var) (Values, error) { return s, nil }

func (s AutomationScope) Get(v Var) (string, bool) {
	switch v.Name {
	case "args":
		return SanitizeVar(s.Args), true
	case PointsToken:
		return s.Points, true
	case "arg":
		return SanitizeVar(s.ArgMap[v.Payload]), true
	case localTokenName:
		return SanitizeVar(s.Locals[strings.ToLower(v.Payload)]), true
	case "countdown":
		return s.timeLeft(s.CountdownEndMS), true
	case domain.CooldownTokenName:
		return s.timeLeft(s.CooldownEndMS), true
	default:
		return SanitizeVar(s.Event[strings.TrimPrefix(v.Name, eventTokenPrefix)]), true
	}
}

func (s AutomationScope) timeLeft(endMS int64) string {
	if endMS == 0 {
		return ""
	}
	now := time.Now
	if s.Now != nil {
		now = s.Now
	}
	left := time.Duration(endMS-now().UnixMilli()) * time.Millisecond
	return i18n.CompactDuration(s.Locale, left)
}

type VariableScope struct {
	Store    VariableStore
	Channel  VariableOwner
	Viewer   VariableOwner
	OnViewer bool
}

func (VariableScope) Owns(v Var) bool {
	return v.HasPayload && (v.Name == varTokenName || v.Name == viewerVarTokenName)
}

type variableValues map[string]string

func (s VariableScope) Plan(ctx context.Context, wants []Var) (Values, error) {
	values := variableValues{}
	if s.Store == nil {
		return values, nil
	}
	if err := s.load(ctx, values, variableSource{varTokenName, s.Channel}, wants); err != nil {
		return values, err
	}
	if !s.OnViewer {
		return values, nil
	}
	return values, s.load(ctx, values, variableSource{viewerVarTokenName, s.Viewer}, wants)
}

type variableSource struct {
	token string
	owner VariableOwner
}

func (s VariableScope) load(ctx context.Context, into variableValues, source variableSource, wants []Var) error {
	names := wantedVariableNames(source.token, wants)
	if len(names) == 0 {
		return nil
	}
	found, err := s.Store.VariablesGet(ctx, source.owner, names)
	for name, value := range found {
		into[source.token+":"+name] = value
	}
	return err
}

func wantedVariableNames(token string, wants []Var) []string {
	var names []string
	for _, want := range wants {
		name, ok := domain.VariableName(want.Payload)
		if ok && want.Name == token {
			names = append(names, name)
		}
	}
	return names
}

// Stored text renders once as a value: it is never lexed, so a saved {arg:1} stays literal.
func (v variableValues) Get(tok Var) (string, bool) {
	return SanitizeVar(v[tok.Name+":"+strings.ToLower(tok.Payload)]), true
}
