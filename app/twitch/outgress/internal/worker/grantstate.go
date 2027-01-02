// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package worker

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"ItsBagelBot/app/twitch/outgress/internal/twitch"
	"ItsBagelBot/internal/domain/outgress"
	"ItsBagelBot/internal/domain/rpc/manage"
	usersrpc "ItsBagelBot/internal/domain/rpc/users"

	"go.uber.org/zap"
)

type grantRegistry interface {
	Get(ctx context.Context, broadcasterID string) (manage.Channel, bool, error)
	SetGrantState(ctx context.Context, broadcasterID string, state manage.GrantState) error
}

func (w *Worker) callTwitch(ctx context.Context, id twitch.Identity, broadcasterID string, call twitch.HelixCall) (*http.Response, error) {
	var err error
	ctx, err = w.channelAttemptContext(ctx, broadcasterID)
	if err != nil {
		return nil, err
	}
	res, err := w.twitch.ExecuteAs(ctx, id, broadcasterID, call)
	w.noteGrantHealth(ctx, id, broadcasterID, err)
	return res, err
}

func (w *Worker) guardedCall(ctx context.Context, id twitch.Identity, broadcasterID string, call func(context.Context) error) error {
	err := w.admittedCall(ctx, broadcasterID, call)
	w.noteGrantHealth(ctx, id, broadcasterID, err)
	return err
}

func (w *Worker) admittedCall(ctx context.Context, broadcasterID string, call func(context.Context) error) error {
	guarded, err := w.channelAttemptContext(ctx, broadcasterID)
	if err != nil {
		return err
	}
	return call(guarded)
}

func (w *Worker) noteGrantHealth(ctx context.Context, id twitch.Identity, broadcasterID string, err error) {
	if !w.grantTrackable(id, broadcasterID) {
		return
	}
	if twitch.GrantDead(err) {
		w.setGrantState(ctx, broadcasterID, manage.GrantDead)
		return
	}
	if err == nil {
		w.setGrantState(ctx, broadcasterID, manage.GrantUnknown)
	}
}

func (w *Worker) grantTrackable(id twitch.Identity, broadcasterID string) bool {
	return id == twitch.IdentityBroadcaster && broadcasterID != "" && w.grants != nil
}

func (w *Worker) currentGrantState(ctx context.Context, broadcasterID string) (manage.GrantState, bool) {
	ch, found, err := w.grants.Get(ctx, broadcasterID)
	if err != nil || !found {
		return manage.GrantUnknown, false
	}
	return ch.GrantState, true
}

func (w *Worker) setGrantState(ctx context.Context, broadcasterID string, state manage.GrantState) {
	current, ok := w.currentGrantState(ctx, broadcasterID)
	if !ok {
		return
	}
	if current == state {
		return
	}

	if err := w.grants.SetGrantState(ctx, broadcasterID, state); err != nil {
		w.log.Warn("grant state write failed",
			zap.String("broadcaster_id", broadcasterID),
			zap.String("grant_state", string(state)),
			zap.Error(err))
		return
	}

	w.log.Info("grant state changed",
		zap.String("broadcaster_id", broadcasterID),
		zap.String("from", string(current)),
		zap.String("to", string(state)))

	if w.lifecycleNC != nil {
		if state == manage.GrantDead {
			_ = w.observeGrant(ctx, grantObservation{userID: broadcasterID, action: usersrpc.LifecycleGrantMissing, eventID: "dead-grant"})
		}
		return
	}
	w.notifyGrantDead(ctx, broadcasterID, state)
}

func (w *Worker) clearGrantDead(ctx context.Context, broadcasterID string, ch manage.Channel) {
	if w.grants == nil || ch.GrantState != manage.GrantDead {
		return
	}
	if err := w.grants.SetGrantState(ctx, broadcasterID, manage.GrantUnknown); err != nil {
		w.log.Warn("clearing grant state failed",
			zap.String("broadcaster_id", broadcasterID), zap.Error(err))
		return
	}
	w.log.Info("grant restored by re-consent", zap.String("broadcaster_id", broadcasterID))
}

func (w *Worker) notifyGrantDead(ctx context.Context, broadcasterID string, state manage.GrantState) {
	if state != manage.GrantDead || w.reauth == nil {
		return
	}
	w.reauth.Notify(ctx, broadcasterID, noticeGrantDead, w.grantEpisode(ctx, broadcasterID))
}

func (w *Worker) grantEpisode(ctx context.Context, broadcasterID string) time.Time {
	ch, found, err := w.grants.Get(ctx, broadcasterID)
	if err != nil || !found {
		return time.Time{}
	}
	return ch.GrantCheckedAt
}

func (w *Worker) channelAttemptContext(ctx context.Context, broadcasterID string) (context.Context, error) {
	if w.runtime == nil || broadcasterID == "" {
		return ctx, nil
	}
	fence, present := ctx.Value(admissionFenceKey{}).(admissionFence)
	if !present {
		payload := &outgress.Message{BroadcasterID: broadcasterID}
		if err := w.stampCurrent(ctx, payload); err != nil {
			return ctx, err
		}
		fence = admissionFence{payload.AccountCreatedAt, payload.AdmissionGeneration}
		ctx = context.WithValue(ctx, admissionFenceKey{}, fence)
	}
	// The Twitch client checks this fence before and after credential acquisition on every attempt.
	return twitch.WithChannelAdmission(ctx, func(ctx context.Context) error {
		p := &outgress.Message{BroadcasterID: broadcasterID, AccountCreatedAt: fence.incarnation, AdmissionGeneration: fence.generation}
		return w.checkAttemptAdmission(ctx, p)
	}), nil
}
func (w *Worker) checkAttemptAdmission(ctx context.Context, payload *outgress.Message) error {
	allowed, err := w.admitPayload(ctx, payload)
	if err != nil {
		return fmt.Errorf("%w: %w", errAdmissionUnread, err)
	}
	if !allowed {
		return errLifecycleStopped
	}
	return nil
}
