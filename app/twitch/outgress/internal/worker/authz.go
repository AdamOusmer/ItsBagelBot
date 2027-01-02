// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package worker

import (
	usersrpc "ItsBagelBot/internal/domain/rpc/users"
	"context"
	"errors"
	"strconv"
	"time"

	"ItsBagelBot/app/twitch/outgress/internal/twitch"
	"ItsBagelBot/internal/domain/event/eventsub"
	"ItsBagelBot/internal/domain/rpc/manage"
	"ItsBagelBot/internal/utils"
	"ItsBagelBot/pkg/bus"
	"ItsBagelBot/pkg/codec"
	"ItsBagelBot/pkg/monitor"

	"go.uber.org/zap"
)

var errBotAuthRevoked = errors.New("bot account authorization revoked")

type authzUser struct {
	UserID     string    `json:"user_id"`
	UserLogin  string    `json:"user_login"`
	EventID    string    `json:"event_id"`
	ObservedAt time.Time `json:"observed_at"`
}

type authzSubRevoked struct {
	BroadcasterID  string    `json:"broadcaster_id"`
	Type           string    `json:"type"`
	Status         string    `json:"status"`
	SubscriptionID string    `json:"subscription_id"`
	UserID         string    `json:"user_id"`
	EventID        string    `json:"event_id"`
	ObservedAt     time.Time `json:"observed_at"`
}

func (w *Worker) HandleAuthzGranted(msg *bus.Message) error {
	ctx := msg.Context()
	ev, ok := w.decodeAuthzUser(ctx, msg)
	if !ok {
		return nil
	}

	if w.lifecycleNC != nil {
		return w.observeGrant(ctx, grantObservation{userID: ev.UserID, action: usersrpc.LifecycleGrantRestored, eventID: ev.EventID, observedAt: ev.ObservedAt, provider: true})
	}
	ch, found, err := w.registry.Get(ctx, ev.UserID)
	if err != nil {
		return err
	}
	if !found || !ch.Enabled {
		return nil
	}

	w.clearGrantDead(ctx, ev.UserID, ch)

	if !reenrollableSubState(ch.SubState) {
		return nil
	}
	return w.reenrollAfterGrant(ctx, ev, ch)
}

func (w *Worker) decodeAuthzUser(ctx context.Context, msg *bus.Message) (authzUser, bool) {
	var ev authzUser
	if err := codec.Unmarshal(msg.Payload, &ev); err != nil || ev.UserID == "" {
		monitor.TxnLogger(ctx, w.log).Error("dropping malformed authz user event",
			zap.String("uuid", msg.UUID), zap.Error(err))
		return authzUser{}, false
	}
	return ev, true
}

func (w *Worker) reenrollAfterGrant(ctx context.Context, ev authzUser, ch manage.Channel) error {
	if blockedChannel(ch) {
		w.setChannelActive(ctx, ev.UserID, true)
	}

	monitor.TxnLogger(ctx, w.log).Info("authorization granted, re-enrolling eventsubs",
		zap.String("broadcaster_id", ev.UserID),
		zap.String("user_login", ev.UserLogin),
		zap.String("prior_sub_state", string(ch.SubState)))

	_ = w.registry.SetSubState(ctx, ev.UserID, manage.SubPending, "")
	return w.enableEventSubs(ctx, enrollment{broadcasterID: ev.UserID, conduitID: w.conduitID})
}

func reenrollableSubState(state manage.SubState) bool {
	switch state {
	case manage.SubRevoked, manage.SubChatBanned, manage.SubFailing, manage.SubPending:
		return true
	}
	return false
}

