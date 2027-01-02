// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package engine

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"strconv"
	"strings"

	"ItsBagelBot/app/twitch/sesame/module"
	"ItsBagelBot/internal/channelruntime"
	"ItsBagelBot/internal/domain/event/lane"
	"ItsBagelBot/internal/domain/outgress"
	"ItsBagelBot/internal/moderation"
	"ItsBagelBot/pkg/bus"
	"ItsBagelBot/pkg/codec"
	"ItsBagelBot/pkg/idempotency"

	"go.uber.org/zap"
)

type emitState struct {
	emit          module.Emit
	pipeline      *Pipeline
	ctx           context.Context
	partition     string
	intent        commandIntent
	publishCtx    context.Context
	admission     channelruntime.Snapshot
	subject       string
	replayBase    string
	locale        string
	mctx          *module.Context
	env           *lane.Envelope
	baseDone      bool
	ordinal       int
	accepted      int
	needsFlush    bool
	wakeAttempted bool
	err           error
	legacy        *idempotency.Handoff
}

func (s *emitState) replayID() string {
	if !s.baseDone {
		s.replayBase = outputReplayBase(s.env)
		s.baseDone = true
	}
	if s.replayBase == "" {
		return ""
	}
	if s.mctx != nil && s.mctx.EffectScope != "" {
		s.mctx.EffectOrdinal++
		return replayOutputID(s.replayBase+":"+s.mctx.EffectScope, s.mctx.EffectOrdinal)
	}
	return replayOutputID(s.replayBase, s.ordinal)
}

func (s *emitState) countOutput() {
	s.ordinal++
}

func (s *emitState) acceptOutput(o *module.Output) {
	n := outputCount(o)
	s.accepted += n
	if s.mctx != nil {
		s.mctx.Emitted += n
	}
}

func outputCount(o *module.Output) int {
	if o.Type != outgress.TypeBatch {
		return 1
	}
	n := 0
	for i := range o.Items {
		n += outputCount(&o.Items[i])
	}
	return n
}

func (p *Pipeline) newEmit(ctx context.Context, partition string, state *emitState) module.Emit {
	state.pipeline, state.ctx, state.partition = p, ctx, partition
	if state.emit == nil {
		state.emit = state.send
	}
	return state.emit
}

func (s *emitState) send(o *module.Output) {
	if s.err != nil {
		s.fail(s.ctx, s.err)
		return
	}
	if !s.pipeline.prepareEmission(s.ctx, s, o) {
		return
	}
	s.countOutput()
	replayID := s.replayID()
	if s.publishCtx == nil {
		s.publishCtx = bus.WithPublishPartition(s.ctx, s.partition)
	}
	accepted, err := s.pipeline.publishOutput(s.publishCtx, s, replayID, o)
	if err != nil {
		s.err = err
		s.fail(s.ctx, err)
		return
	}
	if !accepted {
		return
	}
	s.acceptOutput(o)
	if replayID == "" {
		s.needsFlush = true
		s.joinLegacy(s.ctx)
	}
}

func (p *Pipeline) prepareEmission(ctx context.Context, state *emitState, o *module.Output) bool {
	if o == nil {
		return false
	}
	if o.Type == "" {
		return false
	}
	Translate(o)
	applyOutputLocale(o, state.outputLocale(ctx))
	if isEmptyAction(o) {
		return false
	}
	capEmitText(o)
	return !p.floorSuppressed(o)
}

func (s *emitState) joinLegacy(ctx context.Context) {
	if s.mctx != nil && s.mctx.EffectContext != nil {
		ctx = s.mctx.EffectContext
	}
	if !idempotency.Tracking(ctx) {
		return
	}
	if s.legacy == nil {
		s.legacy = &idempotency.Handoff{}
	}
	idempotency.Join(ctx, s.legacy)
}

func (s *emitState) finishLegacy() {
	if s.legacy != nil {
		s.legacy.Resolve(s.err)
	}
}

func (s *emitState) fail(ctx context.Context, err error) {
	idempotency.Fail(ctx, err)
	if s.mctx == nil {
		return
	}
	s.mctx.Failure = err
	if s.mctx.EffectContext != nil {
		idempotency.Fail(s.mctx.EffectContext, err)
	}
}

