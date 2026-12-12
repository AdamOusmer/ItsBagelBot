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
	"time"

	loyaltyrpc "ItsBagelBot/internal/domain/rpc/loyalty"
	outgressrpc "ItsBagelBot/internal/domain/rpc/outgress"

	"ItsBagelBot/web/dashboard/platform/rpc"
)

const (
	loyaltyTimeout = 4 * time.Second

	verbCounterGet         = "counter.get"
	verbCounterList        = "counter.list"
	verbCounterCreate      = "counter.create"
	verbCounterSet         = "counter.set"
	verbCounterRename      = "counter.rename"
	verbCounterDelete      = "counter.delete"
	verbCounterEntryDelete = "counter.entry.delete"
	verbCounterEntries     = "counter.entries"
)

type CounterScope string

const (
	ScopeChannel       CounterScope = "channel"
	ScopeViewer        CounterScope = "viewer"
	ScopeCommand       CounterScope = "command"
	ScopeViewerCommand CounterScope = "viewer_command"
)

var counterScopes = []CounterScope{ScopeChannel, ScopeViewer, ScopeCommand, ScopeViewerCommand}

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
	return slices.Contains(counterScopes, CounterScope(raw))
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
	if !slices.Contains(counterScopes, scope) {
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

func (s *Services) loyalty(ctx context.Context, verb string, req loyaltyrpc.Request) (loyaltyrpc.Reply, error) {
	return rpc.Request[loyaltyrpc.Reply](ctx, s.RPC, rpc.Call{Subject: s.Config.Subjects.Loyalty + "." + verb, Body: req, Timeout: loyaltyTimeout})
}

func (s *Services) ListCounters(ctx context.Context, userID twitchID) ([]CounterDef, error) {
	reply, err := s.loyalty(ctx, verbCounterList, loyaltyrpc.Request{UserID: userID})
	if err != nil {
		return nil, err
	}
	return counterDefs(reply.Counters)
}

func (s *Services) CreateCounter(ctx context.Context, userID twitchID, name string, scope CounterScope) (CounterDef, error) {
	reply, err := s.loyalty(ctx, verbCounterCreate, loyaltyrpc.Request{UserID: userID, Name: name, Scope: string(scope)})
	if err != nil {
		return CounterDef{}, err
	}
	if reply.Counter == nil {
		return CounterDef{}, errors.New("empty counter reply")
	}
	return counterDef(*reply.Counter)
}

func (s *Services) SetCounter(ctx context.Context, userID twitchID, write CounterWrite) (bool, error) {
	reply, err := s.loyalty(ctx, verbCounterSet, loyaltyrpc.Request{
		UserID:        userID,
		Name:          write.Name,
		CounterValue:  write.Value,
		ViewerID:      write.Target.ViewerID,
		Command:       write.Target.Command,
		ViewerLogin:   write.Target.ViewerLogin,
		RequireTarget: write.Target.ViewerID != "" || write.Target.Command != "",
	})
	return reply.Found, err
}

func (s *Services) GetCounter(ctx context.Context, userID twitchID, name string) (*CounterDef, error) {
	reply, err := s.loyalty(ctx, verbCounterGet, loyaltyrpc.Request{UserID: userID, Name: name})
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
	reply, err := s.loyalty(ctx, verbCounterRename, loyaltyrpc.Request{UserID: userID, Name: name, NewName: newName})
	return reply.Found, err
}

func (s *Services) DeleteCounter(ctx context.Context, userID twitchID, name string) error {
	_, err := s.loyalty(ctx, verbCounterDelete, loyaltyrpc.Request{UserID: userID, Name: name})
	return err
}

func (s *Services) DeleteCounterEntry(ctx context.Context, userID twitchID, name string, target CounterTarget) (bool, error) {
	reply, err := s.loyalty(ctx, verbCounterEntryDelete, loyaltyrpc.Request{UserID: userID, Name: name, ViewerID: target.ViewerID, Command: target.Command})
	return reply.Found, err
}

func (s *Services) CounterEntries(ctx context.Context, userID twitchID, name string, limit int) ([]CounterEntryView, error) {
	reply, err := s.loyalty(ctx, verbCounterEntries, loyaltyrpc.Request{UserID: userID, Name: name, Limit: limit})
	if err != nil {
		return nil, err
	}
	out := make([]CounterEntryView, 0, len(reply.Entries))
	for _, entry := range reply.Entries {
		value, err := counterText(entry.Value)
		if err != nil {
			return nil, err
		}
		out = append(out, CounterEntryView{
			ViewerID: entry.ViewerID, ViewerLogin: entry.ViewerLogin, ViewerName: entry.ViewerName, Command: entry.Command, Value: value,
		})
	}
	return out, nil
}

func (s *Services) ImportCounterEntries(ctx context.Context, req loyaltyrpc.Request) (map[string]string, error) {
	reply, err := s.loyalty(ctx, loyaltyrpc.VerbCounterImport, req)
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
