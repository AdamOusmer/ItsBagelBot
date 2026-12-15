// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package modules

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"time"

	"ItsBagelBot/app/twitch/sesame/engine"
	"ItsBagelBot/app/twitch/sesame/module"
	catalog "ItsBagelBot/internal/domain/analytics"
	gossiprpc "ItsBagelBot/internal/domain/rpc/gossip"
	"ItsBagelBot/internal/projection"
	"ItsBagelBot/pkg/bus"
	"ItsBagelBot/pkg/cache"

	"go.uber.org/zap"
)

const songqueueListLen = 3

const srlistLen = 5

// Per pod, and any of the 3 sesame pods may render {song}: keep 3x the call rate well under the shared 30-per-60s Spotify bucket.
const songVariableCacheTTL = 10 * time.Second
const songVariableCacheCapacity int64 = 1024

const spotifyWarnWindow = time.Minute
const spotifyWarnCapacity int64 = 2048

type songqueueConfig struct {
	MaxDepth       settingInt       `json:"maxDepth"`
	AddMessage     string           `json:"addMessage"`
	PlayingMessage string           `json:"playingMessage"`
	RetractMessage string           `json:"retractMessage"`
	CurrentMessage string           `json:"currentMessage"`
	Sr             *songqueueSr     `json:"sr"`
	Redeem         *songqueueRedeem `json:"redeem"`
	Quotas         *songqueueQuotas `json:"quotas"`
}

type songqueueQuotas struct {
	Everyone *settingInt `json:"everyone"`
	Sub      *settingInt `json:"sub"`
	VIP      *settingInt `json:"vip"`
	Mod      *settingInt `json:"mod"`
}

type songqueueSr struct {
	Enabled      *bool  `json:"enabled"`
	Perm         string `json:"perm"`
	AllowOffline bool   `json:"allowOffline"`
}

type songqueueRedeem struct {
	Enabled      bool   `json:"enabled"`
	RewardID     string `json:"rewardId"`
	OnRedeem     string `json:"onRedeem"`
	ReplyMessage string `json:"replyMessage"`
	AllowOffline bool   `json:"allowOffline"`
}

func SongQueue(d engine.Deps) module.Module {
	log := songQueueLog(d)
	warn := newSpotifyWarnThrottle()

	m := module.FromCatalog("songqueue")
	m.Command("sr").Run(songQueueDispatch(d, log, warn))
	m.Command("song").Run(songQueueView(d, log, warn))
	m.Command("skip").Run(songQueueMutation(d, log, warn, songSkip))
	m.Command("clear").Run(songQueueMutation(d, log, warn, songClear))
	m.Command("remove").Run(songQueueMutation(d, log, warn, songRemove))
	m.Command("srlist").Run(songQueueList(d, log, warn))

	m.On(engine.RedemptionAddType, songqueueRedemption(d, log, warn))
	return m.Build()
}

func newSpotifyWarnThrottle() *cache.Keyed[string, bool] {
	return cache.New[bool](spotifyWarnCapacity, spotifyWarnWindow)
}

func songQueueLog(d engine.Deps) *zap.Logger {
	if d.Log == nil {
		return zap.NewNop()
	}
	return d.Log
}

type songQueueCmd struct {
	chatReplier
	deps     engine.Deps
	store    engine.SongQueueStore
	gossip   engine.GossipCaller
	live     engine.IsLiveChecker
	cfg      songqueueConfig
	log      *zap.Logger
	warn     *cache.Keyed[string, bool]
	maxDepth int
}

func newSongQueueCmd(d engine.Deps, c *module.Context, log *zap.Logger, warn *cache.Keyed[string, bool]) (qc songQueueCmd, ok bool) {
	if d.SongQueue == nil {
		return songQueueCmd{}, false
	}
	qc = songQueueCmd{chatReplier: newChatReplier(c), deps: d, store: d.SongQueue, gossip: d.Gossip, live: d.Live, log: log, warn: warn}
	if err := c.Decode(&qc.cfg); err != nil {
		qc.log.Warn("songqueue: config decode failed", qc.c.BID(), zap.Error(err))
	}
	qc.maxDepth = int(qc.cfg.MaxDepth)
	return qc, true
}

