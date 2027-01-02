// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package worker

import (
	"context"
	"slices"
	"strconv"
	"strings"

	"ItsBagelBot/app/twitch/outgress/internal/twitch"
	"ItsBagelBot/internal/domain/outgress"
	"ItsBagelBot/internal/utils"

	"go.uber.org/zap"
)

const (
	pollStatusActive       = "ACTIVE"
	predictionStatusActive = "ACTIVE"
	predictionStatusLocked = "LOCKED"
)

type createLimits struct {
	titleRunes, itemRunes       int
	minItems, maxItems          int
	minSeconds, maxSeconds, def int
}

var (
	pollLimits       = createLimits{outgress.MaxPollTitleRunes, outgress.MaxChoiceRunes, 2, 5, 15, 1800, 60}
	predictionLimits = createLimits{outgress.MaxPredictionTitleRunes, outgress.MaxChoiceRunes, 2, 10, 1, 1800, 120}
)

var predictionEndFrom = map[string][]string{
	outgress.PredictionLocked:   {predictionStatusActive},
	outgress.PredictionResolved: {predictionStatusActive, predictionStatusLocked},
	outgress.PredictionCanceled: {predictionStatusActive, predictionStatusLocked},
}

func clipRunes(s string, limit int) string {
	return strings.TrimSpace(utils.TruncateRunes(strings.TrimSpace(s), limit))
}

func (l createLimits) items(raw []string) []string {
	out := make([]string, 0, len(raw))
	for _, item := range raw {
		if item = clipRunes(item, l.itemRunes); item != "" && len(out) < l.maxItems {
			out = append(out, item)
		}
	}
	return out
}

func (l createLimits) seconds(requested int) int {
	if requested == 0 {
		return l.def
	}
	return min(max(requested, l.minSeconds), l.maxSeconds)
}

func (w *Worker) dropTyped(payload *outgress.Message, reason string) {
	w.log.Warn("dropping twitch action: "+reason,
		zap.String("type", payload.Type), zap.String("broadcaster_id", payload.BroadcasterID))
}

func (w *Worker) skipTyped(payload *outgress.Message, reason string) {
	w.log.Info("twitch action skipped: "+reason,
		zap.String("type", payload.Type), zap.String("broadcaster_id", payload.BroadcasterID))
}

type createFunc func(context.Context, twitch.ContestCreation) error
type createJob struct {
	limits  createLimits
	options twitch.CreateOptions
	create  createFunc
}

type contestCreation[T any] struct {
	limits  createLimits
	options func(T) twitch.CreateOptions
	create  createFunc
}

func createContest[T any](w *Worker, ctx context.Context, payload *outgress.Message, creation contestCreation[T]) error {
	var in T
	if !w.decodeTyped(payload, &in) {
		return nil
	}
	return w.runCreate(ctx, payload, createJob{creation.limits, creation.options(in), creation.create})
}

func pollOptions(in outgress.PollCreate) twitch.CreateOptions {
	return twitch.CreateOptions{
		Title: in.Title, Items: in.Choices, Seconds: in.Duration, ChannelPointsPerVote: in.ChannelPointsPerVote,
	}
}

func predictionOptions(in outgress.PredictionCreate) twitch.CreateOptions {
	return twitch.CreateOptions{Title: in.Title, Items: in.Outcomes, Seconds: in.Window}
}

func (w *Worker) processPollCreate(ctx context.Context, payload *outgress.Message) error {
	return createContest(w, ctx, payload, contestCreation[outgress.PollCreate]{pollLimits, pollOptions, w.twitch.CreatePoll})
}

func (w *Worker) runCreate(ctx context.Context, payload *outgress.Message, job createJob) error {
	limits, options := job.limits, job.options
	title, items := clipRunes(options.Title, limits.titleRunes), limits.items(options.Items)
	if title == "" || len(items) < limits.minItems {
		w.dropTyped(payload, "needs a title and at least two options")
		return nil
	}
	options.Title, options.Items, options.Seconds = title, items, limits.seconds(options.Seconds)
	return w.runTyped(ctx, payload, typedJob{as: outgress.AsBroadcaster, call: func(ctx context.Context) error {
		return job.create(ctx, twitch.ContestCreation{Channel: twitch.ContestChannel{BroadcasterID: payload.BroadcasterID}, Options: options})
	}})
}

func pollEndStatus(raw string) (string, bool) {
	status := strings.ToUpper(strings.TrimSpace(raw))
	if status == "" {
		status = outgress.PollTerminated
	}
	return status, status == outgress.PollTerminated || status == outgress.PollArchived
}

type contestEnding[T any] struct {
	normalize func(T) (T, bool)
	resolve   func(context.Context, *outgress.Message, T) error
	rejection string
}

