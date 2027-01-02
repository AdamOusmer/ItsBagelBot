// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package services

import (
	"context"
	"slices"
	"time"

	notificationsrpc "ItsBagelBot/internal/domain/rpc/notifications"

	"ItsBagelBot/web/console/platform/fabric"
	"ItsBagelBot/web/console/platform/rpc"
)

type Notification = notificationsrpc.NotificationView

type NotificationsView struct {
	Notifications []Notification `json:"notifications"`
	UnreadCount   int            `json:"unreadCount"`
}

func (v NotificationsView) expired(now time.Time) bool {
	return slices.ContainsFunc(v.Notifications, func(n Notification) bool {
		return n.ExpiresAt != nil && !n.ExpiresAt.After(now)
	})
}

func (s *Services) NotificationsForUser(ctx context.Context, userID string) (NotificationsView, error) {
	key := fabric.FamilyNotifications.Key(userID)
	load := func(ctx context.Context) (NotificationsView, error) {
		reply, err := rpc.Request[notificationsrpc.UserListReply](ctx, s.RPC, rpc.Call{Subject: s.Config.Subjects.Notifications + ".list", Body: notificationsrpc.UserListRequest{UserID: userID}, Timeout: rpc.ReadTimeout})
		return NotificationsView{Notifications: emptyIfNil(reply.Notifications), UnreadCount: reply.UnreadCount}, err
	}
	view, err := fabric.ReadKey(ctx, s.Fabric, key, fabric.PolicyEntity, load)
	if err != nil || !view.expired(time.Now()) {
		return view, err
	}
	s.Fabric.Invalidate(key)
	return fabric.ReadKey(ctx, s.Fabric, key, fabric.PolicyEntity, load)
}
