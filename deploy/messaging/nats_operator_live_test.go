// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package messaging

import (
	"context"
	"testing"
	"time"

	sesamerpc "ItsBagelBot/internal/domain/rpc/sesame"
	"ItsBagelBot/pkg/bus"

	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// A 3-node operator-mode cluster with a JWT-issued BUS account must serve JetStream through the hub domain.
func TestOperatorModeSmoke(t *testing.T) {
	nodes := buildTopology(t, 3)
	op := newOperatorFixture(t)
	url := startCluster(t, nodes, func(n testNode) string { return op.clusterConf(n, nodes) })
	busJWT, busSeed := newRoleUser(t, op.ring, "BUS", "bus")
	nc, err := nats.Connect(url, nats.UserJWTAndSeed(busJWT, busSeed), nats.Timeout(5*time.Second))
	require.NoError(t, err, "connect as BUS role user")
	t.Cleanup(nc.Close)
	waitForJetStreamReady(t, nc, "hub")
	js, err := jetstream.NewWithDomain(nc, "hub")
	require.NoError(t, err)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err = js.CreateStream(ctx, jetstream.StreamConfig{Name: "SMOKE", Subjects: []string{"smoke.>"}})

	assert.NoError(t, err, "create stream through operator mode BUS account")
}

// TestLiveACLPermissions compiles the real accounts.yaml with freshly generated keys, runs one operator-mode
// server preloaded with the result, and checks a sample of roles against real allowed and forbidden traffic.
func TestLiveACLPermissions(t *testing.T) {
	server := newLiveACLServer(t, committedACL(t))

	t.Run("forbids publishes outside a role's grants with a permissions violation", func(t *testing.T) {
		for _, probe := range []struct {
			role    roleEndpoint
			subject string
		}{
			{roleEndpoint{"BUS", "users_bus"}, "$JS.API.STREAM.DELETE.DATA"},
			{roleEndpoint{"BUS", "outgress_bus"}, "twitch.ingress.event.premium"},
			{roleEndpoint{controlsGatewayAccount, "controls_gateway_rpc"}, "overlay.tts.42"},
			{roleEndpoint{controlsGatewayAccount, "controls_gateway_rpc"}, "$JS.API.STREAM.CREATE.OVERLAY_TTS"},
			{roleEndpoint{controlsGatewayAccount, "controls_gateway_rpc"}, "$JS.API.STREAM.CREATE.OVERLAYS_PREMIUM"},
			{roleEndpoint{controlsGatewayAccount, "controls_gateway_rpc"}, "overlays.premium.tts.42"},
			{roleEndpoint{controlsGatewayAccount, "worker_tts_bus"}, "overlays.state.42"},
			{roleEndpoint{controlsGatewayAccount, "gossip_jobs_bus"}, "overlays.presence.42"},
			{roleEndpoint{controlsGatewayAccount, "overlays_feed_bus"}, "overlays.premium.tts.42"},
			{roleEndpoint{controlsGatewayAccount, "worker_tts_bus"}, "overlays.session.42"},
			{roleEndpoint{controlsGatewayAccount, "gossip_jobs_bus"}, "overlays.standard.tts.42"},
			{roleEndpoint{controlsGatewayAccount, "gossip_jobs_bus"}, "overlays.premium.custom.42"},
			{roleEndpoint{controlsGatewayAccount, "worker_tts_bus"}, "overlays.premium.custom.42"},
			{roleEndpoint{controlsGatewayAccount, "worker_tts_bus"}, "overlays.standard.custom.42"},
			{roleEndpoint{controlsGatewayAccount, "gossip_jobs_bus"}, "gossip.jobs.tts.42"},
			{roleEndpoint{"BUS", "overlays_bus"}, "data.users.changed"},
		} {
			err := server.publishOutcome(t, probe.role, probe.subject, 500*time.Millisecond)

			require.Error(t, err, "%s publish %s: expected a permissions violation, saw none", probe.role.role, probe.subject)
			assert.ErrorContains(t, err, "Permissions Violation", "%s publish %s", probe.role.role, probe.subject)
		}
	})
	t.Run("allows publishes inside a role's grants", func(t *testing.T) {
		for _, probe := range []struct {
			role    roleEndpoint
			subject string
		}{
			{roleEndpoint{"BUS", "users_bus"}, "data.users.changed"},
			{roleEndpoint{"BUS", "outgress_bus"}, "data.twitch.clip.created"},
			{roleEndpoint{"BUS", "commands_bus"}, "dlq.data.users.deleted"},
			{roleEndpoint{"BUS", "modules_bus"}, "dlq.data.users.deleted"},
			{roleEndpoint{"BUS", "overlays_bus"}, "data.overlays.powered.changed"},
			{roleEndpoint{"BUS", "overlays_bus"}, "dlq.data.users.deleted"},
			{roleEndpoint{controlsGatewayAccount, "overlays_feed_bus"}, "overlays.state.42"},
			{roleEndpoint{controlsGatewayAccount, "overlays_feed_bus"}, "overlays.standard.custom.42"},
			{roleEndpoint{controlsGatewayAccount, "gossip_jobs_bus"}, "overlays.state.42"},
			{roleEndpoint{controlsGatewayAccount, "controls_gateway_rpc"}, "overlays.presence.42"},
			{roleEndpoint{controlsGatewayAccount, "controls_gateway_rpc"}, "overlays.state.42"},
			{roleEndpoint{controlsGatewayAccount, "controls_gateway_rpc"}, "overlays.standard.pet.42"},
		} {
			assert.NoError(t, server.publishOutcome(t, probe.role, probe.subject, 50*time.Millisecond), "%s should publish %s", probe.role.role, probe.subject)
		}
	})
	t.Run("serves a request across an account import", func(t *testing.T) {
		for _, probe := range []crossAccountProbe{
			{roleEndpoint{"USERS_RPC", "users_rpc"}, roleEndpoint{"OUTGRESS_RPC", "outgress_rpc"}, "rpc.internal.tokens.get"},
			{roleEndpoint{"PROJECTOR_RPC", "projector_rpc"}, roleEndpoint{controlsGatewayAccount, "controls_gateway_rpc"}, "rpc.internal.projector.overlays.tts.resolve"},
			{roleEndpoint{"PROJECTOR_RPC", "projector_rpc"}, roleEndpoint{controlsGatewayAccount, "controls_gateway_rpc"}, "rpc.internal.projector.overlays.tts.check"},
			{roleEndpoint{"PROJECTOR_RPC", "projector_rpc"}, roleEndpoint{controlsGatewayAccount, "controls_gateway_rpc"}, "rpc.internal.projector.overlays.powered.resolve"},
			{roleEndpoint{"OVERLAYS_RPC", "overlays_rpc"}, roleEndpoint{"PROJECTOR_RPC", "projector_rpc"}, "rpc.internal.overlays.powered.by_token"},
			{roleEndpoint{"OVERLAYS_RPC", "overlays_rpc"}, roleEndpoint{"DASHBOARD_RPC", "dashboard_rpc"}, "rpc.overlays.powered.save"},
			{roleEndpoint{"OVERLAYS_RPC", "overlays_rpc"}, roleEndpoint{"PROJECTOR_RPC", "projector_rpc"}, "rpc.internal.overlays.tts.by_hash"},
			{roleEndpoint{"OVERLAYS_RPC", "overlays_rpc"}, roleEndpoint{"PROJECTOR_RPC", "projector_rpc"}, "rpc.internal.overlays.tts.by_user"},
			{roleEndpoint{"OVERLAYS_RPC", "overlays_rpc"}, roleEndpoint{"DASHBOARD_RPC", "dashboard_rpc"}, "rpc.overlays.tts.save"},
			{roleEndpoint{"USERS_RPC", "users_rpc"}, roleEndpoint{"OVERLAYS_RPC", "overlays_rpc"}, "rpc.internal.users.voice.check"},
			{roleEndpoint{"PROJECTOR_RPC", "projector_rpc"}, roleEndpoint{"WORKER_RPC", "worker_rpc"}, "rpc.internal.projector.overlays.tts.settings"},
			{roleEndpoint{"ADMIN_SERVICE_RPC", "admin_service_rpc"}, roleEndpoint{"USERS_RPC", "users_rpc"}, "rpc.admin.user.auth.check"},
			{roleEndpoint{"ADMIN_SERVICE_RPC", "admin_service_rpc"}, roleEndpoint{"USERS_RPC", "users_rpc"}, "rpc.internal.admin.audit.append"},
			{roleEndpoint{"ADMIN_SERVICE_RPC", "admin_service_rpc"}, roleEndpoint{"DASHBOARD_RPC", "dashboard_rpc"}, "rpc.admin.user.audit.append"},
			{roleEndpoint{"WORKER_RPC", "worker_rpc"}, roleEndpoint{"DASHBOARD_RPC", "dashboard_rpc"}, sesamerpc.VoiceTestSubject},
			{roleEndpoint{"WORKER_RPC", "worker_rpc"}, roleEndpoint{"DASHBOARD_RPC", "dashboard_rpc"}, sesamerpc.VoiceTestSubject + ".node.n1"},
			{roleEndpoint{"ADMIN_SERVICE_RPC", "admin_service_rpc"}, roleEndpoint{"ADMIN_RPC", "admin_rpc"}, "rpc.admin.analytics"},
			{roleEndpoint{"ADMIN_SERVICE_RPC", "admin_service_rpc"}, roleEndpoint{"USERS_RPC", "users_rpc"}, "rpc.internal.admin.staff.active"},
			{roleEndpoint{"ADMIN_SERVICE_RPC", "admin_service_rpc"}, roleEndpoint{"PROJECTOR_RPC", "projector_rpc"}, "rpc.health.admin"},
			{roleEndpoint{"ADMIN_SERVICE_RPC", "admin_service_rpc"}, roleEndpoint{"TRANSACTIONS_RPC", "transactions_rpc"}, "rpc.admin.user.auth.check"},
			{roleEndpoint{"USERS_RPC", "users_rpc"}, roleEndpoint{"ADMIN_RPC", "admin_rpc"}, "rpc.admin.user.test.set"},
		} {
			server.assertCrossAccountRequest(t, probe)
		}
	})
}

func TestAuditDeliveryCannotBeCalledByConsoles(t *testing.T) {
	server := newLiveACLServer(t, committedACL(t))
	responder := server.connectRole(t, roleEndpoint{"ADMIN_SERVICE_RPC", "admin_service_rpc"})
	_, err := responder.Subscribe("rpc.internal.admin.audit.>", func(msg *nats.Msg) { _ = msg.Respond([]byte("ok")) })
	require.NoError(t, err)
	require.NoError(t, responder.Flush())

	for _, caller := range []roleEndpoint{
		{"ADMIN_RPC", "admin_rpc"},
		{"DASHBOARD_RPC", "dashboard_rpc"},
		{"TRANSACTIONS_RPC", "transactions_rpc"},
	} {
		t.Run(caller.account, func(t *testing.T) {
			nc := server.connectRole(t, caller)
			for _, subject := range []string{"rpc.internal.admin.audit.append", "rpc.internal.admin.audit.append.node.n1"} {
				_, err := nc.Request(subject, nil, time.Second)
				require.ErrorIs(t, err, nats.ErrNoResponders)
			}
		})
	}
}

func TestDataOwnersAndConsumersShareDeferralStream(t *testing.T) {
	s := startLiveACLServer(t, committedACL(t), true)
	owner := s.connectRole(t, roleEndpoint{"BUS", "users_bus"})
	js, err := owner.JetStream(nats.Domain("hub"))
	require.NoError(t, err)
	for _, spec := range bus.DataOwnerStreams() {
		_, err = js.AddStream(&nats.StreamConfig{Name: spec.Name, Subjects: spec.Subjects, Storage: spec.Storage, MaxAge: spec.MaxAge, Replicas: 1})
		require.NoError(t, err)
	}
	for _, role := range []string{"commands_bus", "modules_bus", "loyalty_bus", "overlays_bus", "projector_bus", "users_bus"} {
		t.Run(role, func(t *testing.T) {
			nc := s.connectRole(t, roleEndpoint{"BUS", role})
			consumer, err := nc.JetStream(nats.Domain("hub"))
			require.NoError(t, err)
			subject := "bus.data.deferral." + role
			ack, err := consumer.Publish(subject, nil)
			require.NoError(t, err)
			require.Equal(t, "DATA_DEFERRALS", ack.Stream)
			_, err = consumer.GetLastMsg(ack.Stream, subject)
			require.NoError(t, err)
		})
	}
}

func TestLiveChatSubjectsCrossOnlyTheirDeclaredAccounts(t *testing.T) {
	server := newLiveACLServer(t, committedACL(t))
	ingress := server.connectRole(t, roleEndpoint{"BUS", "twitch_ingress_bus"})
	gateway := server.connectRole(t, roleEndpoint{controlsGatewayAccount, "controls_gateway_rpc"})
	for _, route := range []struct {
		sender, receiver *nats.Conn
		subject          string
	}{
		{gateway, ingress, "chat.presence.instance"},
		{ingress, gateway, "chat.premium.42"},
		{ingress, gateway, "chat.standard.42"},
		{ingress, gateway, "chat.moderation.42"},
	} {
		t.Run(route.subject, func(t *testing.T) {
			sub, err := route.receiver.SubscribeSync(route.subject)
			require.NoError(t, err)
			require.NoError(t, route.receiver.Flush())
			require.NoError(t, route.sender.Publish(route.subject, []byte("fact")))
			msg, err := sub.NextMsg(3 * time.Second)
			require.NoError(t, err)
			assert.Equal(t, "fact", string(msg.Data))
		})
	}
}

func TestSongRPCPermissions(t *testing.T) {
	server := newLiveACLServer(t, committedACL(t))
	for _, probe := range []crossAccountProbe{
		{roleEndpoint{"WORKER_RPC", "worker_rpc"}, roleEndpoint{"GOSSIP_RPC", "gossip_rpc"}, "rpc.internal.sesame.song"},
		{roleEndpoint{"WORKER_RPC", "worker_rpc"}, roleEndpoint{"GOSSIP_RPC", "gossip_rpc"}, "rpc.internal.sesame.song.node.n1"},
		{roleEndpoint{"GOSSIP_RPC", "gossip_rpc"}, roleEndpoint{"WORKER_RPC", "worker_rpc"}, "rpc.gossip.spotify.requests"},
		{roleEndpoint{"GOSSIP_RPC", "gossip_rpc"}, roleEndpoint{"DASHBOARD_RPC", "dashboard_rpc"}, "rpc.gossip.spotify.next"},
		{roleEndpoint{"GOSSIP_RPC", "gossip_rpc"}, roleEndpoint{"DASHBOARD_RPC", "dashboard_rpc"}, "rpc.gossip.spotify.unqueue"},
	} {
		server.assertCrossAccountRequest(t, probe)
	}
}
