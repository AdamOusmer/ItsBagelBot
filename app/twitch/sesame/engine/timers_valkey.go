// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package engine

import (
	"cmp"
	"context"
	"fmt"
	"math/rand/v2"
	"strconv"
	"strings"
	"sync"
	"time"

	"ItsBagelBot/app/twitch/sesame/module"
	"ItsBagelBot/internal/activity"
	"ItsBagelBot/internal/channelruntime"
	catalog "ItsBagelBot/internal/domain/analytics"
	"ItsBagelBot/internal/domain/i18n"
	"ItsBagelBot/internal/domain/invalidate"
	livekey "ItsBagelBot/internal/domain/live"
	"ItsBagelBot/internal/domain/outgress"
	"ItsBagelBot/internal/moderation"
	"ItsBagelBot/internal/projection"
	"ItsBagelBot/pkg/bus"
	"ItsBagelBot/pkg/cache"
	modcatalog "ItsBagelBot/pkg/catalog"
	"ItsBagelBot/pkg/codec"
	"ItsBagelBot/pkg/idempotency"
	pkg_valkey "ItsBagelBot/pkg/valkey"

	"github.com/valkey-io/valkey-go"
	"go.uber.org/zap"
)

const timerKeyPrefix = "timer:"

const timerClaimPrefix = "timer:claim:"

const timerClaimTTL = 5 * time.Second

const minTimerInterval = 30 * time.Second

const timerFirstFireJitter = 30 * time.Second

const rearmTimeout = 5 * time.Second

const timerFireTimeout = 10 * time.Second

const reconcileInterval = time.Minute

const reconcileClaimKey = timerClaimPrefix + "reconcile"

const reconcileClaimTTL = 30 * time.Second

const timerAuxPrefix = "timerx:"

const timerAuxTTL = 48 * time.Hour

type timerDef struct {
	ID           string `json:"id"`
	Message      string `json:"message"`
	Interval     int    `json:"intervalSeconds"`
	Enabled      bool   `json:"enabled"`
	MinChatLines int    `json:"minChatLines"`
	MaxFires     int    `json:"maxFiresPerStream"`
	EndsAt       string `json:"endsAt"`

	ChatWindowMinutes int  `json:"chatWindowMinutes"`
	AllowOffline      bool `json:"allowOffline"`

	JitterS int `json:"-"`
}

type timersConfig struct {
	Timers []timerDef `json:"timers"`
}

type ValkeyTimerStore struct {
	runtime channelruntime.Reader
	client  valkey.Client
	pub     bus.Publisher
	proj    projection.Reader
	live    IsLiveChecker

	invalidations cache.Feed

	outgressPremium  string
	outgressStandard string

	keyspaceDB int
	expiry     *pkg_valkey.ExpiryHub
	log        *zap.Logger

	flagsCache *cache.Keyed[uint64, chatFlags]

	rearmThrottle *cache.Keyed[uint64, bool]

	now func() time.Time

	badEndsAtWarned sync.Map

	blankFireWarned sync.Map

	chatLinesMu sync.Mutex
	chatLines   map[uint64][]time.Time

	pipeline *Pipeline
}

// Call before starting the watchers: fire reads the field unsynchronized.
func (s *ValkeyTimerStore) WirePipeline(p *Pipeline) {
	s.pipeline = p
}

type TimersConfig struct {
	Live                    IsLiveChecker
	Runtime                 channelruntime.Reader
	OutgressPremiumSubject  string
	OutgressStandardSubject string
	KeyspaceDB              int
	Expiry                  *pkg_valkey.ExpiryHub
	Invalidations           cache.Feed
	Log                     *zap.Logger
}

