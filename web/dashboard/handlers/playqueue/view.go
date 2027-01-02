// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package playqueue

import (
	"context"
	"sync"
	"time"

	"go.uber.org/zap"

	contract "ItsBagelBot/internal/domain/rpc/projection"
	"ItsBagelBot/pkg/catalog"
	"ItsBagelBot/pkg/playqueue"

	"ItsBagelBot/web/dashboard/services"
)

const shownRows = 200

var roles = map[playqueue.Standing]string{
	playqueue.Follower: "follower", playqueue.Subscriber: "sub", playqueue.VIP: "vip", playqueue.Moderator: "mod",
}

type Player struct {
	ID       string `json:"id"`
	Login    string `json:"login"`
	Name     string `json:"name"`
	Note     string `json:"note"`
	Role     string `json:"role"`
	Guest    bool   `json:"guest"`
	JoinedAt int64  `json:"joinedAt"`
	Games    int64  `json:"games"`
	Boost    int64  `json:"boost"`
	Wait     *int64 `json:"wait"`
}

type Line struct {
	Open     bool     `json:"open"`
	ClosesAt int64    `json:"closesAt"`
	CalledAt int64    `json:"calledAt"`
	Access   string   `json:"access"`
	Total    int64    `json:"total"`
	Playing  []Player `json:"playing"`
	Waiting  []Player `json:"waiting"`
	Degraded bool     `json:"degraded"`
	At       int64    `json:"at"`
}

type pageSettings struct {
	enabled  bool
	revision int
	config   map[string]string
	rules    playqueue.Settings
	degraded bool
}

type rewardView struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Cost     int    `json:"cost"`
	Color    string `json:"color"`
	Cooldown int    `json:"cooldown"`
}

func rulesOf(rows []contract.ModuleView) playqueue.Settings {
	row := services.ModuleRow(rows, catalog.ModQueue)
	if row == nil {
		return playqueue.Settings{}
	}
	rules, _ := playqueue.ParseSettings(row.Configs)
	return rules
}

func readSettings(ctx context.Context, svc *services.Services, userID string) pageSettings {
	rows, err := svc.ListModulesForEditing(ctx, userID)
	if err != nil {
		svc.Log.Warn("play queue settings unavailable", zap.Error(err))
		return pageSettings{config: map[string]string{}, degraded: true}
	}
	row := services.ModuleRow(rows, catalog.ModQueue)
	view := pageSettings{enabled: row != nil && row.IsEnabled, rules: rulesOf(rows)}
	view.config, view.revision = services.ModuleEditState(row)
	delete(view.config, "blocked")
	delete(view.config, "rewardId")
	return view
}

func (s pageSettings) blocked() []playqueue.BlockedViewer {
	return append([]playqueue.BlockedViewer{}, s.rules.Blocked...)
}

func millis(at time.Time) int64 {
	if at.IsZero() {
		return 0
	}
	return at.UnixMilli()
}

func playerOf(entry playqueue.Entry) Player {
	return Player{
		ID: string(entry.ID), Login: entry.Login, Name: entry.Name, Note: entry.Note, Role: roles[entry.Standing],
		Guest: entry.ID.Guest(), JoinedAt: entry.At, Games: entry.Games, Boost: entry.Boost,
	}
}

func players(entries []playqueue.Entry) []Player {
	rows := make([]Player, len(entries))
	for i, entry := range entries {
		rows[i] = playerOf(entry)
	}
	return rows
}

func lineView(line playqueue.Snapshot, rules playqueue.Settings, now time.Time) Line {
	open := line.Accepting(now)
	if !open {
		line.Access = ""
	}
	view := Line{
		Open: open, ClosesAt: millis(line.ClosesAt), CalledAt: millis(line.CalledAt),
		Access: string(rules.EffectiveAccess(line.Access)), Total: line.Total,
		Playing: players(line.Playing), Waiting: players(line.Waiting), At: now.UnixMilli(),
	}
	for i := range view.Waiting {
		if wait, known := rules.Wait(playqueue.Progress{Position: int64(i + 1), CalledAt: line.CalledAt, Now: now}); known {
			seconds := int64(wait / time.Second)
			view.Waiting[i].Wait = &seconds
		}
	}
	return view
}

func readLine(ctx context.Context, svc *services.Services, userID string, rules func() playqueue.Settings) Line {
	var (
		line playqueue.Snapshot
		err  error
		wg   sync.WaitGroup
	)
	wg.Go(func() { rules() })
	wg.Go(func() { line, err = svc.PlayQueue(ctx, userID, shownRows) })
	wg.Wait()
	if err != nil {
		svc.Log.Warn("play queue line unavailable", zap.Error(err))
		return Line{Access: string(rules().EffectiveAccess("")), Playing: []Player{}, Waiting: []Player{}, Degraded: true, At: time.Now().UnixMilli()}
	}
	return lineView(line, rules(), time.Now())
}

func currentLine(ctx context.Context, svc *services.Services, userID string) Line {
	return readLine(ctx, svc, userID, sync.OnceValue(func() playqueue.Settings {
		rows, _ := svc.ListModules(ctx, userID)
		return rulesOf(rows)
	}))
}

func readReward(ctx context.Context, svc *services.Services, userID, rewardID string) *rewardView {
	if rewardID == "" {
		return nil
	}
	remote, found := svc.LiveRewards(ctx, userID)[services.RewardID(rewardID)]
	if !found {
		return &rewardView{ID: rewardID}
	}
	view := &rewardView{ID: rewardID, Title: remote.Title, Cost: remote.Cost, Color: remote.BackgroundColor}
	if remote.GlobalCooldownEnabled {
		view.Cooldown = remote.GlobalCooldownSeconds
	}
	return view
}