func (w *Worker) HandleAuthzRevoked(msg *bus.Message) error {
	ctx := msg.Context()
	ev, ok := w.decodeAuthzUser(ctx, msg)
	if !ok {
		return nil
	}

	if ev.UserID == w.botID {
		monitor.TxnLogger(ctx, w.log).Error("BOT ACCOUNT authorization revoked, chat send and chat reads will fail until the bot re-authorizes",
			zap.String("bot_id", w.botID))
		noticeError(ctx, errBotAuthRevoked)
		return nil
	}
	if w.lifecycleNC != nil {
		return w.observeGrant(ctx, grantObservation{userID: ev.UserID, action: usersrpc.LifecycleGrantMissing, eventID: ev.EventID, observedAt: ev.ObservedAt, provider: true})
	}
	return w.blockChannel(ctx, ev.UserID, blockRevoked.because("authorization_revoked"))
}

func (w *Worker) HandleAuthzSubRevoked(msg *bus.Message) error {
	ctx := msg.Context()
	log := monitor.TxnLogger(ctx, w.log)

	var ev authzSubRevoked
	if err := codec.Unmarshal(msg.Payload, &ev); err != nil || ev.BroadcasterID == "" {
		log.Error("dropping malformed authz.subrevoked event", zap.Error(err))
		return nil
	}

	if ev.BroadcasterID == w.botID {
		log.Error("subscription carrying the bot's own authorization revoked",
			zap.String("type", ev.Type), zap.String("status", ev.Status))
		return nil
	}

	if w.lifecycleNC != nil {
		valid, err := w.admitSubscriptionRevocation(ctx, ev)
		if err != nil {
			return err
		}
		if !valid {
			return nil
		}
	}

	return w.applySubscriptionRevocation(ctx, ev)
}

func (w *Worker) applySubscriptionRevocation(ctx context.Context, ev authzSubRevoked) error {
	reason := ev.Status + ": " + ev.Type
	switch {
	case consentRevokedStatus(ev.Status) && ev.UserID != w.botID:
		if w.lifecycleNC != nil {
			return w.observeGrant(ctx, grantObservation{userID: ev.BroadcasterID, action: usersrpc.LifecycleGrantMissing, eventID: ev.EventID, observedAt: ev.ObservedAt, provider: true})
		}
		return w.blockChannel(ctx, ev.BroadcasterID, blockRevoked.because(reason))
	case ev.Status == statusChatUserBanned:
		if w.lifecycleNC != nil {
			return w.observeChatRevocation(ctx, ev)
		}

		return w.blockChannel(ctx, ev.BroadcasterID, blockBanned.because(reason))
	default:
		return w.markSubDropped(ctx, ev)
	}
}

const statusChatUserBanned = "chat_user_banned"

func consentRevokedStatus(status string) bool {
	return status == "authorization_revoked" || status == "user_removed"
}

type blockade struct {
	state  manage.SubState
	notice notice
	reason string
}

var (
	blockRevoked = blockade{state: manage.SubRevoked, notice: noticeRevoked}
	blockBanned  = blockade{state: manage.SubChatBanned, notice: noticeBanned}
)

func (b blockade) because(reason string) blockade {
	b.reason = reason
	return b
}

func (w *Worker) blockChannel(ctx context.Context, broadcasterID string, b blockade) error {
	ch, found, err := w.registry.Get(ctx, broadcasterID)
	if err != nil {
		return err
	}
	if !found {
		return nil
	}
	return w.applyBlock(ctx, broadcasterID, b, ch.SubState)
}

func (w *Worker) blockChannelFrom(ctx context.Context, broadcasterID string, b blockade, priorState manage.SubState) error {
	return w.applyBlock(ctx, broadcasterID, b, priorState)
}

