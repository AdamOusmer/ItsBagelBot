// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package rpc_test

import (
	"strconv"
	"testing"
	"time"

	"ItsBagelBot/app/db/notifications/ent/notification"
	"ItsBagelBot/app/db/notifications/rpc"
	notificationsrpc "ItsBagelBot/internal/domain/rpc/notifications"
	"ItsBagelBot/pkg/bus"

	"github.com/stretchr/testify/require"
)

func TestMarkReadPublishesNotificationsInvalidation(t *testing.T) {
	f := newInvalidationFixture(t)
	broadcast := f.client.Notification.Create().SetScope(notification.ScopeBroadcast).SetTitle("broadcast").SetBody("body").SetCreatedBy(1).SetCreatedByLogin("admin").SaveX(t.Context())
	f.serveUser(t)

	_, err := bus.RequestJSONTimeout[notificationsrpc.MarkReadReply](t.Context(), f.wiring.NC, "test.notifications.mark_read", notificationsrpc.MarkReadRequest{UserID: "42", NotificationID: strconv.Itoa(broadcast.ID)}, time.Second)
	require.NoError(t, err)
	require.Equal(t, "42", f.nextID(t))
}

func TestNoticesReachStreamersUnsigned(t *testing.T) {
	f := newInvalidationFixture(t)
	f.client.Notification.Create().SetScope(notification.ScopeBroadcast).SetTitle("notice").SetBody("body").SetCreatedBy(1).SetCreatedByLogin("admin").ExecX(t.Context())
	require.NoError(t, rpc.SubscribeAdmin(f.wiring, rpc.AdminConfig{Prefix: "test.admin"}))
	f.serveUser(t)

	streamer, err := bus.RequestJSONTimeout[notificationsrpc.UserListReply](t.Context(), f.wiring.NC, "test.notifications.list", notificationsrpc.UserListRequest{UserID: "42"}, time.Second)
	require.NoError(t, err)
	require.Equal(t, []string{""}, signatures(streamer.Notifications))

	staff, err := bus.RequestJSONTimeout[notificationsrpc.ListAdminReply](t.Context(), f.wiring.NC, "test.admin.list", notificationsrpc.ListAdminRequest{Page: 1}, time.Second)
	require.NoError(t, err)
	require.Equal(t, []string{"admin"}, signatures(staff.Notifications))
}

func signatures(views []notificationsrpc.NotificationView) []string {
	logins := make([]string, 0, len(views))
	for _, view := range views {
		logins = append(logins, view.CreatedByLogin)
	}
	return logins
}
