// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package services_test

import (
	"context"
	"testing"
	"time"

	"github.com/nats-io/nats.go"
	"go.uber.org/zap"

	"ItsBagelBot/pkg/bus/bustest"

	"ItsBagelBot/web/laravel-admin/services"
)

const analyticsReply = `{"analytics":{"rows":[` +
	`{"start":"2026-12-01","metric":"lifecycle","dims":["a"],"value":1},` +
	`{"start":"2025-01-01","metric":"lifecycle","dims":[],"value":1},` +
	`{"start":"2026-12-02","metric":"chat.messages","dims":[],"value":5}]}}`

func assembled(t *testing.T) (*services.Services, *nats.Conn) {
	t.Helper()
	conn := bustest.NATS(t)
	cfg := services.Config{
		InvalidationPrefix: "cache.invalidate",
		L1CacheCapacity:    50,
		Subjects:           services.Subjects{Analytics: "rpc.admin.analytics", Health: "rpc.health"},
	}
	s, err := services.Assemble(cfg, zap.NewNop(), services.Backends{NATS: conn})
	if err != nil {
		t.Fatal(err)
	}
	return s, conn
}

func TestAnalyticsReadsCohortDays(t *testing.T) {
	now := time.Date(2026, 12, 3, 9, 0, 0, 0, time.UTC)
	cases := []struct {
		name       string
		days       int
		cohortRows int
	}{
		{"short window fetches the lifecycle series", 30, 3},
		{"long window derives it from the daily counters", 90, 1},
	}
	s, conn := assembled(t)
	bustest.Respond(t, conn, "rpc.admin.analytics", analyticsReply)
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			reads, err := s.AnalyticsReads(context.Background(), "1", services.NewAnalyticsWindow(c.days, now))
			if err != nil {
				t.Fatal(err)
			}
			if got := len(reads.CohortDays); got != c.cohortRows {
				t.Fatalf("cohort rows = %d, want %d", got, c.cohortRows)
			}
		})
	}
}

func TestAnalyticsWindowPeriod(t *testing.T) {
	now := time.Date(2026, 12, 3, 23, 0, 0, 0, time.UTC)
	period := services.NewAnalyticsWindow(7, now).Period()
	if period.From != "2026-11-27" || period.To != "2026-12-03" {
		t.Fatalf("period = %+v", period)
	}
}

func TestPickWindow(t *testing.T) {
	cases := []struct {
		raw  string
		want int
	}{
		{"7", 7},
		{" 90 ", 90},
		{"30.0", 30},
		{"8", 30},
		{"", 30},
		{"abc", 30},
	}
	for _, c := range cases {
		if got := services.PickWindow(c.raw, []int{7, 30, 90}, 30); got != c.want {
			t.Errorf("PickWindow(%q) = %d, want %d", c.raw, got, c.want)
		}
	}
}

func TestHealthReportsUnreachableServices(t *testing.T) {
	s, conn := assembled(t)
	bustest.Respond(t, conn, "rpc.health.users", `{}`)
	byID := map[string]services.ServiceHealth{}
	for _, probe := range s.Health(context.Background()) {
		byID[probe.ID] = probe
	}
	if !byID["users"].OK {
		t.Fatalf("users probe = %+v", byID["users"])
	}
	if down := byID["admin"]; down.OK || down.Error == "" {
		t.Fatalf("admin probe = %+v", down)
	}
}
