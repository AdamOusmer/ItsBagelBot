// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package twitch

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/url"

	"ItsBagelBot/pkg/codec"
)

var ErrInvalidReply = errors.New("invalid twitch reply")

type SocketSubscription struct {
	ID       string
	Conflict bool
}

func (c *Client) CreateSocketEventSub(ctx context.Context, spec SubSpec, sessionID string) (SocketSubscription, error) {
	body, _ := codec.Marshal(map[string]any{
		"type":      spec.Type,
		"version":   spec.Version,
		"condition": spec.Condition,
		"transport": map[string]string{"method": "websocket", "session_id": sessionID},
	})
	res, err := c.ExecuteAs(ctx, IdentityBot, "", HelixCall{Method: http.MethodPost, Endpoint: "/helix/eventsub/subscriptions", Body: body})
	if err != nil {
		return SocketSubscription{}, err
	}
	defer drain(res)
	if !socketCreateAnswered(res.StatusCode) {
		return SocketSubscription{}, statusError(res, "eventsub socket create")
	}
	return decodeSocketSubscription(res)
}

func socketCreateAnswered(status int) bool {
	if status == http.StatusConflict {
		return true
	}
	return status >= http.StatusOK && status < http.StatusMultipleChoices
}

func decodeSocketSubscription(res *http.Response) (SocketSubscription, error) {
	raw, _ := io.ReadAll(io.LimitReader(res.Body, 4096))
	var created struct {
		ID   string `json:"id"`
		Data []struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	if codec.Unmarshal(raw, &created) != nil {
		return SocketSubscription{}, ErrInvalidReply
	}
	if res.StatusCode == http.StatusConflict {
		return SocketSubscription{ID: created.ID, Conflict: true}, nil
	}
	id := created.ID
	if len(created.Data) != 0 {
		id = created.Data[0].ID
	}
	if id == "" {
		return SocketSubscription{}, ErrInvalidReply
	}
	return SocketSubscription{ID: id}, nil
}

func (c *Client) SocketEventSub(ctx context.Context, id string) (EventSubEntry, bool, error) {
	data, err := readData[EventSubEntry](ctx, c, helixRead{botTarget(""), "/helix/eventsub/subscriptions?subscription_id=" + url.QueryEscape(id)})
	if err != nil || len(data) != 1 {
		return EventSubEntry{}, false, err
	}
	return data[0], true, nil
}

func (c *Client) DeleteSocketEventSub(ctx context.Context, id string) error {
	return c.deleteEventSub(ctx, botTarget(""), id)
}

func (c *Client) DisplayName(ctx context.Context, userID string) (string, error) {
	users, err := readData[helixUser](ctx, c, helixRead{botTarget(""), "/helix/users?id=" + url.QueryEscape(userID)})
	if err != nil || len(users) != 1 {
		return "", err
	}
	if users[0].ID != userID {
		return "", nil
	}
	return users[0].DisplayName, nil
}
