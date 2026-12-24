// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package modules

import (
	"cmp"
	"context"
	"slices"
	"strconv"
	"time"

	"ItsBagelBot/app/twitch/sesame/engine"
	"ItsBagelBot/app/twitch/sesame/module"
	"ItsBagelBot/internal/domain/event/lane"
	"ItsBagelBot/internal/domain/rpc"
	drawrpc "ItsBagelBot/internal/domain/rpc/draw"
	"ItsBagelBot/pkg/bus"
	"ItsBagelBot/pkg/catalog"
	"ItsBagelBot/pkg/playqueue"
)

const queueRPCTimeout = 5 * time.Second

type queueRPC struct {
	deps engine.Deps
	post engine.AnnouncementConfig
}

type queueCommand func(h queueHost, ctx context.Context, req drawrpc.QueueRequest, emit module.Emit) (refused string, err error)

func SubscribeQueueRPC(w bus.RPCWiring, d engine.Deps, post engine.AnnouncementConfig) error {
	s := queueRPC{deps: d, post: post}
	verbs := make([]bus.Verb[drawrpc.QueueRequest, drawrpc.QueueReply], 0, len(queueCommands))
	for name, run := range queueCommands {
		verbs = append(verbs, bus.VerbForUser(name, s.serve(name, run)))
	}
	return bus.ServeVerbs(w.Within(queueRPCTimeout), drawrpc.QueuePrefix, verbs...)
}

func validQueueCall(req drawrpc.QueueRequest, channel uint64) bool {
	_, err := bus.NonZeroUserID(req.ActorID)
	return err == nil && channel != 0 && req.Source == "dashboard"
}

func (s queueRPC) serve(name string, run queueCommand) func(context.Context, drawrpc.QueueRequest, uint64) (drawrpc.QueueReply, error) {
	return func(ctx context.Context, req drawrpc.QueueRequest, channel uint64) (drawrpc.QueueReply, error) {
		if !validQueueCall(req, channel) {
			return drawrpc.QueueReply{Refusal: rpc.Refused(rpc.CodeInvalid, "invalid user_id, actor_id or source")}, nil
		}
		h, on, err := s.host(ctx, channel, req)
		if err != nil {
			return drawrpc.QueueReply{}, err
		}
		if !on && name != drawrpc.VerbQueueRemove {
			return refuseQueue("off"), nil
		}
		reason, err := run(h, ctx, req, func(o *module.Output) { s.post.Post(ctx, channel, o.Text, s.deps.Log) })
		switch {
		case err != nil:
			return drawrpc.QueueReply{}, err
		case reason != "":
			return refuseQueue(reason), nil
		}
		return drawrpc.QueueReply{Done: true}, nil
	}
}

func refuseQueue(reason string) drawrpc.QueueReply {
	return drawrpc.QueueReply{Reason: reason, Refusal: rpc.Refused(rpc.CodeConflict, "queue action no longer applies")}
}

func (s queueRPC) host(ctx context.Context, channel uint64, req drawrpc.QueueRequest) (queueHost, bool, error) {
	user, err := s.deps.Proj.User(ctx, channel)
	if err != nil {
		return queueHost{}, false, err
	}
	view, found, err := s.deps.Proj.Module(ctx, channel, catalog.ModQueue)
	c := &module.Context{BroadcasterID: channel, Locale: user.Locale, Config: view.Configs, Log: s.deps.Log}
	h := newQueueHost(s.deps, c).speakFor(lane.Mention{UserID: req.ActorID, UserLogin: req.ActorName, UserName: req.ActorName})
	return h, found && view.IsEnabled, err
}

func applied(done bool, err error) (string, error) {
	if err != nil || done {
		return "", err
	}
	return "gone", nil
}

