package worker

import (
	"ItsBagelBot/app/twitch/outgress/internal/twitch"
	"ItsBagelBot/internal/domain/lifecycle"
	notificationsrpc "ItsBagelBot/internal/domain/rpc/notifications"
	usersrpc "ItsBagelBot/internal/domain/rpc/users"
	"ItsBagelBot/pkg/bus"
	"context"
	"slices"
	"strconv"
	"time"
)

func (w *Worker) reconcileErasure(ctx context.Context, e usersrpc.LifecycleErasure) {
	req := usersrpc.LifecycleRequest{UserID: e.UserID, AccountCreatedAt: e.AccountCreatedAt, Action: usersrpc.LifecycleEraseClaim}
	claimed, err := w.lifecycleRequest(ctx, req)
	if err != nil || !claimed.Applied {
		return
	}
	if !e.NotificationsDone {
		w.eraseNotifications(ctx, e)
	}
	if e.OutgressDone {
		return
	}
	if w.eraseOwnedSubscriptions(ctx, e) != nil {
		return
	}
	w.ackErasure(ctx, e, usersrpc.ErasedByOutgress)
}

func (w *Worker) ackErasure(ctx context.Context, e usersrpc.LifecycleErasure, reason string) {
	_, _ = w.lifecycleRequest(ctx, usersrpc.LifecycleRequest{UserID: e.UserID, AccountCreatedAt: e.AccountCreatedAt, Action: usersrpc.LifecycleEraseAck, Reason: reason})
}
func (w *Worker) eraseNotifications(ctx context.Context, e usersrpc.LifecycleErasure) {
	req := notificationsrpc.ConnectionRequest{AccountID: e.UserID, AccountCreatedAt: e.AccountCreatedAt, ErasedAt: e.DeletedAt}
	result, err := bus.RequestJSONTimeout[notificationsrpc.ConnectionReply](ctx, w.lifecycleNC, notificationsrpc.ConnectionSubject+".erase", req, 3*time.Second)
	if err != nil {
		return
	}
	if result.Outcome == "erased" {
		w.ackErasure(ctx, e, usersrpc.ErasedByNotifications)
	}
}
func (w *Worker) eraseOwnedSubscriptions(ctx context.Context, e usersrpc.LifecycleErasure) error {
	account := enrollment{broadcasterID: strconv.FormatUint(e.UserID, 10), conduitID: w.conduitID}
	return w.underEnrollLock(ctx, "erase", account, func() error {
		if err := w.deleteErasedSubscriptions(ctx, e, account); err != nil {
			return err
		}
		// Matching incarnation only: a replacement account's registry entry survives.
		return w.registry.EraseIncarnation(ctx, account.broadcasterID, e.AccountCreatedAt)
	})
}

func (w *Worker) deleteErasedSubscriptions(ctx context.Context, e usersrpc.LifecycleErasure, account enrollment) error {
	kept, replaced, err := w.replacementSubscriptionIDs(ctx, e)
	if err != nil {
		return err
	}
	if err := w.deleteSubscriptions(ctx, erasedSubscriptionIDs(e.State, kept)); err != nil {
		return err
	}
	// A newer account shares this broadcaster ID: listing by broadcaster would delete its live subscriptions.
	if replaced {
		return nil
	}
	return w.deleteRemainingSubscriptions(ctx, account)
}

func (w *Worker) replacementSubscriptionIDs(ctx context.Context, e usersrpc.LifecycleErasure) (kept map[string]bool, replaced bool, err error) {
	current, err := w.lifecycleRequest(ctx, usersrpc.LifecycleRequest{UserID: e.UserID, Action: usersrpc.LifecycleGet})
	if bus.NotFoundReply(err) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	if current.AccountCreatedAt == e.AccountCreatedAt {
		return nil, false, nil
	}
	return recordedSubscriptionIDs(current.State.OwnedSubscriptions), true, nil
}

func erasedSubscriptionIDs(erased lifecycle.State, kept map[string]bool) []string {
	ids := slices.Clone(erased.OwnedSubscriptions)
	if len(ids) == 0 && erased.ChatSubscriptionID != "" {
		ids = []string{erased.ChatSubscriptionID}
	}
	return slices.DeleteFunc(ids, func(id string) bool { return kept[id] })
}

func (w *Worker) deleteRemainingSubscriptions(ctx context.Context, account enrollment) error {
	var ids []string
	collect := func(sub twitch.EventSubEntry) error {
		if ownedSub(sub, account) {
			ids = append(ids, sub.ID)
		}
		return nil
	}
	cursor := ""
	for {
		next, err := w.visitSubscriptionPage(ctx, account, cursor, collect)
		if err != nil {
			return err
		}
		if next == "" {
			return w.deleteSubscriptions(ctx, ids)
		}
		cursor = next
	}
}

func (w *Worker) deleteSubscriptions(ctx context.Context, ids []string) error {
	for _, id := range ids {
		if err := w.takeSystemHelix(ctx); err != nil {
			return err
		}
		if err := w.twitch.DeleteEventSub(ctx, id); err != nil {
			return err
		}
	}
	return nil
}
