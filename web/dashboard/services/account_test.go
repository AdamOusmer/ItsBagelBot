// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package services_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"go.uber.org/zap/zaptest/observer"

	"ItsBagelBot/pkg/bus/bustest"

	"ItsBagelBot/web/console/platform/rpc"
	"ItsBagelBot/web/dashboard/services"
)

func TestViewAsAuditFailuresAreLogged(t *testing.T) {
	nc := bustest.NATS(t)
	bustest.Respond(t, nc, "audit.refused.append", `{"error":"forbidden: actor is not active staff","code":"forbidden"}`)
	for name, subject := range map[string]string{"refused": "audit.refused", "unanswered": "audit.unanswered"} {
		t.Run(name, func(t *testing.T) {
			core, logs := observer.New(zap.ErrorLevel)
			svc := &services.Services{
				RPC: rpc.NewClient(nc), Log: zap.New(core), Config: services.Config{Subjects: services.Subjects{Audit: subject}},
			}
			svc.AuditImpersonation(t.Context(), staffViewingOwner(), "module:toggle", "quotes=true")
			require.Eventually(t, func() bool { return logs.Len() == 1 }, 2*time.Second, 5*time.Millisecond)
			fields := logs.All()[0].ContextMap()
			if fields["actor_id"] != "97" || fields["target_id"] != "42" {
				t.Fatalf("logged %v", fields)
			}
		})
	}
}
