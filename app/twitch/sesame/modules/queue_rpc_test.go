// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package modules

import (
	"context"
	"testing"
	"time"

	"ItsBagelBot/app/twitch/sesame/engine"
	drawrpc "ItsBagelBot/internal/domain/rpc/draw"
	"ItsBagelBot/internal/projection"
	"ItsBagelBot/pkg/bus"
	"ItsBagelBot/pkg/bus/bustest"
	"ItsBagelBot/pkg/playqueue"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

type queueRPCCase struct {
	name   string
	verb   string
	req    drawrpc.QueueRequest
	queue  fakeQueue
	off    bool
	reason string
	code   string
	chat   []string
	line   []string
}

func (tc queueRPCCase) call(t *testing.T, d engine.Deps, pub bus.Publisher) drawrpc.QueueReply {
	t.Helper()
	nc := bustest.NATS(t)
	wiring := bus.RPCWiring{NC: nc, Queue: "test-queue", Log: zap.NewNop()}
	require.NoError(t, SubscribeQueueRPC(wiring, d, engine.AnnouncementConfig{Proj: d.Proj, Pub: pub}))
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	var reply drawrpc.QueueReply
	require.NoError(t, bus.RequestInto(ctx, nc, bus.RPCRequest{Subject: drawrpc.QueuePrefix + "." + tc.verb, Body: tc.req, DecodeErrorReply: true}, &reply))
	return reply
}

func (tc queueRPCCase) run(t *testing.T) {
	q, pub := tc.queue, &variablePublisher{}
	d := queueDeps(&q)
	d.Proj = &fakeProj{modules: []projection.ModuleView{{Name: "queue", IsEnabled: !tc.off, Configs: []byte(`{"partySize":"2"}`)}}}
	if tc.req.UserID == "" {
		tc.req.UserID, tc.req.ActorID, tc.req.Source = "100", "100", "dashboard"
	}
	reply := tc.call(t, d, pub)
	assert.Equal(t, tc.reason, reply.Reason)
	assert.Equal(t, tc.code, string(reply.Code))
	assert.Equal(t, tc.reason == "" && tc.code == "", reply.Done)
	assert.Equal(t, append([]string{}, tc.line...), queueNames(q.line))
	assert.Equal(t, tc.chat, drawReplies(t, pub))
}

func TestQueueRPC(t *testing.T) {
	const conflict = "conflict"
	bob := drawrpc.QueueRequest{Players: []string{"bob"}}
	pair := drawrpc.QueueRequest{Players: []string{"carl", "bob"}}
	for _, tc := range []queueRPCCase{
		{name: "open tells chat who can join", verb: "open", req: drawrpc.QueueRequest{Access: "sub"}, chat: []string{"The queue is now open! Type !join to get in line. Who can join: subscribers, VIPs and mods."}},
		{name: "open refuses an unknown group", verb: "open", req: drawrpc.QueueRequest{Access: "friends"}, reason: "invalid", code: conflict},
		{name: "close with a countdown", verb: "close", req: drawrpc.QueueRequest{Seconds: 60}, queue: openLine(), chat: []string{"The queue closes in 1m."}},
		{name: "next calls the configured group", verb: "next", queue: openLine("alice", "bob", "carl"), chat: []string{"@alice, @bob you are up next! (1 still waiting)"}, line: []string{"carl"}},
		{name: "next on an empty line", verb: "next", queue: openLine(), reason: "empty", code: conflict},
		{name: "pick calls one player", verb: "pick", req: bob, queue: openLine("alice", "bob"), chat: []string{"@bob you are up next! (1 still waiting)"}, line: []string{"alice"}},
		{name: "a player who left cannot be picked", verb: "pick", req: bob, queue: openLine("alice"), reason: "gone", code: conflict, line: []string{"alice"}},
		{name: "remove stays out of chat", verb: "remove", req: bob, queue: openLine("alice", "bob"), line: []string{"alice"}},
		{name: "pick calls a hand-made team in one message", verb: "pick", req: pair, queue: openLine("alice", "bob", "carl"), chat: []string{"@carl, @bob you are up next! (1 still waiting)"}, line: []string{"alice"}},
		{name: "remove takes several players", verb: "remove", req: pair, queue: openLine("alice", "bob", "carl"), line: []string{"alice"}},
		{name: "move stays out of chat", verb: "move", req: drawrpc.QueueRequest{Players: []string{"bob"}, Spot: 1}, queue: openLine("alice", "bob"), line: []string{"bob", "alice"}},
		{name: "several players keep their order at the front", verb: "move", req: drawrpc.QueueRequest{Players: []string{"carl", "bob"}, Spot: 1}, queue: openLine("alice", "bob", "carl"), line: []string{"carl", "bob", "alice"}},
		{name: "several players only move to the front", verb: "move", req: drawrpc.QueueRequest{Players: []string{"alice", "bob"}, Spot: 2}, queue: openLine("alice", "bob", "carl"), reason: "invalid", code: conflict, line: []string{"alice", "bob", "carl"}},
		{name: "add a guest", verb: "add", req: drawrpc.QueueRequest{Name: " Sam "}, queue: openLine("alice"), line: []string{"alice", "Sam"}},
		{name: "add a viewer by id", verb: "add", req: drawrpc.QueueRequest{Player: "77", Login: "zoe", Name: "Zoe"}, queue: openLine("alice"), line: []string{"alice", "Zoe"}},
		{name: "add refuses a viewer without a real id", verb: "add", req: drawrpc.QueueRequest{Player: "guest:zoe", Login: "zoe"}, queue: openLine(), reason: "invalid", code: conflict},
		{name: "add needs a name", verb: "add", req: drawrpc.QueueRequest{Name: "  "}, queue: openLine(), reason: "invalid", code: conflict},
		{name: "shuffle", verb: "shuffle", queue: openLine("alice", "bob"), line: []string{"bob", "alice"}},
		{name: "clear", verb: "clear", queue: openLine("alice", "bob")},
		{name: "a disabled module refuses", verb: "clear", queue: openLine("alice"), off: true, reason: "off", code: conflict, line: []string{"alice"}},
		{name: "remove works while the module is off", verb: "remove", req: bob, queue: openLine("alice", "bob"), off: true, line: []string{"alice"}},
		{name: "a call without an actor is refused", verb: "clear", req: drawrpc.QueueRequest{UserID: "100", Source: "dashboard"}, queue: openLine("alice"), code: "invalid", line: []string{"alice"}},
	} {
		t.Run(tc.name, tc.run)
	}
}

func TestQueueRPCRotateSendsPlayersBack(t *testing.T) {
	q := openLine("alice")
	d := queueDeps(&q)
	d.Proj = &fakeProj{modules: []projection.ModuleView{{Name: "queue", IsEnabled: true}}}
	tc := queueRPCCase{verb: "rotate", req: drawrpc.QueueRequest{UserID: "100", ActorID: "100", Source: "dashboard", Count: 3}}
	require.True(t, tc.call(t, d, &variablePublisher{}).Done)
	assert.Equal(t, playqueue.Call{Count: 3, Rotate: true, Now: q.calls[0].Now}, q.calls[0])
}
