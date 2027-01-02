// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package services

import (
	"context"
	"errors"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"ItsBagelBot/internal/domain/event/data"
	loyaltyrpc "ItsBagelBot/internal/domain/rpc/loyalty"
	outgressrpc "ItsBagelBot/internal/domain/rpc/outgress"

	"ItsBagelBot/web/console/platform/rpc"
)

type CounterScope = data.CounterScope

const (
	ScopeChannel       CounterScope = data.CounterScopeChannel
	ScopeViewer        CounterScope = data.CounterScopeViewer
	ScopeCommand       CounterScope = data.CounterScopeCommand
	ScopeViewerCommand CounterScope = data.CounterScopeViewerCommand
)

var counterValueDigits = regexp.MustCompile(`^\d{1,19}$`)

var errCounterValue = errors.New("invalid counter value from loyalty")

type CounterDef struct {
	Name  string       `json:"name"`
	Scope CounterScope `json:"scope"`
	Value string       `json:"value"`
}

type CounterEntryView struct {
	ViewerID    string `json:"viewerId"`
	ViewerLogin string `json:"viewerLogin"`
	ViewerName  string `json:"viewerName"`
	Command     string `json:"command"`
	Value       string `json:"value"`
}

type CounterEntryQuery struct {
	Name   string
	Search string
	Limit  int
	Offset int
}

type CounterEntryPage struct {
	Rows  []CounterEntryView
	Total int64
}

type CounterTarget struct {
	ViewerID    string
	Command     string
	ViewerLogin string
}

type CounterWrite struct {
	Name   string
	Value  string
	Target CounterTarget
}

func ValidCounterScope(raw string) bool {
	return CounterScope(raw).ChannelOwned()
}

func ParseCounterValue(raw string) (string, bool) {
	digits := strings.TrimSpace(raw)
	if !counterValueDigits.MatchString(digits) {
		return "", false
	}
	value, err := strconv.ParseInt(digits, 10, 64)
	if err != nil {
		return "", false
	}
	return strconv.FormatInt(value, 10), true
}

func counterText(value int64) (string, error) {
	if value < 0 {
		return "", errCounterValue
	}
	return strconv.FormatInt(value, 10), nil
}

func counterDef(wire loyaltyrpc.Counter) (CounterDef, error) {
	value, err := counterText(wire.Value)
	scope := CounterScope(wire.Scope)
	if !scope.ChannelOwned() {
		scope = ScopeChannel
	}
	return CounterDef{Name: wire.Name, Scope: scope, Value: value}, err
}

func counterDefs(wire []loyaltyrpc.Counter) ([]CounterDef, error) {
	out := make([]CounterDef, 0, len(wire))
	for _, w := range wire {
		def, err := counterDef(w)
		if err != nil {
			return nil, err
		}
		out = append(out, def)
	}
	return out, nil
}

func (s *Services) ListCounters(ctx context.Context, userID twitchID) ([]CounterDef, error) {
	reply, err := callLoyalty[loyaltyrpc.Reply](ctx, s, loyaltyrpc.VerbCounterList, rpc.Call{Body: loyaltyrpc.Request{UserID: userID}})
	if err != nil {
		return nil, err
	}
	return counterDefs(reply.Counters)
}

func (s *Services) CreateCounter(ctx context.Context, userID twitchID, name string, scope CounterScope) (CounterDef, error) {
	reply, err := callLoyalty[loyaltyrpc.Reply](ctx, s, loyaltyrpc.VerbCounterCreate, rpc.Call{Body: loyaltyrpc.Request{UserID: userID, Name: name, Scope: string(scope)}})
	if err != nil {
		return CounterDef{}, err
	}
	if reply.Counter == nil {
		return CounterDef{}, errors.New("empty counter reply")
	}
	return counterDef(*reply.Counter)
}

func (s *Services) SetCounter(ctx context.Context, userID twitchID, write CounterWrite) (bool, error) {
	reply, err := callLoyalty[loyaltyrpc.Reply](ctx, s, loyaltyrpc.VerbCounterSet, rpc.Call{Body: loyaltyrpc.Request{
		UserID:        userID,
		Name:          write.Name,
		CounterValue:  write.Value,
		ViewerID:      write.Target.ViewerID,
		Command:       write.Target.Command,
		ViewerLogin:   write.Target.ViewerLogin,
		RequireTarget: write.Target.ViewerID != "" || write.Target.Command != "",
	}})
	return reply.Found, err
}

