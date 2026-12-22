// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package worker

import (
	"ItsBagelBot/internal/analytics"
	"context"
	"sync/atomic"
	"time"

	"ItsBagelBot/app/twitch/outgress/internal/action"
	"ItsBagelBot/app/twitch/outgress/internal/channels"
	"ItsBagelBot/app/twitch/outgress/internal/twitch"
	"ItsBagelBot/internal/channelruntime"
	"ItsBagelBot/internal/domain/invalidate"
	"ItsBagelBot/internal/domain/outgress"
	"ItsBagelBot/internal/domain/rpc/manage"
	usersrpc "ItsBagelBot/internal/domain/rpc/users"
	"ItsBagelBot/internal/projection"
	"ItsBagelBot/pkg/bus"
	"ItsBagelBot/pkg/cache"
	"ItsBagelBot/pkg/monitor"
	"ItsBagelBot/pkg/ratelimit"

	"github.com/nats-io/nats.go"

	"github.com/newrelic/go-agent/v3/newrelic"

	"go.uber.org/zap"
)

var (
	nodeRegion string
	nodeName   string
)

func SetNodeIdentity(region, host string) {
	nodeRegion = region
	nodeName = host
}

type Lane int

const (
	LanePremium Lane = iota
	LaneStandard
	LaneSystem
)

type expectedNackError string

func (e expectedNackError) Error() string      { return string(e) }
func (e expectedNackError) ExpectedNack() bool { return true }

const (
	ErrPaused          expectedNackError = "outgress is paused"
	errRateLimitFirst  expectedNackError = "rate limit exceeded on reserved bucket"
	errRateLimitShared expectedNackError = "rate limit exceeded on shared bucket"
)

type lifecycleRuntime interface {
	Get(context.Context, uint64) (channelruntime.Snapshot, error)
	Apply(context.Context, uint64, usersrpc.LifecycleReply) error
}

type Worker struct {
	analytics   *analytics.Recorder
	runtime     lifecycleRuntime
	lifecycleNC *nats.Conn
	log         *zap.Logger
	blocked     *BlockedLog
	limiter     ratelimit.Manager
	registry    *channels.Registry
	twitch      *twitch.Client
	botID       string
	owner       string
	conduitID   string
	lane        Lane
	batch       BatchStore
	actions     action.Registry
	userIDs     *cache.Cache[string]
	staleDrops  atomic.Uint64

	modVerifier *ModVerifier
	reauth      *ReauthNotifier
	factPub     bus.Publisher

	loadBroadcasterToken func(context.Context, string) (twitch.StoredToken, error)

	live       *LiveWriter
	streamInfo *projection.Store

	rewardSnapshots *RewardSnapshots

	grants     grantRegistry
	chatHealth chatHealthStore

	clipVerify  chan struct{}
	tokenWarm   chan struct{}
	scopeNotice chan struct{}
}

type Config struct {
	Runtime     lifecycleRuntime
	LifecycleNC *nats.Conn
	Log         *zap.Logger
	Blocked     *BlockedLog
	Limiter     ratelimit.Manager
	Registry    *channels.Registry
	Twitch      *twitch.Client
	BotID       string
	Owner       string
	ConduitID   string
	Lane        Lane
	Batch       BatchStore
	UserIDs     *cache.Cache[string]

	LoadBroadcasterToken func(context.Context, string) (twitch.StoredToken, error)

	RewardSnapshots *RewardSnapshots
	ChatHealth      chatHealthStore
}

func New(cfg Config) *Worker {
	userIDs := cfg.UserIDs
	if userIDs == nil {
		userIDs = NewUserIDCache()
	}
	// A nil *channels.Registry in an interface would defeat the grant marker's nil guards.
	var grants grantRegistry
	if cfg.Registry != nil {
		grants = cfg.Registry
	}
	w := &Worker{
		runtime: cfg.Runtime, lifecycleNC: cfg.LifecycleNC,
		grants:     grants,
		chatHealth: cfg.ChatHealth,
		log:        cfg.Log,
		blocked:    cfg.Blocked,
		limiter:    cfg.Limiter,
		registry:   cfg.Registry,
		twitch:     cfg.Twitch,
		botID:      cfg.BotID,
		owner:      cfg.Owner,
		conduitID:  cfg.ConduitID,
		lane:       cfg.Lane,
		batch:      cfg.Batch,
		userIDs:    userIDs,
		clipVerify: make(chan struct{}, clipVerifySlots),
		tokenWarm:  make(chan struct{}, tokenWarmSlots),

		scopeNotice: make(chan struct{}, scopeNoticeSlots),

		loadBroadcasterToken: cfg.LoadBroadcasterToken,
		rewardSnapshots:      cfg.RewardSnapshots,
	}
	w.actions = w.buildActions()
	return w
}

func (w *Worker) SetLiveWriter(lw *LiveWriter) { w.live = lw }

func (w *Worker) SetStreamInfoStore(s *projection.Store) { w.streamInfo = s }

func (w *Worker) SetModVerifier(v *ModVerifier) { w.modVerifier = v }

func (w *Worker) SetReauthNotifier(r *ReauthNotifier) { w.reauth = r }

func (w *Worker) SetFactPublisher(pub bus.Publisher) { w.factPub = pub }

func (w *Worker) SetAnalytics(rec *analytics.Recorder) { w.analytics = rec }

const (
	UserIDCacheCapacity = 1024
	UserIDCacheTTL      = 10 * time.Minute
)

func NewUserIDCache(feeds ...cache.Feed) *cache.Cache[string] {
	c := cache.New[string](UserIDCacheCapacity, UserIDCacheTTL)
	for _, feed := range feeds {
		c.InvalidateOn(feed, loginKeys, invalidate.ScopeRename)
	}
	return c
}

var (
	stageRegistry = monitor.NewStage("outgress.registry_ms")
	stageTwitch   = monitor.NewStage("outgress.twitch_ms")
	stageTotal    = monitor.NewStage("outgress.total_ms")
	stageDecode   = monitor.NewStage("outgress.decode_ms")
	stagePause    = monitor.NewStage("outgress.pause_ms")
	stageLimiter  = monitor.NewStage("outgress.limiter_ms")
)

func recordStageDuration(ctx context.Context, stage *monitor.Stage, started time.Time, exceptional bool) {
	elapsed := time.Since(started)
	stage.Observe(elapsed, exceptional)
	if txn := newrelic.FromContext(ctx); txn != nil {
		txn.AddAttribute(stage.Name(), float64(elapsed.Microseconds())/1000)
	}
}

func noticeError(ctx context.Context, err error) {
	if txn := newrelic.FromContext(ctx); txn != nil {
		monitor.NoticeError(txn, err)
	}
}

func (w *Worker) botIdentity(action string, payload *outgress.Message) (string, bool) {
	id := payload.SenderID
	if id == "" {
		id = w.botID
	}
	if id == "" {
		w.log.Error("dropping "+action+": no bot identity configured",
			zap.String("broadcaster_id", payload.BroadcasterID))
		return "", false
	}
	return id, true
}

func (w *Worker) modStatus(ctx context.Context, payload *outgress.Message, ch manage.Channel, found bool) bool {
	if w.modVerifier == nil {
		return found && ch.IsMod
	}
	return w.modVerifier.Status(ctx, ch, found, payload)
}

func (w *Worker) scheduleModStatus(ctx context.Context, broadcasterID, senderID string) {
	if w.modVerifier == nil {
		return
	}
	if w.modVerifier.Admit == nil && !w.backgroundAllowed(ctx, broadcasterID) {
		return
	}
	w.modVerifier.Schedule(ctx, broadcasterID, senderID)
}
