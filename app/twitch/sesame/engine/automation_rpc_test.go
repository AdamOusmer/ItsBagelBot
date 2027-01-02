// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package engine

import (
	"context"
	"strconv"
	"strings"
	"testing"
	"time"

	"ItsBagelBot/internal/domain/automation"
	"ItsBagelBot/internal/domain/rpc"
	automationrpc "ItsBagelBot/internal/domain/rpc/automation"
	automationsrpc "ItsBagelBot/internal/domain/rpc/automations"
	"ItsBagelBot/internal/projection"
	"ItsBagelBot/pkg/bus"
	"ItsBagelBot/pkg/bus/bustest"
	"ItsBagelBot/pkg/catalog"
	"ItsBagelBot/pkg/codec"
	pkg_valkey "ItsBagelBot/pkg/valkey"

	"github.com/nats-io/nats.go"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/valkey-io/valkey-go"
	"go.uber.org/zap"
)

type listSource []automation.Automation

func (s listSource) Automations(context.Context, uint64) ([]automation.Automation, error) {
	return s, nil
}

func (s listSource) AutomationIndex(context.Context, uint64) (*automation.TriggerIndex, error) {
	return automation.CompileIndex(s), nil
}

type rpcFixture struct {
	p     *Pipeline
	pub   *fakePublisher
	nc    *nats.Conn
	runs  *ValkeyRunLog
	valk  valkey.Client
	bid   uint64
	bidSt string
}

func automationOn() map[string]projection.ModuleView {
	return map[string]projection.ModuleView{catalog.ModAutomations: {IsEnabled: true}}
}

func chatAutomation(id, name, trigger string, params string) automation.Automation {
	action, _ := codec.Marshal(map[string]any{"text": "hello from " + name})
	return automation.Automation{
		ID: id, UserID: 1, Name: name, Enabled: true,
		Definition: automation.Definition{
			Version: 1,
			Trigger: automation.Trigger{Type: automation.TriggerType(trigger), Params: codec.RawMessage(params)},
			Actions: []automation.Action{{Type: "chat", Params: action}},
		},
	}
}

func newRPCFixture(t *testing.T, modules map[string]projection.ModuleView, autos ...automation.Automation) *rpcFixture {
	t.Helper()
	valk := newHotPathTestClient(t)
	fx := &rpcFixture{pub: &fakePublisher{}, valk: valk, runs: NewValkeyRunLog(valk, zap.NewNop()), bid: uniqueBroadcaster()}
	fx.bidSt = strconv.FormatUint(fx.bid, 10)
	d := Deps{
		Proj: fakeReader{modules: modules}, Live: liveAlways{}, Cooldown: NoopCooldown{}, Pub: fx.pub, Log: zap.NewNop(),
		Dedup:       NewEventDedup(newRecordingStore(), "t:", time.Minute, zap.NewNop()),
		Automations: AutomationDeps{Source: listSource(autos), Runs: fx.runs},
	}
	fx.p = NewPipeline(d, NewRegistry(zap.NewNop()), Config{OutgressPremium: premiumSubj, OutgressStandard: standardSubj})
	fx.nc = bustest.NATS(t)
	require.NoError(t, SubscribeAutomationRPC(fx.nc, "sesame-rpc", AutomationRPCDeps{Pipeline: fx.p, Client: valk, Log: zap.NewNop()}))
	return fx
}

func call[T any](t *testing.T, nc *nats.Conn, subject string, req any) T {
	t.Helper()
	body, err := codec.Marshal(req)
	require.NoError(t, err)
	msg, err := nc.Request(subject, body, 5*time.Second)
	require.NoError(t, err)
	var out T
	require.NoError(t, codec.Unmarshal(msg.Data, &out))
	return out
}

func (fx *rpcFixture) run(t *testing.T, name, source, requestID string) automationsrpc.RunReply {
	t.Helper()
	return call[automationsrpc.RunReply](t, fx.nc, automationsrpc.SubjectRun, automationsrpc.RunRequest{
		BroadcasterID: fx.bidSt, Name: name, Source: source, RequestID: requestID,
	})
}

