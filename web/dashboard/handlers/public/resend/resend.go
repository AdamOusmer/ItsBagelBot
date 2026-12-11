// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package resend

import (
	"encoding/json"
	"regexp"
	"strings"

	"ItsBagelBot/internal/domain/consent"
	usersrpc "ItsBagelBot/internal/domain/rpc/users"
)

var (
	angleAddress = regexp.MustCompile(`<([^<>]+)>`)
	marketingTag = struct{ name, value string }{"category", "marketing"}
)

type eventData struct {
	EmailID string          `json:"email_id"`
	To      json.RawMessage `json:"to"`
	Tags    json.RawMessage `json:"tags"`
	Bounce  struct {
		Type string `json:"type"`
	} `json:"bounce"`
}

type Event struct {
	Type string
	Data eventData
}

func Parse(body string) (Event, bool) {
	var parsed struct {
		Type json.RawMessage `json:"type"`
		Data json.RawMessage `json:"data"`
	}
	if json.Unmarshal([]byte(body), &parsed) != nil {
		return Event{}, false
	}
	var kind string
	if json.Unmarshal(parsed.Type, &kind) != nil {
		return Event{}, false
	}
	var data eventData
	if len(parsed.Data) > 0 && parsed.Data[0] == '{' {
		_ = json.Unmarshal(parsed.Data, &data)
	}
	return Event{Type: kind, Data: data}, true
}

type Plan struct {
	Suppressions []usersrpc.MarketingSuppressRequest
	Delivery     *usersrpc.MarketingDeliveryRequest
}

func suppressionReason(event Event) consent.SuppressionReason {
	switch event.Type {
	case "email.bounced":
		if event.Data.Bounce.Type == "Permanent" {
			return consent.SuppressHardBounce
		}
	case "email.complained":
		return consent.SuppressComplaint
	case "email.suppressed":
		return consent.SuppressHardBounce
	}
	return ""
}

var deliveryEvents = map[string]consent.SendStatus{"email.delivered": "delivered", "email.bounced": "bounced", "email.complained": "complained"}

func marketingTagged(raw json.RawMessage) bool {
	var list []struct {
		Name  any `json:"name"`
		Value any `json:"value"`
	}
	if json.Unmarshal(raw, &list) == nil {
		for _, tag := range list {
			if tag.Name == marketingTag.name && tag.Value == marketingTag.value {
				return true
			}
		}
		return false
	}
	var object map[string]any
	return json.Unmarshal(raw, &object) == nil && object[marketingTag.name] == marketingTag.value
}

func recipientEntries(raw json.RawMessage) []any {
	var list []any
	if json.Unmarshal(raw, &list) == nil {
		return list
	}
	var single any
	if json.Unmarshal(raw, &single) == nil {
		return []any{single}
	}
	return []any{}
}

func recipients(raw json.RawMessage) []string {
	out := []string{}
	for _, entry := range recipientEntries(raw) {
		if address := addressOf(entry); address != "" {
			out = append(out, address)
		}
	}
	return out
}

func addressOf(entry any) string {
	text, ok := entry.(string)
	if !ok {
		return ""
	}
	if match := angleAddress.FindStringSubmatch(text); match != nil {
		text = match[1]
	}
	return strings.TrimSpace(text)
}

func (e Event) tracked() bool {
	return e.Data.EmailID != "" && marketingTagged(e.Data.Tags)
}

func PlanFor(event Event) Plan {
	plan := Plan{Suppressions: []usersrpc.MarketingSuppressRequest{}}
	if reason := suppressionReason(event); reason != "" {
		for _, email := range recipients(event.Data.To) {
			plan.Suppressions = append(plan.Suppressions, usersrpc.MarketingSuppressRequest{Email: email, Reason: reason})
		}
	}
	if kind, ok := deliveryEvents[event.Type]; ok && event.tracked() {
		plan.Delivery = &usersrpc.MarketingDeliveryRequest{ResendID: event.Data.EmailID, Event: kind}
	}
	return plan
}
