// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package engine

import (
	"context"
	"time"

	"ItsBagelBot/app/twitch/sesame/engine/draw"
	"ItsBagelBot/app/twitch/sesame/engine/eligibility"
	"ItsBagelBot/app/twitch/sesame/engine/scope"
	"ItsBagelBot/internal/analytics"
	"ItsBagelBot/internal/channelruntime"
	loyaltyrpc "ItsBagelBot/internal/domain/rpc/loyalty"
	modulesrpc "ItsBagelBot/internal/domain/rpc/modules"
	"ItsBagelBot/internal/domain/voiceplan"
	"ItsBagelBot/internal/projection"
	"ItsBagelBot/pkg/bus"
	pkg_valkey "ItsBagelBot/pkg/valkey"

	"github.com/valkey-io/valkey-go"

	"go.uber.org/zap"
)

type CommandManager interface {
	Create(ctx context.Context, userID string, cmd projection.Command) (created bool, err error)
	Upsert(ctx context.Context, userID string, cmd projection.Command) (saved bool, err error)
	Delete(ctx context.Context, userID string, cmd projection.Command) (deleted bool, err error)
}

type QuotesStore interface {
	QuoteAdd(ctx context.Context, broadcasterID uint64, text, addedBy string) (modulesrpc.Quote, error)
	QuoteGet(ctx context.Context, broadcasterID, number uint64) (modulesrpc.Quote, bool, error)
	QuoteRandom(ctx context.Context, broadcasterID uint64) (modulesrpc.Quote, bool, error)
	QuoteSearch(ctx context.Context, broadcasterID uint64, term string) (modulesrpc.Quote, bool, error)
	QuoteEdit(ctx context.Context, broadcasterID, number uint64, text string) (modulesrpc.Quote, bool, error)
	QuoteRemove(ctx context.Context, broadcasterID, number uint64) (bool, error)
}

type AlertVoicePublisher interface {
	Enabled(ctx context.Context, broadcasterID string) (bool, error)
	Publish(context.Context, voiceplan.AlertJob) error
	TTSConnected(ctx context.Context, broadcasterID string) (bool, error)
}

type Deps struct {
	FailureText    func(string)
	GambleRoll     func() (int64, error)
	AlertVoice     AlertVoicePublisher
	GiftBundles    GiftBundleStore
	Eligibility    *eligibility.Checker
	Runtime        *channelruntime.Client
	TrialStore     valkey.Client
	Proj           projection.Reader
	Live           LiveStore
	RewardResets   RewardResetLookup
	Greet          GreetStore
	Cooldown       CooldownStore
	Special        *SpecialSet
	Pub            bus.Publisher
	Commands       CommandManager
	Gossip         GossipCaller
	CustomFetch    UrlFetchCaller
	Followage      FollowageLookup
	AccountAge     AccountAgeLookup
	TwitchAccounts TwitchAccountLookup
	Uptime         UptimeLookup
	StreamInfo     StreamInfoLookup
	ChannelCounts  ChannelCountsLookup
	Viewers        ViewerLookup
	Log            *zap.Logger
	Timers         TimersStore
	ChatLines      chatLineCounter
	Queue          QueueStore
	SongQueue      SongQueueStore
	SongWatch      SongWatcher
	SongOffers     SongOffers
	Draw           DrawStore
	Duel           DuelStore
	Quotes         QuotesStore
	Loyalty        LoyaltyStore
	LoyaltyFreeze  LoyaltyFreeze
	LoyaltyTick    LoyaltyTicker
	Stats          CounterBumper
	PublicBaseURL  string
	Personality    PersonalityStore
	EmotePlay      EmotePlayStore
	Emotes         scope.EmoteSource
	Dedup          *EventDedup
	Seq            *Sequencer
	Nuke           *Nuke
	Automations    AutomationDeps
	AutomationHook *AutomationHook
	Analytics      *analytics.Recorder

	StandingsSnapshots StandingsSnapshots
	StreamHistory      StreamHistory
	LeaderboardBaseURL string
	QueueBaseURL       string

	GiveawayWinners GiveawayWinnersStore
}

type FeedCounts struct {
	Today int64
	Total int64
}

type FeedBoardEntry struct {
	BroadcasterID uint64
	Name          string
	Count         int64
}

type FeedBoard struct {
	Entries []FeedBoardEntry
	Ranked  uint64
	Channel int64
	Rank    uint64
}