type songQueueAction func(qc *songQueueCmd, ctx context.Context, args, rest string, emit module.Emit) error

var songQueueActions = map[string]songQueueAction{
	"retract": (*songQueueCmd).actRetract,
	"cancel":  (*songQueueCmd).actRetract,
	"remove":  (*songQueueCmd).actRemove,
	"next":    (*songQueueCmd).actNext,
	"skip":    (*songQueueCmd).actNext,
	"clear":   (*songQueueCmd).actClear,
	"queue":   (*songQueueCmd).actView,
	"list":    (*songQueueCmd).actView,
}

func songQueueView(d engine.Deps, log *zap.Logger, warn *cache.Keyed[string, bool]) module.RunFunc {
	return func(ctx context.Context, c *module.Context, _ string, emit module.Emit) error {
		qc, ok := newSongQueueCmd(d, c, log, warn)
		if !ok {
			return nil
		}
		return qc.current(ctx, emit)
	}
}

func (qc songQueueCmd) current(ctx context.Context, emit module.Emit) error {
	player, failure := qc.readPlayer(ctx, songqueueListLen)
	if failure != "" {
		qc.say(emit, failure)
		return nil
	}
	track := player.track
	if track == nil {
		return qc.renderSnapshot(ctx, player, songqueueListLen, emit)
	}
	kv := []string{
		"title", track.Name,
		"artist", strings.Join(track.Artists, ", "),
		"url", track.URL,
	}
	key := replyKey("songqueue.current.ok")
	if req := qc.requesterOf(ctx, player); req != "" {
		kv = append(kv, "req", req)
		key = "songqueue.current.req"
	}
	qc.reply(emit, qc.cfg.CurrentMessage, key, kv...)
	return nil
}

func (qc songQueueCmd) livePlayer(ctx context.Context) (*gossiprpc.SpotifyTrack, string) {
	if qc.gossip == nil {
		return nil, ""
	}
	reply, err := engine.SpotifyNowPlaying(ctx, qc.gossip, qc.c.BroadcasterID)
	if reason := qc.spotifyFailureMessage(ctx, reply.Error, err); reason != "" {
		return nil, reason
	}
	if err != nil {
		qc.log.Warn("songqueue: nowplaying rpc failed", qc.c.BID(), zap.Error(err))
		return nil, qc.render("", "songqueue.err.upstream")
	}
	return engine.PlayingTrack(reply), ""
}

func (qc songQueueCmd) requesterOf(ctx context.Context, player playerObservation) string {
	snap, err := qc.snapshot(ctx, player, 0)
	if err != nil {
		return ""
	}
	return songRequester(snap.Current, player.track.ID)
}

func songRequester(current *engine.SongEntry, trackID string) string {
	if current == nil {
		return ""
	}
	if current.TrackID != trackID {
		return ""
	}
	return current.RequesterName
}

func (qc songQueueCmd) snapshot(ctx context.Context, player playerObservation, depth int) (engine.SongQueueSnapshot, error) {
	if player.snapshot != nil {
		return *player.snapshot, nil
	}
	return qc.store.Snapshot(ctx, qc.c.BroadcasterID, depth)
}

func (qc songQueueCmd) readPlayer(ctx context.Context, depth int) (playerObservation, string) {
	if reply, ok := qc.playerQueue(ctx); ok {
		snapshot := qc.syncQueueSnapshot(ctx, reply, depth)
		return playerObservation{track: reply.Current, fresh: true, snapshot: snapshot}, ""
	}
	// A queue-read failure must not prevent a normal request or queue view.
	// The older now-playing endpoint still reconciles any request it sees live.
	track, failure := qc.livePlayer(ctx)
	if failure == "" && track != nil {
		qc.syncPlaying(ctx, track.ID)
	}
	return playerObservation{track: track}, failure
}