func NewValkeyTimerStore(client valkey.Client, pub bus.Publisher, proj projection.Reader, cfg TimersConfig) *ValkeyTimerStore {
	log := cfg.Log
	if log == nil {
		log = zap.NewNop()
	}
	return &ValkeyTimerStore{
		runtime:          cfg.Runtime,
		client:           client,
		pub:              pub,
		proj:             proj,
		live:             cfg.Live,
		invalidations:    cfg.Invalidations,
		outgressPremium:  cfg.OutgressPremiumSubject,
		outgressStandard: cfg.OutgressStandardSubject,
		keyspaceDB:       cfg.KeyspaceDB,
		expiry:           cfg.Expiry,
		log:              log,
		flagsCache:       cache.NewKeyed[uint64, chatFlags](gatedCacheCapacity, gatedCacheTTL),
		rearmThrottle:    cache.NewKeyed[uint64, bool](gatedCacheCapacity, chatRearmInterval),
		now:              time.Now,
	}
}

const gatedCacheCapacity int64 = 4096

const gatedCacheTTL = 10 * time.Minute

const chatRearmInterval = time.Minute

type timerRef struct {
	broadcasterID uint64
	id            string
}

func (r timerRef) scheduleKey() string {
	return cache.PairKey(timerKeyPrefix, r.broadcasterID, r.id)
}

func (r timerRef) firesKey() string {
	return cache.PairKey(timerAuxPrefix+"fires:", r.broadcasterID, r.id)
}

type armedTimer struct {
	admission channelruntime.Snapshot
	ref       timerRef
	def       timerDef
	channel   []timerDef
}

func chatLog(broadcasterID uint64) pkg_valkey.RecentLog {
	return pkg_valkey.RecentLog{
		Key:  cache.UserKey(timerAuxPrefix+"chat:", broadcasterID),
		Keep: maxGateLines,
		TTL:  maxChatWindowMinutes * time.Minute,
	}
}

func (s *ValkeyTimerStore) ArmAll(ctx context.Context, broadcasterID uint64) {
	s.eachTimer(ctx, broadcasterID, func(at armedTimer) { s.armOne(ctx, at) })
}

func (s *ValkeyTimerStore) ArmOnline(ctx context.Context, broadcasterID uint64) {
	var laid []armedTimer
	s.eachTimer(ctx, broadcasterID, func(at armedTimer) {
		if at.ref.id != "" {
			s.delAuxKey(ctx, at.ref, at.ref.firesKey())
		}
		laid = s.armOrLay(ctx, at, laid)
	})
	s.armLayout(ctx, broadcasterID, laid)
}

func (s *ValkeyTimerStore) armOrLay(ctx context.Context, at armedTimer, laid []armedTimer) []armedTimer {
	if !s.armable(ctx, at) {
		return laid
	}
	if at.ref.automation() {
		s.armJittered(ctx, at)
		return laid
	}
	return append(laid, at)
}

func (s *ValkeyTimerStore) armLayout(ctx context.Context, broadcasterID uint64, laid []armedTimer) {
	var running []string
	for _, at := range laid {
		if at.def.AllowOffline {
			running = append(running, at.ref.scheduleKey())
		}
	}
	s.delKeys(ctx, broadcasterID, running)
	for i, delay := range liveLayout(laid) {
		s.armAfter(ctx, laid[i], delay)
	}
}

func (s *ValkeyTimerStore) armOffline(ctx context.Context, broadcasterID uint64) {
	s.eachTimer(ctx, broadcasterID, func(at armedTimer) {
		if at.def.AllowOffline {
			s.armOne(ctx, at)
		}
	})
}

func (s *ValkeyTimerStore) eachTimer(ctx context.Context, broadcasterID uint64, step func(armedTimer)) {
	if !s.admitted(ctx, broadcasterID) {
		return
	}
	cfg, ok := s.config(ctx, broadcasterID)
	if !ok {
		return
	}
	for _, td := range cfg.Timers {
		step(armedTimer{ref: timerRef{broadcasterID: broadcasterID, id: td.ID}, def: td, channel: cfg.Timers})
	}
}

func (s *ValkeyTimerStore) armOne(ctx context.Context, at armedTimer) {
	if s.armable(ctx, at) {
		s.armJittered(ctx, at)
	}
}

