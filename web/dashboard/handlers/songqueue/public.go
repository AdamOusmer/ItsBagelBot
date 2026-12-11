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

	"ItsBagelBot/internal/domain/validate"
	"ItsBagelBot/pkg/catalog"
	pkgvalkey "ItsBagelBot/pkg/valkey"

	"ItsBagelBot/web/dashboard/handlers/commands"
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
}

type QueueSnapshot struct {
	Open     bool         `json:"open"`
	Total    int64        `json:"total"`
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

func QueueSnapshotOf(line pkgvalkey.QueueSnapshot, readErr error, now int64) QueueSnapshot {
	if readErr != nil {
		return QueueSnapshot{Entries: []QueueEntry{}, Degraded: true, At: now}
	}
	entries := []QueueEntry{}
	for _, member := range line.Members {
		if member.Member != "" && finite(member.Score) {
			entries = append(entries, QueueEntry{Login: member.Member, JoinedAt: int64(member.Score)})
		}
	}
	return QueueSnapshot{Open: line.Open, Total: line.Total, Entries: entries, At: now}
}

func songRowOf(entry pkgvalkey.SongQueueEntry, now int64) SongRow {
	joined := entry.EnqueuedAt
	if joined <= 0 {
		joined = now
	}
	return SongRow{Title: entry.Title, Artists: strings.Join(entry.Artists, ", "), Requester: entry.RequesterName, JoinedAt: joined, Href: spotifyTrackHref(entry.TrackID)}
}

func PublicSongQueue(doc pkgvalkey.SongQueueDoc, open bool, now int64) SongSnapshot {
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

func moduleVisible(ctx context.Context, svc *services.Services, userID, name string) (visibility, map[string]any) {
	rows, err := svc.ListModules(ctx, userID)
	row := commands.ModuleRow(rows, name)
	if row == nil {
		return visibilityOf(false, err), nil
	}
	return visibilityOf(row.IsEnabled, err), asMap(configsOf(*row))
}

func readQueueBoard(ctx context.Context, svc *services.Services, channel boardChannel) boardRead {
	var (
		enabled visibility
		line    pkgvalkey.QueueSnapshot
		lineErr error
		wg      sync.WaitGroup
	)
	wg.Go(func() { enabled, _ = moduleVisible(ctx, svc, channel.userID, moduleQueue) })
	wg.Go(func() { line, lineErr = svc.PublicQueueLine(ctx, channel.userID) })
	wg.Wait()
	if anyHidden(enabled) {
		return boardRead{hidden: true}
	}
	snapshot := QueueSnapshotOf(line, lineErr, time.Now().UnixMilli())
	return boardRead{channel: channel, snapshot: snapshot, shareable: !snapshot.Degraded && !anyUnknown(enabled)}
}

func requestsOpen(configs map[string]any) bool {
	sr := asMap(configs["sr"])
	return sr["enabled"] != false
}

func readSongBoard(ctx context.Context, svc *services.Services, channel boardChannel) boardRead {
	var (
		enabled  visibility
		configs  map[string]any
		pageFlag visibility
		doc      pkgvalkey.SongQueueDoc
		docErr   error
		wg       sync.WaitGroup
	)
	wg.Go(func() { enabled, configs = moduleVisible(ctx, svc, channel.userID, moduleName) })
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
	open := enabled != visibilityUnknown && requestsOpen(configs)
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