func endContest[T any](w *Worker, ctx context.Context, payload *outgress.Message, ending contestEnding[T]) error {
	var in T
	if !w.decodeTyped(payload, &in) {
		return nil
	}
	in, valid := ending.normalize(in)
	if !valid {
		w.dropTyped(payload, ending.rejection)
		return nil
	}
	return w.runTyped(ctx, payload, typedJob{as: outgress.AsBroadcaster, call: func(ctx context.Context) error {
		return ending.resolve(ctx, payload, in)
	}})
}

func normalizePollEnd(in outgress.PollEnd) (outgress.PollEnd, bool) {
	status, valid := pollEndStatus(in.Status)
	in.Status = status
	return in, valid
}

func (w *Worker) processPollEnd(ctx context.Context, payload *outgress.Message) error {
	return endContest(w, ctx, payload, contestEnding[outgress.PollEnd]{normalizePollEnd, w.endLatestPoll, "unsupported poll end status"})
}

func (w *Worker) endLatestPoll(ctx context.Context, payload *outgress.Message, in outgress.PollEnd) error {
	poll, found, err := w.twitch.LatestPoll(ctx, twitch.ContestChannel{BroadcasterID: payload.BroadcasterID})
	if err != nil {
		return err
	}
	if !found || poll.Status != pollStatusActive {
		w.skipTyped(payload, "no active poll")
		return nil
	}
	if err := w.takeGeneralHelix(ctx, payload); err != nil {
		return err
	}
	return w.twitch.EndPoll(ctx, twitch.PollUpdate{Channel: twitch.ContestChannel{BroadcasterID: payload.BroadcasterID}, Resolution: twitch.PollResolution{ID: poll.ID, Status: in.Status}})
}

func (w *Worker) processPredictionCreate(ctx context.Context, payload *outgress.Message) error {
	return createContest(w, ctx, payload, contestCreation[outgress.PredictionCreate]{predictionLimits, predictionOptions, w.twitch.CreatePrediction})
}

func winningOutcomeID(p twitch.Prediction, in outgress.PredictionEnd) (string, bool) {
	if in.Status != outgress.PredictionResolved {
		return "", true
	}
	winner := in.Winner
	if outcome := strings.TrimSpace(in.Outcome); outcome != "" {
		winner = outcomePosition(p.Outcomes, outcome)
	}
	if !validOutcomePosition(winner, len(p.Outcomes)) {
		return "", false
	}
	return p.Outcomes[winner-1].ID, true
}

func outcomePosition(outcomes []twitch.PredictionOutcome, name string) int {
	titled := slices.IndexFunc(outcomes, func(outcome twitch.PredictionOutcome) bool {
		return strings.EqualFold(strings.TrimSpace(outcome.Title), name)
	})
	if titled >= 0 {
		return titled + 1
	}
	position, _ := strconv.Atoi(name)
	return position
}

func validOutcomePosition(position, count int) bool { return position >= 1 && position <= count }

func normalizePredictionEnd(in outgress.PredictionEnd) (outgress.PredictionEnd, bool) {
	in.Status = strings.ToUpper(strings.TrimSpace(in.Status))
	_, supported := predictionEndFrom[in.Status]
	return in, supported
}

func (w *Worker) processPredictionEnd(ctx context.Context, payload *outgress.Message) error {
	return endContest(w, ctx, payload, contestEnding[outgress.PredictionEnd]{normalizePredictionEnd, w.endLatestPrediction, "unsupported prediction end status"})
}

func (w *Worker) endLatestPrediction(ctx context.Context, payload *outgress.Message, in outgress.PredictionEnd) error {
	prediction, found, err := w.twitch.LatestPrediction(ctx, twitch.ContestChannel{BroadcasterID: payload.BroadcasterID})
	if err != nil {
		return err
	}
	if !found || !slices.Contains(predictionEndFrom[in.Status], prediction.Status) {
		w.skipTyped(payload, "no eligible prediction")
		return nil
	}
	return w.resolvePrediction(ctx, payload, prediction, in)
}

func (w *Worker) resolvePrediction(ctx context.Context, payload *outgress.Message, prediction twitch.Prediction, in outgress.PredictionEnd) error {
	winnerID, ok := winningOutcomeID(prediction, in)
	if !ok {
		w.skipTyped(payload, "winner outcome out of range")
		return nil
	}
	if err := w.takeGeneralHelix(ctx, payload); err != nil {
		return err
	}
	return w.twitch.EndPrediction(ctx, twitch.PredictionUpdate{Channel: twitch.ContestChannel{BroadcasterID: payload.BroadcasterID}, Resolution: twitch.PredictionResolution{ID: prediction.ID, Status: in.Status, WinningOutcomeID: winnerID}})
}
