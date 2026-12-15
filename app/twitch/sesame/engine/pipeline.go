// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package engine

import (
	"context"
	"errors"
	"time"

	"ItsBagelBot/app/twitch/sesame/engine/scope"
	"ItsBagelBot/app/twitch/sesame/module"
	"ItsBagelBot/internal/analytics"
	"ItsBagelBot/internal/channelruntime"
	"ItsBagelBot/internal/domain/event/lane"
	"ItsBagelBot/internal/projection"
	"ItsBagelBot/pkg/bus"
	"ItsBagelBot/pkg/codec"
	"ItsBagelBot/pkg/idempotency"

	"go.uber.org/zap"
)

type Config struct {
	BotID            string
	OutgressPremium  string
	OutgressStandard string
	CountUses        bool

	ShieldEnabled bool

	AutoRefundChannel string
	CheckinChannelID  string
}

type Pipeline struct {
	failureText  func(string)
	runtime      *channelruntime.Client
	trialCounts  CounterBumper
	log          *zap.Logger
	pub          bus.Publisher
	proj         projection.Reader
	localeLookup func(context.Context, uint64) (string, error)
	registry     *Registry

	live          IsLiveChecker
	cooldown      CooldownStore
	uses          *useReporter
	loyalty       LoyaltyStore
	dedup         *EventDedup
	followage     FollowageLookup
	accountAge    AccountAgeLookup
	streamInfo    StreamInfoLookup
	channelCounts ChannelCountsLookup
	viewers       ViewerLookup
	stats         *botStats
	customFetch   UrlFetchCaller
	quotes        QuotesStore
	gossip        GossipCaller
	accounts      TwitchAccountLookup
	emotes        scope.EmoteSource
	roster        *chatterRoster

	botID            string
	botUserID        uint64
	outgressPremium  string
	outgressStandard string

	automationsBeta bool

	shieldEnabled bool
	raidGate      *raidCooldown

	nuke *Nuke

	special           *SpecialSet
	autoRefundChannel string
	checkinChannelID  string

	observers []*observerLane

	analytics *analytics.Recorder

	chatLineCounter chatLineCounter

	automations AutomationDeps
	autoExec    autoExecState
	autoSegment time.Duration

	queueWaiters     *queueWaiters
	queueTiming      queueTiming
	durable          *durableRuns
	countdownCancel  context.CancelFunc
	countdownDone    chan struct{}
	completionNeeded bool
	completions      completionSet
	speech           SpeechQueue
}

func NewPipeline(d Deps, registry *Registry, cfg Config) *Pipeline {
	p := &Pipeline{
		failureText:       d.FailureText,
		runtime:           d.Runtime,
		trialCounts:       d.Stats,
		log:               d.Log,
		pub:               d.Pub,
		proj:              d.Proj,
		registry:          registry,
		live:              d.Live,
		cooldown:          d.Cooldown,
		loyalty:           d.Loyalty,
		dedup:             d.Dedup,
		followage:         d.Followage,
		accountAge:        d.AccountAge,
		streamInfo:        d.StreamInfo,
		channelCounts:     d.ChannelCounts,
		viewers:           d.Viewers,
		customFetch:       d.CustomFetch,
		quotes:            d.Quotes,
		gossip:            d.Gossip,
		accounts:          d.TwitchAccounts,
		botID:             cfg.BotID,
		botUserID:         parseBotUserID(cfg.BotID),
		outgressPremium:   cfg.OutgressPremium,
		outgressStandard:  cfg.OutgressStandard,
		automationsBeta:   moduleBeta(registry, AutomationsModuleName),
		shieldEnabled:     cfg.ShieldEnabled,
		raidGate:          newRaidCooldown(time.Minute),
		emotes:            d.Emotes,
		roster:            newChatterRoster(),
		nuke:              d.Nuke,
		special:           d.Special,
		autoRefundChannel: cfg.AutoRefundChannel,
		checkinChannelID:  cfg.CheckinChannelID,
		chatLineCounter:   d.ChatLines,
		automations:       withAutomationDefaults(d.Automations),
		analytics:         d.Analytics,
		queueWaiters:      newQueueWaiters(),
		queueTiming:       defaultQueueTiming,
		speech:            d.Speech(),
	}
	p.localeLookup = p.readLocale
	p.completionNeeded = needsCompletion(d, cfg)
	if cfg.CountUses && d.Pub != nil {
		p.uses = newUseReporter(d.Pub, d.Log)
	}
	if d.Nuke != nil {
		d.Nuke.setShield(p.shieldDecision)
	}
	if d.Stats != nil {
		p.stats = newBotStats(d.Stats)
	}
	p.durable = newDurableRuns(p, p.automations)
	p.startCountdownWorker()
	return p
}

func (p *Pipeline) Close() {
	defer p.dedup.Finish(context.Background())
	if p.countdownCancel != nil {
		p.countdownCancel()
		<-p.countdownDone
	}
	p.durable.halt()
	p.queueWaiters.close()
	p.durable.handOff()
	p.closeObservers()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	p.Finish(ctx)
	if p.uses != nil {
		p.uses.Close()
	}
	if p.stats != nil {
		p.stats.Close()
	}
}

