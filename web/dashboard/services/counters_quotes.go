// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package services

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"

	modulesrpc "ItsBagelBot/internal/domain/rpc/modules"
	"ItsBagelBot/pkg/catalog"

	"ItsBagelBot/web/console/platform/rpc"
)

const defaultQuotePerm = string(catalog.PermMod)

type QuoteKind string

const (
	QuoteAddPerm  QuoteKind = "addPerm"
	QuoteEditPerm QuoteKind = "editPerm"
)

type QuotePerms struct {
	AddPerm  string `json:"addPerm"`
	EditPerm string `json:"editPerm"`
}

type QuotesView struct {
	QuotePerms
	Enabled          bool               `json:"enabled"`
	DisabledTriggers string             `json:"disabledTriggers"`
	Quotes           []modulesrpc.Quote `json:"quotes"`
}

type QuoteDraft struct {
	Text      string
	AddedBy   string
	CreatedAt string
}

type quoteState struct {
	QuotePerms
	enabled          bool
	disabledTriggers string
}

func quoteSubject(s *Services, verb string) string {
	return s.Config.Subjects.Modules + ".quote." + verb
}

func configText(configs map[string]any, key string) string {
	text, _ := configs[key].(string)
	return text
}

func (s *Services) readQuoteState(ctx context.Context, userID twitchID) (quoteState, error) {
	blob, err := s.ReadModuleBlob(ctx, userID, catalog.ModQuotes)
	if err != nil {
		return quoteState{}, err
	}
	state := quoteState{
		QuotePerms:       QuotePerms{AddPerm: configText(blob.Configs, string(QuoteAddPerm)), EditPerm: configText(blob.Configs, string(QuoteEditPerm))},
		enabled:          blob.Enabled,
		disabledTriggers: configText(blob.Configs, catalog.DisabledTriggersKey),
	}
	state.AddPerm = cmp.Or(state.AddPerm, defaultQuotePerm)
	state.EditPerm = cmp.Or(state.EditPerm, defaultQuotePerm)
	return state, nil
}

func (s *Services) quoteCall(ctx context.Context, verb string, req modulesrpc.QuoteRequest) (modulesrpc.QuoteReply, error) {
	return rpc.Request[modulesrpc.QuoteReply](ctx, s.RPC, rpc.Call{Subject: quoteSubject(s, verb), Body: req, Timeout: rpc.ReadTimeout})
}

func (s *Services) ReadQuotes(ctx context.Context, userID twitchID) (QuotesView, error) {
	var state quoteState
	var reply modulesrpc.QuoteReply
	err := inParallel(
		func() (err error) { state, err = s.readQuoteState(ctx, userID); return err },
		func() (err error) {
			reply, err = s.quoteCall(ctx, "list", modulesrpc.QuoteRequest{UserID: userID})
			return err
		},
	)
	if err != nil {
		return QuotesView{}, err
	}
	quotes := reply.Quotes
	if quotes == nil {
		quotes = []modulesrpc.Quote{}
	}
	return QuotesView{QuotePerms: state.QuotePerms, Enabled: state.enabled, DisabledTriggers: state.disabledTriggers, Quotes: quotes}, nil
}

func (s *Services) AddQuote(ctx context.Context, userID string, draft QuoteDraft) (modulesrpc.Quote, error) {
	reply, err := s.quoteCall(ctx, "add", modulesrpc.QuoteRequest{UserID: userID, Text: draft.Text, AddedBy: draft.AddedBy, CreatedAt: draft.CreatedAt})
	if err != nil {
		return modulesrpc.Quote{}, err
	}
	if reply.Quote == nil {
		return modulesrpc.Quote{}, errors.New("quote add returned no row")
	}
	return *reply.Quote, nil
}

func (s *Services) EditQuote(ctx context.Context, userID string, number uint64, draft QuoteDraft) (modulesrpc.Quote, error) {
	reply, err := s.quoteCall(ctx, "edit", modulesrpc.QuoteRequest{UserID: userID, Number: number, Text: draft.Text, CreatedAt: draft.CreatedAt})
	if err != nil {
		return modulesrpc.Quote{}, err
	}
	if !reply.Found {
		return modulesrpc.Quote{}, &rpc.Error{Message: fmt.Sprintf("quote edit: #%d does not exist", number), Code: rpc.CodeNotFound}
	}
	if reply.Quote == nil {
		return modulesrpc.Quote{}, errors.New("quote edit returned no row")
	}
	return *reply.Quote, nil
}

func (s *Services) RemoveQuote(ctx context.Context, userID string, number uint64) (bool, error) {
	reply, err := s.quoteCall(ctx, "remove", modulesrpc.QuoteRequest{UserID: userID, Number: number})
	return reply.Found, err
}

func (s *Services) SetQuotesEnabled(ctx context.Context, userID string, enabled bool) error {
	_, err := s.SetModuleEnabled(ctx, userID, catalog.ModQuotes, enabled)
	return err
}

func (s *Services) SetQuotePerm(ctx context.Context, userID string, kind QuoteKind, perm string) error {
	return s.PatchModuleConfig(ctx, userID, catalog.ModQuotes, map[string]any{string(kind): perm})
}

func (s *Services) SetQuoteDisabledTriggers(ctx context.Context, userID, raw string) (string, error) {
	def, _ := catalog.Module(catalog.ModQuotes)
	disabled := slices.Collect(maps.Keys(catalog.ParseDisabledTriggers(raw)))
	normalized := catalog.FormatDisabledTriggers(disabled, def.AllowedTriggers())
	err := s.PatchModuleConfig(ctx, userID, catalog.ModQuotes, map[string]any{catalog.DisabledTriggersKey: normalized})
	return normalized, err
}
