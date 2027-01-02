// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package songqueue

import (
	"cmp"
	"context"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"time"

	"go.laravel.com/head"
	"go.laravel.com/web"

	contract "ItsBagelBot/internal/domain/rpc/projection"
	"ItsBagelBot/internal/domain/validate"
	"ItsBagelBot/pkg/catalog"
	"ItsBagelBot/pkg/playqueue"
	pkgvalkey "ItsBagelBot/pkg/valkey"

	"ItsBagelBot/web/dashboard/middleware"
	"ItsBagelBot/web/dashboard/services"
)

const (
	queueHost       = "queue.itsbagelbot.com"
	maxSongRows     = 10
	moduleQueue     = catalog.ModQueue
	channelNotFound = "Channel not found"
)

type QueueEntry struct {
	Login    string `json:"login"`
	JoinedAt int64  `json:"joinedAt"`
	Wait     *int64 `json:"wait,omitempty"`
}

type QueueSnapshot struct {
	Open     bool         `json:"open"`
	Total    int64        `json:"total"`
	Random   bool         `json:"random"`
	Playing  []string     `json:"playing"`
	Entries  []QueueEntry `json:"entries"`
	Degraded bool         `json:"degraded"`
	At       int64        `json:"at"`
}

type SongRow struct {
	Title     string `json:"title"`
	Artists   string `json:"artists"`
	Requester string `json:"requester"`
	JoinedAt  int64  `json:"joinedAt"`
	Href      string `json:"href"`
}

const spotifyTrackURL = "https://open.spotify.com/track/"

var spotifyTrackID = regexp.MustCompile(`^[A-Za-z0-9]{22}$`)

func spotifyTrackHref(trackID string) string {
	if !spotifyTrackID.MatchString(trackID) {
		return ""
	}
	return spotifyTrackURL + trackID
}

type SongSnapshot struct {
	Open     bool      `json:"open"`
	Current  *SongRow  `json:"current"`
	Up       []SongRow `json:"up"`
	Total    int       `json:"total"`
	Degraded bool      `json:"degraded"`
	At       int64     `json:"at"`
}

func QueueSnapshotOf(line playqueue.Snapshot, rules playqueue.Settings, now time.Time) QueueSnapshot {
	snapshot := QueueSnapshot{
		Open: line.Accepting(now), Total: line.Total, Random: rules.Order == playqueue.OrderRandom,
		Playing: make([]string, len(line.Playing)), Entries: make([]QueueEntry, len(line.Waiting)), At: now.UnixMilli(),
	}
	for i, player := range line.Playing {
		snapshot.Playing[i] = player.Handle()
	}
	for i, viewer := range line.Waiting {
		snapshot.Entries[i] = QueueEntry{Login: viewer.Handle(), JoinedAt: viewer.At}
		if wait, known := rules.Wait(playqueue.Progress{Position: int64(i + 1), CalledAt: line.CalledAt, Now: now}); known {
			seconds := int64(wait / time.Second)
			snapshot.Entries[i].Wait = &seconds
		}
	}
	return snapshot
}

func songRowOf(entry pkgvalkey.SongQueueEntry, now int64) SongRow {
	joined := entry.EnqueuedAt
	if joined <= 0 {
		joined = now
	}
	return SongRow{Title: entry.Title, Artists: strings.Join(entry.Artists, ", "), Requester: entry.RequesterName, JoinedAt: joined, Href: spotifyTrackHref(entry.TrackID)}
}

func PublicSongQueue(doc pkgvalkey.SongQueueDoc, open bool, now int64) SongSnapshot {
	doc.Up = doc.Upcoming()
	snapshot := SongSnapshot{Open: open, Up: []SongRow{}, Total: len(doc.Up), At: now}
	if doc.Current != nil {
		row := songRowOf(*doc.Current, now)
		snapshot.Current = &row
	}
	for _, entry := range doc.Up[:min(len(doc.Up), maxSongRows)] {
		snapshot.Up = append(snapshot.Up, songRowOf(entry, now))
	}
	return snapshot
}

