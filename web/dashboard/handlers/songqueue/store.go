// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package songqueue

import (
	"context"
	"slices"

	gossiprpc "ItsBagelBot/internal/domain/rpc/gossip"
	"ItsBagelBot/internal/domain/rpc/manage"
	"ItsBagelBot/internal/domain/rpc/projection"
	spotifyrpc "ItsBagelBot/internal/domain/rpc/spotify"
	"ItsBagelBot/pkg/catalog"

	"ItsBagelBot/web/dashboard/platform/rpc"
	"ItsBagelBot/web/dashboard/services"
)

const playbackScope = "user-modify-playback-state"

type Backend interface {
	services.ModuleWriter
	ListModules(ctx context.Context, userID string) ([]projection.ModuleView, error)
	SongqueueRewardCall(ctx context.Context, verb string, request manage.RewardRequest) (manage.RewardReply, error)
	SongqueueEnsureOptionalEventSub(ctx context.Context, broadcasterID string) error
	SpotifyStatus(ctx context.Context, userID string) (spotifyrpc.RefreshTokenStatusReply, error)
	SpotifyAppStatus(ctx context.Context, userID string) (spotifyrpc.AppStatusReply, error)
	SpotifyExchange(ctx context.Context, request gossiprpc.Request) (gossiprpc.SpotifyExchangeReply, error)
	SpotifyAppSet(ctx context.Context, request spotifyrpc.AppSetRequest) (spotifyrpc.RefreshTokenMutateReply, error)
	SpotifyAppClear(ctx context.Context, userID string) (spotifyrpc.RefreshTokenMutateReply, error)
	SpotifyClear(ctx context.Context, userID string) (spotifyrpc.RefreshTokenMutateReply, error)
	SpotifyNext(ctx context.Context, userID string) (gossiprpc.SpotifyPlayerReply, error)
}

type Result struct {
	OK                  bool
	MissingScope        bool
	MissingSpotifyScope bool
	DuplicateTitle      bool
	NotAffiliate        bool
	Code                string
	Error               string
}

var succeeded = Result{OK: true}

type Store struct {
	backend Backend
	userID  string
}

func NewStore(backend Backend, userID string) Store { return Store{backend: backend, userID: userID} }

func (s Store) Read(ctx context.Context) (View, error) {
	rows, err := s.backend.ListModules(ctx, s.userID)
	return rowView(rows), err
}

func (s Store) authoritative(ctx context.Context) (View, error) {
	rows, err := s.backend.ListModulesForEditing(ctx, s.userID)
	return rowView(rows), err
}

func (s Store) Grant(ctx context.Context) Grant {
	status, err := s.backend.SpotifyStatus(ctx, s.userID)
	if err != nil {
		return Grant{Scopes: []string{}, Unknown: true}
	}
	scopes := status.Scopes
	if scopes == nil {
		scopes = []string{}
	}
	return Grant{Connected: status.Present, Scopes: scopes, NeedsReconnect: status.NeedsReconnect}
}

func (s Store) App(ctx context.Context) App {
	status, err := s.backend.SpotifyAppStatus(ctx, s.userID)
	if err != nil {
		return App{}
	}
	return App{Present: status.Present, ClientID: status.ClientID}
}

func replyResult(reply spotifyrpc.RefreshTokenMutateReply, err error) (Result, error) {
	if err != nil {
		return Result{}, err
	}
	if reply.Error != "" {
		return Result{Error: reply.Error}, nil
	}
	return succeeded, nil
}

func (s Store) SaveApp(ctx context.Context, clientID, clientSecret string) (Result, error) {
	app := gossiprpc.SpotifyApp{ClientID: clientID, ClientSecret: clientSecret}
	reply, err := s.backend.SpotifyExchange(ctx, gossiprpc.Request{ChannelID: s.userID, SpotifyApp: &app})
	if err != nil {
		return Result{}, err
	}
	if reply.Error == gossiprpc.SpotifyCodeInvalidClient {
		return Result{Code: reply.Error}, nil
	}
	if !reply.AppAccepted || reply.Error != "" {
		return Result{}, rpc.Refusal("Spotify app validation unavailable", rpc.CodeUnavailable)
	}
	return replyResult(s.backend.SpotifyAppSet(ctx, spotifyrpc.AppSetRequest{UserID: s.userID, ClientID: clientID, ClientSecret: clientSecret}))
}

func (s Store) ClearApp(ctx context.Context) (Result, error) {
	return replyResult(s.backend.SpotifyAppClear(ctx, s.userID))
}

func (s Store) Disconnect(ctx context.Context) (Result, error) {
	return replyResult(s.backend.SpotifyClear(ctx, s.userID))
}

func (s Store) edit(ctx context.Context, change services.ModuleConfigEdit) (Result, error) {
	change.UserID, change.Name = s.userID, moduleName
	err := change.Apply(ctx, s.backend)
	return Result{OK: err == nil}, err
}