var queueCommands = map[string]queueCommand{
	drawrpc.VerbQueueOpen: func(h queueHost, ctx context.Context, req drawrpc.QueueRequest, emit module.Emit) (string, error) {
		access := playqueue.Access(req.Access)
		if access != "" && !access.Known() {
			return "invalid", nil
		}
		return "", h.openFor(ctx, access, emit)
	},
	drawrpc.VerbQueueClose: func(h queueHost, ctx context.Context, req drawrpc.QueueRequest, emit module.Emit) (string, error) {
		if req.Seconds < 0 {
			return "invalid", nil
		}
		return "", h.closeIn(ctx, time.Duration(req.Seconds)*time.Second, emit)
	},
	drawrpc.VerbQueueNext:   queueCallGroup(false),
	drawrpc.VerbQueueRotate: queueCallGroup(true),
	drawrpc.VerbQueuePick: func(h queueHost, ctx context.Context, req drawrpc.QueueRequest, emit module.Emit) (string, error) {
		return applied(h.callPicked(ctx, emit, chosen(req)...))
	},
	drawrpc.VerbQueueAdd: func(h queueHost, ctx context.Context, req drawrpc.QueueRequest, _ module.Emit) (string, error) {
		return h.addRequested(ctx, req)
	},
	drawrpc.VerbQueueRemove: func(h queueHost, ctx context.Context, req drawrpc.QueueRequest, _ module.Emit) (string, error) {
		return applied(h.d.Queue.Remove(ctx, h.c.BroadcasterID, h.now, chosen(req)...))
	},
	drawrpc.VerbQueueMove: func(h queueHost, ctx context.Context, req drawrpc.QueueRequest, _ module.Emit) (string, error) {
		return h.moveChosen(ctx, chosen(req), req.Spot)
	},
	drawrpc.VerbQueueShuffle: func(h queueHost, ctx context.Context, _ drawrpc.QueueRequest, _ module.Emit) (string, error) {
		_, err := h.d.Queue.Shuffle(ctx, h.c.BroadcasterID)
		return "", err
	},
	drawrpc.VerbQueueClear: func(h queueHost, ctx context.Context, _ drawrpc.QueueRequest, _ module.Emit) (string, error) {
		return "", h.d.Queue.Clear(ctx, h.c.BroadcasterID)
	},
}

func chosen(req drawrpc.QueueRequest) []playqueue.ViewerID {
	viewers := make([]playqueue.ViewerID, len(req.Players))
	for i, player := range req.Players {
		viewers[i] = playqueue.ViewerID(player)
	}
	return viewers
}

func (h queueHost) moveChosen(ctx context.Context, viewers []playqueue.ViewerID, spot int64) (string, error) {
	if len(viewers) > 1 && spot != 1 {
		return "invalid", nil
	}
	moved := false
	for _, viewer := range slices.Backward(viewers) {
		landed, err := h.d.Queue.Move(ctx, h.c.BroadcasterID, viewer, spot)
		if err != nil {
			return "", err
		}
		moved = moved || landed > 0
	}
	return applied(moved, nil)
}

func queueCallGroup(rotate bool) queueCommand {
	return func(h queueHost, ctx context.Context, req drawrpc.QueueRequest, emit module.Emit) (string, error) {
		called, err := h.call(ctx, playqueue.Call{Count: h.party(strconv.Itoa(req.Count)), Rotate: rotate}, emit)
		if err != nil || called {
			return "", err
		}
		return "empty", nil
	}
}

func requestedEntry(req drawrpc.QueueRequest) (playqueue.Entry, bool) {
	if req.Player == "" {
		guest := playqueue.GuestEntry(req.Name)
		return guest, guest.Name != ""
	}
	_, err := bus.NonZeroUserID(req.Player)
	return playqueue.Entry{ID: playqueue.ViewerID(req.Player), Login: req.Login, Name: cmp.Or(req.Name, req.Login)}, err == nil && req.Login != ""
}

func (h queueHost) addRequested(ctx context.Context, req drawrpc.QueueRequest) (string, error) {
	entry, valid := requestedEntry(req)
	if !valid {
		return "invalid", nil
	}
	result, allowed, err := h.addEntry(ctx, entry)
	switch {
	case err != nil:
		return "", err
	case !allowed:
		return "refused", nil
	case result.Outcome != playqueue.Joined:
		return "already", nil
	}
	return "", nil
}