func degradedSongQueue(open bool, now int64) SongSnapshot {
	return SongSnapshot{Open: open, Up: []SongRow{}, Degraded: true, At: now}
}

type visibility int

const (
	visibilityUnknown visibility = iota
	visibilityShown
	visibilityHidden
)

func visibilityOf(on bool, err error) visibility {
	switch {
	case err != nil:
		return visibilityUnknown
	case on:
		return visibilityShown
	}
	return visibilityHidden
}

func anyHidden(flags ...visibility) bool {
	for _, flag := range flags {
		if flag == visibilityHidden {
			return true
		}
	}
	return false
}

func anyUnknown(flags ...visibility) bool {
	for _, flag := range flags {
		if flag == visibilityUnknown {
			return true
		}
	}
	return false
}

func normalizeLogin(segment string) string { return strings.ToLower(strings.TrimLeft(segment, "@")) }

func CanonicalPath(target *url.URL, login string) string {
	canonical := target.Path[:strings.LastIndex(target.Path, "/")+1] + login
	if target.RawQuery != "" {
		canonical += "?" + target.RawQuery
	}
	return canonical
}

var (
	boardEdge   = middleware.EdgePolicy{FreshSec: 5, StaleSec: 5}
	hiddenEdge  = middleware.EdgePolicy{FreshSec: 5, StaleSec: 5, CacheNotFound: true}
	missingEdge = middleware.EdgePolicy{FreshSec: 60, StaleSec: 60, CacheNotFound: true}
)

type publicRefusal struct {
	message string
	policy  *middleware.EdgePolicy
}

func (f *publicRefusal) page(r *web.Request) *web.Response {
	res := web.Abortf(http.StatusNotFound, "%s", f.message)
	if f.policy == nil {
		return res
	}
	return middleware.EdgeShared(r, res, *f.policy)
}

func (f *publicRefusal) data() *web.Response {
	return web.Abortf(http.StatusNotFound, "%s", f.message)
}

func boardLogin(r *web.Request, segment string) (string, *publicRefusal) {
	if services.From(r.Context()).Config.AppEnv != "local" && r.Hostname() != queueHost {
		return "", &publicRefusal{"Not found", &missingEdge}
	}
	login := normalizeLogin(segment)
	if !validate.LoginPattern.MatchString(login) {
		return "", &publicRefusal{channelNotFound, &missingEdge}
	}
	return login, nil
}

type boardChannel struct {
	userID string
	login  string
	name   string
}

type boardRead struct {
	channel   boardChannel
	snapshot  any
	shareable bool
	hidden    bool
}

type boardReader func(ctx context.Context, svc *services.Services, channel boardChannel) boardRead

func lookupChannel(r *web.Request, svc *services.Services, login string) (boardChannel, *publicRefusal) {
	found := svc.Identity().LookupLogin(r.Context(), login)
	switch found.Kind {
	case services.LoginFound:
		return boardChannel{userID: found.Channel.UserID, login: login, name: cmp.Or(found.Channel.DisplayName, found.Channel.Username, login)}, nil
	case services.LoginMissing:
		return boardChannel{}, &publicRefusal{channelNotFound, &missingEdge}
	}
	return boardChannel{}, &publicRefusal{message: channelNotFound}
}

func moduleVisible(ctx context.Context, svc *services.Services, userID, name string) (visibility, contract.ModuleView) {
	rows, err := svc.ListModules(ctx, userID)
	row := services.ModuleRow(rows, name)
	if row == nil {
		return visibilityOf(false, err), contract.ModuleView{}
	}
	return visibilityOf(row.IsEnabled, err), *row
}

func readQueueBoard(ctx context.Context, svc *services.Services, channel boardChannel) boardRead {
	var (
		enabled visibility
		module  contract.ModuleView
		line    playqueue.Snapshot
		lineErr error
		wg      sync.WaitGroup
	)
	wg.Go(func() { enabled, module = moduleVisible(ctx, svc, channel.userID, moduleQueue) })
	wg.Go(func() { line, lineErr = svc.PlayQueue(ctx, channel.userID, maxQueueEntries) })
	wg.Wait()
	if anyHidden(enabled) {
		return boardRead{hidden: true}
	}
	now := time.Now()
	if lineErr != nil {
		return boardRead{channel: channel, snapshot: QueueSnapshot{Playing: []string{}, Entries: []QueueEntry{}, Degraded: true, At: now.UnixMilli()}}
	}
	rules, _ := playqueue.ParseSettings(module.Configs)
	return boardRead{channel: channel, snapshot: QueueSnapshotOf(line, rules, now), shareable: !anyUnknown(enabled)}
}