func (s Store) rewards() rewardFlow { return rewardFlow{backend: s.backend, userID: s.userID} }

func (s Store) SetEnabled(ctx context.Context, enabled bool) (Result, error) {
	result, err := s.backend.PatchModule(ctx, services.ModulePatch{UserID: s.userID, Name: moduleName, IsEnabled: enabled, Partial: map[string]any{}})
	if result.Conflict {
		return Result{}, rpc.Refusal("module settings changed", rpc.CodeConflict)
	}
	return Result{OK: err == nil}, err
}

func (s Store) SaveSr(ctx context.Context, sr SrConfig) (Result, error) {
	return s.edit(ctx, services.ModuleConfigEdit{Partial: map[string]any{"sr": serializeSr(sr)}})
}

func (s Store) EnableOnConnect(ctx context.Context) (Result, error) {
	return s.edit(ctx, services.ModuleConfigEdit{Rebase: enableRequests})
}

func enableRequests(row projection.ModuleView, patch *services.ModulePatch) error {
	patch.IsEnabled = true
	patch.Partial = map[string]any{}
	if asMap(asMap(configsOf(row))["sr"]) == nil {
		patch.Partial["sr"] = serializeSr(readSr(nil))
	}
	return nil
}

func (s Store) SaveLimits(ctx context.Context, quotas Quotas, maxDepth *int) (Result, error) {
	depth := 0
	if maxDepth != nil {
		depth = *maxDepth
	}
	return s.edit(ctx, services.ModuleConfigEdit{Partial: map[string]any{"quotas": quotaMap(quotas), "maxDepth": depth}})
}

func (s Store) SaveDisabledTriggers(ctx context.Context, raw string) (Result, error) {
	def, _ := catalog.Module(catalog.ModSongqueue)
	disabled := make([]string, 0)
	for name := range catalog.ParseDisabledTriggers(raw) {
		disabled = append(disabled, name)
	}
	slices.Sort(disabled)
	normalized := catalog.FormatDisabledTriggers(disabled, def.AllowedTriggers())
	return s.edit(ctx, services.ModuleConfigEdit{Partial: map[string]any{catalog.DisabledTriggersKey: normalized}})
}

func (s Store) SetRedeemPath(ctx context.Context, enabled, allowOffline bool) (Result, error) {
	return s.editRedeem(ctx, nil, func(redeem *RedeemConfig) {
		redeem.Enabled, redeem.AllowOffline = enabled, allowOffline
	})
}

func (s Store) DeleteReward(ctx context.Context) (Result, error) {
	current, err := s.authoritative(ctx)
	if err != nil || current.Redeem.RewardID == "" {
		return succeeded, err
	}
	remote, err := s.rewards().remove(ctx, current.Redeem.RewardID)
	if err != nil || !remote.OK {
		return remote, err
	}
	return s.editRedeem(ctx, &current.Redeem.RewardID, func(redeem *RedeemConfig) {
		*redeem = blankRedeem()
	})
}

func (s Store) editRedeem(ctx context.Context, expected *string, update func(*RedeemConfig)) (Result, error) {
	return s.edit(ctx, services.ModuleConfigEdit{Rebase: func(row projection.ModuleView, patch *services.ModulePatch) error {
		redeem := readRedeem(asMap(configsOf(row))["redeem"])
		if expected != nil && redeem.RewardID != *expected {
			return rpc.Refusal("reward changed", rpc.CodeConflict)
		}
		update(&redeem)
		patch.Partial = map[string]any{"redeem": serializeRedeem(redeem)}
		return nil
	}})
}

func (s Store) SaveReward(ctx context.Context, draft services.RewardCore) (Result, error) {
	initial, err := s.authoritative(ctx)
	if err != nil {
		return Result{}, err
	}
	save := rewardSave{draft: draft, existingID: initial.Redeem.RewardID}
	return s.rewards().save(ctx, save, func(mirrored Reward) error {
		_, err := s.editRedeem(ctx, &save.existingID, func(redeem *RedeemConfig) {
			redeem.RewardID, redeem.OnRedeem, redeem.ReplyMessage, redeem.Reward = mirrored.RewardID, draft.OnRedeem, draft.ReplyMessage, &mirrored
		})
		return err
	})
}

func (s Store) Skip(ctx context.Context) (Result, error) {
	grant := s.Grant(ctx)
	if len(grant.Scopes) > 0 && !slices.Contains(grant.Scopes, playbackScope) {
		return Result{MissingSpotifyScope: true}, nil
	}
	reply, err := s.backend.SpotifyNext(ctx, s.userID)
	if err != nil {
		return Result{}, err
	}
	if reply.Error == "" {
		return succeeded, nil
	}
	code := reply.Code
	if code == "" {
		code = "failed"
	}
	return Result{MissingSpotifyScope: reply.Code == gossiprpc.SpotifyCodeScope, Code: code}, nil
}
