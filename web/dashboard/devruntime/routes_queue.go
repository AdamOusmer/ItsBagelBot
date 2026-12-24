//go:build dev

// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package devruntime

import (
	"cmp"
	"context"
	"encoding/json"
	"slices"
	"time"

	drawrpc "ItsBagelBot/internal/domain/rpc/draw"
	"ItsBagelBot/pkg/playqueue"
)

const queueCallTimeout = time.Second

var queueOwner = ownerNumber()

type queueCall func(ctx context.Context, req drawrpc.QueueRequest) (done bool, err error)

func (rt *runtime) queueSettings() (playqueue.Settings, error) {
	for _, row := range rt.modules {
		if row["name"] == "queue" {
			raw, err := json.Marshal(row["configs"])
			if err != nil {
				return playqueue.Settings{}, err
			}
			return playqueue.ParseSettings(raw)
		}
	}
	return playqueue.Settings{}, nil
}

func (rt *runtime) queueRoutes(store *playqueue.Store) map[string]route {
	call := func(rotate bool) queueCall {
		return func(ctx context.Context, req drawrpc.QueueRequest) (bool, error) {
			settings, err := rt.queueSettings()
			if err != nil {
				return false, err
			}
			called, err := store.Next(ctx, queueOwner, playqueue.Call{Count: cmp.Or(req.Count, settings.Party()), Rotate: rotate, Now: time.Now()})
			return len(called.Players) > 0, err
		}
	}
	calls := map[string]queueCall{
		drawrpc.VerbQueueOpen: func(ctx context.Context, req drawrpc.QueueRequest) (bool, error) {
			return true, store.Open(ctx, queueOwner, playqueue.Opening{Access: playqueue.Access(req.Access)})
		},
		drawrpc.VerbQueueClose: func(ctx context.Context, req drawrpc.QueueRequest) (bool, error) {
			if req.Seconds == 0 {
				return true, store.Close(ctx, queueOwner, time.Time{})
			}
			return true, store.Close(ctx, queueOwner, time.Now().Add(time.Duration(req.Seconds)*time.Second))
		},
		drawrpc.VerbQueueNext:   call(false),
		drawrpc.VerbQueueRotate: call(true),
		drawrpc.VerbQueuePick: func(ctx context.Context, req drawrpc.QueueRequest) (bool, error) {
			called, err := store.Pick(ctx, queueOwner, time.Now(), chosenPlayers(req)...)
			return len(called.Players) > 0, err
		},
		drawrpc.VerbQueueAdd: func(ctx context.Context, req drawrpc.QueueRequest) (bool, error) {
			entry := playqueue.GuestEntry(req.Name)
			if req.Player != "" {
				entry = playqueue.Entry{ID: playqueue.ViewerID(req.Player), Login: req.Login, Name: req.Name}
			}
			result, err := store.Join(ctx, queueOwner, playqueue.JoinRequest{Entry: entry, Force: true, Now: time.Now()})
			return result.Outcome == playqueue.Joined, err
		},
		drawrpc.VerbQueueRemove: func(ctx context.Context, req drawrpc.QueueRequest) (bool, error) {
			return store.Remove(ctx, queueOwner, time.Now(), chosenPlayers(req)...)
		},
		drawrpc.VerbQueueMove: func(ctx context.Context, req drawrpc.QueueRequest) (bool, error) {
			moved := int64(0)
			for _, player := range slices.Backward(chosenPlayers(req)) {
				spot, err := store.Move(ctx, queueOwner, player, req.Spot)
				if err != nil {
					return false, err
				}
				moved += spot
			}
			return moved > 0, nil
		},
		drawrpc.VerbQueueShuffle: func(ctx context.Context, _ drawrpc.QueueRequest) (bool, error) {
			_, err := store.Shuffle(ctx, queueOwner)
			return true, err
		},
		drawrpc.VerbQueueClear: func(ctx context.Context, _ drawrpc.QueueRequest) (bool, error) {
			return true, store.Clear(ctx, queueOwner)
		},
	}
	routes := map[string]route{}
	for verb, run := range calls {
		routes[drawrpc.QueuePrefix+"."+verb] = queueRoute(run)
	}
	return routes
}

func chosenPlayers(req drawrpc.QueueRequest) []playqueue.ViewerID {
	viewers := make([]playqueue.ViewerID, len(req.Players))
	for i, player := range req.Players {
		viewers[i] = playqueue.ViewerID(player)
	}
	return viewers
}

func queueRoute(run queueCall) route {
	return func(body object) any {
		var req drawrpc.QueueRequest
		raw, err := json.Marshal(body)
		if err == nil {
			err = json.Unmarshal(raw, &req)
		}
		if err != nil {
			return refusal("invalid", "bad queue request")
		}
		ctx, cancel := context.WithTimeout(context.Background(), queueCallTimeout)
		defer cancel()
		done, err := run(ctx, req)
		switch {
		case err != nil:
			return refusal("internal", "dev queue unavailable")
		case !done:
			return object{"reason": "gone", "error": "queue action no longer applies", "code": "conflict"}
		}
		return object{"done": true}
	}
}

const demoRedeemer = playqueue.ViewerID("505")

func demoLine() []playqueue.Entry {
	return []playqueue.Entry{
		{ID: "501", Login: "crumbcatcher", Name: "CrumbCatcher", Standing: playqueue.Moderator},
		{ID: "502", Login: "toastedtomato", Name: "ToastedTomato", Standing: playqueue.Subscriber},
		{ID: "503", Login: "sesame_sam", Name: "sesame_sam", Standing: playqueue.VIP},
		{ID: "504", Login: "lox_and_load", Name: "lox_and_load"},
		{ID: demoRedeemer, Login: "pixelpretzel", Name: "PixelPretzel", Standing: playqueue.Subscriber},
		{ID: "506", Login: "nightowl_nox", Name: "nightowl_nox"},
		playqueue.GuestEntry("Sam from work"),
		{ID: "508", Login: "cream_cheese_kid", Name: "cream_cheese_kid", Standing: playqueue.Follower},
		{ID: "509", Login: "everythingbagel", Name: "EverythingBagel"},
	}
}

func joinDemoLine(ctx context.Context, store *playqueue.Store, now time.Time) error {
	players := demoLine()
	for index, player := range players {
		at := now.Add(-time.Duration(len(players)-index) * time.Minute)
		if _, err := store.Join(ctx, queueOwner, playqueue.JoinRequest{Entry: player, Force: true, Now: at}); err != nil {
			return err
		}
	}
	return nil
}

func seedPlayQueue(ctx context.Context, store *playqueue.Store) error {
	now := time.Now()
	ids := []playqueue.ViewerID{}
	for _, player := range demoLine() {
		ids = append(ids, player.ID)
	}
	steps := []func() error{
		func() error {
			_, err := store.Remove(ctx, queueOwner, now, ids...)
			return err
		},
		func() error { return store.Clear(ctx, queueOwner) },
		func() error { return store.StartStream(ctx, queueOwner) },
		func() error { return store.Open(ctx, queueOwner, playqueue.Opening{}) },
		func() error { return joinDemoLine(ctx, store, now) },
		func() error {
			_, err := store.Next(ctx, queueOwner, playqueue.Call{Count: 1, Now: now.Add(-4 * time.Minute)})
			return err
		},
		func() error {
			_, err := store.Boost(ctx, queueOwner, playqueue.BoostRequest{Viewer: demoRedeemer, Now: now})
			return err
		},
	}
	for _, step := range steps {
		if err := step(); err != nil {
			return err
		}
	}
	return nil
}