func requestsOpen(configs map[string]any) bool {
	sr := asMap(configs["sr"])
	return sr["enabled"] != false
}

func readSongBoard(ctx context.Context, svc *services.Services, channel boardChannel) boardRead {
	var (
		enabled  visibility
		module   contract.ModuleView
		pageFlag visibility
		doc      pkgvalkey.SongQueueDoc
		docErr   error
		wg       sync.WaitGroup
	)
	wg.Go(func() { enabled, module = moduleVisible(ctx, svc, channel.userID, moduleName) })
	wg.Go(func() {
		pageOn, pageErr := svc.PublicPageVisible(ctx, channel.userID, services.PageSongQueue)
		pageFlag = visibilityOf(pageOn, pageErr)
	})
	wg.Go(func() { doc, docErr = svc.PublicSongQueueDoc(ctx, channel.userID) })
	wg.Wait()
	if anyHidden(enabled, pageFlag) {
		return boardRead{hidden: true}
	}
	now := time.Now().UnixMilli()
	open := enabled != visibilityUnknown && requestsOpen(asMap(configsOf(module)))
	snapshot := degradedSongQueue(open, now)
	if docErr == nil {
		snapshot = PublicSongQueue(doc, open, now)
	}
	return boardRead{channel: channel, snapshot: snapshot, shareable: docErr == nil && !anyUnknown(enabled, pageFlag)}
}

func boardPage(kind boardKind, read boardReader) web.Handler {
	return func(r *web.Request) *web.Response {
		segment := r.PathValue("user")
		login, refused := boardLogin(r, segment)
		if refused != nil {
			return refused.page(r)
		}
		if segment != login {
			original := *r.URL
			original.Path, original.RawPath = middleware.OriginalPath(r), ""
			return web.Redirect(CanonicalPath(&original, login)).WithStatus(http.StatusPermanentRedirect)
		}
		svc := services.From(r.Context())
		channel, refused := lookupChannel(r, svc, login)
		if refused != nil {
			return refused.page(r)
		}
		result := read(r.Context(), svc, channel)
		if result.hidden {
			return (&publicRefusal{channelNotFound, &hiddenEdge}).page(r)
		}
		builder := boardBuilder{r: r, kind: kind}
		head.Merge(r, builder.head(result.channel))
		page := web.View(kind.view, builder.view(result.channel, result.snapshot))
		if !result.shareable {
			return page
		}
		return middleware.EdgeShared(r, page, boardEdge)
	}
}

func boardData(read boardReader) web.Handler {
	return func(r *web.Request) *web.Response {
		login, refused := boardLogin(r, r.PathValue("user"))
		if refused != nil {
			return refused.data()
		}
		svc := services.From(r.Context())
		channel, refused := lookupChannel(r, svc, login)
		if refused != nil {
			return refused.data()
		}
		result := read(r.Context(), svc, channel)
		if result.hidden {
			return (&publicRefusal{message: channelNotFound}).data()
		}
		return withEdgeHeaders(web.JSON(result.snapshot), result.shareable)
	}
}

func withEdgeHeaders(res *web.Response, shareable bool) *web.Response {
	if !shareable {
		return res.WithHeader("Cache-Control", "no-store")
	}
	return res.
		WithHeader("Cache-Control", "public, max-age=0").
		WithHeader("CDN-Cache-Control", "max-age=2, stale-while-revalidate=2, stale-if-error=30")
}

var (
	QueuePage       = boardPage(queueKind, readQueueBoard)
	QueueData       = boardData(readQueueBoard)
	SongRequestPage = boardPage(songKind, readSongBoard)
	SongRequestData = boardData(readSongBoard)
)
