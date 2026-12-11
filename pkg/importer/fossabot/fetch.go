// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package fossabot

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"time"

	"ItsBagelBot/pkg/codec"
	"ItsBagelBot/pkg/importer"
)

var (
	apiBase      = "https://fossabot.com"
	fetchTimeout = 10 * time.Second
	slugShape    = regexp.MustCompile(`^[a-z0-9_.-]{1,64}$`)
)

type route struct {
	path     string
	notFound string
}

type fetchEnvelope struct {
	Channel  importer.Row `json:"channel"`
	Roles    any          `json:"roles"`
	Commands any          `json:"commands"`
}

func openSlug(slug string) (string, error) {
	wanted := importer.LowerJS(importer.TrimJS(slug))
	if wanted == "" {
		return "", errors.New("fossabot: a channel name is required")
	}
	if !slugShape.MatchString(wanted) {
		return "", fmt.Errorf("fossabot: %s is not a channel name (letters, digits, dot, dash and underscore only)", importer.Quote(slug))
	}
	return wanted, nil
}

func escapeComponent(s string) string {
	const unreserved = "-_.!~*'()"
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		if isAlnum(c) || strings.IndexByte(unreserved, c) >= 0 {
			b.WriteByte(c)
			continue
		}
		fmt.Fprintf(&b, "%%%02X", c)
	}
	return b.String()
}

func isAlnum(c byte) bool {
	switch {
	case c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z', c >= '0' && c <= '9':
		return true
	}
	return false
}

func channelID(channel importer.Row, slug string) (string, error) {
	switch id := channel["id"].(type) {
	case string:
		if trimmed := importer.TrimJS(id); trimmed != "" {
			return trimmed, nil
		}
	case codec.Number:
		if f, ok := importer.AsNum(id); ok {
			return importer.JSNumber(f), nil
		}
	}
	return "", fmt.Errorf("fossabot: the lookup for %s answered without a channel id", importer.Quote(slug))
}

func (r route) get(ctx context.Context) (any, error) {
	header := http.Header{"Accept": {"application/json"}}
	res, err := importer.GetText(ctx, importer.TextRequest{URL: apiBase + r.path, Header: header, Timeout: fetchTimeout})
	if err != nil {
		return nil, fmt.Errorf("fossabot: %s: %w", r.path, err)
	}
	if res.Status == http.StatusOK {
		return decodeResponse(res.Body, r.path)
	}
	if res.Status < http.StatusInternalServerError {
		return nil, fmt.Errorf("fossabot: %s", r.notFound)
	}
	return nil, fmt.Errorf("fossabot: %s returned %d: %s", r.path, res.Status, importer.Snippet(res.Body))
}

func decodeResponse(body, path string) (any, error) {
	doc, err := importer.DecodeJSON([]byte(body))
	if err != nil {
		return nil, fmt.Errorf("fossabot: %s: decoding response: %w", path, err)
	}
	return doc, nil
}

func orEmptyList(v any) any {
	if v == nil {
		return []any{}
	}
	return v
}

func Fetch(ctx context.Context, credential string) ([]byte, error) {
	slug, err := openSlug(credential)
	if err != nil {
		return nil, err
	}
	bySlug := route{
		path:     "/api/v2/cached/channels/by-slug/" + escapeComponent(slug),
		notFound: "no Fossabot channel named " + importer.Quote(slug),
	}
	doc, err := bySlug.get(ctx)
	if err != nil {
		return nil, err
	}
	root, _ := importer.AsObj(doc)
	channel, _ := importer.AsObj(root["channel"])
	if channel == nil {
		channel = importer.Row{}
	}
	id, err := channelID(channel, slug)
	if err != nil {
		return nil, err
	}
	commandsRoute := route{
		path:     "/api/v2/cached/channels/" + escapeComponent(id) + "/commands",
		notFound: importer.Quote(slug) + " publishes no commands directory",
	}
	doc, err = commandsRoute.get(ctx)
	if err != nil {
		return nil, err
	}
	root, _ = importer.AsObj(doc)
	return codec.Marshal(fetchEnvelope{Channel: channel, Roles: orEmptyList(root["roles"]), Commands: orEmptyList(root["commands"])})
}