func (s *ValkeyTimerStore) armable(ctx context.Context, at armedTimer) bool {
	if !at.def.Enabled || at.ref.id == "" {
		return false
	}
	var fires int64
	if clampCount(at.def.MaxFires, maxFireCap) > 0 {
		fires = s.fireCount(ctx, at.ref)
	}
	return !stopped(at.def, fires, s.now())
}

func (s *ValkeyTimerStore) Rearm(ctx context.Context, broadcasterID uint64) {
	if !s.admitted(ctx, broadcasterID) {
		return
	}
	if broadcasterID == 0 {
		return
	}
	live, err := s.live.IsLive(ctx, broadcasterID)
	switch {
	case err != nil:
		idempotency.Fail(ctx, err)
	case live:
		s.ArmAll(ctx, broadcasterID)
	default:
		s.armOffline(ctx, broadcasterID)
	}
}

func (s *ValkeyTimerStore) StartReconciler(ctx context.Context) {
	ticker := time.NewTicker(reconcileInterval)
	defer ticker.Stop()
	s.log.Info("timers: reconciler starting", zap.Duration("interval", reconcileInterval))
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			s.reconcile(ctx)
		}
	}
}

func (s *ValkeyTimerStore) reconcile(ctx context.Context) {
	if won, err := pkg_valkey.ClaimOnce(ctx, s.client, reconcileClaimKey, reconcileClaimTTL); err != nil || !won {
		return
	}
	for _, id := range s.liveBroadcasters(ctx) {
		s.ArmAll(ctx, id)
	}
}

func (s *ValkeyTimerStore) liveBroadcasters(ctx context.Context) []uint64 {
	ids, err := livekey.BroadcasterIDs(ctx, s.client)
	if err != nil {
		s.log.Warn("timers: reconcile scan failed", zap.Error(err))
		return nil
	}
	return ids
}

func clampInterval(seconds int) time.Duration {
	d := time.Duration(seconds) * time.Second
	if d < minTimerInterval {
		d = minTimerInterval
	}
	return d
}

func (s *ValkeyTimerStore) arm(ctx context.Context, at armedTimer) {
	delay := clampInterval(at.def.Interval)
	if at.ref.automation() {
		delay = s.spreadDelay(ctx, at, delay+armJitter(at.def))
	}
	s.armAfter(ctx, at, delay)
}

func (s *ValkeyTimerStore) armJittered(ctx context.Context, at armedTimer) {
	interval := clampInterval(at.def.Interval)
	spread := interval
	if spread > timerFirstFireJitter {
		spread = timerFirstFireJitter
	}
	offset := time.Duration(rand.Int64N(int64(spread.Seconds())+1)) * time.Second
	s.armAfter(ctx, at, s.spreadDelay(ctx, at, interval+offset+armJitter(at.def)))
}

func (s *ValkeyTimerStore) armAfter(ctx context.Context, at armedTimer, ex time.Duration) {
	if !at.def.Enabled || at.ref.id == "" {
		return
	}
	err := s.armSchedule(ctx, at.ref, ex)
	if err != nil && !valkey.IsValkeyNil(err) {
		idempotency.Fail(ctx, err)
		s.log.Warn("timers: failed to arm", module.BIDField(at.ref.broadcasterID), zap.String("timer_id", at.ref.id), zap.Error(err))
	}
}

func (s *ValkeyTimerStore) armSchedule(ctx context.Context, ref timerRef, ex time.Duration) error {
	if s.runtime == nil {
		_, err := pkg_valkey.ClaimOnce(ctx, s.client, ref.scheduleKey(), ex.Truncate(time.Second))
		return err
	}
	state, err := s.runtime.Get(ctx, ref.broadcasterID)
	idempotency.Fail(ctx, err)
	if err != nil || !state.AllowsBackground() {
		return nil
	}
	generation := runtimeFence(state)
	_, err = timerAdmissionClaim(ref).Arm(ctx, s.client, generation, ex)
	return err
}