func (w *Worker) applyBlock(ctx context.Context, broadcasterID string, b blockade, priorState manage.SubState) error {
	if w.lifecycleNC != nil {
		return w.observeGrant(ctx, grantObservation{userID: broadcasterID, action: usersrpc.LifecycleGrantMissing, eventID: b.reason})
	}
	if alreadyBlockedState(priorState, b) {
		return w.registry.SetSubState(ctx, broadcasterID, b.state, b.reason)
	}

	if err := w.registry.SetSubState(ctx, broadcasterID, b.state, b.reason); err != nil {
		return err
	}
	if err := w.markBlockedNow(ctx, broadcasterID); err != nil {
		return err
	}
	w.log.Warn("channel blocked until the streamer acts",
		zap.String("broadcaster_id", broadcasterID),
		zap.String("state", string(b.state)),
		zap.String("reason", b.reason))

	w.setChannelActive(ctx, broadcasterID, false)
	w.notifyBlock(ctx, broadcasterID, b)
	return nil
}

func (w *Worker) markBlockedNow(ctx context.Context, broadcasterID string) error {
	return w.registry.MarkBlocked(ctx, manage.Channel{BroadcasterID: broadcasterID})
}

func (w *Worker) notifyBlock(ctx context.Context, broadcasterID string, b blockade) {
	if w.reauth == nil {
		return
	}
	w.reauth.Notify(ctx, broadcasterID, b.notice, w.blockEpisode(ctx, broadcasterID))
}

func (w *Worker) blockEpisode(ctx context.Context, broadcasterID string) time.Time {
	ch, found, err := w.registry.Get(ctx, broadcasterID)
	if err != nil || !found {
		return time.Time{}
	}
	return ch.BlockedAt
}

func alreadyBlocked(ch manage.Channel, b blockade) bool {
	return alreadyBlockedState(ch.SubState, b)
}

func alreadyBlockedState(state manage.SubState, b blockade) bool {
	return state == b.state || state == manage.SubRevoked
}

func blockedChannel(ch manage.Channel) bool {
	return blockedState(ch.SubState)
}

func blockedState(state manage.SubState) bool {
	return state == manage.SubRevoked || state == manage.SubChatBanned
}

func (w *Worker) setChannelActive(ctx context.Context, broadcasterID string, active bool) {
	if w.reauth == nil {
		return
	}
	if err := w.reauth.SetActive(ctx, broadcasterID, active); err != nil {
		w.log.Warn("channel active flag not updated",
			zap.String("broadcaster_id", broadcasterID),
			zap.Bool("active", active),
			zap.Error(err))
	}
}

func (w *Worker) markSubDropped(ctx context.Context, ev authzSubRevoked) error {
	ch, found, err := w.registry.Get(ctx, ev.BroadcasterID)
	if err != nil {
		return err
	}
	if !found || blockedChannel(ch) {
		return nil
	}

	if err := w.registry.SetSubState(ctx, ev.BroadcasterID, manage.SubFailing, ev.Status+": "+ev.Type); err != nil {
		return err
	}
	w.log.Error("eventsub subscription revoked for a bot-side fault",
		zap.String("broadcaster_id", ev.BroadcasterID),
		zap.String("type", ev.Type),
		zap.String("status", ev.Status))
	return nil
}

func (w *Worker) EnsureClientEventSubs(ctx context.Context) {
	clientID := w.twitch.ClientID()
	if clientID == "" {
		w.log.Warn("client id not configured, skipping user.authorization subscriptions")
		return
	}

	for attempt := 1; ctx.Err() == nil; attempt++ {
		if w.tryCreateClientEventSubs(ctx, clientID, attempt) {
			return
		}
		if utils.Sleep(ctx, backoffDelay(attempt)) != nil {
			return
		}
	}
}

func (w *Worker) tryCreateClientEventSubs(ctx context.Context, clientID string, attempt int) bool {
	err := w.createClientEventSubs(ctx, clientID)
	if err == nil {
		w.log.Info("user.authorization and conduit.shard.disabled eventsubs ensured on conduit")
		return true
	}
	if ctx.Err() == nil {
		w.log.Warn("ensuring client eventsubs failed, will retry",
			zap.Int("attempt", attempt), zap.Error(err))
	}
	return false
}

