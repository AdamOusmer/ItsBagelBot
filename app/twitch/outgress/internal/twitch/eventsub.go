// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package twitch

import (
	"ItsBagelBot/pkg/codec"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"slices"
	"time"

	"ItsBagelBot/internal/domain/event/eventsub"
)

type SubSpec struct {
	Type      string            `json:"type"`
	Version   string            `json:"version"`
	Condition map[string]string `json:"condition"`
}

func ChannelSubscriptions(broadcasterID, botID string) []SubSpec {
	specs := make([]SubSpec, 0, 17)

	specs = append(specs,
		SubSpec{eventsub.StreamOnline, "1", map[string]string{"broadcaster_user_id": broadcasterID}},
		SubSpec{eventsub.StreamOffline, "1", map[string]string{"broadcaster_user_id": broadcasterID}},
		SubSpec{eventsub.ChannelUpdate, "2", map[string]string{"broadcaster_user_id": broadcasterID}},
		SubSpec{eventsub.ChannelRaid, "1", map[string]string{"to_broadcaster_user_id": broadcasterID}},
		SubSpec{eventsub.ChannelSubscribe, "1", map[string]string{"broadcaster_user_id": broadcasterID}},
		SubSpec{eventsub.ChannelSubGift, "1", map[string]string{"broadcaster_user_id": broadcasterID}},
		SubSpec{eventsub.ChannelSubMessage, "1", map[string]string{"broadcaster_user_id": broadcasterID}},
		SubSpec{eventsub.ChannelCheer, "1", map[string]string{"broadcaster_user_id": broadcasterID}},
		SubSpec{eventsub.ChannelFollow, "2", map[string]string{"broadcaster_user_id": broadcasterID, "moderator_user_id": broadcasterID}},
		SubSpec{eventsub.UserUpdate, "1", map[string]string{"user_id": broadcasterID}},
	)

	controls := []SubSpec{
		{eventsub.ChannelBan, "1", map[string]string{"broadcaster_user_id": broadcasterID}},
		{eventsub.ChannelUnban, "1", map[string]string{"broadcaster_user_id": broadcasterID}},
	}
	specs = append(specs[:4], append(controls, specs[4:]...)...)
	if botID != "" {
		chatCondition := map[string]string{"broadcaster_user_id": broadcasterID, "user_id": botID}
		for _, kind := range botChatTypes {
			specs = append(specs, SubSpec{kind, "1", chatCondition})
		}
	}

	return specs
}

// Control subscriptions precede chat enrollment so a chat ban cannot prevent
// enrollment of the signal that restores service.
func ControlSubscriptions(specs []SubSpec) []SubSpec {
	controls := make([]SubSpec, 0, 2)
	for _, spec := range specs {
		switch spec.Type {
		case eventsub.ChannelBan, eventsub.ChannelUnban:
			controls = append(controls, spec)
		}
	}
	return controls
}

var botChatTypes = []string{
	eventsub.ChatNotification, eventsub.ChatMessageDelete, eventsub.ChatClearUserMessages, eventsub.ChatClear, eventsub.ChatMessage,
}

func (s SubSpec) BotChat() bool {
	return slices.Contains(botChatTypes, s.Type)
}

func ChannelOptionalSubscriptions(broadcasterID string) []SubSpec {
	return []SubSpec{
		{eventsub.ChannelUnbanRequest, "1", map[string]string{"broadcaster_user_id": broadcasterID, "moderator_user_id": broadcasterID}},
		{eventsub.RewardRedemption, "1", map[string]string{"broadcaster_user_id": broadcasterID}},
		{eventsub.ChannelAdBreakBegin, "1", map[string]string{"broadcaster_user_id": broadcasterID}},
	}
}

type ConduitID string

