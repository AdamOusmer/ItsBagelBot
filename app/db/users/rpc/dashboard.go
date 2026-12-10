// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package rpc

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/nats-io/nats.go"
	"go.uber.org/zap"

	"ItsBagelBot/app/db/users/ent"
	"ItsBagelBot/app/db/users/ent/tokens"
	"ItsBagelBot/app/db/users/repository"
	"ItsBagelBot/internal/domain/i18n"
	"ItsBagelBot/internal/domain/invalidate"
	domainrpc "ItsBagelBot/internal/domain/rpc"
	usersrpc "ItsBagelBot/internal/domain/rpc/users"
	"ItsBagelBot/internal/domain/validate"
	"ItsBagelBot/pkg/bus"
	"ItsBagelBot/pkg/codec"
	"ItsBagelBot/pkg/monitor"
)

const dashboardTimeout = 3 * time.Second

type dashboardRPC struct {
	repo          *repository.Users
	invalidations *bus.Invalidations
	log           *zap.Logger
	safety        Safety
}

func SubscribeDashboard(w Wiring, prefix string) error {
	d := &dashboardRPC{
		repo:          w.Repo,
		invalidations: w.Repo.Invalidations(),
		log:           w.Log,
		safety:        w.Safety,
	}

	verbs := map[string]func(context.Context, *nats.Msg){
		"upsert_user":          d.handleUpsertUser,
		"grant_save":           d.handleGrantSave,
		"grant_has":            d.handleGrantHas,
		"active_set":           d.handleActiveSet,
		"active_get":           d.handleActiveGet,
		"status_get":           d.handleStatusGet,
		"state_get":            d.handleStateGet,
		"consent_set":          ownerWrite(d.setConsent),
		"marketing_set":        ownerWrite(d.setMarketing),
		"session_replay_set":   ownerWrite(d.setSessionReplay),
		"marketing_token_get":  d.handleMarketingTokenGet,
		"marketing_token_set":  d.handleMarketingTokenSet,
		"lifecycle_retry":      d.handleLifecycleRetry,
		"login_resolve":        d.handleLoginResolve,
		"identity_sync":        d.handleIdentitySync,
		"onboarded_set":        d.handleOnboardedSet,
		"locale_set":           d.handleLocaleSet,
		"cursor_set":           d.handleCursorSet,
		"commands_page_set":    d.handleCommandsPageSet,
		"leaderboard_page_set": d.handleLeaderboardPageSet,
		"songqueue_page_set":   d.handleSongQueuePageSet,
		"voice_get":            d.handleVoiceGet,
		"voice_safety":         d.handleVoiceSafety,
		"delete_self":          d.handleDeleteSelf,
	}
	return serveMsgVerbs(w.Within(dashboardTimeout), prefix, verbs)
}

func serveMsgVerbs(w bus.RPCWiring, prefix string, verbs map[string]func(context.Context, *nats.Msg)) error {
	for verb, fn := range verbs {
		if err := bus.ServeMsg(w, prefix+"."+verb, fn); err != nil {
			return err
		}
	}
	return nil
}

func respondErr(msg *nats.Msg, text string) {
	bus.Respond(msg, domainrpc.Refused(domainrpc.CodeInvalid, text))
}

var entNotFound = domainrpc.When(ent.IsNotFound, domainrpc.CodeNotFound)

func respondFail(msg *nats.Msg, err error, rules ...domainrpc.Rule) {
	rules = append(rules, entNotFound)
	bus.Respond(msg, domainrpc.Fail(err, rules...))
}

func respondOK(msg *nats.Msg) { bus.Respond(msg, map[string]any{"ok": true}) }

func decodeRequest[T any](msg *nats.Msg) (req T, ok bool) {
	if err := codec.Unmarshal(msg.Data, &req); err != nil {
		respondErr(msg, "bad request")
		return req, false
	}
	return req, true
}

func parseWireID(msg *nats.Msg, raw, field string) (uint64, bool) {
	id, err := strconv.ParseUint(raw, 10, 64)
	if err != nil {
		respondErr(msg, field+" must be numeric")
		return 0, false
	}
	return id, true
}

type dashboardWrite struct {
	scope invalidate.Scope
	id    uint64
	op    string
	write func(context.Context) error
}

func (d *dashboardRPC) writeThenInvalidate(ctx context.Context, msg *nats.Msg, w dashboardWrite) {
	if err := w.write(ctx); err != nil {
		d.log.Error(w.op, zap.Error(err))
		respondFail(msg, err)
		return
	}
	if w.scope != "" {
		d.invalidations.Publish(w.scope, w.id)
	}
	respondOK(msg)
}