func (s *ValkeyTimerStore) DisarmAll(ctx context.Context, broadcasterID uint64) {
	cfg, ok := s.config(ctx, broadcasterID)
	if !ok {
		return
	}
	var keys []string
	for _, td := range cfg.Timers {
		if td.ID == "" {
			continue
		}
		at := armedTimer{ref: timerRef{broadcasterID: broadcasterID, id: td.ID}, def: td, channel: cfg.Timers}
		s.badEndsAtWarned.Delete(at.ref)
		s.blankFireWarned.Delete(at.ref)
		if td.Enabled && td.AllowOffline {
			s.delAuxKey(ctx, at.ref, at.ref.firesKey())
			s.armOne(ctx, at)
			continue
		}
		keys = append(keys, at.ref.firesKey(), at.ref.scheduleKey())
	}
	s.delKeys(ctx, broadcasterID, keys)
}

func (s *ValkeyTimerStore) delKeys(ctx context.Context, broadcasterID uint64, keys []string) {
	if len(keys) == 0 {
		return
	}
	if err := pkg_valkey.DelKeys(ctx, s.client, keys...); err != nil {
		idempotency.Fail(ctx, err)
		s.log.Warn("timers: failed to disarm", module.BIDField(broadcasterID), zap.Int("keys", len(keys)), zap.Error(err))
	}
}

func (s *ValkeyTimerStore) delAuxKey(ctx context.Context, ref timerRef, key string) {
	if err := pkg_valkey.DelKeys(ctx, s.client, key); err != nil {
		idempotency.Fail(ctx, err)
		s.log.Warn("timers: failed to disarm", module.BIDField(ref.broadcasterID), zap.String("timer_id", ref.id), zap.String("key", key), zap.Error(err))
	}
}

func (s *ValkeyTimerStore) config(ctx context.Context, broadcasterID uint64) (timersConfig, bool) {
	cfg, ok := s.moduleTimers(ctx, broadcasterID)
	auto := s.automationTimers(ctx, broadcasterID)
	cfg.Timers = append(cfg.Timers, auto...)
	return cfg, ok || len(auto) > 0
}

func (s *ValkeyTimerStore) moduleTimers(ctx context.Context, broadcasterID uint64) (timersConfig, bool) {
	view, state, err := ModuleLookup{Proj: s.proj, BroadcasterID: broadcasterID, Name: modcatalog.ModTimers, Absent: ModuleOff}.Resolve(ctx)
	if err != nil {
		idempotency.Fail(ctx, err)
		s.log.Warn("timers: failed to read module views", module.BIDField(broadcasterID), zap.Error(err))
	}
	if len(view.Configs) == 0 {
		return timersConfig{}, false
	}
	var cfg timersConfig
	if err := codec.Unmarshal(view.Configs, &cfg); err != nil {
		idempotency.Fail(ctx, err)
		s.log.Warn("timers: bad config", module.BIDField(broadcasterID), zap.Error(err))
		return timersConfig{}, false
	}
	for i := range cfg.Timers {
		cfg.Timers[i].Enabled = cfg.Timers[i].Enabled && state == ModuleOn
	}
	return cfg, true
}

func (s *ValkeyTimerStore) StartRearmWatcher(ctx context.Context) {
	if s.invalidations == nil {
		return
	}
	s.invalidations.Watch(invalidate.ScopeModules, s.onRearm)
	s.invalidations.Watch(invalidate.ScopeAutomations, s.onRearm)
	s.invalidations.WatchGap(func() {
		s.flagsCache.Clear()
		s.rearmThrottle.Clear()
	})
}

func (s *ValkeyTimerStore) onRearm(e cache.Event) {
	s.flagsCache.Invalidate(e.ID)
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), rearmTimeout)
		defer cancel()
		s.Rearm(ctx, e.ID)
	}()
}

func (s *ValkeyTimerStore) StartExpiryWatcher(ctx context.Context) {
	pkg_valkey.ExpiryHubOr(s.expiry, s.client, s.keyspaceDB, s.log).Watch(ctx, s.onExpired, timerKeyPrefix)
}