func (qc songQueueCmd) playerQueue(ctx context.Context) (gossiprpc.SpotifyQueueReply, bool) {
	var reply gossiprpc.SpotifyQueueReply
	if qc.gossip == nil {
		return reply, false
	}
	err := qc.gossip.Call(ctx,
		engine.GossipRoute{Provider: "spotify", Endpoint: "playerqueue"},
		gossiprpc.Request{ChannelID: strconv.FormatUint(qc.c.BroadcasterID, 10)}, &reply)
	return reply, err == nil && reply.Error == ""
}

func (qc songQueueCmd) syncQueueSnapshot(ctx context.Context, reply gossiprpc.SpotifyQueueReply, depth int) *engine.SongQueueSnapshot {
	snap, err := qc.store.SyncQueue(ctx, qc.c.BroadcasterID, engine.PlayerQueueIDsOf(reply), depth)
	if err != nil {
		qc.log.Warn("songqueue: player queue sync failed", qc.c.BID(), zap.Error(err))
		return nil
	}
	return &snap
}

func (qc songQueueCmd) syncPlaying(ctx context.Context, trackID string) {
	if _, err := qc.store.SyncPlaying(ctx, qc.c.BroadcasterID, trackID); err != nil {
		qc.log.Warn("songqueue: player sync failed", qc.c.BID(), zap.Error(err))
	}
}

type playerSnapshot struct {
	track *gossiprpc.SpotifyTrack
}

func (qc songQueueCmd) cachedReadPlayer(ctx context.Context, players *cache.Keyed[uint64, playerSnapshot]) (playerObservation, string) {
	if snap, ok := players.Get(qc.c.BroadcasterID); ok {
		return playerObservation{track: snap.track}, ""
	}
	player, failure := qc.readPlayer(ctx, 0)
	if failure == "" {
		players.Set(qc.c.BroadcasterID, playerSnapshot{track: player.track})
	}
	return player, failure
}

type songMutation uint8

const (
	songSkip songMutation = iota
	songClear
	songRemove
)

func songQueueMutation(d engine.Deps, log *zap.Logger, warn *cache.Keyed[string, bool], action songMutation) module.RunFunc {
	return func(ctx context.Context, c *module.Context, args string, emit module.Emit) error {
		qc, ok := newSongQueueCmd(d, c, log, warn)
		if !ok {
			return nil
		}
		return qc.mutate(ctx, func(ctx context.Context) error {
			switch action {
			case songSkip:
				return qc.nextTrack(ctx, emit)
			case songClear:
				return qc.clearAll(ctx, emit)
			default:
				return qc.actRemove(ctx, args, strings.TrimSpace(args), emit)
			}
		})
	}
}

func songQueueList(d engine.Deps, log *zap.Logger, warn *cache.Keyed[string, bool]) module.RunFunc {
	return func(ctx context.Context, c *module.Context, _ string, emit module.Emit) error {
		qc, ok := newSongQueueCmd(d, c, log, warn)
		if !ok {
			return nil
		}
		return qc.viewLinked(ctx, srlistLen, emit)
	}
}

func songQueueDispatch(d engine.Deps, log *zap.Logger, warn *cache.Keyed[string, bool]) module.RunFunc {
	return func(ctx context.Context, c *module.Context, args string, emit module.Emit) error {
		qc, ok := newSongQueueCmd(d, c, log, warn)
		if !ok {
			return nil
		}
		return qc.dispatch(ctx, strings.TrimSpace(args), emit)
	}
}

func (qc songQueueCmd) dispatch(ctx context.Context, args string, emit module.Emit) error {
	if args == "" {
		return qc.view(ctx, emit)
	}
	sub, rest := splitFirst(args)
	sub = strings.ToLower(sub)
	if songQueueRead(sub, rest) {
		return qc.actView(ctx, args, rest, emit)
	}
	return qc.mutate(ctx, func(ctx context.Context) error {
		act := songQueueActions[sub]
		if act == nil {
			return qc.request(ctx, args, emit)
		}
		return act(&qc, ctx, args, rest, emit)
	})
}