func (w *Worker) createClientEventSubs(ctx context.Context, clientID string) error {
	for _, spec := range twitch.ClientSubscriptions(clientID, twitch.ConduitID(w.conduitID)) {
		if err := w.takeSystemHelix(ctx); err != nil {
			return err
		}
		if err := w.twitch.CreateEventSub(ctx, spec, w.conduitID); err != nil {
			return err
		}
	}
	return nil
}

func backoffDelay(attempt int) time.Duration {
	d := time.Duration(attempt) * 5 * time.Second
	if d > time.Minute {
		return time.Minute
	}
	return d
}

func (w *Worker) admitSubscriptionRevocation(ctx context.Context, ev authzSubRevoked) (bool, error) {
	uid, err := strconv.ParseUint(ev.BroadcasterID, 10, 64)
	if err != nil {
		return false, nil
	}
	current, err := w.lifecycleRequest(ctx, usersrpc.LifecycleRequest{UserID: uid, Action: usersrpc.LifecycleGet})
	if err != nil {
		return false, err
	}
	if !revocationMatchesAccount(ev, current, w.botID) {
		return false, nil
	}
	if controlSubscription(ev.Type) {
		w.persistControlHealth(ctx, enrollment{broadcasterID: ev.BroadcasterID, incarnation: current.AccountCreatedAt, generation: current.State.AdmissionGeneration}, false, usersrpc.ReasonListenerRevoked)
	}
	return true, nil
}

func revocationMatchesAccount(ev authzSubRevoked, current usersrpc.LifecycleReply, botID string) bool {
	if moderationMatchesIncarnation(botModeration{SubscriptionID: ev.SubscriptionID, ObservedAt: ev.ObservedAt}, current) {
		return true
	}
	return unrecordedChatBan(ev, current, botID)
}

func unrecordedChatBan(ev authzSubRevoked, current usersrpc.LifecycleReply, botID string) bool {
	if ev.Status != statusChatUserBanned || !ev.chatBanObservation(botID) {
		return false
	}
	if current.State.ChatSubscriptionID != "" || current.AccountCreatedAt == 0 {
		return false
	}
	return ev.ObservedAt.UnixMicro() >= current.AccountCreatedAt
}

func (ev authzSubRevoked) chatBanObservation(botID string) bool {
	if ev.Type != eventsub.ChatMessage {
		return false
	}
	if ev.UserID != botID {
		return false
	}
	if ev.SubscriptionID == "" {
		return false
	}
	if ev.ObservedAt.IsZero() {
		return false
	}
	return ev.EventID != ""
}
func (w *Worker) observeChatRevocation(ctx context.Context, ev authzSubRevoked) error {
	if !ev.chatBanObservation(w.botID) {
		return nil
	}
	uid, err := strconv.ParseUint(ev.BroadcasterID, 10, 64)
	if err != nil {
		return nil
	}
	current, err := w.lifecycleRequest(ctx, usersrpc.LifecycleRequest{UserID: uid, Action: usersrpc.LifecycleGet})
	if err != nil {
		return err
	}
	if current.State.ChatSubscriptionID == "" {
		w.observeUnrecordedChatBan(ctx, enrollment{broadcasterID: ev.BroadcasterID, incarnation: current.AccountCreatedAt, generation: current.State.AdmissionGeneration})
		return nil
	}
	if current.State.ChatSubscriptionID != ev.SubscriptionID {
		return nil
	}
	req := usersrpc.LifecycleRequest{UserID: uid, AccountCreatedAt: current.AccountCreatedAt, AdmissionGeneration: current.State.AdmissionGeneration, Action: usersrpc.LifecycleBan, SubscriptionID: ev.SubscriptionID, EventID: ev.EventID, ObservedAt: ev.ObservedAt, Reason: usersrpc.ReasonBotBanned}
	changed, err := w.lifecycleRequest(ctx, req)
	if err != nil {
		return err
	}
	if !changed.Applied {
		return nil
	}
	return w.applyLifecycle(ctx, uid, changed)
}
