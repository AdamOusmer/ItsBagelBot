// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package modules

import (
	"context"

	"ItsBagelBot/app/twitch/sesame/engine"
	"ItsBagelBot/app/twitch/sesame/module"
	"ItsBagelBot/internal/domain/event/eventsub"
	gossiprpc "ItsBagelBot/internal/domain/rpc/gossip"
	"ItsBagelBot/pkg/catalog"

	"go.uber.org/zap"
)

const (
	defaultMcsrEloTemplate     = "{mcsr:player}: {mcsr:elo} elo · rank #{mcsr:rank} · {mcsr:wins}W {mcsr:losses}L this season"
	defaultMcsrSessionTemplate = "{mcsr:player} this stream: {mcsr:elochange} elo ({mcsr:elo} now) · {mcsr:wins}W {mcsr:losses}L {mcsr:draws}D in {mcsr:matches} matches"

	legacyMcsrSessionTemplate = "{player} this stream: {elochange} elo ({elo} now) · {wins}W {losses}L in {matches} matches"

	defaultMcsrLastMatchTemplate = "{mcsr:player} vs {mcsr:opponent}: {mcsr:result} · {mcsr:time} · {mcsr:seed} {mcsr:structure} · {mcsr:elochange} elo · {mcsr:ago} ago"
	defaultMcsrRecordTemplate    = "{mcsr:playera} {mcsr:winsa} - {mcsr:winsb} {mcsr:playerb} · {mcsr:played} played"
	defaultMcsrLbTemplate        = "{mcsr:board}: {mcsr:list}"
	defaultMcsrRaceTemplate      = "#1 {mcsr:leader} ({mcsr:leadertime}) · {mcsr:player}: {mcsr:time} (#{mcsr:rank})"
	defaultMcsrPbTemplate        = "{mcsr:player}: {mcsr:time} ({mcsr:window} PB)"

	defaultMcsrPaceTemplate     = "{mcsr:player} this session: {mcsr:nethers} nethers (avg {mcsr:nether}) · bastion {mcsr:bastion} · fortress {mcsr:fortress} · fp {mcsr:firstportal} · {mcsr:nph} nph"
	defaultMcsrNethersTemplate  = "{mcsr:player}: {mcsr:nethers} nethers this session (avg {mcsr:nether}) · {mcsr:nph} nph"
	defaultMcsrLastFortTemplate = "{mcsr:player} last fort: nether {mcsr:nether} · bastion {mcsr:bastion} · fortress {mcsr:fortress} · fp {mcsr:firstportal} · sh {mcsr:stronghold} · {mcsr:ago} ago"
)

type mcsrConfig struct {
	linkedAccountConfig

	EloEnabled     string `json:"eloEnabled"`
	EloMessage     string `json:"eloMessage"`
	SessionEnabled string `json:"sessionEnabled"`
	SessionMessage string `json:"sessionMessage"`

	PaceEnabled     string `json:"paceEnabled"`
	PaceMessage     string `json:"paceMessage"`
	NethersEnabled  string `json:"nethersEnabled"`
	NethersMessage  string `json:"nethersMessage"`
	LastFortEnabled string `json:"lastFortEnabled"`
	LastFortMessage string `json:"lastFortMessage"`

	LastMatchEnabled string `json:"lastMatchEnabled"`
	LastMatchMessage string `json:"lastMatchMessage"`
	RecordEnabled    string `json:"recordEnabled"`
	RecordMessage    string `json:"recordMessage"`
	LbEnabled        string `json:"lbEnabled"`
	LbMessage        string `json:"lbMessage"`
	RaceEnabled      string `json:"raceEnabled"`
	RaceMessage      string `json:"raceMessage"`

	PbEnabled string `json:"pbEnabled"`
	PbMessage string `json:"pbMessage"`
}

func Mcsr(d engine.Deps) module.Module {
	m := module.FromCatalog(catalog.ModMcsr)

	m.Command("elo").Run(mcsrEloRun(d))
	m.Command("session").Run(mcsrSessionRun(d))
	m.Command("lastmatch").Run(mcsrLastMatchRun(d))
	m.Command("record").Run(mcsrRecordRun(d))
	m.Command("lb").Run(mcsrLbRun(d))
	m.Command("race").Run(mcsrRaceRun(d))
	m.Command("pb").Run(mcsrPbRun(d))
	m.Command("pace").Run(mcsrPaceRun(d))
	m.Command("nethers").Run(mcsrNethersRun(d))
	m.Command("lastfort").Run(mcsrLastFortRun(d))

	online, offline := snapshotHandlers(d, snapshotSpec[mcsrConfig, gossiprpc.McsrSnapshotReply]{
		provider: gossiprpc.ProviderMCSR,
		enabled:  func(mcsrConfig) bool { return true },
		request:  mcsrSnapshotRequest,
		stored:   func(r *gossiprpc.McsrSnapshotReply) zap.Field { return zap.Int("elo", r.Elo) },
	})
	m.On(eventsub.StreamOnline, online)
	m.On(eventsub.StreamOffline, offline)

	return m.Build()
}

func mcsrSnapshotRequest(c *module.Context, cfg mcsrConfig, channelID string) gossiprpc.Request {
	account, _ := resolveLinked(c, accountSources{
		Linked: cfg.Account, LinkedUUID: cfg.AccountUUID, PreferUUID: true,
	})
	return gossiprpc.Request{Account: account, ChannelID: channelID, IsPremium: c.Regress.IsPremium()}
}

func mcsrRoute(endpoint string) engine.GossipRoute {
	return engine.GossipRoute{Provider: gossiprpc.ProviderMCSR, Endpoint: endpoint}
}

func pacemanRoute(endpoint string) engine.GossipRoute {
	return engine.GossipRoute{Provider: gossiprpc.ProviderPaceman, Endpoint: endpoint}
}

type mcsrRequest = func(statsCall[mcsrConfig], statsSubject) gossiprpc.Request

func mcsrCommand[R any](d engine.Deps, route engine.GossipRoute, enabled func(mcsrConfig) string, render func(statsCall[mcsrConfig], *R) string) statsHandler[mcsrConfig, R] {
	return statsHandler[mcsrConfig, R]{
		d:       d,
		enabled: enabled,
		route:   route,
		target:  linkedTarget[mcsrConfig](route.Provider == gossiprpc.ProviderMCSR),
		request: accountRequest[mcsrConfig],
		render:  render,
	}
}

func mcsrSeasonRun[R any](h statsHandler[mcsrConfig, R], scope func(season int) mcsrRequest) module.RunFunc {
	return func(ctx context.Context, c *module.Context, args string, emit module.Emit) error {
		rest, season := parseMcsrSeason(args)
		scoped := h
		scoped.request = scope(season)
		return scoped.run(ctx, c, rest, emit)
	}
}

func mcsrAccountSeason(season int) mcsrRequest {
	return func(call statsCall[mcsrConfig], subject statsSubject) gossiprpc.Request {
		return gossiprpc.Request{Account: subject.Account, Season: season, IsPremium: call.Ctx.Regress.IsPremium()}
	}
}

func mcsrEmpty[R any](key string, empty func(*R) (player string, isEmpty bool)) func(statsCall[mcsrConfig], *R) (string, bool) {
	return func(call statsCall[mcsrConfig], reply *R) (string, bool) {
		player, isEmpty := empty(reply)
		if !isEmpty {
			return "", false
		}
		return mcsrEmptyText(call.Ctx, player, key), true
	}
}
