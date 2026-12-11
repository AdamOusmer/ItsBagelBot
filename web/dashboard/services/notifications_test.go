// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package services_test

import (
	"testing"
	"time"

	notificationsrpc "ItsBagelBot/internal/domain/rpc/notifications"

	"ItsBagelBot/web/dashboard/services"
	"ItsBagelBot/web/dashboard/tests"
)

func TestBellRereadsAListWithAnExpiredNotification(t *testing.T) {
	now := time.Now()
	past, future := now.Add(-time.Minute), now.Add(time.Hour)
	cases := []struct {
		name  string
		list  []services.Notification
		reads int
	}{
		{"empty", nil, 1},
		{"no expiry", []services.Notification{{}}, 1},
		{"future expiry", []services.Notification{{ExpiresAt: &future}}, 1},
		{"one past expiry", []services.Notification{{ExpiresAt: &future}, {ExpiresAt: &past}}, 2},
	}
	for _, c := range cases {
		g := tests.NewRig(t, nil)
		subject := g.Svc.Config.Subjects.Notifications + ".list"
		answerJSON(t, g, subject, notificationsrpc.UserListReply{Notifications: c.list})
		if _, err := g.Svc.NotificationsForUser(g.Client.Context(), g.UID); err != nil {
			t.Fatal(err)
		}
		if got := len(g.Seen(subject)); got != c.reads {
			t.Errorf("%s: reads = %d, want %d", c.name, got, c.reads)
		}
	}
}
