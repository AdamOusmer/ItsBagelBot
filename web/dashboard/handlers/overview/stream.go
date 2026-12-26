// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package overview

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"go.laravel.com/routing"
	"go.laravel.com/web"

	"ItsBagelBot/web/console/platform/session"
	"ItsBagelBot/web/dashboard/handlers/overview/live"
	"ItsBagelBot/web/dashboard/services"
)

const (
	tickInterval   = 5 * time.Second
	pingInterval   = 25 * time.Second
	unchangedFrame = "{}"
)

var readyEvent = web.Event{Name: "ready", Data: "1"}

func boardID(r *web.Request) string {
	cur := session.Current(r)
	if !session.HasOwnerAccess(cur) {
		return ""
	}
	return cur.UserID
}

func unauthorized() *web.Response {
	return web.Text("unauthorized").WithStatus(http.StatusUnauthorized)
}

type attachFunc func(*live.Subscriber) (detach func())

func serve(r *web.Request, keepAlive time.Duration, attach attachFunc) *web.Response {
	revocations, viewer := services.From(r.Context()).Revocations, *session.Current(r)
	stream := func(send func(web.Event) error) error {
		ctx, cancel := revocations.StreamContext(r.Context(), viewer)
		defer cancel()
		sink := live.NewSubscriber()
		defer attach(sink)()
		return sink.Serve(ctx, send)
	}
	return web.EventStream{KeepAlive: keepAlive, WithoutEndEvent: true, Stream: stream}.Response().
		WithHeader("Cache-Control", "no-store").WithHeader("Connection", "keep-alive").WithHeader("X-Accel-Buffering", "no")
}

func eventsStream(hub *live.Hub, r *web.Request) *web.Response {
	board := boardID(r)
	if board == "" {
		return unauthorized()
	}
	hub.Observe(services.From(r.Context()).Fabric)
	return serve(r, pingInterval, func(sink *live.Subscriber) func() {
		sink.Push(readyEvent)
		return hub.Subscribe(board, sink)
	})
}

type livePayload struct {
	Stream   services.StreamMeta      `json:"stream"`
	History  services.StreamHistory   `json:"history"`
	Counters services.StreamCounters  `json:"counters"`
	Volume   services.ChatVolume      `json:"volume"`
	Feed     services.ActivityFeed    `json:"feed"`
	Answered services.AnsweredTonight `json:"answered"`
}

func await(ctx context.Context, svc *services.Services, board string) (livePayload, error) {
	lanes := svc.OverviewLanes(ctx, board)
	var p livePayload
	var err error
	if p.Stream, err = lanes.Stream.Await(ctx); err != nil {
		return p, err
	}
	if p.History, err = lanes.History.Await(ctx); err != nil {
		return p, err
	}
	if p.Counters, err = lanes.Counters.Await(ctx); err != nil {
		return p, err
	}
	if p.Volume, err = lanes.Volume.Await(ctx); err != nil {
		return p, err
	}
	if p.Feed, err = lanes.Feed.Await(ctx); err != nil {
		return p, err
	}
	p.Answered, err = awaitAnswered(ctx, lanes)
	return p, err
}

func awaitAnswered(ctx context.Context, lanes *services.OverviewLanes) (services.AnsweredTonight, error) {
	answered, err := lanes.Answered.Await(ctx)
	if answered.Commands == nil {
		answered.Commands = []services.AnsweredCommand{}
	}
	return answered, err
}

func liveFrame(svc *services.Services) live.Frame {
	return func(ctx context.Context, board string) (string, error) {
		payload, err := await(ctx, svc, board)
		if err != nil {
			return "", err
		}
		body, err := json.Marshal(payload)
		return string(body), err
	}
}

func overviewStream(broadcast *live.Broadcast, r *web.Request) *web.Response {
	board := boardID(r)
	if board == "" {
		return unauthorized()
	}
	return serve(r, 0, func(sink *live.Subscriber) func() {
		sink.Push(readyEvent)
		return broadcast.Subscribe(board, sink)
	})
}

func RegisterLive(r *routing.Router, _ *services.Services) {
	hub := live.NewHub()
	r.Get("/events", func(req *web.Request) *web.Response { return eventsStream(hub, req) })
}