const chatType = "channel.chat.message"

func (p *Pipeline) Process(msg *bus.Message) (err error) {
	start := time.Now()
	defer func() { stageTotal.Observe(time.Since(start), err != nil) }()
	ctx, cancel := messageContext(msg)
	defer cancel()
	ctx = withTrace(ctx)

	env := GetEnvelope()
	defer PutEnvelope(env)
	if err := decodeEnvelope(ctx, msg.Payload, env); err != nil {
		traceResult(ctx, "invalid")
		return bus.Poison(err)
	}
	switch env.Type {
	case "channel.cheer", "channel.subscription.message":
		ctx = bus.WithOriginTrace(ctx, msg.Metadata)
	}
	if !p.completionNeeded {
		return p.processAcknowledged(ctx, env)
	}
	ctx, work, completion := p.startCompletion(ctx, msg)
	defer p.completions.deliveries.FinishOnReturn(work, completion, &err)
	defer finishDeliveryExecution(ctx, work)
	return p.processAcknowledged(ctx, env)
}

func finishDeliveryExecution(ctx context.Context, work *idempotency.Work) {
	if work.Deferred() {
		bus.HoldDelivery(ctx)
	}
	bus.EndDeliveryExecution(ctx)
}

func (p *Pipeline) processAcknowledged(ctx context.Context, env *lane.Envelope) error {
	err := p.processEnvelope(ctx, env)
	p.recordAcknowledged(ctx, env, err)
	if err != nil && p.failureText != nil {
		p.captureFailure(ctx, env, err)
	}
	return err
}

func (p *Pipeline) captureFailure(ctx context.Context, env *lane.Envelope, err error) {
	if env.Type != chatType || env.Text == "" {
		return
	}
	if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
		return
	}
	if ctx.Err() == nil && bus.DeliveryTerminal(ctx) {
		p.failureText(env.Text)
	}
}

func (p *Pipeline) processEnvelope(ctx context.Context, env *lane.Envelope) error {
	broadcasterID, ok := env.BroadcasterID()
	p.countDecoded(ctx, env, broadcasterID)
	traceEnvelope(ctx, env)
	if !p.eligible(env) {
		traceResult(ctx, "filtered")
		return nil
	}

	if !ok {
		traceResult(ctx, "invalid")
		return nil
	}
	return p.processByOrigin(ctx, env, broadcasterID)
}

func (p *Pipeline) countDecoded(ctx context.Context, env *lane.Envelope, broadcasterID uint64) {
	p.countDecodedMetrics(ctx, decodedMetricsFor(env, broadcasterID))
}

type decodedMetrics struct {
	target  uint64
	change  delta
	trialID string
	trial   int64
}

func decodedMetricsFor(env *lane.Envelope, broadcasterID uint64) decodedMetrics {
	m := decodedMetrics{target: broadcasterID, change: decodedDelta(env)}
	if env.Origin == "trial" {
		m.target, m.trialID, m.trial = 0, env.BroadcasterUserID, env.MessageCount()
	}
	return m
}

func (p *Pipeline) countDecodedMetrics(ctx context.Context, m decodedMetrics) {
	if p.stats != nil {
		p.stats.record(ctx, func() { p.stats.count(m.target, m.change) })
	}
	if m.trial > 0 {
		p.addTrial(ctx, m.trialID, "decoded", m.trial)
	}
}

func decodedDelta(env *lane.Envelope) delta {
	n := counterDelta(env.MessageCount())
	if env.Type == chatType {
		return chatDelta(n)
	}
	return eventDelta(n)
}

func (p *Pipeline) processByOrigin(ctx context.Context, env *lane.Envelope, broadcasterID uint64) error {
	if env.Origin == "trial" {
		return p.processTrial(ctx, env, broadcasterID)
	}
	sample := startStage(ctx, stageAdmission)
	admission, allowed, err := p.runtimeAdmission(ctx, broadcasterID)
	endStageForError(sample, err, "error")
	if err != nil || !allowed {
		return err
	}

	p.roster.ObserveEnvelope(broadcasterID, env)

	if p.nuke != nil {
		p.nuke.recordChat(broadcasterID, env)
	}

	mctx := p.leaseContext(env, broadcasterID)
	defer PutContext(mctx)
	mctx.AccountCreatedAt = admission.AccountCreatedAt
	intent := p.registry.commandIntent(mctx)
	views, err := p.loadMessageProjections(ctx, mctx, &intent)
	p.feedChatGate(ctx, mctx, intent.plan)
	if err != nil {
		traceResult(ctx, "error")
		return err
	}

	emission := emissionPool.Get().(*emitState)
	defer putEmission(emission)
	emission.admission = admission
	emission.intent = intent
	emission.subject = p.laneSubject(mctx.Regress)
	emission.env = env
	emission.locale = mctx.Locale
	emission.mctx = mctx
	started := time.Now()
	p.runTracedStages(ctx, mctx, views, emission)
	p.flushLegacyOutput(ctx, emission)
	p.recordActivity(ctx, mctx, emission, started)

	p.recordProcessedEffect(ctx, mctx, admission.AccountCreatedAt, emission.accepted)

	p.notifyObservers(ctx, emission, started)

	tracePipelineResult(ctx, emission.err)
	return emission.err
}

