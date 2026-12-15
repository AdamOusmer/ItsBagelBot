// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package worker

import (
	"bytes"
	"reflect"

	"ItsBagelBot/internal/domain/outgress"
	"ItsBagelBot/pkg/codec"
)

type wireMessage struct {
	EventAt             int64                  `json:"event_at,omitempty"`
	AccountCreatedAt    int64                  `json:"account_created_at,omitempty"`
	AdmissionGeneration int64                  `json:"admission_generation,omitempty"`
	Type                string                 `json:"type"`
	BroadcasterID       string                 `json:"broadcaster_id"`
	Locale              string                 `json:"locale,omitempty"`
	SenderID            string                 `json:"sender_id"`
	Endpoint            string                 `json:"endpoint"`
	Method              string                 `json:"method"`
	Payload             codec.NoCopyRawMessage `json:"payload"`
	As                  string                 `json:"as,omitempty"`
	Color               string                 `json:"color,omitempty"`
	To                  string                 `json:"to,omitempty"`
	TargetUserID        string                 `json:"target_user_id,omitempty"`
	MsgID               string                 `json:"msg_id,omitempty"`
	RewardID            string                 `json:"reward_id,omitempty"`
	RedemptionID        string                 `json:"redemption_id,omitempty"`
	Status              string                 `json:"status,omitempty"`
	Origin              string                 `json:"origin,omitempty"`
	TrialGeneration     uint64                 `json:"trial_generation,omitempty"`
	RunID               string                 `json:"run_id,omitempty"`
	ActionSlot          string                 `json:"action_slot,omitempty"`
}

func PrepareJSON() error {
	return codec.Pretouch(
		reflect.TypeOf(wireMessage{}),
		reflect.TypeOf(outgress.Batch{}),
		reflect.TypeOf(outgress.EventSubJob{}),
		reflect.TypeOf(outgress.StreamStatusJob{}),
	)
}

func decodeMessage(data []byte, destination *outgress.Message) error {
	var wire wireMessage
	if err := codec.FastUnmarshal(data, &wire); err != nil {
		return err
	}
	*destination = outgress.Message{
		EventAt:          wire.EventAt,
		AccountCreatedAt: wire.AccountCreatedAt, AdmissionGeneration: wire.AdmissionGeneration,
		Type: wire.Type, BroadcasterID: wire.BroadcasterID, Locale: wire.Locale, SenderID: wire.SenderID,
		Endpoint: wire.Endpoint, Method: wire.Method, Payload: codec.RawMessage(wire.Payload),
		As: wire.As, Color: wire.Color, To: wire.To, TargetUserID: wire.TargetUserID, MsgID: wire.MsgID,
		RewardID: wire.RewardID, RedemptionID: wire.RedemptionID, Status: wire.Status,
		Origin: wire.Origin, TrialGeneration: wire.TrialGeneration,
		RunID: wire.RunID, ActionSlot: wire.ActionSlot,
	}
	return nil
}

func decodeBatch(data []byte, destination *outgress.Batch) error {
	return codec.FastUnmarshal(data, destination)
}

func withSenderID(body []byte, senderID string) []byte {
	return withField(body, "sender_id", senderID)
}

func withField(body []byte, field, value string) []byte {
	if hasField(body, field) {
		return body
	}
	end := bytes.LastIndexByte(body, '}')
	if end < 0 {
		if len(bytes.TrimSpace(body)) != 0 {
			return body
		}
		body = []byte("{}")
		end = 1
	}

	out := make([]byte, 0, len(body)+len(field)+len(value)+6)
	out = append(out, body[:end]...)
	if needsComma(body, end) {
		out = append(out, ',')
	}
	out = append(out, '"')
	out = append(out, field...)
	out = append(out, '"', ':')
	out = appendFieldValue(out, value)
	return append(out, body[end:]...)
}

func hasField(body []byte, field string) bool {
	if !bytes.Contains(body, []byte(field)) && !bytes.Contains(body, []byte(`\u`)) {
		return false
	}
	_, _, err := codec.ExtractValue(body, codec.Path{field})
	return err == nil
}

func appendFieldValue(out []byte, value string) []byte {
	for i := range len(value) {
		if needsEscape(value[i]) {
			encoded, _ := codec.MarshalUnescaped(value)
			return append(out, encoded...)
		}
	}
	out = append(out, '"')
	out = append(out, value...)
	return append(out, '"')
}

func needsEscape(c byte) bool {
	return c < ' ' || c >= 127 || c == '"' || c == '\\'
}

func needsComma(body []byte, end int) bool {
	for i := end - 1; i >= 0; i-- {
		switch body[i] {
		case ' ', '\t', '\n', '\r':
			continue
		default:
			return body[i] != '{'
		}
	}
	return false
}