func (s *Services) GetCounter(ctx context.Context, userID twitchID, name string) (*CounterDef, error) {
	reply, err := callLoyalty[loyaltyrpc.Reply](ctx, s, loyaltyrpc.VerbCounterGet, rpc.Call{Body: loyaltyrpc.Request{UserID: userID, Name: name}})
	found := reply.Found && reply.Counter != nil
	if err != nil || !found {
		return nil, err
	}
	def, err := counterDef(*reply.Counter)
	return &def, err
}

func (s *Services) ResolveViewerID(ctx context.Context, login string) (string, error) {
	reply, err := s.AccountAge(ctx, outgressrpc.AccountAgeRequest{TargetLogin: login})
	if err != nil {
		return "", err
	}
	if reply.Error != "" {
		return "", errors.New("viewer lookup failed")
	}
	if !accountResolved(reply) {
		return "", nil
	}
	if reply.Login != "" && !strings.EqualFold(reply.Login, login) {
		return "", nil
	}
	return reply.TargetID, nil
}

func (s *Services) RenameCounter(ctx context.Context, userID twitchID, name, newName string) (bool, error) {
	reply, err := callLoyalty[loyaltyrpc.Reply](ctx, s, loyaltyrpc.VerbCounterRename, rpc.Call{Body: loyaltyrpc.Request{UserID: userID, Name: name, NewName: newName}})
	return reply.Found, err
}

func (s *Services) DeleteCounter(ctx context.Context, userID twitchID, name string) error {
	_, err := callLoyalty[loyaltyrpc.Reply](ctx, s, loyaltyrpc.VerbCounterDelete, rpc.Call{Body: loyaltyrpc.Request{UserID: userID, Name: name}})
	return err
}

func (s *Services) DeleteCounterEntry(ctx context.Context, userID twitchID, name string, target CounterTarget) (bool, error) {
	reply, err := callLoyalty[loyaltyrpc.Reply](ctx, s, loyaltyrpc.VerbCounterEntryDelete, rpc.Call{Body: loyaltyrpc.Request{UserID: userID, Name: name, ViewerID: target.ViewerID, Command: target.Command}})
	return reply.Found, err
}

func (s *Services) CounterEntries(ctx context.Context, userID twitchID, q CounterEntryQuery) (CounterEntryPage, error) {
	reply, err := callLoyalty[loyaltyrpc.Reply](ctx, s, loyaltyrpc.VerbCounterEntries, rpc.Call{Body: loyaltyrpc.Request{UserID: userID, Name: q.Name, Limit: q.Limit, Offset: q.Offset, Query: q.Search}})
	if err != nil {
		return CounterEntryPage{}, err
	}
	out := make([]CounterEntryView, 0, len(reply.Entries))
	for _, entry := range reply.Entries {
		value, err := counterText(entry.Value)
		if err != nil {
			return CounterEntryPage{}, err
		}
		out = append(out, CounterEntryView{
			ViewerID: entry.ViewerID, ViewerLogin: entry.ViewerLogin, ViewerName: entry.ViewerName, Command: entry.Command, Value: value,
		})
	}
	return CounterEntryPage{Rows: out, Total: reply.Total}, nil
}

func (s *Services) ImportCounterEntries(ctx context.Context, req loyaltyrpc.Request) (map[string]string, error) {
	reply, err := callLoyalty[loyaltyrpc.Reply](ctx, s, loyaltyrpc.VerbCounterImport, rpc.Call{Body: req})
	if err != nil {
		return nil, err
	}
	if !reply.Found {
		return nil, errors.New("counter unavailable")
	}
	existing := make(map[string]string, len(reply.Entries))
	for _, row := range reply.Entries {
		existing[row.ViewerID] = strconv.FormatInt(row.Value, 10)
	}
	return existing, nil
}

func (s *Services) ResolveViewerIDs(ctx context.Context, logins []string) (map[string]string, error) {
	ids := make(map[string]string, len(logins))
	for batch := range slices.Chunk(logins, outgressrpc.MaxUserLookup) {
		reply, err := s.AccountAge(ctx, outgressrpc.AccountAgeRequest{TargetLogins: batch})
		if err != nil {
			return nil, err
		}
		if reply.Error != "" {
			return nil, errors.New("viewer lookup failed")
		}
		maps.Copy(ids, reply.ViewerIDs)
	}
	return ids, nil
}
