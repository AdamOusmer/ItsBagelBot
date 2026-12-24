// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package rpc

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"ItsBagelBot/app/twitch/outgress/internal/twitch"
	"ItsBagelBot/internal/domain/event/eventsub"
	"ItsBagelBot/internal/domain/trial"
	"ItsBagelBot/pkg/bus"
	pkg_valkey "ItsBagelBot/pkg/valkey"
	valkey "github.com/valkey-io/valkey-go"
)

type TrialSubscriptionRequest struct {
	Version         int    `json:"version"`
	BroadcasterID   string `json:"broadcaster_id"`
	SessionID       string `json:"session_id,omitempty"`
	SubscriptionID  string `json:"subscription_id,omitempty"`
	OwnerEpoch      int64  `json:"owner_epoch"`
	TrialGeneration string `json:"trial_generation"`
	Slot            int    `json:"slot"`
}

const trialSockets = 3

// Slot 0 keeps the single-socket key names so a mixed ingress rollout stays owned.
func trialOwnerKey(slot int) string {
	if slot == 0 {
		return "trial:owner"
	}
	return "trial:owner:" + strconv.Itoa(slot)
}

func trialSessionKey(slot int) string {
	if slot == 0 {
		return "trial:owner_session"
	}
	return "trial:owner_session:" + strconv.Itoa(slot)
}

func trialSlotMatches(fields map[string]string, slot int) bool {
	assigned := fields["slot"]
	if assigned == "" {
		assigned = "0"
	}
	return assigned == strconv.Itoa(slot)
}

type TrialSubscriptionReply struct {
	SubscriptionID string `json:"subscription_id,omitempty"`
	Deleted        bool   `json:"deleted,omitempty"`
	Error          string `json:"error,omitempty"`
}

type trialSubscriptions struct {
	store  valkey.Client
	twitch *twitch.Client
	botID  string
}

func SubscribeTrialSubscriptions(wiring bus.RPCWiring, store valkey.Client, tw *twitch.Client, botID string) error {
	h := &trialSubscriptions{store: store, twitch: tw, botID: botID}
	return bus.ServeVerbs(wiring, "rpc.outgress.trial_subscription",
		bus.At("create", h.create),
		bus.At("delete", h.delete),
	)
}

func (h *trialSubscriptions) owned(ctx context.Context, req TrialSubscriptionRequest) (map[string]string, bool) {
	if !req.valid() {
		return nil, false
	}
	owner, err := pkg_valkey.NewKV(h.store).ReadString(ctx, trialOwnerKey(req.Slot))
	if err != nil {
		return nil, false
	}
	if !strings.HasPrefix(owner, fmt.Sprint(req.OwnerEpoch)+":") {
		return nil, false
	}
	fields, err := pkg_valkey.HashAll(ctx, h.store, trial.BroadcasterID(req.BroadcasterID).ChannelKey())
	if err != nil {
		return nil, false
	}
	if fields["generation"] != req.TrialGeneration {
		return nil, false
	}
	return fields, trialSlotMatches(fields, req.Slot)
}

func (req TrialSubscriptionRequest) valid() bool {
	if req.Version != 1 {
		return false
	}
	if req.BroadcasterID == "" {
		return false
	}
	if req.OwnerEpoch <= 0 {
		return false
	}
	if req.Slot < 0 || req.Slot >= trialSockets {
		return false
	}
	return req.TrialGeneration != ""
}

func (h *trialSubscriptions) currentSession(ctx context.Context, req TrialSubscriptionRequest) bool {
	if req.SessionID == "" {
		return false
	}
	session, err := pkg_valkey.NewKV(h.store).ReadString(ctx, trialSessionKey(req.Slot))
	return err == nil && session == fmt.Sprint(req.OwnerEpoch)+":"+req.SessionID
}

func (h *trialSubscriptions) create(ctx context.Context, req TrialSubscriptionRequest) TrialSubscriptionReply {
	fields, ok := h.mayCreate(ctx, req)
	if !ok {
		return TrialSubscriptionReply{Error: "stale_or_invalid_owner"}
	}
	if h.dropPreviousSubscription(ctx, req, fields) != nil {
		return TrialSubscriptionReply{Error: "twitch_unavailable"}
	}
	id, issue := h.createOnTwitch(ctx, req)
	if issue != "" {
		return TrialSubscriptionReply{Error: issue}
	}
	if !h.activate(ctx, req, id) {
		_ = h.twitch.DeleteSocketEventSub(ctx, id)
		return TrialSubscriptionReply{Error: "stale_owner_or_valkey_unavailable"}
	}
	go func() {
		lookupCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		h.recordDisplayName(lookupCtx, req)
	}()
	return TrialSubscriptionReply{SubscriptionID: id}
}

func (h *trialSubscriptions) mayCreate(ctx context.Context, req TrialSubscriptionRequest) (map[string]string, bool) {
	fields, owned := h.owned(ctx, req)
	if !owned {
		return nil, false
	}
	if !h.currentSession(ctx, req) {
		return nil, false
	}
	if h.botID == "" {
		return nil, false
	}
	if fields["enabled"] == "0" {
		return nil, false
	}
	switch trial.State(fields["state"]) {
	case trial.StatePending, trial.StateReceiving, trial.StateFailed:
		return fields, true
	default:
		return nil, false
	}
}