func songQueueRead(sub, rest string) bool {
	return rest == "" && (sub == "queue" || sub == "list")
}

func (qc songQueueCmd) mutate(ctx context.Context, run func(context.Context) error) error {
	return qc.deps.Dedup.Effect(ctx, engine.EffectRef{Identity: engine.EventIdentity(&qc.c.Env), Effect: "songqueue:mutation"}, run)
}

func (qc songQueueCmd) actRetract(ctx context.Context, _, _ string, emit module.Emit) error {
	return qc.retract(ctx, emit)
}

func (qc songQueueCmd) actRemove(ctx context.Context, _ string, rest string, emit module.Emit) error {
	if n := parsePosition(rest); n > 0 && qc.c.Chatter().Allows(module.RoleModerator) {
		return qc.removeAt(ctx, n, emit)
	}
	return qc.retract(ctx, emit)
}

func (qc songQueueCmd) actNext(ctx context.Context, args, rest string, emit module.Emit) error {
	return qc.bareModVerb(ctx, args, rest, emit, qc.nextTrack)
}

func (qc songQueueCmd) actView(ctx context.Context, args, rest string, emit module.Emit) error {
	if rest != "" {
		return qc.request(ctx, args, emit)
	}
	return qc.viewLinked(ctx, songqueueListLen, emit)
}

func (qc songQueueCmd) actClear(ctx context.Context, args, rest string, emit module.Emit) error {
	return qc.bareModVerb(ctx, args, rest, emit, qc.clearAll)
}

func (qc songQueueCmd) bareModVerb(ctx context.Context, args, rest string, emit module.Emit, mod func(context.Context, module.Emit) error) error {
	if rest != "" {
		return qc.request(ctx, args, emit)
	}
	if !qc.c.Chatter().Allows(module.RoleModerator) {
		return nil
	}
	return mod(ctx, emit)
}

func (qc songQueueCmd) request(ctx context.Context, query string, emit module.Emit) error {
	if !qc.canRequest() {
		return nil
	}
	if key := qc.srRefusal(); key != "" {
		qc.recordRequest(strings.TrimPrefix(string(key), "songqueue.sr."))
		qc.reply(emit, "", key)
		return nil
	}
	if !qc.chatLiveOK(ctx) {
		qc.recordRequest("offline")
		qc.reply(emit, "", "songqueue.sr.offline")
		return nil
	}
	track, failure := qc.resolveTrack(ctx, query)
	if failure != "" {
		qc.recordRequest("not_found")
		qc.say(emit, failure)
		return nil
	}
	pos, err := qc.addRequest(ctx, *track)
	if err != nil {
		return qc.reportAdd(emit, *track, pos, err)
	}
	if failure := qc.pushToPlayer(ctx, track.ID); failure != "" {
		qc.retractRefused(ctx)
		qc.recordRequest("player_refused")
		qc.say(emit, failure)
		return nil
	}
	qc.recordRequest("queued")
	return qc.reportAdd(emit, *track, pos, nil)
}

func (qc songQueueCmd) addRequest(ctx context.Context, track gossiprpc.SpotifyTrack) (int, error) {
	limits := engine.SongQueueLimits{RequireEmpty: true, MaxDepth: qc.maxDepth, PerRequester: qc.quotaFor()}
	entry := qc.entry(track)
	pos, err := qc.store.Add(ctx, qc.c.BroadcasterID, entry, limits)
	if !errors.Is(err, engine.ErrSongQueueNeedsSync) {
		return pos, err
	}
	qc.readPlayer(ctx, 0)
	limits.RequireEmpty = false
	return qc.store.Add(ctx, qc.c.BroadcasterID, entry, limits)
}

func (qc songQueueCmd) retractRefused(ctx context.Context) {
	if _, _, err := qc.store.RetractOwn(ctx, qc.c.BroadcasterID, qc.c.Env.ChatterUserID); err != nil {
		qc.log.Warn("songqueue: rollback after player refusal failed", qc.c.BID(), zap.Error(err))
	}
}

