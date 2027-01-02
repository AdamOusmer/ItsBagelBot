// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package worker

import (
	"context"
	"net/url"
	"time"

	"ItsBagelBot/internal/activity"
	"ItsBagelBot/internal/domain/i18n"
	"ItsBagelBot/internal/domain/outgress"
	"ItsBagelBot/internal/domain/validate"

	"go.uber.org/zap"
)

type modAction struct {
	name        string
	activityKey string
}

var (
	banAction    = modAction{"ban/timeout", "activity.automod.ban_timeout"}
	shieldAction = modAction{"shield_mode", ""}
	warnAction   = modAction{"warn", ""}
)

func (w *Worker) applyRoute(payload *outgress.Message, messageType, moderatorID string) {
	act, _ := w.actions.Lookup(messageType)
	payload.As, payload.Method = act.As, act.Method
	payload.Endpoint = modEndpoint(act.Endpoint, payload.BroadcasterID, moderatorID)
}

func (w *Worker) processModAction(ctx context.Context, payload *outgress.Message, action modAction) error {
	mod, ok := w.botIdentity(action.name, payload)
	if !ok {
		return nil
	}

	if err := w.takeGeneralHelix(ctx, payload); err != nil {
		return err
	}

	w.applyRoute(payload, payload.Type, mod)

	return w.executeModAction(ctx, payload, action.activityKey)
}

func (w *Worker) executeModAction(ctx context.Context, payload *outgress.Message, activityKey string) error {
	outcome, err := w.executeHelix(ctx, payload)
	if outcome == helixSucceeded && activityKey != "" {
		activity.Emit(ctx, payload.BroadcasterID, activity.Row{
			Kind: activity.KindEvent,
			Text: i18n.T(payload.Locale, activityKey),
			At:   time.Now(),
		})
	}
	return err
}

func (w *Worker) processBan(ctx context.Context, payload *outgress.Message) error {
	return w.processModAction(ctx, payload, banAction)
}

func (w *Worker) processShieldMode(ctx context.Context, payload *outgress.Message) error {
	return w.processModAction(ctx, payload, shieldAction)
}

func (w *Worker) processWarn(ctx context.Context, payload *outgress.Message) error {
	return w.processModAction(ctx, payload, warnAction)
}

func modEndpoint(path, broadcasterID, moderatorID string) string {
	return path + "?broadcaster_id=" + url.QueryEscape(broadcasterID) +
		"&moderator_id=" + url.QueryEscape(moderatorID)
}

func (w *Worker) processAnnounce(ctx context.Context, payload *outgress.Message) error {
	mod, ok := w.botIdentity("announce", payload)
	if !ok {
		return nil
	}

	act, _ := w.actions.Lookup(outgress.TypeAnnounce)
	payload.As = act.As
	if err := w.takeGeneralHelix(ctx, payload); err != nil {
		return err
	}

	color := payload.Color
	if color == "" {
		color = "primary"
	}

	w.applyRoute(payload, outgress.TypeAnnounce, mod)
	payload.Payload = withField(payload.Payload, "color", color)

	return w.execute(ctx, payload)
}

type modDeleteAction struct {
	queryKey    string
	missingID   string
	activityKey string
}

func (w *Worker) processDelete(ctx context.Context, payload *outgress.Message) error {
	return w.processModDelete(ctx, payload, payload.MsgID, modDeleteAction{
		queryKey:    "message_id",
		missingID:   "dropping delete: no message id",
		activityKey: "activity.automod.deleted",
	})
}

func (w *Worker) processUnban(ctx context.Context, payload *outgress.Message) error {
	return w.processModDelete(ctx, payload, payload.TargetUserID, modDeleteAction{
		queryKey:  "user_id",
		missingID: "dropping unban: no target user id",
	})
}

func (w *Worker) processModDelete(ctx context.Context, payload *outgress.Message, id string, action modDeleteAction) error {
	mod, ok := w.botIdentity(payload.Type, payload)
	if !ok {
		return nil
	}
	if id == "" {
		w.log.Error(action.missingID, zap.String("broadcaster_id", payload.BroadcasterID))
		return nil
	}

	if err := w.takeGeneralHelix(ctx, payload); err != nil {
		return err
	}

	w.applyRoute(payload, payload.Type, mod)
	payload.Endpoint += "&" + action.queryKey + "=" + url.QueryEscape(id)
	payload.Payload = nil

	return w.executeModAction(ctx, payload, action.activityKey)
}

func (w *Worker) processShoutout(ctx context.Context, payload *outgress.Message) error {
	payload.To = validate.NormalizeLogin(payload.To)
	if payload.To == "" {
		w.log.Error("dropping shoutout: no target login",
			zap.String("broadcaster_id", payload.BroadcasterID))
		return nil
	}

	mod, ok := w.botIdentity("shoutout", payload)
	if !ok {
		return nil
	}

	toID, err := w.resolveShoutoutTarget(ctx, payload)
	if err != nil || toID == "" {
		return err
	}

	act, _ := w.actions.Lookup(outgress.TypeShoutout)
	payload.As = act.As
	if err := w.takeGeneralHelix(ctx, payload); err != nil {
		return err
	}

	payload.Method = act.Method
	payload.Endpoint = act.Endpoint + "?" + shoutoutQuery(payload.BroadcasterID, toID, mod)
	payload.Payload = nil

	return w.execute(ctx, payload)
}

func (w *Worker) resolveShoutoutTarget(ctx context.Context, payload *outgress.Message) (string, error) {
	toID, err := w.userIDs.GetOrLoad(ctx, "login:"+payload.To,
		func(ctx context.Context) (string, error) {
			return w.resolveTypedLogin(ctx, payload, payload.To)
		})
	if err != nil {
		w.log.Warn("shoutout target resolve failed, will retry",
			zap.String("broadcaster_id", payload.BroadcasterID),
			zap.String("recipient", payload.To), zap.Error(err))
		return "", err
	}
	if toID == "" {
		w.log.Warn("dropping shoutout: no such target user",
			zap.String("broadcaster_id", payload.BroadcasterID),
			zap.String("recipient", payload.To))
	}
	return toID, nil
}

func shoutoutQuery(fromBroadcasterID, toID, moderatorID string) string {
	return "from_broadcaster_id=" + url.QueryEscape(fromBroadcasterID) +
		"&to_broadcaster_id=" + url.QueryEscape(toID) +
		"&moderator_id=" + url.QueryEscape(moderatorID)
}