type PersonalityStore interface {
	FactCursor(ctx context.Context, broadcasterID uint64) (int64, error)
	Feed(ctx context.Context, broadcasterID uint64, name, eventID string) (FeedCounts, error)
	FeedBoard(ctx context.Context, broadcasterID uint64, limit int) (FeedBoard, error)
	Mood(ctx context.Context, broadcasterID uint64, candidate string) (string, error)
}

type FeedTotals struct {
	Total   int64
	Channel int64
	Rank    uint64
}

type FeedTotalPersister interface {
	FeedBump(ctx context.Context, broadcasterID uint64, name, eventID string) (FeedTotals, error)
	FeedBoard(ctx context.Context, broadcasterID uint64, limit int) (FeedBoard, error)
}

type EmotePlayStore interface {
	Bump(ctx context.Context, u EmotePlayUpdate) (EmotePlayResult, error)
}

type IsLiveChecker interface {
	IsLive(ctx context.Context, broadcasterID uint64) (bool, error)
}

type LiveStore interface {
	IsLiveChecker
	// IsLiveAdmitted skips the ban and lifecycle read, for a message whose admission was just checked.
	IsLiveAdmitted(ctx context.Context, broadcasterID uint64) (bool, error)
	SetLive(ctx context.Context, broadcasterID uint64, version int64) (applied bool, err error)
	ClearLive(ctx context.Context, broadcasterID uint64, version int64) (applied bool, err error)
}

type GreetStore interface {
	FirstGreet(ctx context.Context, broadcasterID uint64, chatterID string) (bool, error)
	ResetGreets(ctx context.Context, broadcasterID uint64) error
}

type CooldownWindow = pkg_valkey.Claim

type CooldownStore interface {
	Allow(ctx context.Context, key string, ttl time.Duration) (bool, error)
	AllowAll(ctx context.Context, windows []CooldownWindow) (bool, error)
	TimeLeft(ctx context.Context, key string) (time.Duration, error)
}

type Viewer struct {
	ID    uint64
	Login string
	Name  string
}

type CounterBump struct {
	BroadcasterID uint64
	Name          string
	Viewer        Viewer
	Command       string
	Delta         int64
}

type CounterAssignment struct {
	BroadcasterID uint64
	Name          string
	ViewerID      uint64
	Command       string
	Value         int64
	RequireTarget bool
}

type BalanceAdjustment struct {
	BroadcasterID uint64
	ViewerID      uint64
	ViewerLogin   string
	Value         int64
	Absolute      bool
}

type PointEarning struct {
	AccountCreatedAt int64
	Context          context.Context
	BroadcasterID    uint64
	ViewerID         uint64
	Login            string
	Name             string
	Points           int64
	WatchSeconds     uint64
}

type PointTransfer struct {
	BroadcasterID  uint64
	FromViewerID   uint64
	TargetViewerID uint64
	TargetLogin    string
	Amount         int64
}

type PointCredit struct {
	BroadcasterID    uint64
	ViewerID         uint64
	ViewerLogin      string
	Value            int64
	Key              string
	AccountCreatedAt int64
}

type CreditOutcome struct {
	Balance  loyaltyrpc.Balance
	Replayed bool
}

type PointDebit PointCredit

type DebitOutcome struct {
	Balance  loyaltyrpc.Balance
	Spent    bool
	Replayed bool
}

type PointWager struct {
	BroadcasterID uint64
	ViewerID      uint64
	Login         string
	Amount        int64
	Won           bool
}

type WagerOutcome struct {
	Balance       loyaltyrpc.Balance
	Found         bool
	Applied       bool
	LimitExceeded bool
}

type LoyaltyFreeze interface {
	FreezeGet(context.Context, draw.ChannelID) (loyaltyrpc.FreezeView, error)
	FreezeSet(ctx context.Context, channel draw.ChannelID, minutes FreezeMinutes) (loyaltyrpc.FreezeTimes, error)
	FreezeRelease(ctx context.Context, channel draw.ChannelID) (bool, error)
}

type StandingsSnapshots interface {
	SnapshotCreate(context.Context, SnapshotRequest) (SnapshotRef, error)
	SnapshotDrop(context.Context, SnapshotDropRequest) error
}