func (qc songQueueCmd) recordRequest(outcome string) {
	if qc.c.Env.Origin != "trial" {
		qc.deps.Analytics.Count(catalog.SongRequests, outcome)
	}
}

func (qc songQueueCmd) srRefusal() replyKey {
	if qc.cfg.Sr == nil {
		return ""
	}
	if qc.cfg.Sr.Enabled != nil && !*qc.cfg.Sr.Enabled {
		return "songqueue.sr.off"
	}
	if !qc.c.Chatter().Allows(module.ParsePerm(qc.cfg.Sr.Perm)) {
		return "songqueue.sr.perm"
	}
	return ""
}

func (qc songQueueCmd) chatLiveOK(ctx context.Context) bool {
	return qc.livePermits(ctx, qc.cfg.Sr != nil && qc.cfg.Sr.AllowOffline)
}

func (qc songQueueCmd) livePermits(ctx context.Context, allowOffline bool) bool {
	if allowOffline {
		return true
	}
	if qc.live == nil {
		return true
	}
	ok, err := qc.live.IsLive(ctx, qc.c.BroadcasterID)
	if err != nil {
		qc.log.Warn("songqueue: live check failed, denying", qc.c.BID(), zap.Error(err))
		return false
	}
	return ok
}

func (qc songQueueCmd) quotaFor() int {
	q := qc.cfg.Quotas
	if q == nil {
		return 0
	}
	var tier *settingInt
	switch role := qc.c.Chatter(); {
	case role.Allows(module.RoleBroadcaster):
		return 0
	case role.Allows(module.RoleModerator):
		tier = q.Mod
	case role.Allows(module.RoleVIP):
		tier = q.VIP
	case role.Allows(module.RoleSubscriber):
		tier = q.Sub
	default:
		tier = q.Everyone
	}
	if tier == nil || int(*tier) <= 0 {
		return 0
	}
	return int(*tier)
}

func (qc songQueueCmd) pushToPlayer(ctx context.Context, trackID string) string {
	if qc.gossip == nil {
		return qc.render("", "songqueue.err.upstream")
	}
	var reply gossiprpc.SpotifyPlayerReply
	err := qc.gossip.Call(ctx,
		engine.GossipRoute{Provider: "spotify", Endpoint: "queue"},
		gossiprpc.Request{ChannelID: strconv.FormatUint(qc.c.BroadcasterID, 10), TrackID: trackID}, &reply)
	if reason := qc.spotifyFailureMessage(ctx, reply.Error, err); reason != "" {
		return reason
	}
	if err != nil {
		qc.log.Warn("songqueue: player queue push failed", qc.c.BID(), zap.Error(err))
		return qc.render("", "songqueue.err.upstream")
	}
	wakeSongWatch(ctx, qc.deps, qc.c.BroadcasterID, qc.log)
	return ""
}

func wakeSongWatch(ctx context.Context, d engine.Deps, channel uint64, log *zap.Logger) {
	if d.SongWatch == nil {
		return
	}
	if err := d.SongWatch.Wake(ctx, channel); err != nil {
		log.Warn("songqueue: song watch wake failed", module.BIDField(channel), zap.Error(err))
	}
}

func (qc songQueueCmd) skipPlayer(ctx context.Context) string {
	if qc.gossip == nil {
		return qc.render("", "songqueue.err.upstream")
	}
	var reply gossiprpc.SpotifyPlayerReply
	err := qc.gossip.Call(ctx,
		engine.GossipRoute{Provider: "spotify", Endpoint: "next"},
		gossiprpc.Request{ChannelID: strconv.FormatUint(qc.c.BroadcasterID, 10)}, &reply)
	if reason := qc.spotifyFailureMessage(ctx, reply.Error, err); reason != "" {
		return reason
	}
	if err != nil {
		qc.log.Warn("songqueue: player skip failed", qc.c.BID(), zap.Error(err))
		return qc.render("", "songqueue.err.upstream")
	}
	wakeSongWatch(ctx, qc.deps, qc.c.BroadcasterID, qc.log)
	return ""
}