func (s *ValkeyTimerStore) onExpired(ctx context.Context, key string) {
	ref, ok := parseTimerKey(key)
	if !ok {
		return
	}

	claimKey := timerClaimPrefix + strconv.FormatUint(ref.broadcasterID, 10) + ":" + ref.id
	if won, err := pkg_valkey.ClaimOnce(ctx, s.client, claimKey, timerClaimTTL); err != nil || !won {
		return
	}

	at, ok := s.resolveArmed(ctx, ref)
	if !ok || !s.mayTick(ctx, at) {
		return
	}
	s.tick(ctx, at)
}

func (s *ValkeyTimerStore) mayTick(ctx context.Context, at armedTimer) bool {
	if at.def.AllowOffline {
		return true
	}
	live, err := s.live.IsLive(ctx, at.ref.broadcasterID)
	return err == nil && live
}

func parseTimerKey(key string) (timerRef, bool) {
	if !strings.HasPrefix(key, timerKeyPrefix) || strings.HasPrefix(key, timerClaimPrefix) {
		return timerRef{}, false
	}
	rest := strings.TrimPrefix(key, timerKeyPrefix)
	parts := strings.SplitN(rest, ":", 2)
	if len(parts) != 2 {
		return timerRef{}, false
	}
	broadcasterID, err := strconv.ParseUint(parts[0], 10, 64)
	if err != nil || broadcasterID == 0 {
		return timerRef{}, false
	}
	return timerRef{broadcasterID: broadcasterID, id: parts[1]}, true
}

func (s *ValkeyTimerStore) resolveArmed(ctx context.Context, ref timerRef) (armedTimer, bool) {
	admission, allowed := s.timerAdmission(ctx, ref)
	if !allowed {
		return armedTimer{}, false
	}
	cfg, ok := s.config(ctx, ref.broadcasterID)
	if !ok {
		return armedTimer{}, false
	}
	td, ok := findTimer(cfg.Timers, ref.id)
	if !ok || !td.Enabled {
		return armedTimer{}, false
	}
	return armedTimer{ref: ref, def: td, admission: admission, channel: cfg.Timers}, true
}

func (s *ValkeyTimerStore) timerAdmission(ctx context.Context, ref timerRef) (channelruntime.Snapshot, bool) {
	if s.runtime == nil {
		return channelruntime.Snapshot{}, true
	}
	admission, err := s.runtime.Get(ctx, ref.broadcasterID)
	if err != nil || !admission.AllowsBackground() {
		return admission, false
	}
	generation, ok := pkg_valkey.NewKV(s.client).GetString(ctx, ref.admissionKey())
	return admission, ok && generation == runtimeFence(admission)
}

func runtimeFence(state channelruntime.Snapshot) string {
	return strconv.FormatInt(state.AccountCreatedAt, 10) + ":" + strconv.FormatInt(state.State.AdmissionGeneration, 10)
}

func (s *ValkeyTimerStore) tick(ctx context.Context, at armedTimer) {
	if s.hasStopped(ctx, at) {
		s.recordTick("stopped")
		return
	}
	if !s.gateOpen(ctx, at) {
		s.recordTick("gated")
		s.arm(ctx, at)
		return
	}
	s.fireBounded(at)
	s.recordFire(ctx, at)
	s.arm(ctx, at)
}

func (s *ValkeyTimerStore) fireBounded(at armedTimer) {
	go func() {
		fctx, cancel := context.WithTimeout(context.Background(), timerFireTimeout)
		defer cancel()
		s.fire(fctx, at)
	}()
}

func (s *ValkeyTimerStore) hasStopped(ctx context.Context, at armedTimer) bool {
	s.warnUnparsableEndsAt(at)
	var fires int64
	if clampCount(at.def.MaxFires, maxFireCap) > 0 {
		fires = s.fireCount(ctx, at.ref)
	}
	return stopped(at.def, fires, s.now())
}

