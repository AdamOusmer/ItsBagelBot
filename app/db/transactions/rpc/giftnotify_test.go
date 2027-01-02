// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package rpc

import (
	"context"
	"testing"
	"time"

	"ItsBagelBot/app/db/transactions/mail"
	"ItsBagelBot/app/db/transactions/web"
	notificationsrpc "ItsBagelBot/internal/domain/rpc/notifications"
	usersrpc "ItsBagelBot/internal/domain/rpc/users"
	"ItsBagelBot/internal/testnats"
	"ItsBagelBot/pkg/bus"

	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func TestGiftNotifierUsesTwitchIDsForDelivery(t *testing.T) {
	for _, tc := range []struct {
		name              string
		sender            *usersrpc.AdminUserView
		legacy, wantLogin string
	}{
		{"new gift", &usersrpc.AdminUserView{ID: 7, Username: "sender"}, "", "sender"},
		{"renamed sender", &usersrpc.AdminUserView{ID: 7, Username: "renamed"}, "previous", "renamed"},
		{"missing sender", nil, "", ""},
		{"legacy gift", nil, "previous", ""},
		{"wrong account", &usersrpc.AdminUserView{ID: 12, Username: "stranger"}, "", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			wiring := bus.RPCWiring{NC: testnats.Connect(t), Log: zap.NewNop()}
			lookups := make(chan usersrpc.AdminRequest, 1)
			notices := make(chan notificationsrpc.SendRequest, 1)
			require.NoError(t, bus.Serve(wiring, "users.get", func(_ context.Context, req usersrpc.AdminRequest) usersrpc.AdminReply {
				lookups <- req
				return usersrpc.AdminReply{User: tc.sender}
			}))
			require.NoError(t, bus.Serve(wiring, "notifications.send", func(_ context.Context, req notificationsrpc.SendRequest) notificationsrpc.SendReply {
				notices <- req
				return notificationsrpc.SendReply{}
			}))
			notifier := NewGiftNotifier(wiring, GiftNotifierConfig{SendSubject: "notifications.send", UserGetSubject: "users.get"})
			gift := web.GiftNotice{WebhookID: "evt", RecipientID: 9, GiftedByID: 7, GiftedByLogin: tc.legacy}
			require.NoError(t, notifier.Notify(t.Context(), gift))
			require.Len(t, lookups, 1)
			lookup := <-lookups
			require.Equal(t, usersrpc.AdminRequest{UserID: "7"}, lookup)
			require.Len(t, notices, 1)
			sent := <-notices
			require.Equal(t, [3]string{"9", "7", tc.wantLogin}, [3]string{sent.TargetUserID, sent.ActorID, sent.ActorLogin})
		})
	}
}

func TestGiftDeliveryChannelsFailIndependently(t *testing.T) {
	wiring := bus.RPCWiring{NC: testnats.Connect(t), Log: zap.NewNop()}
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	contactStarted := make(chan struct{})
	noticeStarted := make(chan struct{})
	require.NoError(t, bus.Serve(wiring, "users.get", func(context.Context, usersrpc.AdminRequest) usersrpc.AdminReply {
		return usersrpc.AdminReply{User: &usersrpc.AdminUserView{ID: 7, Username: "sender"}}
	}))
	require.NoError(t, bus.Serve(wiring, "users.email", func(context.Context, usersrpc.EmailGetRequest) usersrpc.EmailGetReply {
		close(contactStarted)
		select {
		case <-noticeStarted:
		case <-ctx.Done():
		}
		return usersrpc.EmailGetReply{Email: "recipient@example.com", Locale: "en"}
	}))
	require.NoError(t, bus.Serve(wiring, "notifications.send", func(context.Context, notificationsrpc.SendRequest) notificationsrpc.SendReply {
		close(noticeStarted)
		select {
		case <-contactStarted:
		case <-ctx.Done():
		}
		var reply notificationsrpc.SendReply
		reply.Error = "sensitive provider response"
		return reply
	}))
	notifier := NewGiftNotifier(wiring, GiftNotifierConfig{SendSubject: "notifications.send", UserGetSubject: "users.get", EmailSubject: "users.email", Mailer: &mail.Mailer{}})
	err := notifier.Notify(ctx, web.GiftNotice{WebhookID: "evt", RecipientID: 9, GiftedByID: 7})
	require.NoError(t, ctx.Err())
	require.EqualError(t, err, "direct gift notification failed\ngift email send failed")
}
