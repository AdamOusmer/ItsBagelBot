// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package worker

import (
	"context"

	"time"

	catalog "ItsBagelBot/internal/domain/analytics"
	"ItsBagelBot/internal/domain/outgress"
	"ItsBagelBot/internal/domain/trial"
	"ItsBagelBot/pkg/bus"
	"ItsBagelBot/pkg/codec"
	"ItsBagelBot/pkg/monitor"

	"github.com/newrelic/go-agent/v3/newrelic"

	"go.uber.org/zap"
)

func (w *Worker) Process(msg *bus.Message) (result error) {
	ctx := msg.Context()
	processStarted := time.Now()
	defer func() { recordStageDuration(ctx, stageTotal, processStarted, result != nil) }()

	var payload outgress.Message
	if !w.decodePayload(ctx, msg.Payload, &payload) {
		return nil
	}
	w.setEventTime(&payload, msg)
	w.annotateTxn(ctx, &payload)
	err := w.processDecoded(ctx, &payload, msg.UUID)
	if err != nil && msg.FinalDelivery() {
		w.recordExhaustedRewards(ctx, &payload)
		w.analytics.Count(catalog.OutgressDropped, sendKind(&payload), "exhausted")
	}
	return err
}

func sendKind(payload *outgress.Message) string {
	if payload.Type == outgress.TypeChat {
		return "chat"
	}
	return "helix"
}

func (w *Worker) setEventTime(payload *outgress.Message, msg *bus.Message) {
	if w.lane == LaneSystem || payload.EventAt != 0 {
		return
	}
	if !msg.StoredAt().IsZero() {
		payload.EventAt = msg.StoredAt().UnixMilli()
	}
}

func (w *Worker) processDecoded(ctx context.Context, payload *outgress.Message, uuid string) error {
	if w.dropStale(ctx, payload) {
		return nil
	}
	if allowed, err := w.admit(ctx, payload); err != nil || !allowed {
		return err
	}

	if err := w.checkPaused(ctx); err != nil {
		return err
	}
	if payload.Type == outgress.TypeBatch {
		return w.processBatchMessage(ctx, payload, uuid)
	}
	if w.dropStale(ctx, payload) {
		return nil
	}
	ctx, cancel := w.actionContext(ctx, payload)
	defer cancel()
	return w.runAdmitted(ctx, payload)
}

func (w *Worker) processPayload(ctx context.Context, payload *outgress.Message) error {
	if w.dropStale(ctx, payload) {
		return nil
	}
	ctx, cancel := w.actionContext(ctx, payload)
	defer cancel()
	if allowed, err := w.admit(ctx, payload); err != nil || !allowed {
		return err
	}
	return w.runAdmitted(ctx, payload)
}

func (w *Worker) runAdmitted(ctx context.Context, payload *outgress.Message) error {
	act, ok := w.actions.Lookup(payload.Type)
	if !ok {
		w.log.Error("dropping message with unknown type", zap.String("type", payload.Type))
		return nil
	}
	if !act.FillRoute(payload) {
		w.log.Error("dropping message with invalid request",
			zap.String("type", payload.Type),
			zap.String("endpoint", payload.Endpoint),
			zap.String("method", payload.Method))
		return nil
	}
	ctx = context.WithValue(ctx, admissionFenceKey{}, admissionFence{payload.AccountCreatedAt, payload.AdmissionGeneration})
	return act.Run(ctx, payload)
}

// Origin tag only: a trial-membership lookup here would stall every send on a Valkey error.
func (w *Worker) rejectTrialOutput(ctx context.Context, payload *outgress.Message) bool {
	if payload.Origin != trial.Origin {
		return false
	}
	w.logTrialBlocked(payload)
	markDropped(ctx, "trial")
	return true
}

func (w *Worker) admit(ctx context.Context, payload *outgress.Message) (bool, error) {
	allowed, err := w.admitPayload(ctx, payload)
	if err != nil {
		return false, err
	}
	if !allowed {
		markDropped(ctx, "admission")
		return false, nil
	}
	return !w.rejectTrialOutput(ctx, payload), nil
}

const droppedAttribute = "outgress.dropped"

func markDropped(ctx context.Context, reason string) {
	if txn := newrelic.FromContext(ctx); txn != nil {
		txn.AddAttribute(droppedAttribute, reason)
	}
}

func (w *Worker) logTrialBlocked(payload *outgress.Message) {
	var batch outgress.Batch
	if payload.Type == outgress.TypeBatch && decodeBatch(payload.Payload, &batch) == nil {
		for i := range batch.Items {
			w.logTrialBlocked(&batch.Items[i])
		}
		return
	}
	w.blocked.Record(payload)
}

// A reply carries the fence of the job it answers: without one, a channel that ever reconnected gets no reply.
func (w *Worker) sendBotLine(ctx context.Context, broadcasterID, text string) error {
	fence := jobFence(ctx)
	sc, ok := outgress.CutSlash(text)
	if !ok {
		return w.sendBotChat(ctx, broadcasterID, text, fence)
	}
	msg, err := slashMessage(broadcasterID, sc)
	if err != nil || msg == nil {
		return err
	}
	msg.AccountCreatedAt, msg.AdmissionGeneration = fence.incarnation, fence.generation
	return w.processPayload(ctx, msg)
}