func (s *ValkeyTimerStore) warnUnparsableEndsAt(at armedTimer) {
	if at.def.EndsAt == "" {
		return
	}
	if _, ok := parseEndsAt(at.def.EndsAt); ok {
		return
	}
	if _, alreadyWarned := s.badEndsAtWarned.LoadOrStore(at.ref, struct{}{}); alreadyWarned {
		return
	}
	s.log.Warn("timers: unparsable end date, treating as never-ends",
		module.BIDField(at.ref.broadcasterID), zap.String("timer_id", at.ref.id), zap.String("ends_at", at.def.EndsAt))
}

func (s *ValkeyTimerStore) gateOpen(ctx context.Context, at armedTimer) bool {
	if !isGated(at.def) {
		return true
	}
	return gatePasses(at.def, s.recentLines(ctx, at))
}

func (s *ValkeyTimerStore) recordFire(ctx context.Context, at armedTimer) {
	if _, err := pkg_valkey.Incr(ctx, s.client, at.ref.firesKey(), timerAuxTTL); err != nil {
		s.log.Warn("timers: failed to record fire", module.BIDField(at.ref.broadcasterID), zap.String("timer_id", at.ref.id), zap.Error(err))
	}
}

func (s *ValkeyTimerStore) fireCount(ctx context.Context, ref timerRef) int64 {
	n, err := pkg_valkey.GetInt(ctx, s.client, ref.firesKey())
	if err != nil {
		s.log.Warn("timers: failed to read fire count", module.BIDField(ref.broadcasterID), zap.String("timer_id", ref.id), zap.Error(err))
	}
	return n
}

func (s *ValkeyTimerStore) recentLines(ctx context.Context, at armedTimer) int64 {
	since := s.now().Add(-chatWindow(at.def))
	n, err := pkg_valkey.CountRecentSince(ctx, s.client, chatLog(at.ref.broadcasterID).Key, since)
	if err != nil {
		s.log.Warn("timers: failed to read chat line count", module.BIDField(at.ref.broadcasterID), zap.String("timer_id", at.ref.id), zap.Error(err))
	}
	return n
}

func (s *ValkeyTimerStore) countChatLine(ctx context.Context, broadcasterID uint64, cfg timerChatConfig) {
	if broadcasterID == 0 {
		return
	}
	flags, known := cfg.flags, cfg.valid
	if !known {
		flags, known = s.flagsCache.Get(broadcasterID)
	}
	if known && s.skipChatLine(broadcasterID, flags) {
		return
	}
	ctx, cancel := chatLineContext(ctx)
	if !known {
		flags = s.chatFlags(ctx, broadcasterID)
	}
	if !flags.active() {
		cancel()
		return
	}
	s.countChatAsync(ctx, cancel, broadcasterID, flags)
}

func chatLineContext(ctx context.Context) (context.Context, context.CancelFunc) {
	deadline := time.Now().Add(countChatLineTimeout)
	if limit, ok := ctx.Deadline(); ok && limit.Before(deadline) {
		deadline = limit
	}
	return context.WithDeadline(context.WithoutCancel(ctx), deadline)
}

func (s *ValkeyTimerStore) skipChatLine(id uint64, flags chatFlags) bool {
	if flags.gated {
		return false
	}
	if !flags.offline {
		return true
	}
	_, throttled := s.rearmThrottle.Get(id)
	return throttled
}

func (s *ValkeyTimerStore) countChatAsync(ctx context.Context, cancel context.CancelFunc, broadcasterID uint64, flags chatFlags) {
	if flags.gated {
		s.recordChatLine(broadcasterID)
	}
	if !flags.offline {
		cancel()
		return
	}
	go func() {
		defer cancel()
		s.throttledRearm(ctx, broadcasterID)
	}()
}

func (s *ValkeyTimerStore) recordChatLine(broadcasterID uint64) {
	s.chatLinesMu.Lock()
	defer s.chatLinesMu.Unlock()
	if s.chatLines == nil {
		s.chatLines = make(map[uint64][]time.Time)
		time.AfterFunc(chatLineFlushInterval, s.flushChatLines)
	}
	s.chatLines[broadcasterID] = append(s.chatLines[broadcasterID], s.now())
}