func (qc songQueueCmd) canRequest() bool {
	return qc.gossip != nil && qc.c.Env.ChatterUserID != ""
}

func (qc songQueueCmd) reportAdd(emit module.Emit, track gossiprpc.SpotifyTrack, pos int, err error) error {
	switch {
	case errors.Is(err, engine.ErrSongQuotaReached):
		qc.recordRequest("queue_full")
		qc.reply(emit, "", "songqueue.add.quota", "limit", strconv.Itoa(qc.quotaFor()))
	case errors.Is(err, engine.ErrSongQueueFull):
		qc.recordRequest("queue_full")
		qc.reply(emit, "", "songqueue.add.full")
	case err != nil:
		qc.log.Warn("songqueue: add failed", qc.c.BID(), zap.Error(err))
		return err
	default:
		qc.reply(emit, qc.cfg.AddMessage, "songqueue.add.ok",
			"title", track.Name,
			"artist", strings.Join(track.Artists, ", "),
			"pos", strconv.Itoa(pos),
		)
	}
	return nil
}

func (qc songQueueCmd) resolveTrack(ctx context.Context, query string) (*gossiprpc.SpotifyTrack, string) {
	var reply gossiprpc.SpotifySearchReply
	err := qc.gossip.Call(ctx,
		engine.GossipRoute{Provider: "spotify", Endpoint: "search"},
		gossiprpc.Request{
			ChannelID: strconv.FormatUint(qc.c.BroadcasterID, 10),
			Query:     query,
			Limit:     1,
		}, &reply)
	switch reason := qc.spotifyFailureMessage(ctx, reply.Error, err); {
	case reason != "":
		return nil, reason
	case err != nil:
		qc.log.Warn("songqueue: search rpc failed",
			zap.String("query", query), qc.c.BID(), zap.Error(err))
		return nil, qc.render("", "songqueue.err.upstream")
	case len(reply.Tracks) == 0:
		qc.log.Info("songqueue: no song matched", qc.c.BID(), zap.String("query", query))
		return nil, qc.render("", "songqueue.search.none")
	}
	return &reply.Tracks[0], ""
}

var spotifyFailureKeys = map[string]replyKey{
	"no Spotify connection on file":                                                     "songqueue.err.setup",
	"no Spotify app set up for this channel":                                            "songqueue.err.setup",
	"your Spotify connection needs to be set up again":                                  "songqueue.err.reconnect",
	"the Spotify connection is missing playback control, reconnect it on the dashboard": "songqueue.err.reconnect",
	"Spotify Premium is required for queue control":                                     "songqueue.err.premium",
	"no active Spotify device, start playing something first":                           "songqueue.err.no_device",
	"Spotify is unavailable right now, try again in a moment":                           "songqueue.err.busy",
	"Spotify is busy right now, try again in a few seconds":                             "songqueue.err.busy",
	"Spotify is busy right now, try again in a moment":                                  "songqueue.err.busy",
	"Spotify is rate limiting requests right now, try again in a moment":                "songqueue.err.busy",
	"that Spotify link type isn't supported; share a track or album":                    "songqueue.err.link",
	"not found on Spotify":                                                              "songqueue.search.none",
	"could not read your Spotify connection":                                            "songqueue.err.upstream",
	"could not reach Spotify":                                                           "songqueue.err.upstream",
	"invalid request":                                                                   "songqueue.err.upstream",
	"Spotify playback not permitted right now":                                          "songqueue.err.upstream",
	"track search failed":                                                               "songqueue.err.upstream",
}

// GossipRPC returns provider refusals as RPCReplyError before decoding the
// typed reply. Known Spotify provider messages map to chat keys by exact match.
// Other RPC text never reaches chat because it can include credentials, URLs or internal details.
func (qc songQueueCmd) spotifyFailureMessage(ctx context.Context, replyError string, err error) string {
	message := replyError
	if message == "" {
		var re bus.RPCReplyError
		if errors.As(err, &re) {
			message = re.Message
		}
	}
	if message == "" {
		return ""
	}
	if key, ok := spotifyFailureKeys[message]; ok {
		return qc.render("", key)
	}
	qc.warnSpotifyRefusal(ctx, message, err)
	return qc.render("", "songqueue.err.upstream")
}