type boolPref[T any] struct {
	scope       invalidate.Scope
	op          string
	broadcaster func(T) string
	write       func(context.Context, uint64, T) error
}

func setBoolPref[T any](d *dashboardRPC, ctx context.Context, msg *nats.Msg, p boolPref[T]) {
	req, ok := decodeRequest[T](msg)
	if !ok {
		return
	}
	id, ok := parseWireID(msg, p.broadcaster(req), "broadcaster_user_id")
	if !ok {
		return
	}
	d.writeThenInvalidate(ctx, msg, dashboardWrite{scope: p.scope, id: id, op: p.op,
		write: func(ctx context.Context) error { return p.write(ctx, id, req) }})
}

func (d *dashboardRPC) handleUpsertUser(ctx context.Context, msg *nats.Msg) {
	log := monitor.TxnLogger(ctx, d.log)
	req, ok := decodeRequest[usersrpc.UpsertUserRequest](msg)
	if !ok {
		return
	}
	id, ok := parseWireID(msg, req.UserID, "user_id")
	if !ok {
		return
	}

	email := fmt.Sprintf("%d@twitch.tv", id)

	if err := d.repo.Register(ctx, repository.Registration{ID: id, Username: req.Username, DisplayName: req.DisplayName, Email: email}); err != nil {
		log.Error("upsert_user register", zap.Error(err))
		respondFail(msg, err)
		return
	}

	// Best effort: must never bounce a login or log the address.
	if req.Email != "" {
		if err := d.repo.SetContactEmail(ctx, id, req.Email); err != nil {
			log.Warn("upsert_user contact email store failed",
				zap.Uint64("user_id", id), zap.Error(err))
		}
	}

	respondOK(msg)
}

func (d *dashboardRPC) handleGrantSave(ctx context.Context, msg *nats.Msg) {
	req, ok := decodeRequest[usersrpc.GrantSaveRequest](msg)
	if !ok {
		return
	}
	id, ok := parseWireID(msg, req.BroadcasterUserID, "broadcaster_user_id")
	if !ok {
		return
	}

	d.writeThenInvalidate(ctx, msg, dashboardWrite{scope: invalidate.ScopeGrant, id: id, op: "grant_save",
		write: func(ctx context.Context) error {
			write := repository.TokenWrite{
				UserID: id, Type: tokens.TypeUserToken, Platform: tokens.PlatformTwitch,
				AccessToken: []byte(req.AccessToken), RefreshToken: []byte(req.RefreshToken), Scopes: req.Scopes,
				ReplaceScopes: true,
			}
			if err := d.repo.UpsertToken(ctx, write); err != nil {
				return err
			}
			return d.repo.ResumeAfterReconnect(ctx, id)
		}})
}

func (d *dashboardRPC) handleGrantHas(ctx context.Context, msg *nats.Msg) {
	req, ok := decodeRequest[usersrpc.GrantHasRequest](msg)
	if !ok {
		return
	}
	id, ok := parseWireID(msg, req.BroadcasterUserID, "broadcaster_user_id")
	if !ok {
		return
	}

	token, err := d.repo.Token(ctx, id, tokens.TypeUserToken, tokens.PlatformTwitch)
	hasGrant := err == nil && len(token.AccessToken) > 0
	bus.Respond(msg, map[string]any{"has_grant": hasGrant})
}

func (d *dashboardRPC) handleActiveSet(ctx context.Context, msg *nats.Msg) {
	setBoolPref(d, ctx, msg, boolPref[usersrpc.ActiveSetRequest]{op: "active_set",
		broadcaster: func(r usersrpc.ActiveSetRequest) string { return r.BroadcasterUserID },
		write: func(ctx context.Context, id uint64, r usersrpc.ActiveSetRequest) error {
			return d.repo.SetActiveNow(ctx, id, r.Active)
		}})
}

func (d *dashboardRPC) handleActiveGet(ctx context.Context, msg *nats.Msg) {
	d.readView(ctx, msg, func(_ usersrpc.StateGetRequest, view repository.UserView) map[string]any {
		return map[string]any{"active": view.IsActive}
	})
}

func (d *dashboardRPC) handleStatusGet(ctx context.Context, msg *nats.Msg) {
	d.readView(ctx, msg, func(_ usersrpc.StateGetRequest, view repository.UserView) map[string]any {
		return map[string]any{"status": view.Status, "onboarded": view.Onboarded}
	})
}