func (s *ValkeyTimerStore) flushChatLines() {
	s.chatLinesMu.Lock()
	lines := s.chatLines
	s.chatLines = nil
	s.chatLinesMu.Unlock()
	ctx, cancel := context.WithTimeout(context.Background(), countChatLineTimeout)
	defer cancel()
	for broadcasterID, at := range lines {
		newest := at[max(0, len(at)-maxGateLines):]
		if err := pkg_valkey.RecordRecent(ctx, s.client, chatLog(broadcasterID), newest...); err != nil {
			s.log.Debug("timers: chat line count failed", module.BIDField(broadcasterID), zap.Error(err))
		}
	}
}

func (s *ValkeyTimerStore) throttledRearm(ctx context.Context, broadcasterID uint64) {
	_, err := s.rearmThrottle.GetOrLoad(ctx, broadcasterID, func(ctx context.Context) (bool, error) {
		ctx, work := idempotency.NewWork(ctx)
		s.Rearm(ctx, broadcasterID)
		work.Seal(nil)
		return true, idempotency.Failure(ctx)
	})
	idempotency.Fail(ctx, err)
}

func (s *ValkeyTimerStore) chatFlags(ctx context.Context, broadcasterID uint64) chatFlags {
	flags, err := s.flagsCache.GetOrLoadTTL(ctx, broadcasterID, func(ctx context.Context) (chatFlags, time.Duration, error) {
		ctx, work := idempotency.NewWork(ctx)
		cfg, _ := s.config(ctx, broadcasterID)
		work.Seal(nil)
		flags := flagsOf(cfg.Timers)
		err := idempotency.Failure(ctx)
		if err != nil && flags.active() {
			return flags, cache.SkipStoreTTL, nil
		}
		return flags, gatedCacheTTL, err
	})
	if err != nil {
		idempotency.Fail(ctx, err)
		return chatFlags{}
	}
	return flags
}

func flagsOf(timers []timerDef) chatFlags {
	var flags chatFlags
	for _, td := range timers {
		if !td.Enabled {
			continue
		}
		flags.gated = flags.gated || isGated(td)
		flags.offline = flags.offline || td.AllowOffline
	}
	return flags
}

const (
	countChatLineTimeout  = 5 * time.Second
	chatLineFlushInterval = time.Second
)

func findTimer(timers []timerDef, id string) (timerDef, bool) {
	for _, td := range timers {
		if td.ID == id {
			return td, true
		}
	}
	return timerDef{}, false
}

func (s *ValkeyTimerStore) fire(ctx context.Context, at armedTimer) {
	if !s.admitted(ctx, at.ref.broadcasterID) {
		s.recordTick("refused")
		return
	}
	if at.ref.automation() {
		s.fireAutomation(ctx, at)
		return
	}
	if term, hit := moderation.CheckFloor(at.def.Message); hit {
		s.recordTick("floor")
		s.log.Warn("timers: suppressed message carrying floor content",
			module.BIDField(at.ref.broadcasterID), zap.String("timer_id", at.ref.id), zap.String("term", term))
		return
	}

	idStr := strconv.FormatUint(at.ref.broadcasterID, 10)
	subject, user := s.timerRoute(ctx, at.ref.broadcasterID)
	outputs := s.timerOutputs(idStr, s.timerText(ctx, at, user))
	if len(outputs) == 0 {
		s.recordTick("blank")
		s.warnBlankFire(at)
		return
	}
	s.postOutputs(ctx, at, timerPost{subject: subject, user: user}, outputs)
}

type timerPost struct {
	subject string
	user    projection.User
}