// Twitch rejects a second subscription with the same condition, so a channel
// moving to another socket must drop the old one before the new create.
func (h *trialSubscriptions) dropPreviousSubscription(ctx context.Context, req TrialSubscriptionRequest, fields map[string]string) error {
	previous := fields["subscription_id"]
	if previous == "" || fields["session_id"] == req.SessionID {
		return nil
	}
	return h.twitch.DeleteSocketEventSub(ctx, previous)
}

func (h *trialSubscriptions) createOnTwitch(ctx context.Context, req TrialSubscriptionRequest) (string, string) {
	created, err := h.twitch.CreateSocketEventSub(ctx, twitch.SubSpec{
		Type: eventsub.ChatMessage, Version: "1",
		Condition: map[string]string{"broadcaster_user_id": req.BroadcasterID, "user_id": h.botID},
	}, req.SessionID)
	if err != nil {
		return "", createIssue(err)
	}
	if created.Conflict {
		return h.conflictID(ctx, req, created.ID)
	}
	return created.ID, ""
}

func createIssue(err error) string {
	if errors.Is(err, twitch.ErrInvalidReply) {
		return "invalid_twitch_reply"
	}
	var status *twitch.StatusError
	if errors.As(err, &status) {
		return fmt.Sprintf("twitch_%d", status.Status)
	}
	return "token_or_twitch_unavailable"
}

func (h *trialSubscriptions) conflictID(ctx context.Context, req TrialSubscriptionRequest, id string) (string, string) {
	if id == "" {
		return "", "subscription_conflict"
	}
	if !h.existingSubscriptionMatches(ctx, id, req) {
		return "", "subscription_conflict"
	}
	return id, ""
}

func (h *trialSubscriptions) activate(ctx context.Context, req TrialSubscriptionRequest, id string) bool {
	gate := pkg_valkey.EpochGate{Owner: trialOwnerKey(req.Slot), Session: trialSessionKey(req.Slot), Record: trial.BroadcasterID(req.BroadcasterID).ChannelKey()}
	activated, err := gate.Activate(ctx, h.store, pkg_valkey.EpochActivation{
		Epoch: fmt.Sprint(req.OwnerEpoch), Generation: req.TrialGeneration, SubscriptionID: id, SessionID: req.SessionID, Slot: strconv.Itoa(req.Slot),
	})
	return err == nil && activated
}

func (h *trialSubscriptions) existingSubscriptionMatches(ctx context.Context, id string, req TrialSubscriptionRequest) bool {
	sub, found, err := h.twitch.SocketEventSub(ctx, id)
	if err != nil || !found {
		return false
	}
	got := [6]string{sub.ID, sub.Type, sub.Condition.BroadcasterUserID, sub.Condition.UserID, sub.Transport.Method, sub.Transport.SessionID}
	return got == [6]string{id, eventsub.ChatMessage, req.BroadcasterID, h.botID, "websocket", req.SessionID}
}

func (h *trialSubscriptions) recordDisplayName(ctx context.Context, req TrialSubscriptionRequest) {
	name, err := h.twitch.DisplayName(ctx, req.BroadcasterID)
	if err != nil || name == "" {
		return
	}
	_, _ = pkg_valkey.GuardedFieldWrite{Key: trial.BroadcasterID(req.BroadcasterID).ChannelKey(), GuardField: "generation", Field: "display_name"}.Apply(ctx, h.store, req.TrialGeneration, name)
}

func (h *trialSubscriptions) delete(ctx context.Context, req TrialSubscriptionRequest) TrialSubscriptionReply {
	fields, ok := h.owned(ctx, req)
	if !ok || !trialDeletionMatches(fields, req.SubscriptionID) {
		return TrialSubscriptionReply{Error: "stale_or_invalid_owner"}
	}
	if req.SubscriptionID != "" {
		if err := h.twitch.DeleteSocketEventSub(ctx, req.SubscriptionID); err != nil {
			return TrialSubscriptionReply{Error: "twitch_unavailable"}
		}
	}
	if !h.release(ctx, req) {
		return TrialSubscriptionReply{Error: "stale_owner_or_valkey_unavailable"}
	}
	return TrialSubscriptionReply{Deleted: true}
}

func trialDeletionMatches(fields map[string]string, subscriptionID string) bool {
	if subscriptionID != fields["subscription_id"] {
		return false
	}
	state := trial.State(fields["state"])
	return state == trial.StateStopping || state == trial.StateDisabled
}

func (h *trialSubscriptions) release(ctx context.Context, req TrialSubscriptionRequest) bool {
	gate := pkg_valkey.EpochGate{Owner: trialOwnerKey(req.Slot), Record: trial.BroadcasterID(req.BroadcasterID).ChannelKey()}
	released, err := gate.Release(ctx, h.store, pkg_valkey.EpochRelease{Epoch: fmt.Sprint(req.OwnerEpoch), Generation: req.TrialGeneration, SubscriptionID: req.SubscriptionID})
	return err == nil && released
}
