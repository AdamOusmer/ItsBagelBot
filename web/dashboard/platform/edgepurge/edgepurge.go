// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package edgepurge

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/httpclient"
	"go.uber.org/zap"

	"ItsBagelBot/internal/domain/validate"

	"ItsBagelBot/web/dashboard/kit"
)

const (
	purgeTimeout  = 3 * time.Second
	purgeBatch    = 100
	notConfigured = -1
	purgeURL      = "https://api.cloudflare.com/client/v4/zones/%s/purge_cache"
)

type kind struct {
	field    string
	debounce time.Duration
	retry    time.Duration
	label    string
}

var (
	pageURLs        = kind{field: "files", debounce: 1500 * time.Millisecond, retry: 2 * time.Second, label: "channel page"}
	leaderboardTags = kind{field: "tags", debounce: 10 * time.Second, retry: 15 * time.Second, label: "leaderboard tag"}
)

type Zone struct {
	ID    string
	Token string
}

type channel struct {
	userID string
	logins []string
}

func channelPageURLs(c channel) []string {
	commands := kit.SeoOrigin[kit.SeoCommands]
	var pages []string
	for _, login := range c.logins {
		pages = append(pages, commands+"/user/"+login, commands+"/user/@"+login)
	}
	if c.userID != "" {
		pages = append(pages, commands+"/user/"+c.userID)
	}
	var urls []string
	for _, page := range pages {
		urls = append(urls, page, page+"?inertia=")
	}
	return urls
}

func allPageURLs(c channel) []string {
	urls := channelPageURLs(c)
	for _, login := range c.logins {
		page := kit.SeoOrigin[kit.SeoQueue] + "/sr/" + login
		urls = append(urls, page, page+"/data")
	}
	return urls
}

func (c channel) canonicalLogins() []string {
	var known []string
	for _, raw := range c.logins {
		if login := strings.ToLower(raw); validate.LoginPattern.MatchString(login) {
			known = append(known, login)
		}
	}
	return known
}

func succeeded(status int) bool { return status >= 200 && status < 300 }

type queue struct {
	mu      sync.Mutex
	pending []string
	armed   bool
}

type Purger struct {
	background func(context.Context) context.Context
	lookup     func(ctx context.Context, userID string) (string, error)
	zone       Zone
	log        *zap.Logger
	pages      queue
	boards     queue
}

func New(lookup func(ctx context.Context, userID string) (string, error), zone Zone, log *zap.Logger) *Purger {
	return &Purger{background: context.WithoutCancel, lookup: lookup, zone: zone, log: log}
}

func (p *Purger) WithApplication(app *laravel.App) *Purger {
	p.background = func(context.Context) context.Context { return app.Context(context.Background()) }
	return p
}

func (p *Purger) Configured() bool { return p.zone.ID != "" && p.zone.Token != "" }

func (p *Purger) request(ctx context.Context, body map[string]any) int {
	if !p.Configured() {
		return notConfigured
	}
	res, err := httpclient.Token(p.zone.Token).Timeout(purgeTimeout).JSON(body).Post(ctx, fmt.Sprintf(purgeURL, p.zone.ID))
	if err != nil {
		return 0
	}
	return res.Status
}

func (p *Purger) TagPurge(ctx context.Context, tag string) bool {
	return succeeded(p.request(ctx, map[string]any{"tags": []string{tag}}))
}

func (p *Purger) batchOnce(ctx context.Context, k kind, body map[string]any) int {
	status := p.request(ctx, body)
	if status != 429 {
		return status
	}
	time.Sleep(k.retry)
	return p.request(ctx, body)
}

type purgeItems []string

func (p *Purger) purgeAll(ctx context.Context, k kind, items purgeItems) bool {
	ok := true
	for batch := range slices.Chunk(items, purgeBatch) {
		status := p.batchOnce(ctx, k, map[string]any{k.field: batch})
		if status == notConfigured {
			return false
		}
		if !succeeded(status) {
			ok = false
			p.log.Error("[edge-purge] "+k.label+" purge failed", zap.Int("status", status), zap.Int("count", len(batch)))
		}
	}
	return ok
}

func (q *queue) add(items purgeItems, k kind, flush func(purgeItems)) {
	q.mu.Lock()
	defer q.mu.Unlock()
	for _, item := range items {
		if !slices.Contains(q.pending, item) {
			q.pending = append(q.pending, item)
		}
	}
	if q.armed || len(q.pending) == 0 {
		return
	}
	q.armed = true
	time.AfterFunc(k.debounce, func() {
		q.mu.Lock()
		items := q.pending
		q.pending, q.armed = nil, false
		q.mu.Unlock()
		flush(items)
	})
}

func (p *Purger) known(ctx context.Context, c channel) channel {
	if len(c.logins) > 0 {
		return channel{userID: c.userID, logins: c.canonicalLogins()}
	}
	raw, err := p.lookup(ctx, c.userID)
	if err != nil {
		return channel{userID: c.userID}
	}
	return channel{userID: c.userID, logins: channel{logins: []string{raw}}.canonicalLogins()}
}

func tagsOf(logins []string) []string {
	tags := make([]string, len(logins))
	for i, login := range logins {
		tags[i] = "lb:" + login
	}
	return tags
}

func (p *Purger) PurgeChannelPages(ctx context.Context, userID string) bool {
	known := p.known(ctx, channel{userID: userID})
	pages := p.purgeAll(ctx, pageURLs, allPageURLs(known))
	boards := len(known.logins) > 0 && p.purgeAll(ctx, leaderboardTags, tagsOf(known.logins))
	return pages && boards
}

func (p *Purger) flusher(ctx context.Context, k kind) func(purgeItems) {
	background := p.background(ctx)
	return func(items purgeItems) { p.purgeAll(background, k, items) }
}

func (p *Purger) SchedulePurgeChannel(ctx context.Context, userID string, logins ...string) {
	known := p.known(ctx, channel{userID: userID, logins: logins})
	p.pages.add(allPageURLs(known), pageURLs, p.flusher(ctx, pageURLs))
}

func (p *Purger) ScheduleLeaderboardPurge(ctx context.Context, userID string, logins ...string) {
	known := p.known(ctx, channel{userID: userID, logins: logins})
	p.boards.add(tagsOf(known.logins), leaderboardTags, p.flusher(ctx, leaderboardTags))
}

func (p *Purger) PurgeRenamedChannel(ctx context.Context, userID string, logins ...string) {
	p.SchedulePurgeChannel(ctx, userID, logins...)
	p.ScheduleLeaderboardPurge(ctx, userID, logins...)
}