func (p *Pipeline) feedChatGate(ctx context.Context, mctx *module.Context, plan *chatPlan) {
	if p.chatLineCounter == nil || mctx.Env.Type != chatType {
		return
	}
	var cfg timerChatConfig
	if plan != nil {
		cfg = plan.timers
	}
	if !cfg.valid || cfg.flags.active() {
		ctx, work := idempotency.NewWork(ctx)
		p.chatLineCounter.countChatLine(ctx, mctx.BroadcasterID, cfg)
		work.Seal(nil)
	}
}

func decodeEnvelope(ctx context.Context, payload []byte, env *lane.Envelope) error {
	segment := startStage(ctx, stageDecode)
	err := codec.FastUnmarshal(payload, env)
	endStageForError(segment, err, "invalid")
	return err
}

func (p *Pipeline) runTracedStages(ctx context.Context, mctx *module.Context, views map[string]projection.ModuleView, emission *emitState) {
	segment := startStage(ctx, stageEngine)
	emit := p.newEmit(ctx, mctx.Env.BroadcasterUserID, emission)
	decision := p.runStages(ctx, emission, views, emit)
	if emission.err == nil {
		emission.err = mctx.Failure
	}
	endStageForError(segment, emission.err, "error")
	traceDecision(ctx, decision, emission.accepted)
}

func decisionOf(mctx *module.Context) string {
	switch {
	case mctx.Command != "":
		return "command"
	case mctx.Emitted > 0:
		return "handled"
	default:
		return "ignored"
	}
}

func (p *Pipeline) flushLegacyOutput(ctx context.Context, emission *emitState) {
	defer emission.finishLegacy()
	if emission.err != nil || !emission.needsFlush {
		return
	}
	segment := startStage(ctx, stageOutputFlush)
	emission.err = flushWithin(ctx, p.pub)
	endStageForError(segment, emission.err, "error")
}

func endStageForError(segment stageSample, err error, failure string) {
	if err != nil {
		endStage(segment, failure)
		return
	}
	endStage(segment, "ok")
}

func tracePipelineResult(ctx context.Context, err error) {
	if err != nil {
		traceResult(ctx, "error")
		return
	}
	traceResult(ctx, "ok")
}

func (p *Pipeline) eligible(env *lane.Envelope) bool {
	isChat := env.Type == chatType
	if p.isOwnChat(env, isChat) {
		return false
	}
	return isChat || p.registry.byEvent[env.Type] != nil
}

func (p *Pipeline) leaseContext(env *lane.Envelope, broadcasterID uint64) *module.Context {
	mctx := GetContext()
	mctx.Env = *env
	mctx.Regress = module.RegressFromLane(env.Lane)
	mctx.BroadcasterID = broadcasterID
	mctx.Log = p.log
	mctx.LocaleLookup = p.localeLookup
	return mctx
}

func (p *Pipeline) runStages(ctx context.Context, emission *emitState, views map[string]projection.ModuleView, emit module.Emit) string {
	mctx := emission.mctx
	if mctx.Env.Origin != "trial" && p.refundSpecialRedemption(mctx, emit) {
		return "refunded"
	}
	if emission.err != nil {
		return decisionOf(mctx)
	}
	if p.dispatchChat(ctx, mctx, emission.intent, emit) {
		return "checkin_sync"
	}
	if emission.err == nil {
		p.runHandlers(ctx, views, emission, emit)
	}
	if emission.err != nil || !emission.scanAutomations(views) {
		return decisionOf(mctx)
	}
	stage := startStage(ctx, stageAutomations)
	mctx.EffectScope, mctx.EffectOrdinal, mctx.EffectContext = "automation", 0, ctx
	p.runAutomationStage(ctx, mctx, emit)
	endStageForError(stage, mctx.Failure, "error")
	return decisionOf(mctx)
}

func (p *Pipeline) dispatchChat(ctx context.Context, mctx *module.Context, intent commandIntent, emit module.Emit) bool {
	if mctx.Env.Type != chatType || len(mctx.Env.Senders) != 0 {
		return false
	}
	if p.syncCheckin(ctx, mctx, intent.plan.views) {
		return true
	}
	if intent.name == "" {
		return false
	}
	stage := startStage(ctx, stageDispatch)
	p.dispatch(ctx, mctx, intent, emit)
	endStageForError(stage, mctx.Failure, "error")
	return false
}

func (p *Pipeline) isOwnChat(env *lane.Envelope, isChat bool) bool {
	return p.botID != "" && isChat && env.ChatterUserID == p.botID
}

func (p *Pipeline) moduleViews(ctx context.Context, eventType string, broadcasterID uint64) (map[string]projection.ModuleView, error) {
	if !p.registry.NeedsModuleViews(eventType) {
		return nil, nil
	}
	// The projection cache's shared map: stages must never write or recycle it.
	return p.proj.Modules(ctx, broadcasterID)
}
