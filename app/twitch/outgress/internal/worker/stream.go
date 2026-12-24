// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package worker

import (
	"context"
	"strconv"
	"strings"

	"ItsBagelBot/app/twitch/outgress/internal/twitch"
	"ItsBagelBot/internal/domain/i18n"
	"ItsBagelBot/internal/domain/outgress"
	"ItsBagelBot/pkg/codec"

	"go.uber.org/zap"
)

type streamJob struct {
	kind, locale string
	quiet        bool
	tokens       map[string]string
	call         func(context.Context) error
}

type streamFailure struct {
	locale string
	err    error
	quiet  bool
}

func (w *Worker) processChannelUpdate(ctx context.Context, payload *outgress.Message) error {
	var meta outgress.ChannelUpdate
	decodeStreamMeta(payload, &meta)
	if payload.BroadcasterID == "" {
		return nil
	}

	if meta.Value == "" {
		payload.As = outgress.AsApp
	} else {
		payload.As = outgress.AsBroadcaster
	}
	if err := w.takeGeneralHelix(ctx, payload); err != nil {
		return err
	}

	if meta.Value == "" {
		return w.streamGet(ctx, payload, meta)
	}
	return w.streamSet(ctx, payload, meta)
}

func (w *Worker) streamGet(ctx context.Context, payload *outgress.Message, meta outgress.ChannelUpdate) error {
	var info twitch.ChannelInfo
	err := w.guardedCall(ctx, twitch.ParseIdentity(payload.As), payload.BroadcasterID, func(ctx context.Context) (err error) {
		info, err = w.twitch.ChannelInfo(ctx, payload.BroadcasterID)
		return err
	})
	if err != nil {
		return w.streamHelixErr(ctx, payload, streamFailure{locale: meta.Locale, err: err})
	}
	return w.sendBotLine(ctx, payload.BroadcasterID, streamGetReply(meta, info))
}

func (w *Worker) streamSet(ctx context.Context, payload *outgress.Message, meta outgress.ChannelUpdate) error {
	patch, display, ok, err := w.buildChannelPatch(ctx, payload, meta)
	if err != nil {
		return w.streamHelixErr(ctx, payload, streamFailure{locale: meta.Locale, err: err})
	}
	if !ok {
		return nil
	}

	err = w.admittedCall(ctx, payload.BroadcasterID, func(ctx context.Context) error {
		return w.twitch.ModifyChannel(ctx, payload.BroadcasterID, patch)
	})
	// Deferred past the reply: a dead grant blocks the channel, and a blocked channel drops the reply.
	defer w.noteGrantHealth(ctx, twitch.IdentityBroadcaster, payload.BroadcasterID, err)
	if err != nil {
		return w.streamHelixErr(ctx, payload, streamFailure{locale: meta.Locale, err: err})
	}
	if err := w.sendBotLine(ctx, payload.BroadcasterID, streamSetReply(meta, display)); err != nil {
		w.log.Warn("channel updated but reply chat failed",
			zap.String("broadcaster_id", payload.BroadcasterID),
			zap.String("field", string(meta.Field)),
			zap.Error(err))
	}
	return nil
}

func (w *Worker) buildChannelPatch(ctx context.Context, payload *outgress.Message, meta outgress.ChannelUpdate) (patch twitch.ChannelPatch, display string, ok bool, err error) {
	display = strings.TrimSpace(meta.Value)
	switch meta.Field {
	case outgress.FieldTitle:
		patch.Title = display
	case outgress.FieldGame:
		cat, found, err := w.resolveGame(ctx, payload, meta, display)
		if err != nil || !found {
			return patch, display, false, err
		}
		patch.GameID = cat.ID
		display = cat.Name
	case outgress.FieldTags:
		patch.Tags = splitStreamTags(meta.Value)
		display = strings.Join(patch.Tags, ", ")
	default:
		w.log.Error("dropping channel_update with unknown field",
			zap.String("field", string(meta.Field)),
			zap.String("broadcaster_id", payload.BroadcasterID))
		return patch, display, false, nil
	}
	return patch, display, true, nil
}

func (w *Worker) resolveGame(ctx context.Context, payload *outgress.Message, meta outgress.ChannelUpdate, name string) (cat twitch.Category, found bool, err error) {
	if err := w.takeAppHelix(ctx); err != nil {
		return cat, false, err
	}
	err = w.guardedCall(ctx, twitch.IdentityApp, payload.BroadcasterID, func(ctx context.Context) (err error) {
		cat, found, err = w.twitch.SearchCategory(ctx, name)
		return err
	})
	if err != nil || found {
		return cat, found, err
	}
	_ = w.sendBotLine(ctx, payload.BroadcasterID, streamExpand(meta.Locale, "stream.game.not_found", map[string]string{
		"user": meta.User,
		"game": name,
	}))
	return cat, false, nil
}

