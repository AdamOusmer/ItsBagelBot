// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package modules

import (
	"context"
	"strings"
	"time"

	"ItsBagelBot/app/twitch/sesame/engine"
	"ItsBagelBot/app/twitch/sesame/module"
	"ItsBagelBot/internal/domain/event/eventsub"
	"ItsBagelBot/internal/projection"
	"ItsBagelBot/pkg/catalog"
	"ItsBagelBot/pkg/playqueue"
)

type queueWindow func(h queueHost) engine.CooldownWindow

func queueCooldown(command string) catalog.RuntimeCommand {
	spec, _ := catalog.RuntimeModuleByKey(catalog.ModQueue)
	cmd, _ := spec.Command(command)
	return cmd
}

func queueChannelWindow(name string) queueWindow {
	ttl := queueCooldown("list").Cooldown
	return func(h queueHost) engine.CooldownWindow {
		return engine.CooldownWindow{Key: engine.CommandCooldownKey(h.c.BroadcasterID, name), TTL: ttl}
	}
}

func queueViewerWindow(name string) queueWindow {
	ttl := queueCooldown(name).UserCooldown
	return func(h queueHost) engine.CooldownWindow {
		return engine.CooldownWindow{Key: engine.ViewerCooldownKey(h.c, name), TTL: ttl}
	}
}

type queueConfig struct {
	playqueue.Settings
	JoinMessage    string `json:"joinMessage"`
	AlreadyMessage string `json:"alreadyMessage"`
	LeaveMessage   string `json:"leaveMessage"`
	NextMessage    string `json:"nextMessage"`
	OpenedMessage  string `json:"openedMessage"`
	ClosedMessage  string `json:"closedMessage"`
	BoostMessage   string `json:"boostMessage"`
}

func Queue(d engine.Deps) module.Module {
	d.Log = moduleLog(d)
	m := module.FromCatalog(catalog.ModQueue)
	m.Command("queue").Run(queueRun(d, queueHost.dispatch))
	m.Command("join").Run(queueRun(d, queueHost.join))
	m.Command("leave").Run(queueRun(d, queueHost.leave))
	m.Command("pos").Run(queueRun(d, queueHost.position))
	m.Command("list").Run(queueRun(d, queueHost.list))
	m.On(eventsub.RewardRedemption, queueEvent(d, queueHost.redeemed))
	m.On(eventsub.StreamOnline, queueEvent(d, queueHost.streamStarted))
	return m.Build()
}

type queueHost struct {
	chatReplier
	d   engine.Deps
	cfg queueConfig
	now time.Time
}

func newQueueHost(d engine.Deps, c *module.Context) queueHost {
	h := queueHost{chatReplier: newChatReplier(c), d: d, now: time.Now()}
	_ = c.Decode(&h.cfg)
	return h
}

type queueAction func(h queueHost, ctx context.Context, args string, emit module.Emit) error

func queueRun(d engine.Deps, run queueAction) module.RunFunc {
	return func(ctx context.Context, c *module.Context, args string, emit module.Emit) error {
		if d.Queue == nil {
			return nil
		}
		return run(newQueueHost(d, c), ctx, strings.TrimSpace(args), emit)
	}
}

func queueEvent(d engine.Deps, run func(queueHost, context.Context, module.Emit) error) module.EventHandler {
	return func(ctx context.Context, c *module.Context, emit module.Emit) error {
		if d.Queue == nil {
			return nil
		}
		return run(newQueueHost(d, c), ctx, emit)
	}
}

var queueViewerActions = map[string]queueAction{
	"":      queueHost.status,
	"join":  queueHost.join,
	"leave": queueHost.leave,
	"pos":   queueCooled(queueViewerWindow("pos"), queueHost.position),
	"list":  queueCooled(queueChannelWindow("list"), queueHost.list),
	"full":  queueCooled(queueChannelWindow("queue_full"), queueHost.full),
}

var queueModActions = map[string]queueAction{
	"open":    queueHost.open,
	"close":   queueHost.close,
	"next":    queueHost.next,
	"rotate":  queueHost.rotate,
	"pick":    queueHost.pick,
	"add":     queueHost.add,
	"remove":  queueHost.remove,
	"move":    queueHost.move,
	"shuffle": queueHost.shuffle,
	"notes":   queueHost.notes,
	"clear":   queueHost.clear,
}

func (h queueHost) dispatch(ctx context.Context, args string, emit module.Emit) error {
	sub, rest := splitFirst(args)
	sub = strings.ToLower(sub)
	if run, known := queueViewerActions[sub]; known {
		return run(h, ctx, rest, emit)
	}
	run, known := queueModActions[sub]
	if !known {
		h.reply(emit, "", "queue.err.usage")
		return nil
	}
	if !h.c.Chatter().Allows(module.RoleModerator) {
		return nil
	}
	return h.d.Dedup.Effect(ctx, engine.EffectRef{Identity: engine.EventIdentity(&h.c.Env), Effect: "queue"}, func(ctx context.Context) error {
		return run(h, ctx, rest, emit)
	})
}

func queueCooled(window queueWindow, run queueAction) queueAction {
	return func(h queueHost, ctx context.Context, args string, emit module.Emit) error {
		if h.d.Cooldown == nil {
			return run(h, ctx, args, emit)
		}
		held := window(h)
		ok, err := h.d.Cooldown.Allow(ctx, held.Key, held.TTL)
		if err != nil || !ok {
			return err
		}
		return run(h, ctx, args, emit)
	}
}

func (h queueHost) full(ctx context.Context, _ string, emit module.Emit) error {
	link, _ := publicPageURL(ctx, h.c, h.d, publicPage{
		base:        h.d.QueueBaseURL,
		defaultBase: "https://queue.itsbagelbot.com",
		path:        "/",
		hidden:      func(projection.User) bool { return false },
	})
	h.reply(emit, "", "queue.full", "url", link)
	return nil
}