func (qc songQueueCmd) warnSpotifyRefusal(ctx context.Context, reason string, err error) {
	key := strconv.FormatUint(qc.c.BroadcasterID, 10) + "|" + reason
	_, _ = qc.warn.GetOrLoad(ctx, key, func(context.Context) (bool, error) {
		qc.log.Warn("songqueue: spotify rpc refused", qc.c.BID(), zap.String("reason", reason), zap.Error(err))
		return true, nil
	})
}

func (qc songQueueCmd) entry(t gossiprpc.SpotifyTrack) engine.SongEntry {
	return engine.SongEntry{
		TrackID:       t.ID,
		Title:         t.Name,
		Artists:       t.Artists,
		DurationMS:    t.DurationMS,
		ArtworkURL:    t.ImageURL,
		URL:           t.URL,
		RequesterID:   qc.c.Env.ChatterUserID,
		RequesterName: qc.c.Env.ChatterName(),
	}
}

func (qc songQueueCmd) retract(ctx context.Context, emit module.Emit) error {
	qc.readPlayer(ctx, 0)
	entry, removed, err := qc.store.RetractOwn(ctx, qc.c.BroadcasterID, qc.c.Env.ChatterUserID)
	if err != nil {
		qc.log.Warn("songqueue: retract failed", qc.c.BID(), zap.Error(err))
		return err
	}
	if !removed {
		qc.reply(emit, "", "songqueue.retract.none")
		return nil
	}
	qc.reply(emit, qc.cfg.RetractMessage, "songqueue.retract.ok", "title", entry.Title)
	return nil
}

func (qc songQueueCmd) removeAt(ctx context.Context, pos int, emit module.Emit) error {
	qc.readPlayer(ctx, 0)
	entry, removed, err := qc.store.RemoveAt(ctx, qc.c.BroadcasterID, pos)
	if err != nil {
		qc.log.Warn("songqueue: remove-at failed", zap.Int("position", pos), qc.c.BID(), zap.Error(err))
		return err
	}
	if !removed {
		qc.reply(emit, "", "songqueue.remove.not_found", "pos", strconv.Itoa(pos))
		return nil
	}
	qc.reply(emit, "", "songqueue.remove.ok",
		"pos", strconv.Itoa(entry.Position),
		"title", entry.Title,
		"req", entry.RequesterName,
	)
	return nil
}

func (qc songQueueCmd) nextTrack(ctx context.Context, emit module.Emit) error {
	before, _ := qc.readPlayer(ctx, 0)
	if failure := qc.skipPlayer(ctx); failure != "" {
		qc.say(emit, failure)
		return nil
	}
	after, _ := qc.readPlayer(ctx, 1)
	return qc.reportSkip(ctx, emit, before, after)
}

type playerObservation struct {
	snapshot *engine.SongQueueSnapshot
	track    *gossiprpc.SpotifyTrack
	fresh    bool
}

func (qc songQueueCmd) reportSkip(ctx context.Context, emit module.Emit, before, after playerObservation) error {
	snap, err := qc.snapshot(ctx, after, 1)
	if err != nil {
		qc.log.Warn("songqueue: snapshot after skip failed", qc.c.BID(), zap.Error(err))
		return err
	}
	if snap.Current == nil && len(snap.UpNext) == 0 {
		qc.reply(emit, "", "songqueue.next.empty")
		return nil
	}
	// Spotify's 204 means the skip command was received, not that the player
	// has already moved. Only announce a requested song once a fresh player
	// snapshot confirms it is now playing.
	if !skipReachedRequest(snap.Current, before, after) {
		qc.reply(emit, "", "songqueue.next.pending")
		return nil
	}
	now := snap.Current
	qc.reply(emit, qc.cfg.PlayingMessage, "songqueue.playing",
		"title", now.Title,
		"artist", strings.Join(now.Artists, ", "),
		"req", now.RequesterName,
	)
	return nil
}