func jobFence(ctx context.Context) admissionFence {
	fence, _ := ctx.Value(admissionFenceKey{}).(admissionFence)
	return fence
}

func slashMessage(broadcasterID string, sc outgress.SlashCommand) (*outgress.Message, error) {
	if sc.Type == outgress.TypeShoutout {
		return shoutoutMessage(broadcasterID, sc), nil
	}
	return textActionMessage(broadcasterID, sc)
}

func shoutoutMessage(broadcasterID string, sc outgress.SlashCommand) *outgress.Message {
	if sc.To == "" {
		return nil
	}
	return &outgress.Message{
		Type:          outgress.TypeShoutout,
		BroadcasterID: broadcasterID,
		To:            sc.To,
		Payload:       []byte("{}"),
	}
}

func textActionMessage(broadcasterID string, sc outgress.SlashCommand) (*outgress.Message, error) {
	if sc.Text == "" {
		return nil, nil
	}
	body, err := textActionBody(broadcasterID, sc)
	if err != nil {
		return nil, err
	}
	return &outgress.Message{
		Type:          sc.Type,
		BroadcasterID: broadcasterID,
		Color:         sc.Color,
		Payload:       body,
	}, nil
}

func textActionBody(broadcasterID string, sc outgress.SlashCommand) ([]byte, error) {
	if sc.Type == outgress.TypeAnnounce {
		return codec.Marshal(&struct {
			Message string `json:"message"`
		}{sc.Text})
	}
	return codec.Marshal(&struct {
		BroadcasterID string `json:"broadcaster_id"`
		Message       string `json:"message"`
	}{broadcasterID, sc.Text})
}

func (w *Worker) sendBotChat(ctx context.Context, broadcasterID, text string, fence admissionFence) error {
	body, err := codec.Marshal(&struct {
		BroadcasterID string `json:"broadcaster_id"`
		Message       string `json:"message"`
	}{broadcasterID, text})
	if err != nil {
		return err
	}
	chat := outgress.Message{
		Type:                outgress.TypeChat,
		BroadcasterID:       broadcasterID,
		Payload:             body,
		AccountCreatedAt:    fence.incarnation,
		AdmissionGeneration: fence.generation,
	}
	return w.processPayload(ctx, &chat)
}

func (w *Worker) decodePayload(ctx context.Context, data []byte, payload *outgress.Message) bool {
	decodeStarted := time.Now()
	err := decodeMessage(data, payload)
	recordStageDuration(ctx, stageDecode, decodeStarted, err != nil)
	if err != nil {
		w.log.Error("dropping malformed outgress message", zap.Error(err))
		noticeError(ctx, err)
		return false
	}
	return true
}

func (w *Worker) annotateTxn(ctx context.Context, payload *outgress.Message) {
	txn := newrelic.FromContext(ctx)
	if txn == nil {
		return
	}
	txn.AddAttribute("node.region", w.region)
	txn.AddAttribute("node.name", w.host)
	txn.AddAttribute("event.type", payload.Type)

}

func (w *Worker) checkPaused(ctx context.Context) error {
	pauseStarted := time.Now()
	paused, err := w.registry.Paused(ctx)
	recordStageDuration(ctx, stagePause, pauseStarted, err != nil || paused)
	if err != nil {
		return err
	}
	if paused {
		return ErrPaused
	}
	return nil
}

func (w *Worker) processBatchMessage(ctx context.Context, payload *outgress.Message, uuid string) error {
	var batch outgress.Batch
	if err := decodeBatch(payload.Payload, &batch); err != nil {
		monitor.TxnLogger(ctx, w.log).Error("dropping malformed outgress batch", zap.Error(err))
		noticeError(ctx, err)
		return nil
	}
	inheritBatchAdmission(&batch, payload)
	return w.processBatch(ctx, &batch, payload.BroadcasterID, uuid)
}
func inheritBatchAdmission(batch *outgress.Batch, payload *outgress.Message) {
	for i := range batch.Items {
		item := &batch.Items[i]
		if item.EventAt == 0 {
			item.EventAt = payload.EventAt
		}
		if item.AccountCreatedAt == 0 {
			item.AccountCreatedAt = payload.AccountCreatedAt
		}
		if item.AdmissionGeneration == 0 {
			item.AdmissionGeneration = payload.AdmissionGeneration
		}
	}
}

func (w *Worker) actionContext(ctx context.Context, payload *outgress.Message) (context.Context, context.CancelFunc) {
	if w.lane == LaneSystem || payload.EventAt == 0 {
		return context.WithCancel(ctx)
	}
	return context.WithDeadline(ctx, time.UnixMilli(payload.EventAt).Add(outgress.ActionMaxAge))
}

func (w *Worker) dropStale(ctx context.Context, payload *outgress.Message) bool {
	if w.lane == LaneSystem || !payload.Stale(time.Now()) {
		return false
	}
	w.log.Warn("dropping stale chat action", zap.String("type", payload.Type), zap.Int64("event_at", payload.EventAt),
		zap.Uint64("stale_drops", w.staleDrops.Add(1)))
	if txn := newrelic.FromContext(ctx); txn != nil {
		txn.AddAttribute(droppedAttribute, "stale")
		txn.Application().RecordCustomMetric("Custom/Outgress/StaleDrops", 1)
	}
	return true
}