func ClientSubscriptions(clientID string, conduit ConduitID) []SubSpec {
	return []SubSpec{
		{eventsub.UserAuthorizationGrant, "1", map[string]string{"client_id": clientID}},
		{eventsub.UserAuthorizationRevoke, "1", map[string]string{"client_id": clientID}},
		{eventsub.ConduitShardDisabled, "1", map[string]string{"client_id": clientID, "conduit_id": string(conduit)}},
	}
}

func (c *Client) CreateEventSub(ctx context.Context, spec SubSpec, conduitID string) error {

	body, _ := codec.Marshal(map[string]any{
		"type":      spec.Type,
		"version":   spec.Version,
		"condition": spec.Condition,
		"transport": map[string]string{
			"method":     "conduit",
			"conduit_id": conduitID,
		},
	})

	res, err := c.Do(ctx, http.MethodPost, "/helix/eventsub/subscriptions", body)
	if err != nil {
		return err
	}
	defer drain(res)

	if res.StatusCode == http.StatusAccepted || res.StatusCode == http.StatusConflict {
		return nil
	}
	return statusError(res, "eventsub create")
}

type EventSubEntry struct {
	ID        string `json:"id"`
	Type      string `json:"type"`
	Version   string `json:"version"`
	Status    string `json:"status"`
	Transport struct {
		Method    string `json:"method"`
		ConduitID string `json:"conduit_id"`
		SessionID string `json:"session_id"`
	} `json:"transport"`
	Condition struct {
		BroadcasterUserID   string `json:"broadcaster_user_id"`
		ToBroadcasterUserID string `json:"to_broadcaster_user_id"`
		UserID              string `json:"user_id"`
	} `json:"condition"`
}

func (c *Client) ListEventSubs(ctx context.Context, userID, cursor string) ([]EventSubEntry, string, error) {

	endpoint := "/helix/eventsub/subscriptions?user_id=" + url.QueryEscape(userID)
	if cursor != "" {
		endpoint += "&after=" + url.QueryEscape(cursor)
	}

	res, err := c.Do(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, "", err
	}
	defer drain(res)

	if res.StatusCode != http.StatusOK {
		return nil, "", statusError(res, "eventsub list")
	}

	var page struct {
		Data       []EventSubEntry `json:"data"`
		Pagination struct {
			Cursor string `json:"cursor"`
		} `json:"pagination"`
	}
	if err := codec.NewDecoder(res.Body).Decode(&page); err != nil {
		return nil, "", err
	}
	return page.Data, page.Pagination.Cursor, nil
}

func (c *Client) DeleteEventSub(ctx context.Context, id string) error {
	return c.deleteEventSub(ctx, appTarget(), id)
}

func (c *Client) deleteEventSub(ctx context.Context, target helixTarget, id string) error {
	res, err := c.ExecuteAs(ctx, target.identity, target.broadcasterID,
		HelixCall{Method: http.MethodDelete, Endpoint: "/helix/eventsub/subscriptions?id=" + url.QueryEscape(id)})
	if err != nil {
		return err
	}
	defer drain(res)

	if res.StatusCode == http.StatusNoContent || res.StatusCode == http.StatusNotFound {
		return nil
	}
	return statusError(res, "eventsub delete")
}

type StatusError struct {
	Status int
	Op     string
	Body   string
	reset  time.Time
}

func (e *StatusError) Error() string {
	return fmt.Sprintf("%s returned %d: %s", e.Op, e.Status, e.Body)
}

func (e *StatusError) ExpectedNack() bool { return e.Status == http.StatusTooManyRequests }

func (e *StatusError) RetryAfter() time.Duration {
	if e.reset.IsZero() {
		return 0
	}
	return time.Until(e.reset)
}

func statusError(res *http.Response, op string) error {
	body, _ := io.ReadAll(io.LimitReader(res.Body, 2048))
	return newStatusError(res, op, body)
}

func newStatusError(res *http.Response, op string, body []byte) *StatusError {
	se := &StatusError{Status: res.StatusCode, Op: op, Body: string(body)}
	if res.StatusCode == http.StatusTooManyRequests {
		se.reset = resetAt(res)
	}
	return se
}
