// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package streamelements

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"time"

	"ItsBagelBot/pkg/codec"
	"ItsBagelBot/pkg/importer"
)

const (
	maxCredentialLen         = 4096
	meEndpoint       apiPath = "/kappa/v2/channels/me"
	emptyList                = "[]"
)

type apiPath string

var (
	apiBase      = "https://api.streamelements.com"
	fetchTimeout = 10 * time.Second
	jwtShapeRe   = regexp.MustCompile(`^[A-Za-z0-9_-]+\.[A-Za-z0-9_-]+\.[A-Za-z0-9_-]+$`)
)

type fetchedEnvelope struct {
	Commands codec.RawMessage `json:"commands"`
	Timers   codec.RawMessage `json:"timers"`
}

type kappaClient struct {
	token string
}

func channelClient(ctx context.Context, credential string) (kappaClient, string, error) {
	token := importer.TrimJS(credential)
	if err := checkCredential(token); err != nil {
		return kappaClient{}, "", err
	}
	client := kappaClient{token: token}
	id, err := client.channelID(ctx)
	return client, id, err
}

func Fetch(ctx context.Context, credential string) ([]byte, error) {
	client, id, err := channelClient(ctx, credential)
	if err != nil {
		return nil, err
	}
	commands, err := client.get(ctx, apiPath("/kappa/v2/bot/commands/"+id))
	if err != nil {
		return nil, err
	}
	timers, err := client.get(ctx, apiPath("/kappa/v2/bot/timers/"+id))
	if err != nil {
		return nil, err
	}
	return codec.Marshal(fetchedEnvelope{Commands: listOrEmpty(commands), Timers: listOrEmpty(timers)})
}

func checkCredential(token string) error {
	if token == "" {
		return errors.New(`streamelements: credential is required (JWT from streamelements.com/dashboard/account/channels, "Show secrets")`)
	}
	if len(token) > maxCredentialLen || !jwtShapeRe.MatchString(token) {
		return errors.New(`streamelements: credential does not look like a StreamElements JWT (expected eyX.yyy.zzz from "Show secrets")`)
	}
	return nil
}

func (c kappaClient) channelID(ctx context.Context) (string, error) {
	raw, err := c.get(ctx, meEndpoint)
	if err != nil {
		return "", err
	}
	var me any
	if err := codec.Unmarshal(raw, &me); err != nil {
		return "", fmt.Errorf("%s: decoding response: %s", meEndpoint, err)
	}
	id, _ := objectOrNil(me)["_id"].(string)
	if id == "" {
		return "", errors.New("streamelements: /channels/me returned no _id; the token is not a channel secret JWT")
	}
	return id, nil
}

func listOrEmpty(raw codec.RawMessage) codec.RawMessage {
	if string(raw) == "null" {
		return codec.RawMessage(emptyList)
	}
	return raw
}

func (c kappaClient) get(ctx context.Context, path apiPath) (codec.RawMessage, error) {
	header := http.Header{
		"Authorization": {"Bearer " + c.token},
		"Accept":        {"application/json"},
	}
	res, err := importer.GetText(ctx, importer.TextRequest{URL: apiBase + string(path), Header: header, Timeout: fetchTimeout, Reason: requestFailure})
	if err != nil {
		return nil, fmt.Errorf("%s: %s", path, err)
	}
	if res.Status != http.StatusOK {
		return nil, fmt.Errorf("%s returned %d: %s%s", path, res.Status, importer.Snippet(res.Body), authHint(res.Status))
	}
	var raw codec.RawMessage
	if err := codec.Unmarshal([]byte(res.Body), &raw); err != nil {
		return nil, fmt.Errorf("%s: decoding response: %s", path, err)
	}
	return raw, nil
}

func requestFailure(err error) string {
	if errors.Is(err, context.DeadlineExceeded) {
		return context.DeadlineExceeded.Error()
	}
	var urlErr *url.Error
	if errors.As(err, &urlErr) {
		return urlErr.Err.Error()
	}
	return err.Error()
}

func authHint(status int) string {
	if status == http.StatusUnauthorized || status == http.StatusForbidden {
		return ` (re-copy the JWT from streamelements.com/dashboard/account/channels, "Show secrets"; tokens expire)`
	}
	return ""
}