func (s *ValkeyTimerStore) postOutputs(ctx context.Context, at armedTimer, post timerPost, outputs []module.Output) {
	createdAt := cmp.Or(at.admission.AccountCreatedAt, post.user.AccountCreatedAt)
	published := 0
	for _, out := range outputs {
		ok := s.publishFired(ctx, at, post.subject, out)
		s.recordTimerOutput(at.ref.broadcasterID, createdAt, ok)
		if ok {
			published++
		}
	}
	if published == 0 {
		return
	}
	activity.Emit(ctx, outputs[0].BroadcasterID, activity.Row{
		Kind: activity.KindTimer,
		Text: fmt.Sprintf(i18n.T(post.user.Locale, "activity.timer.posted"), outputs[0].Text),
		At:   s.now(),
	})
}

func (s *ValkeyTimerStore) timerRoute(ctx context.Context, broadcasterID uint64) (string, projection.User) {
	u, err := s.proj.User(ctx, broadcasterID)
	if err != nil {
		return s.outgressStandard, projection.User{}
	}
	if u.Premium() {
		return s.outgressPremium, u
	}
	return s.outgressStandard, u
}

func (s *ValkeyTimerStore) warnBlankFire(at armedTimer) {
	if _, already := s.blankFireWarned.LoadOrStore(at.ref, struct{}{}); already {
		return
	}
	s.log.Warn("timers: expansion left nothing to post, fire slot spent",
		module.BIDField(at.ref.broadcasterID), zap.String("timer_id", at.ref.id))
}

func (s *ValkeyTimerStore) timerText(ctx context.Context, at armedTimer, user projection.User) string {
	if s.pipeline == nil {
		return at.def.Message
	}
	message := defangTimerSlashLines(at.def.Message)
	run := timerRun{ref: at.ref, locale: user.Locale, user: user, firedAt: s.now()}
	return s.pipeline.expandTimerText(ctx, run, message)
}

func (s *ValkeyTimerStore) timerOutputs(idStr, text string) []module.Output {
	out := &module.Output{Type: outgress.TypeChat, BroadcasterID: idStr, Text: text}
	if s.pipeline == nil {
		return []module.Output{*out}
	}
	return s.pipeline.chatLines(out)
}

func (s *ValkeyTimerStore) publishFired(ctx context.Context, at armedTimer, subject string, out module.Output) bool {
	message, err := buildOutgressMessage(&out)
	if err != nil {
		return false
	}
	if at.admission.Registered {
		message.AccountCreatedAt = at.admission.AccountCreatedAt
		message.AdmissionGeneration = at.admission.State.AdmissionGeneration
	}
	body, err := codec.Marshal(message)
	if err != nil {
		s.log.Warn("timers: failed to build outgress message", module.BIDField(at.ref.broadcasterID), zap.String("timer_id", at.ref.id), zap.Error(err))
		return false
	}
	if err := bus.PublishRaw(ctx, s.pub, subject, body); err != nil {
		s.log.Warn("timers: failed to publish", module.BIDField(at.ref.broadcasterID), zap.String("timer_id", at.ref.id), zap.Error(err))
		return false
	}
	return true
}

func (s *ValkeyTimerStore) recordTimerOutput(broadcasterID uint64, createdAt int64, published bool) {
	if s.pipeline == nil || !published {
		return
	}
	s.pipeline.analytics.Count(catalog.TimerFires)
	s.recordTick("fired")
	s.pipeline.recordProcessed(context.Background(), processedMetrics{channel: broadcasterID, created: createdAt, outputs: 1})
}

func (s *ValkeyTimerStore) recordTick(tick string) {
	if s.pipeline != nil {
		s.pipeline.analytics.Count(catalog.TimersTicks, tick)
	}
}

func (s *ValkeyTimerStore) admitted(ctx context.Context, id uint64) bool {
	if s.runtime == nil {
		return true
	}
	state, err := s.runtime.Get(ctx, id)
	idempotency.Fail(ctx, err)
	return err == nil && state.AllowsBackground()
}

func (r timerRef) admissionKey() string {
	return cache.PairKey(timerAuxPrefix+"admission:", r.broadcasterID, r.id)
}

func timerAdmissionClaim(ref timerRef) pkg_valkey.FencedClaim {
	return pkg_valkey.FencedClaim{Claim: ref.scheduleKey(), Fence: ref.admissionKey()}
}