func (fx *rpcFixture) chatCount() int { return len(fx.pub.snapshot()) }

func TestAutomationRunRPCAcceptsAndPublishesOutput(t *testing.T) {
	fx := newRPCFixture(t, automationOn(), chatAutomation("a1", "greet", "manual", `{}`))

	reply := fx.run(t, "GREET", automationsrpc.SourceDashboard, "req-1")

	require.True(t, reply.Accepted, reply.Error)
	require.NotEmpty(t, reply.RunID)
	require.Equal(t, 1, fx.chatCount())
	got := fx.pub.snapshot()[0]
	assert.Contains(t, []string{premiumSubj, standardSubj}, got.subject)
	assert.JSONEq(t, `{"broadcaster_id":"`+fx.bidSt+`","message":"hello from greet"}`, string(got.msg.Payload))
}

func TestAutomationRehearseRPCRefusesOnlyOversizeDefinitions(t *testing.T) {
	fx := newRPCFixture(t, automationOn())
	cases := []struct {
		name    string
		mutate  func(*automation.Definition)
		refused bool
	}{
		{"definition with issues still rehearses", func(d *automation.Definition) { d.Version = 2 }, false},
		{"oversize definition is refused", func(d *automation.Definition) {
			text, _ := codec.Marshal(map[string]any{"text": strings.Repeat("a", automation.MaxDefinitionBytes)})
			d.Actions = []automation.Action{{Type: "chat", Params: text}}
		}, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			def := chatAutomation("a1", "greet", "command", `{"name":"!hello"}`).Definition
			c.mutate(&def)
			reply := call[automationsrpc.RehearseReply](t, fx.nc, automationsrpc.SubjectRehearse, automationsrpc.RehearseRequest{Definition: def})
			if c.refused {
				require.Equal(t, rpc.CodeInvalid, reply.Code)
				return
			}
			require.Empty(t, reply.Error)
			assert.True(t, reply.Starts)
			require.NotEmpty(t, reply.Issues)
			assert.Equal(t, "version", reply.Issues[0].Path)
		})
	}
}

type blockingSource struct{ finished chan struct{} }

func (s blockingSource) Automations(ctx context.Context, _ uint64) ([]automation.Automation, error) {
	<-ctx.Done()
	close(s.finished)
	return nil, ctx.Err()
}

func (s blockingSource) AutomationIndex(ctx context.Context, id uint64) (*automation.TriggerIndex, error) {
	list, err := s.Automations(ctx, id)
	return automation.CompileIndex(list), err
}

func TestAutomationRunRPCStopsAtTheCallersDeadline(t *testing.T) {
	fx := newRPCFixture(t, automationOn())
	source := blockingSource{finished: make(chan struct{})}
	fx.p.automations.Source = source
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()

	_, err := bus.RequestJSON[automationsrpc.RunReply](ctx, fx.nc, automationsrpc.SubjectRun, automationsrpc.RunRequest{
		BroadcasterID: fx.bidSt, Name: "greet", Source: automationsrpc.SourceDashboard, RequestID: "deadline",
	})

	require.Error(t, err)
	select {
	case <-source.finished:
	case <-time.After(automationRPCTimeout / 2):
		t.Fatal("the run outlived its caller")
	}
}

func TestAutomationRunRPCRefusals(t *testing.T) {
	cases := []struct {
		name    string
		modules map[string]projection.ModuleView
		runName string
		source  string
		reqID   string
		code    rpc.Code
	}{
		{"unknown name", automationOn(), "missing", automationsrpc.SourceDashboard, "r", rpc.CodeNotFound},
		{"invalid source", automationOn(), "greet", "web", "r", rpc.CodeInvalid},
		{"missing request id", automationOn(), "greet", automationsrpc.SourceDashboard, "", rpc.CodeInvalid},
		{"module off", nil, "greet", automationsrpc.SourceDashboard, "r", rpc.CodeForbidden},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fx := newRPCFixture(t, tc.modules, chatAutomation("a1", "greet", "manual", `{}`))

			reply := fx.run(t, tc.runName, tc.source, tc.reqID)

			assert.False(t, reply.Accepted)
			assert.Equal(t, tc.code, reply.Code)
			assert.Zero(t, fx.chatCount())
		})
	}
}

