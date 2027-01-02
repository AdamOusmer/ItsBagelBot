// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package services

import (
	"cmp"
	"context"
	"strconv"

	"github.com/google/uuid"

	notificationsrpc "ItsBagelBot/internal/domain/rpc/notifications"

	"ItsBagelBot/web/console/platform/fabric"
	"ItsBagelBot/web/console/platform/rpc"
)

const (
	notificationsPageSize = 20
	NotificationsMaxPages = 25
	notificationsPrefix   = string(fabric.FamilyNotifications) + ":"
)

type Notification = notificationsrpc.NotificationView

type NotificationPage struct {
	Notifications []Notification
	Page          int
	HasMore       bool
}

func (s *Services) NotificationList(ctx context.Context, page int) (NotificationPage, error) {
	key := notificationsPrefix + "list:" + strconv.Itoa(page)
	return fabric.ReadKey(ctx, s.Fabric, key, fabric.PolicyAdminPage, func(ctx context.Context) (NotificationPage, error) {
		reply, err := rpc.Request[notificationsrpc.ListAdminReply](ctx, s.RPC, rpc.Call{
			Subject: s.Config.Subjects.Notifications + ".list",
			Body:    notificationsrpc.ListAdminRequest{Page: page, Limit: notificationsPageSize},
			Timeout: rpc.ReadTimeout,
		})
		if err != nil {
			return NotificationPage{}, err
		}
		return NotificationPage{
			Notifications: append([]Notification{}, reply.Notifications...),
			Page:          cmp.Or(reply.Page, 1),
			HasMore:       reply.HasMore,
		}, nil
	})
}

func (s *Services) RecentNotifications(ctx context.Context, limit int) []Notification {
	page, err := s.NotificationList(ctx, 1)
	if err != nil {
		return []Notification{}
	}
	return page.Notifications[:min(limit, len(page.Notifications))]
}

func (s *Services) NotificationSend(ctx context.Context, request notificationsrpc.SendRequest) error {
	request.RequestID = uuid.NewString()
	_, err := rpc.Request[notificationsrpc.SendReply](ctx, s.RPC, rpc.Call{
		Subject: s.Config.Subjects.Notifications + ".send",
		Body:    request,
		Timeout: rpc.WriteTimeout,
	})
	if err != nil {
		return err
	}
	s.Fabric.Invalidate(notificationsPrefix)
	return nil
}

func (s *Services) NotificationDelete(ctx context.Context, id int64) error {
	_, err := rpc.Request[notificationsrpc.DeleteReply](ctx, s.RPC, rpc.Call{
		Subject: s.Config.Subjects.Notifications + ".delete",
		Body:    notificationsrpc.DeleteRequest{ID: id},
		Timeout: rpc.WriteTimeout,
	})
	if err != nil {
		return err
	}
	s.Fabric.Invalidate(notificationsPrefix)
	return nil
}