func (d *dashboardRPC) handleStateGet(ctx context.Context, msg *nats.Msg) {
	d.readView(ctx, msg, func(req usersrpc.StateGetRequest, view repository.UserView) map[string]any {
		state := map[string]any{
			"active":                      view.IsActive,
			"lifecycle":                   view.Lifecycle,
			"state_revision":              view.StateRevision,
			"account_created_at":          view.AccountCreatedAt,
			"username":                    view.Username,
			"display_name":                view.DisplayName,
			"status":                      view.Status,
			"onboarded":                   view.Onboarded,
			"alpha":                       view.Alpha,
			"terms_version":               view.TermsVersion,
			"marketing_status":            view.MarketingStatus,
			"session_replay":              view.SessionReplay,
			"marketing_reachable":         view.MarketingReachable,
			"locale":                      view.Locale,
			"custom_cursor":               view.CustomCursor,
			"commands_page_hidden":        view.CommandsPageHidden,
			"leaderboard_page_hidden":     view.LeaderboardPageHidden,
			"songqueue_page_hidden":       view.SongQueuePageHidden,
			"creator_code":                view.CreatorCode,
			"expires_at":                  view.SubscriptionExpiresAt,
			"source":                      view.SubscriptionSource,
			"subscription_ref":            view.SubscriptionRef,
			"subscription_cancel_pending": view.SubscriptionCancelPending,
			"subscription_payment_failed": view.SubscriptionPaymentFailed,
		}
		if req.IncludeMaskedEmail {
			state["masked_email"] = d.maskedContactEmail(ctx, view.ID)
		}
		return state
	})
}

func (d *dashboardRPC) handleLoginResolve(ctx context.Context, msg *nats.Msg) {
	req, ok := decodeRequest[usersrpc.LoginResolveRequest](msg)
	if !ok {
		return
	}

	id, err := d.repo.IDByUsername(ctx, req.Login)
	if err != nil {
		respondFail(msg, err, domainrpc.Is(validate.ErrUsernameInvalid, domainrpc.CodeInvalid))
		return
	}
	view, err := d.repo.Get(ctx, id)
	if err != nil {
		respondFail(msg, err)
		return
	}
	bus.Respond(msg, map[string]any{
		"user_id":      strconv.FormatUint(view.ID, 10),
		"username":     view.Username,
		"display_name": view.DisplayName,
	})
}

func (d *dashboardRPC) handleIdentitySync(ctx context.Context, msg *nats.Msg) {
	req, ok := decodeRequest[usersrpc.IdentitySyncRequest](msg)
	if !ok {
		return
	}
	id, ok := parseWireID(msg, req.UserID, "user_id")
	if !ok {
		return
	}

	prior, err := d.repo.SyncIdentity(ctx, id, req.Username, req.DisplayName)
	if err != nil {
		respondFail(msg, err, domainrpc.Is(validate.ErrUsernameInvalid, domainrpc.CodeInvalid))
		return
	}
	if prior != "" {
		d.invalidations.Publish(invalidate.ScopeRename, id, strings.ToLower(strings.TrimSpace(req.Username)), prior)
	}
	bus.Respond(msg, usersrpc.IdentitySyncReply{Renamed: prior != "", PriorUsername: prior})
}

func (d *dashboardRPC) readView(ctx context.Context, msg *nats.Msg, render func(usersrpc.StateGetRequest, repository.UserView) map[string]any) {
	req, ok := decodeRequest[usersrpc.StateGetRequest](msg)
	if !ok {
		return
	}
	id, ok := parseWireID(msg, req.BroadcasterUserID, "broadcaster_user_id")
	if !ok {
		return
	}

	view, err := d.repo.Get(ctx, id)
	if err != nil {
		respondFail(msg, err)
		return
	}
	bus.Respond(msg, render(req, view))
}

func (d *dashboardRPC) handleOnboardedSet(ctx context.Context, msg *nats.Msg) {
	setBoolPref(d, ctx, msg, boolPref[usersrpc.OnboardedSetRequest]{op: "onboarded_set",
		broadcaster: func(r usersrpc.OnboardedSetRequest) string { return r.BroadcasterUserID },
		write: func(ctx context.Context, id uint64, r usersrpc.OnboardedSetRequest) error {
			return d.repo.SetOnboarded(ctx, id, r.Onboarded)
		}})
}

