// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package songqueue

import (
	"cmp"
	"context"
	"slices"

	gossiprpc "ItsBagelBot/internal/domain/rpc/gossip"
	"ItsBagelBot/internal/domain/rpc/manage"
	"ItsBagelBot/internal/domain/rpc/projection"
	spotifyrpc "ItsBagelBot/internal/domain/rpc/spotify"

	"ItsBagelBot/web/console/platform/rpc"
	"ItsBagelBot/web/dashboard/services"
)

const playbackScope = "user-modify-playback-state"

type Backend interface {
	RemoveSongRequests(ctx context.Context, selection gossiprpc.SpotifyUnqueueRequest) (int, error)
	ListModules(ctx context.Context, userID string) ([]projection.ModuleView, error)
	ListModulesForEditing(ctx context.Context, userID string) ([]projection.ModuleView, error)
	PatchModule(ctx context.Context, patch services.ModulePatch) (services.ModulePatchResult, error)
	SaveDisabledTriggers(ctx context.Context, userID, moduleID string, edit services.TriggerEdit) (services.SavedTriggers, error)
	LiveRewards(ctx context.Context, userID string) services.LiveRewards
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
	Revision            int
	MissingScope        bool
	MissingSpotifyScope bool
	DuplicateTitle      bool
	NotAffiliate        bool
	Code                string
	Error               string
}

var (
	succeeded  = Result{OK: true}
	conflicted = Result{Code: "conflict"}
)

type Store struct {
	backend Backend
	userID  string
}

func NewStore(backend Backend, userID string) Store { return Store{backend: backend, userID: userID} }

func (s Store) Read(ctx context.Context) (View, error) {
	rows, err := s.backend.ListModules(ctx, s.userID)
	return rowView(rows), err
}

func (s Store) ReadLive(ctx context.Context) (View, error) {
	view, err := s.Read(ctx)
	id := view.Redeem.RewardID
	if err != nil || id == "" {
		return view, err
	}
	if remote, ok := s.backend.LiveRewards(ctx, s.userID)[services.RewardID(id)]; ok {
		reward := mirrorReward(remote, services.RewardCore{Color: view.Redeem.Reward.Color}, id)
		view.Redeem.Reward = &reward
	}
	return view, nil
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
	saved, err := s.backend.SpotifyAppSet(ctx, spotifyrpc.AppSetRequest{UserID: s.userID, ClientID: clientID, ClientSecret: clientSecret})
	if err != nil {
		return Result{Code: appSaveFailed}, err
	}
	if saved.Error != "" {
		return Result{Code: appSaveFailed}, rpc.Refusal("Spotify app storage refused", rpc.CodeUnavailable)
	}
	return succeeded, nil
}

func (s Store) ClearApp(ctx context.Context) (Result, error) {
	return replyResult(s.backend.SpotifyAppClear(ctx, s.userID))
}

func (s Store) Disconnect(ctx context.Context) (Result, error) {
	return replyResult(s.backend.SpotifyClear(ctx, s.userID))
}

func (s Store) patch(ctx context.Context, patch services.ModulePatch) (Result, error) {
	patch.UserID, patch.Name = s.userID, moduleName
	saved, err := s.backend.PatchModule(ctx, patch)
	if saved.Conflict {
		return Result{}, rpc.Refusal("module settings changed", rpc.CodeConflict)
	}
	return Result{OK: true, Revision: saved.Rev}, err
}

func (s Store) editConfig(ctx context.Context, opened *int, edit func(View) map[string]any) (Result, error) {
	view, err := s.authoritative(ctx)
	if err != nil {
		return Result{}, err
	}
	return s.patch(ctx, services.ModulePatch{IsEnabled: view.Enabled, Partial: edit(view), ExpectedRev: cmp.Or(opened, &view.Revision)})
}

func (s Store) saveForm(ctx context.Context, opened *int, edit func(View) map[string]any) (Result, error) {
	result, err := s.editConfig(ctx, opened, edit)
	if rpc.CodeOf(err) == rpc.CodeConflict {
		return conflicted, nil
	}
	return result, err
}

func (s Store) rewards() rewardFlow { return rewardFlow{backend: s.backend, userID: s.userID} }

func (s Store) SetEnabled(ctx context.Context, enabled bool) (Result, error) {
	return s.patch(ctx, services.ModulePatch{IsEnabled: enabled, Partial: map[string]any{}})
}

func (s Store) SaveSr(ctx context.Context, opened *int, sr SrConfig) (Result, error) {
	return s.saveForm(ctx, opened, func(View) map[string]any {
		return map[string]any{"sr": serializeSr(sr)}
	})
}

func (s Store) configureOnConnect(ctx context.Context, requests bool) (Result, error) {
	rows, err := s.backend.ListModulesForEditing(ctx, s.userID)
	if err != nil {
		return Result{}, err
	}
	partial := map[string]any{}
	if !requests {
		sr := rowView(rows).Sr
		sr.Enabled = false
		partial["sr"] = serializeSr(sr)
	} else if !hasSavedSr(rows) {
		partial["sr"] = serializeSr(readSr(nil))
	}
	_, revision := services.ModuleEditState(services.ModuleRow(rows, moduleName))
	return s.patch(ctx, services.ModulePatch{IsEnabled: requests, Partial: partial, ExpectedRev: &revision})
}

func (s Store) SaveLimits(ctx context.Context, opened *int, limits Limits) (Result, error) {
	depth := 0
	if limits.MaxDepth != nil {
		depth = *limits.MaxDepth
	}
	return s.saveForm(ctx, opened, func(View) map[string]any {
		return map[string]any{"quotas": quotaMap(limits.Quotas), "maxDepth": depth, "rules": limits.Rules}
	})
}

func (s Store) SetRedeemPath(ctx context.Context, opened *int, enabled, allowOffline bool) (Result, error) {
	return s.saveForm(ctx, opened, func(current View) map[string]any {
		redeem := current.Redeem
		redeem.Enabled, redeem.AllowOffline = enabled, allowOffline
		return map[string]any{"redeem": serializeRedeem(redeem)}
	})
}

func (s Store) DeleteReward(ctx context.Context, opened *int) (Result, error) {
	current, err := s.authoritative(ctx)
	if err != nil || current.Redeem.RewardID == "" {
		return succeeded, err
	}
	if opened != nil && *opened != current.Revision {
		return conflicted, nil
	}
	remote, err := s.rewards().remove(ctx, current.Redeem.RewardID)
	if err != nil || !remote.OK {
		return remote, err
	}
	return s.editConfig(ctx, nil, func(View) map[string]any {
		return map[string]any{"redeem": serializeRedeem(blankRedeem())}
	})
}

func (s Store) SaveReward(ctx context.Context, opened *int, draft services.RewardCore) (Result, error) {
	initial, err := s.authoritative(ctx)
	if err != nil {
		return Result{}, err
	}
	if opened != nil && *opened != initial.Revision {
		return conflicted, nil
	}
	save := rewardSave{draft: draft, existingID: initial.Redeem.RewardID}
	return s.rewards().save(ctx, save, func(mirrored Reward) (Result, error) {
		return s.editConfig(ctx, nil, func(latest View) map[string]any {
			redeem := latest.Redeem
			redeem.RewardID, redeem.OnRedeem, redeem.ReplyMessage, redeem.Reward = mirrored.RewardID, draft.OnRedeem, draft.ReplyMessage, &mirrored
			return map[string]any{"redeem": serializeRedeem(redeem)}
		})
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