func (w *Worker) streamJobFor(payload *outgress.Message) streamJob {
	if payload.Type == outgress.TypeCommercial {
		var meta outgress.Commercial
		decodeStreamMeta(payload, &meta)
		return streamJob{
			kind: "commercial", locale: meta.Locale, quiet: meta.Quiet,
			tokens: map[string]string{"user": meta.User, "length": strconv.Itoa(meta.Length)},
			call: func(ctx context.Context) error {
				return w.twitch.StartCommercial(ctx, payload.BroadcasterID, meta.Length)
			},
		}
	}
	var meta outgress.StreamMarker
	decodeStreamMeta(payload, &meta)
	return streamJob{
		kind: "marker", locale: meta.Locale, quiet: meta.Quiet,
		tokens: map[string]string{"user": meta.User},
		call: func(ctx context.Context) error {
			return w.twitch.CreateMarker(ctx, payload.BroadcasterID, meta.Description)
		},
	}
}

func decodeStreamMeta(payload *outgress.Message, meta any) {
	if len(payload.Payload) > 0 {
		_ = codec.Unmarshal(payload.Payload, meta)
	}
}

func (w *Worker) processStreamJob(ctx context.Context, payload *outgress.Message) error {
	job := w.streamJobFor(payload)
	payload.As = outgress.AsBroadcaster
	if err := w.takeGeneralHelix(ctx, payload); err != nil {
		return err
	}
	err := w.admittedCall(ctx, payload.BroadcasterID, job.call)
	// Deferred past the reply: a dead grant blocks the channel, and a blocked channel drops the reply.
	defer w.noteGrantHealth(ctx, twitch.IdentityBroadcaster, payload.BroadcasterID, err)
	if err != nil {
		return w.streamHelixErr(ctx, payload, streamFailure{locale: job.locale, err: err, quiet: job.quiet})
	}
	if job.quiet {
		return nil
	}
	if err := w.sendBotLine(ctx, payload.BroadcasterID, streamExpand(job.locale, "stream."+job.kind+".ok", job.tokens)); err != nil {
		w.log.Warn("stream job ran but reply chat failed",
			zap.String("kind", job.kind),
			zap.String("broadcaster_id", payload.BroadcasterID), zap.Error(err))
	}
	return nil
}

func (w *Worker) streamHelixErr(ctx context.Context, payload *outgress.Message, failure streamFailure) error {
	if !streamDrop(failure.err) {
		w.log.Warn("stream-editor job failed, will retry",
			zap.String("broadcaster_id", payload.BroadcasterID),
			zap.String("type", payload.Type),
			zap.Error(failure.err))
		return failure.err
	}
	w.log.Error("dropping stream-editor job: twitch rejected it",
		zap.String("broadcaster_id", payload.BroadcasterID),
		zap.String("type", payload.Type),
		zap.Error(failure.err))
	if !failure.quiet {
		_ = w.sendBotLine(ctx, payload.BroadcasterID, streamExpand(failure.locale, "stream.unavailable", nil))
	}
	return nil
}

func streamDrop(err error) bool {
	switch twitch.Classify(err) {
	case twitch.Rejected, twitch.DeadCredential, twitch.Unauthorized:
		return true
	}
	return false
}

func streamGetReply(meta outgress.ChannelUpdate, info twitch.ChannelInfo) string {
	switch meta.Field {
	case outgress.FieldTitle:
		return streamExpand(meta.Locale, "stream.title.current", map[string]string{"title": info.Title})
	case outgress.FieldGame:
		return streamExpand(meta.Locale, "stream.game.current", map[string]string{"game": info.GameName})
	case outgress.FieldTags:
		if len(info.Tags) == 0 {
			return streamExpand(meta.Locale, "stream.tags.none", nil)
		}
		return streamExpand(meta.Locale, "stream.tags.current", map[string]string{"tags": strings.Join(info.Tags, ", ")})
	default:
		return streamExpand(meta.Locale, "stream.unavailable", nil)
	}
}

func streamSetReply(meta outgress.ChannelUpdate, value string) string {
	key := "stream." + string(meta.Field) + ".updated"
	tokens := map[string]string{"user": meta.User}
	switch meta.Field {
	case outgress.FieldTitle:
		tokens["title"] = value
	case outgress.FieldGame:
		tokens["game"] = value
	case outgress.FieldTags:
		tokens["tags"] = value
	}
	return streamExpand(meta.Locale, key, tokens)
}

func streamExpand(locale, key string, tokens map[string]string) string {
	tmpl := i18n.T(locale, key)
	if len(tokens) == 0 {
		return tmpl
	}
	parts := strings.Split(key, ".")
	namespace := "stream"
	if len(parts) > 1 {
		switch parts[1] {
		case "title", "game", "tags", "commercial", "marker":
			namespace = parts[1]
		}
	}
	return expandTokensNamespaced(namespace, tmpl, tokens)
}

func splitStreamTags(s string) []string {
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		tag := strings.TrimSpace(p)
		if tag != "" {
			out = append(out, tag)
		}
	}
	return out
}
