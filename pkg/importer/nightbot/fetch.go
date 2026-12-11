// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package nightbot

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"time"

	"ItsBagelBot/pkg/codec"
	"ItsBagelBot/pkg/importer"
)

const (
	fetchTimeout = 10 * time.Second
	maxTokenLen  = 512
)

var (
	apiBase    = "https://api.nightbot.tv"
	tokenShape = regexp.MustCompile(`^[\x21-\x7e]+$`)
)

type fetchEnvelope struct {
	Commands       any   `json:"commands"`
	Timers         any   `json:"timers"`
	SpamProtection []any `json:"spam_protection"`
}

type client struct {
	token string
}

func (c client) get(ctx context.Context, path string) (any, error) {
	header := http.Header{
		"Authorization": {"Bearer " + c.token},
		"Accept":        {"application/json"},
	}
	res, err := importer.GetText(ctx, importer.TextRequest{URL: apiBase + path, Header: header, Timeout: fetchTimeout})
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if res.Status != http.StatusOK {
		return nil, fmt.Errorf("%s returned %d: %s%s", path, res.Status, importer.Snippet(res.Body), authHint(res.Status))
	}
	doc, err := importer.DecodeJSON([]byte(res.Body))
	if err != nil {
		return nil, fmt.Errorf("%s: decoding response: %w", path, err)
	}
	return doc, nil
}

func authHint(status int) string {
	if status == http.StatusUnauthorized || status == http.StatusForbidden {
		return " (reconnect your Nightbot account: the authorization expired or was revoked)"
	}
	return ""
}

func (c client) spamFiltersOrEmpty(ctx context.Context) []any {
	doc, err := c.get(ctx, "/1/spam_protection")
	obj, _ := importer.AsObj(doc)
	if err != nil || obj == nil {
		return []any{}
	}
	list := obj["filters"]
	if list == nil {
		list = obj["spam_protection"]
	}
	filters, ok := list.([]any)
	if !ok {
		return []any{}
	}
	return filters
}

func Fetch(ctx context.Context, credential string) ([]byte, error) {
	token := importer.TrimJS(credential)
	if token == "" {
		return nil, errors.New("nightbot: access token is required (connect your Nightbot account)")
	}
	if len(token) > maxTokenLen || !tokenShape.MatchString(token) {
		return nil, errors.New("nightbot: access token is malformed (reconnect your Nightbot account)")
	}
	c := client{token: token}
	commands, err := c.get(ctx, "/1/commands")
	if err != nil {
		return nil, err
	}
	timers, err := c.get(ctx, "/1/timers")
	if err != nil {
		return nil, err
	}
	return codec.Marshal(fetchEnvelope{Commands: commands, Timers: timers, SpamProtection: c.spamFiltersOrEmpty(ctx)})
}
