// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package engine

import (
	"context"
	"strconv"

	"ItsBagelBot/app/twitch/sesame/module"
	"ItsBagelBot/internal/channelruntime"
	"ItsBagelBot/internal/domain/outgress"
	"ItsBagelBot/internal/moderation"
	"ItsBagelBot/internal/projection"
	"ItsBagelBot/pkg/bus"
	"ItsBagelBot/pkg/codec"
	"ItsBagelBot/pkg/tmpl"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type AnnouncementConfig struct {
	Runtime                 channelruntime.Reader
	OutgressPremiumSubject  string
	OutgressStandardSubject string
	Pub                     bus.Publisher
	Proj                    projection.Reader
}

type banData struct {
	UserID   string `json:"user_id"`
	Duration int    `json:"duration,omitempty"`
	Reason   string `json:"reason,omitempty"`
}

func buildOutgress(ctx context.Context, runtime channelruntime.Reader, o *module.Output) ([]byte, error) {
	msg, err := buildOutgressMessage(o)
	if err != nil {
		return nil, err
	}
	if runtime != nil {
		id, err := strconv.ParseUint(o.BroadcasterID, 10, 64)
		if err != nil {
			return nil, err
		}
		admission, err := runtime.Get(ctx, id)
		if err != nil {
			return nil, err
		}
		msg.AccountCreatedAt = admission.AccountCreatedAt
		msg.AdmissionGeneration = admission.State.AdmissionGeneration
	}
	return codec.Marshal(&msg)
}

func buildOutgressMessage(o *module.Output) (outgress.Message, error) {
	if o.Type == outgress.TypeBatch {
		items := make([]outgress.Message, 0, len(o.Items))
		for i := range o.Items {
			item, err := buildOutgressMessage(&o.Items[i])
			if err != nil {
				return outgress.Message{}, err
			}
			items = append(items, item)
		}
		return payloadMessage(outgress.TypeBatch, o.BroadcasterID, &outgress.Batch{ID: o.BatchID, Items: items})
	}

	o.Text = tmpl.ValueUnescaper.Replace(o.Text)
	build, ok := outgressBuilders[o.Type]
	if !ok {
		return outgress.Message{
			Type:          o.Type,
			BroadcasterID: o.BroadcasterID,
		}, nil
	}
	msg, err := build(o)
	if err != nil {
		return outgress.Message{}, err
	}
	msg.Locale = o.Locale
	return msg, nil
}

var outgressBuilders = map[string]func(*module.Output) (outgress.Message, error){
	outgress.TypePollCreate:       streamActionOutgress,
	outgress.TypePollEnd:          streamActionOutgress,
	outgress.TypePredictionCreate: streamActionOutgress,
	outgress.TypePredictionEnd:    streamActionOutgress,
	outgress.TypeRaidStart:        streamActionOutgress,
	outgress.TypeRaidCancel:       streamActionOutgress,
	outgress.TypeModAdd:           streamActionOutgress,
	outgress.TypeModRemove:        streamActionOutgress,
	outgress.TypeVIPAdd:           streamActionOutgress,
	outgress.TypeVIPRemove:        streamActionOutgress,
	outgress.TypeChatSettings:     streamActionOutgress,
	outgress.TypeClearChat:        streamActionOutgress,
	outgress.TypeAdSnooze:         streamActionOutgress,
	outgress.TypeWhisper:          streamActionOutgress,
	outgress.TypeUnbanResolve:     streamActionOutgress,
	outgress.TypeBrandedContent:   streamActionOutgress,
	outgress.TypeChat:             chatOutgress,
	outgress.TypeAnnounce:         announceOutgress,
	outgress.TypeShoutout:         shoutoutOutgress,
	outgress.TypePin:              pinOutgress,
	outgress.TypeClip:             clipOutgress,
	outgress.TypeChannelUpdate:    channelUpdateOutgress,
	outgress.TypeStreamMarker:     streamMarkerOutgress,
	outgress.TypeCommercial:       commercialOutgress,
	outgress.TypeBan:              banOutgress,
	outgress.TypeUnban:            unbanOutgress,
	outgress.TypeTimeout:          banOutgress,
	outgress.TypeShieldMode:       shieldOutgress,
	outgress.TypeDelete:           deleteOutgress,
	outgress.TypeWarn:             warnOutgress,
	outgress.TypeRedemptionUpdate: redemptionUpdateOutgress,
	outgress.TypeRewardUpdate:     rewardUpdateOutgress,
}

func payloadMessage(msgType, broadcasterID string, payload any) (outgress.Message, error) {
	body, err := codec.Marshal(payload)
	if err != nil {
		return outgress.Message{}, err
	}
	return outgress.Message{
		Type:          msgType,
		BroadcasterID: broadcasterID,
		Payload:       body,
	}, nil
}

func chatOutgress(o *module.Output) (outgress.Message, error) {
	return textOutgress(outgress.TypeChat, o)
}

func pinOutgress(o *module.Output) (outgress.Message, error) {
	return textOutgress(outgress.TypePin, o)
}

func textOutgress(msgType string, o *module.Output) (outgress.Message, error) {
	var parentID string
	if msgType == outgress.TypeChat {
		parentID = o.MsgID
	}
	return payloadMessage(msgType, o.BroadcasterID, &struct {
		BroadcasterID        string `json:"broadcaster_id"`
		Message              string `json:"message"`
		ReplyParentMessageID string `json:"reply_parent_message_id,omitempty"`
	}{o.BroadcasterID, o.Text, parentID})
}

func announceOutgress(o *module.Output) (outgress.Message, error) {
	msg, err := payloadMessage(outgress.TypeAnnounce, o.BroadcasterID, &struct {
		Message string `json:"message"`
	}{o.Text})
	msg.Color = o.Color
	return msg, err
}

func shoutoutOutgress(o *module.Output) (outgress.Message, error) {
	return outgress.Message{
		Type:          outgress.TypeShoutout,
		BroadcasterID: o.BroadcasterID,
		To:            o.To,
		Payload:       []byte("{}"),
	}, nil
}

func clipOutgress(o *module.Output) (outgress.Message, error) {
	return payloadMessage(outgress.TypeClip, o.BroadcasterID, &struct {
		Title    string  `json:"title,omitempty"`
		Clipper  string  `json:"clipper,omitempty"`
		Duration float64 `json:"duration,omitempty"`
		Reply    string  `json:"reply,omitempty"`
		Quiet    bool    `json:"quiet,omitempty"`
	}{o.Text, o.To, o.Duration, o.Template, o.Quiet})
}

func channelUpdateOutgress(o *module.Output) (outgress.Message, error) {
	return payloadMessage(outgress.TypeChannelUpdate, o.BroadcasterID, &struct {
		Field  string `json:"field"`
		Value  string `json:"value,omitempty"`
		Locale string `json:"locale,omitempty"`
		User   string `json:"user,omitempty"`
	}{o.Reason, o.Text, o.Template, o.To})
}

func streamMarkerOutgress(o *module.Output) (outgress.Message, error) {
	return payloadMessage(outgress.TypeStreamMarker, o.BroadcasterID, &struct {
		Description string `json:"description,omitempty"`
		Locale      string `json:"locale,omitempty"`
		User        string `json:"user,omitempty"`
		Quiet       bool   `json:"quiet,omitempty"`
	}{o.Text, o.Template, o.To, o.Quiet})
}

func commercialOutgress(o *module.Output) (outgress.Message, error) {
	return payloadMessage(outgress.TypeCommercial, o.BroadcasterID, &struct {
		Length int    `json:"length"`
		Locale string `json:"locale,omitempty"`
		User   string `json:"user,omitempty"`
		Quiet  bool   `json:"quiet,omitempty"`
	}{int(o.Duration), o.Template, o.To, o.Quiet})
}

func banOutgress(o *module.Output) (outgress.Message, error) {
	return payloadMessage(o.Type, o.BroadcasterID, &struct {
		Data banData `json:"data"`
	}{banData{UserID: o.TargetUserID, Duration: int(o.Duration), Reason: o.Reason}})
}

func unbanOutgress(o *module.Output) (outgress.Message, error) {
	return outgress.Message{Type: outgress.TypeUnban, BroadcasterID: o.BroadcasterID, TargetUserID: o.TargetUserID}, nil
}

const shieldStatusOff = "off"

func shieldOutgress(o *module.Output) (outgress.Message, error) {
	payload := []byte(`{"is_active":true}`)
	if o.Status == shieldStatusOff {
		payload = []byte(`{"is_active":false}`)
	}
	return outgress.Message{
		Type:          outgress.TypeShieldMode,
		BroadcasterID: o.BroadcasterID,
		Payload:       payload,
	}, nil
}

func deleteOutgress(o *module.Output) (outgress.Message, error) {
	return outgress.Message{
		Type:          outgress.TypeDelete,
		BroadcasterID: o.BroadcasterID,
		MsgID:         o.MsgID,
	}, nil
}

func warnOutgress(o *module.Output) (outgress.Message, error) {
	return payloadMessage(outgress.TypeWarn, o.BroadcasterID, &struct {
		Data banData `json:"data"`
	}{banData{UserID: o.TargetUserID, Reason: o.Reason}})
}

func rewardUpdateOutgress(o *module.Output) (outgress.Message, error) {
	msg, err := payloadMessage(outgress.TypeRewardUpdate, o.BroadcasterID, o.Reward)
	msg.RewardID, msg.RunID, msg.ActionSlot = o.RewardID, o.RunID, o.ActionSlot
	return msg, err
}

func redemptionUpdateOutgress(o *module.Output) (outgress.Message, error) {
	return outgress.Message{
		Type:          outgress.TypeRedemptionUpdate,
		BroadcasterID: o.BroadcasterID,
		RewardID:      o.RewardID,
		RedemptionID:  o.RedemptionID,
		Status:        o.Status,
	}, nil
}

func streamActionOutgress(o *module.Output) (outgress.Message, error) {
	payload := o.Action
	if payload == nil {
		payload = struct{}{}
	}
	msg, err := payloadMessage(o.Type, o.BroadcasterID, payload)
	msg.To, msg.TargetUserID = o.To, o.TargetUserID
	return msg, err
}

type announcementLine struct {
	text      string
	confirmed bool
}

func (c AnnouncementConfig) Post(ctx context.Context, broadcasterID uint64, text string, log *zap.Logger) {
	_ = c.post(ctx, broadcasterID, announcementLine{text: text}, log)
}

func (c AnnouncementConfig) post(ctx context.Context, broadcasterID uint64, line announcementLine, log *zap.Logger) error {
	if line.text == "" {
		return nil
	}
	if term, hit := moderation.CheckFloor(line.text); hit {
		log.Warn("announcement: suppressed announcement carrying floor content",
			module.BIDField(broadcasterID), zap.String("term", term))
		return nil
	}

	subject := c.subject(ctx, broadcasterID)
	body, err := buildOutgress(ctx, c.Runtime, &module.Output{Type: outgress.TypeChat, BroadcasterID: strconv.FormatUint(broadcasterID, 10), Text: line.text})
	if err != nil {
		log.Warn("announcement: failed to build outgress message", module.BIDField(broadcasterID), zap.Error(err))
		return err
	}
	err = c.publish(ctx, bus.Publication{Subject: subject, Payload: body}, line.confirmed)
	if err != nil {
		log.Warn("announcement: failed to publish", module.BIDField(broadcasterID), zap.Error(err))
	}
	return err
}

func (c AnnouncementConfig) publish(ctx context.Context, publication bus.Publication, confirmed bool) error {
	if !confirmed {
		return bus.PublishRaw(ctx, c.Pub, publication.Subject, publication.Payload)
	}
	publication.ID = uuid.NewString()
	return bus.PublishConfirmed(ctx, c.Pub, publication)
}

func (c AnnouncementConfig) subject(ctx context.Context, broadcasterID uint64) string {
	subject := c.OutgressStandardSubject
	if u, err := c.Proj.User(ctx, broadcasterID); err == nil && u.Premium() {
		subject = c.OutgressPremiumSubject
	}
	return subject
}