func (d *dashboardRPC) handleLocaleSet(ctx context.Context, msg *nats.Msg) {
	req, ok := decodeRequest[usersrpc.LocaleSetRequest](msg)
	if !ok {
		return
	}
	id, ok := parseWireID(msg, req.BroadcasterUserID, "broadcaster_user_id")
	if !ok {
		return
	}
	if !i18n.Supported(req.Locale) {
		respondErr(msg, "unsupported locale")
		return
	}

	d.writeThenInvalidate(ctx, msg, dashboardWrite{scope: invalidate.ScopeLocale, id: id, op: "locale_set",
		write: func(ctx context.Context) error { return d.repo.SetLocale(ctx, id, req.Locale) }})
}

func (d *dashboardRPC) handleCursorSet(ctx context.Context, msg *nats.Msg) {
	setBoolPref(d, ctx, msg, boolPref[usersrpc.CursorSetRequest]{op: "cursor_set",
		broadcaster: func(r usersrpc.CursorSetRequest) string { return r.BroadcasterUserID },
		write: func(ctx context.Context, id uint64, r usersrpc.CursorSetRequest) error {
			return d.repo.SetCustomCursor(ctx, id, r.CustomCursor)
		}})
}

type pagePref[T any] struct {
	page   repository.PublicPage
	target func(T) (id string, hidden bool)
}

func setPageHidden[T any](d *dashboardRPC, ctx context.Context, msg *nats.Msg, p pagePref[T]) {
	setBoolPref(d, ctx, msg, boolPref[T]{scope: string(p.page) + "_page", op: string(p.page) + "_page_set",
		broadcaster: func(r T) string { id, _ := p.target(r); return id },
		write: func(ctx context.Context, id uint64, r T) error {
			_, hidden := p.target(r)
			return d.repo.SetPageHidden(ctx, id, p.page, hidden)
		}})
}

func (d *dashboardRPC) handleCommandsPageSet(ctx context.Context, msg *nats.Msg) {
	setPageHidden(d, ctx, msg, pagePref[usersrpc.CommandsPageSetRequest]{repository.PageCommands, func(r usersrpc.CommandsPageSetRequest) (string, bool) {
		return r.BroadcasterUserID, r.Hidden
	}})
}

func (d *dashboardRPC) handleLeaderboardPageSet(ctx context.Context, msg *nats.Msg) {
	setPageHidden(d, ctx, msg, pagePref[usersrpc.LeaderboardPageSetRequest]{repository.PageLeaderboard, func(r usersrpc.LeaderboardPageSetRequest) (string, bool) {
		return r.BroadcasterUserID, r.Hidden
	}})
}

func (d *dashboardRPC) handleSongQueuePageSet(ctx context.Context, msg *nats.Msg) {
	setPageHidden(d, ctx, msg, pagePref[usersrpc.SongQueuePageSetRequest]{repository.PageSongQueue, func(r usersrpc.SongQueuePageSetRequest) (string, bool) {
		return r.BroadcasterUserID, r.Hidden
	}})
}

func (d *dashboardRPC) handleDeleteSelf(ctx context.Context, msg *nats.Msg) {
	req, ok := decodeRequest[usersrpc.DeleteSelfRequest](msg)
	if !ok {
		return
	}
	id, ok := parseWireID(msg, req.UserID, "user_id")
	if !ok {
		return
	}

	log := monitor.TxnLogger(ctx, d.log)
	delegateIDs, err := d.repo.DeleteDelegationsByOwner(ctx, id)
	if err != nil {
		log.Error("delete_self delegations", zap.Error(err))
		respondFail(msg, err)
		return
	}
	for _, delID := range delegateIDs {
		d.invalidations.Publish(invalidate.ScopeDelegation, delID)
	}
	if err := d.repo.Delete(ctx, id); err != nil {
		log.Error("delete_self user", zap.Error(err))
		respondFail(msg, err)
		return
	}

	respondOK(msg)
}

func (d *dashboardRPC) handleLifecycleRetry(ctx context.Context, msg *nats.Msg) {
	req, ok := decodeRequest[usersrpc.StateGetRequest](msg)
	if !ok {
		return
	}
	id, ok := parseWireID(msg, req.BroadcasterUserID, "broadcaster_user_id")
	if !ok {
		return
	}
	view, err := d.repo.Get(ctx, id)
	if err != nil {
		respondFail(msg, err)
		return
	}
	rep, err := d.repo.Lifecycle(ctx, usersrpc.LifecycleRequest{UserID: id, AccountCreatedAt: view.AccountCreatedAt, Action: "retry"})
	if err != nil {
		respondFail(msg, err)
		return
	}
	bus.Respond(msg, rep)
}