func TestAutomationRunRPCDuplicateRequestRunsOnce(t *testing.T) {
	fx := newRPCFixture(t, automationOn(), chatAutomation("a1", "greet", "manual", `{}`))

	first := fx.run(t, "greet", automationsrpc.SourceDashboard, "same")
	second := fx.run(t, "greet", automationsrpc.SourceDashboard, "same")

	require.True(t, first.Accepted)
	assert.True(t, second.Accepted)
	assert.Equal(t, first.RunID, second.RunID)
	assert.Equal(t, 1, fx.chatCount())
}

const probeRequestID = "probe"

func (fx *rpcFixture) holdClaim(t *testing.T) {
	t.Helper()
	cmd := fx.valk.B().Set().Key(runRequestKey(fx.bid, probeRequestID)).Value(pkg_valkey.ClaimValue).Build()
	require.NoError(t, fx.valk.Do(context.Background(), cmd).Error())
}

func (fx *rpcFixture) claimExists(t *testing.T) bool {
	t.Helper()
	n, err := fx.valk.Do(context.Background(), fx.valk.B().Exists().Key(runRequestKey(fx.bid, probeRequestID)).Build()).AsInt64()
	require.NoError(t, err)
	return n == 1
}

func TestAutomationRunRPCPendingClaimRepliesAcceptedWithoutRunID(t *testing.T) {
	fx := newRPCFixture(t, automationOn(), chatAutomation("a1", "greet", "manual", `{}`))
	fx.holdClaim(t)

	reply := fx.run(t, "greet", automationsrpc.SourceDashboard, probeRequestID)

	assert.True(t, reply.Accepted)
	assert.Empty(t, reply.RunID)
	assert.Zero(t, fx.chatCount())
}

func TestAutomationRunRPCRefusalReleasesClaim(t *testing.T) {
	fx := newRPCFixture(t, automationOn(), chatAutomation("a1", "greet", "manual", `{}`))

	reply := fx.run(t, "no-such-automation", automationsrpc.SourceDashboard, probeRequestID)

	require.False(t, reply.Accepted)
	assert.False(t, fx.claimExists(t))
}

func TestValkeyRunLogReadsAndWritesThroughPrimary(t *testing.T) {
	client := newHotPathTestClient(t)

	assert.True(t, pkg_valkey.IsPrimary(NewValkeyRunLog(client, zap.NewNop()).client))
}

func TestAutomationRunsRPCReturnsNewestFirstWithFilter(t *testing.T) {
	fx := newRPCFixture(t, automationOn(),
		chatAutomation("a1", "one", "manual", `{}`), chatAutomation("a2", "two", "manual", `{}`))
	var ids []string
	for i, name := range []string{"one", "two", "one"} {
		reply := fx.run(t, name, automationsrpc.SourceDashboard, "r"+strconv.Itoa(i))
		require.True(t, reply.Accepted)
		ids = append(ids, reply.RunID)
	}

	all := call[automationrpc.RunsReply](t, fx.nc, automationrpc.RunsSubject, automationrpc.RunsRequest{BroadcasterID: fx.bidSt})
	assert.Equal(t, []string{ids[2], ids[1], ids[0]}, runIDs(all.Runs))

	one := call[automationrpc.RunsReply](t, fx.nc, automationrpc.RunsSubject, automationrpc.RunsRequest{BroadcasterID: fx.bidSt, AutomationID: "a1", Limit: 1})
	assert.Equal(t, []string{ids[2]}, runIDs(one.Runs))

	bad := call[automationrpc.RunsReply](t, fx.nc, automationrpc.RunsSubject, automationrpc.RunsRequest{BroadcasterID: "x"})
	assert.Equal(t, rpc.CodeInvalid, bad.Code)
}