type LoyaltyStore interface {
	Earn(earning PointEarning)
	CounterBump(ctx context.Context, b CounterBump) (value int64, known bool, err error)
	CounterPeek(ctx context.Context, target CounterTarget) (loyaltyrpc.Counter, bool, error)
	BalanceWager(ctx context.Context, wager PointWager) (WagerOutcome, error)
	BalanceGet(ctx context.Context, broadcasterID, viewerID uint64) (loyaltyrpc.Balance, error)
	BalanceCredit(ctx context.Context, credit PointCredit) (CreditOutcome, error)
	BalanceDebit(ctx context.Context, debit PointDebit) (DebitOutcome, error)
	BalanceSnapshot(ctx context.Context, req BalanceSnapshotRequest) (loyaltyrpc.BalanceSnapshot, error)
	WatchStatus(ctx context.Context) (loyaltyrpc.WatchStatus, error)
	BalanceAdjustViewer(ctx context.Context, adjustment BalanceAdjustment) (loyaltyrpc.Balance, bool, error)
	BalanceTransfer(ctx context.Context, transfer PointTransfer) (bal loyaltyrpc.Balance, found, moved bool, err error)
	Top(ctx context.Context, broadcasterID uint64, limit int) ([]loyaltyrpc.Balance, error)
	CounterCreate(ctx context.Context, broadcasterID uint64, name, scope string) (loyaltyrpc.Counter, error)
	CounterSet(ctx context.Context, set CounterAssignment) (bool, error)
	CounterDelete(ctx context.Context, broadcasterID uint64, name string) error
	CounterList(ctx context.Context, broadcasterID uint64) ([]loyaltyrpc.Counter, error)
}

type CounterBumper interface {
	BumpBot(name string, delta int64)
	BumpChannel(broadcasterID uint64, name string, delta int64)
}

type LoyaltyTicker interface {
	Arm(ctx context.Context, broadcasterID uint64)
	Disarm(ctx context.Context, broadcasterID uint64)
	AccrualHealth(ctx context.Context, broadcasterID uint64) AccrualState
}

type VersionedLoyaltyTicker interface {
	LoyaltyTicker
	ArmVersioned(ctx context.Context, broadcasterID uint64, version int64)
	DisarmVersioned(ctx context.Context, broadcasterID uint64, version int64)
}

type TimersStore interface {
	ArmOnline(ctx context.Context, broadcasterID uint64)
	DisarmAll(ctx context.Context, broadcasterID uint64)
}

type chatLineCounter interface {
	countChatLine(ctx context.Context, broadcasterID uint64, cfg timerChatConfig)
}

type NoopCooldown struct{}

func (NoopCooldown) Allow(context.Context, string, time.Duration) (bool, error) { return true, nil }

func (NoopCooldown) AllowAll(context.Context, []CooldownWindow) (bool, error) { return true, nil }

func (NoopCooldown) TimeLeft(context.Context, string) (time.Duration, error) { return 0, nil }

type DrawStore interface {
	Wake(context.Context, draw.ChannelID) error
	Open(context.Context, draw.OpenRequest) (draw.Round, draw.OpenOutcome, error)
	Joinable(context.Context, draw.ChannelID) (draw.Round, bool, error)
	Join(context.Context, draw.JoinRequest) (draw.JoinOutcome, error)
	Refuse(context.Context, draw.Refusal) (bool, int64, error)
	Close(context.Context, draw.CloseRequest) (bool, error)
	Extend(context.Context, draw.ExtendRequest) (bool, error)
	Cancel(context.Context, draw.ModAction) (bool, error)
	CancelRound(context.Context, draw.ModAction) (draw.Round, bool, error)
	EndSlots(context.Context, draw.SlotAction) (int, error)
	Reroll(context.Context, draw.SlotAction) (int, error)
	SkipRule(context.Context, draw.SlotAction) (int, error)
	LookupClaims(context.Context, draw.ChannelID, draw.ViewerID) (draw.ClaimLookup, error)
	ClaimResolved(context.Context, draw.ClaimLookup) (draw.ClaimOutcome, error)
	Claim(context.Context, draw.ChannelID, draw.ViewerID) (draw.ClaimOutcome, error)
	Settling(context.Context, draw.ChannelID, draw.Kind) (draw.Round, []draw.Slot, bool, error)
	Live(context.Context, draw.ChannelID) ([]draw.RoundView, error)
}