func applyOutputLocale(o *module.Output, locale string) {
	o.Locale = locale
	for i := range o.Items {
		applyOutputLocale(&o.Items[i], locale)
	}
}

func (p *Pipeline) laneSubject(regress module.Regress) string {
	if regress.IsPremium() {
		return p.outgressPremium
	}
	return p.outgressStandard
}

func (p *Pipeline) filterBatch(batch *module.Output) {
	kept := batch.Items[:0]
	for i := range batch.Items {
		if p.floorSuppressed(&batch.Items[i]) {
			continue
		}
		kept = append(kept, batch.Items[i])
	}
	clear(batch.Items[len(kept):])
	batch.Items = kept
}

func (p *Pipeline) floorSuppressed(o *module.Output) bool {
	if o.Type == outgress.TypeBatch {
		p.filterBatch(o)
		return len(o.Items) == 0
	}
	term, hit := moderation.CheckFloor(publicText(o))
	if hit {
		p.log.Warn("suppressed outgoing message carrying floor content",
			zap.String("term", term),
			zap.String("broadcaster_id", o.BroadcasterID))
	}
	return hit
}

var droppedMarks = strings.NewReplacer("}", "", "|", "")

func publicText(o *module.Output) string {
	switch o.Type {
	case outgress.TypeChat, outgress.TypeAnnounce, outgress.TypePin, outgress.TypeChannelUpdate:
		return o.Text
	case outgress.TypeClip:
		return o.To + " " + o.Template + " " + o.Text + " " + droppedMarks.Replace(o.Text)
	default:
		return actionText(o.Action)
	}
}

func actionText(action any) string {
	switch a := action.(type) {
	case outgress.Whisper:
		return a.Message
	case outgress.PollCreate:
		return a.Title + " " + strings.Join(a.Choices, " ")
	case outgress.PredictionCreate:
		return a.Title + " " + strings.Join(a.Outcomes, " ")
	default:
		return ""
	}
}

func (p *Pipeline) publishOutput(ctx context.Context, state *emitState, replayID string, o *module.Output) (bool, error) {
	allowed, err := p.wakeForOutput(ctx, state)
	if err != nil || !allowed {
		return false, err
	}
	body, err := p.encodeOutput(ctx, state, o)
	if err != nil {
		return false, err
	}
	err = publishWithin(ctx, p.pub, bus.Publication{Subject: state.subject, ID: replayID, Payload: body})
	return err == nil, err
}

func (p *Pipeline) encodeOutput(ctx context.Context, state *emitState, o *module.Output) ([]byte, error) {
	encodeSegment := startStage(ctx, stageOutputEncode)
	output, err := buildOutgressMessage(o)
	if err != nil {
		endStage(encodeSegment, "error")
		return nil, err
	}
	if state.env != nil && state.env.Trial() {
		p.addTrial(ctx, state.env.BroadcasterUserID, "blocked", int64(markTrialOutput(&output, state.env.TrialGeneration)))
	}
	if state.admission.Registered {
		output.AccountCreatedAt = state.admission.AccountCreatedAt
		output.AdmissionGeneration = state.admission.State.AdmissionGeneration
	}
	output.EventAt = outputEventTime(state.env)
	body, err := codec.Marshal(&output)
	if err != nil {
		endStage(encodeSegment, "error")
		return nil, err
	}
	endStage(encodeSegment, "ok")
	return body, nil
}

func outputEventTime(env *lane.Envelope) int64 {
	if env == nil {
		return 0
	}
	return env.EventVersion()
}

func outputReplayBase(env *lane.Envelope) string {
	if env == nil || env.EventID == "" {
		return ""
	}
	sum := sha256.Sum256([]byte(env.BroadcasterUserID + "\x00" + env.EventID))
	return "sesame:" + hex.EncodeToString(sum[:16])
}

func replayOutputID(base string, ordinal int) string {
	if base == "" {
		return ""
	}
	return base + ":" + strconv.Itoa(ordinal)
}