func skipReachedRequest(current *engine.SongEntry, before, after playerObservation) bool {
	if !after.fresh {
		return false
	}
	if after.track == nil {
		return false
	}
	if current == nil {
		return false
	}
	if before.fresh && samePlayerTrack(before.track, after.track) {
		return false
	}
	return current.TrackID == after.track.ID
}

func samePlayerTrack(before, after *gossiprpc.SpotifyTrack) bool {
	if before == nil {
		return false
	}
	return before.ID == after.ID
}

func (qc songQueueCmd) clearAll(ctx context.Context, emit module.Emit) error {
	if err := qc.store.Clear(ctx, qc.c.BroadcasterID); err != nil {
		qc.log.Warn("songqueue: clear failed", qc.c.BID(), zap.Error(err))
		return err
	}
	qc.reply(emit, "", "songqueue.cleared")
	return nil
}

func (qc songQueueCmd) view(ctx context.Context, emit module.Emit) error {
	return qc.viewDepth(ctx, songqueueListLen, emit)
}

func (qc songQueueCmd) viewLinked(ctx context.Context, depth int, emit module.Emit) error {
	if err := qc.viewDepth(ctx, depth, emit); err != nil {
		return err
	}
	link, visible := publicPageURL(ctx, qc.c, qc.deps, publicPage{
		base:        qc.deps.QueueBaseURL,
		defaultBase: "https://queue.itsbagelbot.com",
		path:        "/sr/",
		hidden:      func(u projection.User) bool { return u.SongQueuePageHidden },
	})
	if !visible {
		qc.reply(emit, "", "songqueue.page.off")
		return nil
	}
	qc.reply(emit, "", "songqueue.page.link", "url", link)
	return nil
}

func (qc songQueueCmd) viewDepth(ctx context.Context, depth int, emit module.Emit) error {
	player, _ := qc.readPlayer(ctx, depth)
	return qc.renderSnapshot(ctx, player, depth, emit)
}

func (qc songQueueCmd) renderSnapshot(ctx context.Context, player playerObservation, depth int, emit module.Emit) error {
	snap, err := qc.snapshot(ctx, player, depth)
	if err != nil {
		qc.log.Warn("songqueue: snapshot failed", qc.c.BID(), zap.Error(err))
		return err
	}
	if snap.Current == nil && len(snap.UpNext) == 0 {
		qc.reply(emit, "", "songqueue.status.empty")
		return nil
	}
	if snap.Current == nil {
		qc.reply(emit, "", "songqueue.status.queued",
			"list", renderSongLines(snap.UpNext),
			"count", strconv.Itoa(len(snap.UpNext)),
		)
		return nil
	}
	kv := []string{
		"title", snap.Current.Title,
		"req", snap.Current.RequesterName,
	}
	if len(snap.UpNext) > 0 {
		kv = append(kv,
			"list", renderSongLines(snap.UpNext),
			"count", strconv.Itoa(len(snap.UpNext)),
		)
		qc.reply(emit, "", "songqueue.status.playing", kv...)
		return nil
	}
	qc.reply(emit, "", "songqueue.status.current_only", kv...)
	return nil
}

func renderSongLines(entries []engine.SongEntry) string {
	var b strings.Builder
	for i, e := range entries {
		if i > 0 {
			b.WriteString(" · ")
		}
		b.WriteString(strconv.Itoa(e.Position))
		b.WriteString(". ")
		b.WriteString(e.Title)
		b.WriteString(" (by ")
		b.WriteString(e.RequesterName)
		b.WriteString(")")
	}
	return b.String()
}

func parsePosition(s string) int {
	s = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(s), "#"))
	n, err := strconv.Atoi(s)
	if err != nil || n <= 0 {
		return 0
	}
	return n
}
