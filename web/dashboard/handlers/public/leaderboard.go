// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package public

import (
	"cmp"
	"context"
	"strings"
	"sync"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/head"
	"go.laravel.com/web"

	"ItsBagelBot/web/dashboard/handlers/public/board"
	"ItsBagelBot/web/dashboard/kit"
	"ItsBagelBot/web/dashboard/middleware"
	"ItsBagelBot/web/dashboard/platform/loginresolver"
	"ItsBagelBot/web/dashboard/platform/rpc"
	"ItsBagelBot/web/dashboard/services"
)

const (
	defaultCurrency   = "points"
	leaderboardPage   = "public.leaderboard"
	minimumCapSeconds = 1
)

type pin struct {
	freezeID string
	live     bool
	set      bool
}

func pinTo(freeze *services.PublicFreeze) pin {
	if freeze != nil {
		return pin{freezeID: freeze.ID, set: true}
	}
	return pin{live: true, set: true}
}

func (p pin) apply(req services.PublicStandingsRequest) services.PublicStandingsRequest {
	req.FreezeID, req.Live = p.freezeID, p.live
	return req
}

func hasStandings(page services.PublicStandingsPage) bool {
	return page.Freeze != nil || len(page.Rows) > 0
}

type standingsReader struct {
	svc    *services.Services
	userID string
	pin    pin
	busy   bool
}

func (s *standingsReader) read(ctx context.Context, req services.PublicStandingsRequest) (services.PublicStandingsPage, error) {
	page, err := s.svc.PublicStandings(ctx, s.userID, s.pin.apply(req))
	if err != nil {
		return page, err
	}
	if !s.pin.set {
		s.pin = pinTo(page.Freeze)
	}
	return page, nil
}

func (s *standingsReader) loginPage(ctx context.Context, req board.PageRequest) (services.PublicStandingsPage, error) {
	stored, err := s.read(ctx, services.PublicStandingsRequest{Limit: req.Limit, Offset: req.Offset, ViewerLogin: req.Query})
	if err != nil || hasStandings(stored) {
		return stored, err
	}
	resolved := s.svc.Identity().ResolveViewer(ctx, req.Query)
	s.busy = resolved.Kind == loginresolver.Busy
	if resolved.Kind != loginresolver.Found {
		return stored, nil
	}
	return s.read(ctx, services.PublicStandingsRequest{Limit: req.Limit, Offset: req.Offset, ViewerID: resolved.Value, ViewerLogin: req.Query})
}

func (s *standingsReader) searchPage(ctx context.Context, req board.PageRequest) (services.PublicStandingsPage, error) {
	switch {
	case req.Query == "":
		return s.read(ctx, services.PublicStandingsRequest{Limit: req.Limit, Offset: req.Offset})
	case !board.IsSearchable(req.Query):
		return services.PublicStandingsPage{}, nil
	case board.IsViewerID(req.Query):
		return s.read(ctx, services.PublicStandingsRequest{Limit: req.Limit, Offset: req.Offset, ViewerID: req.Query})
	}
	return s.loginPage(ctx, req)
}

func (s *standingsReader) fetch(ctx context.Context, req board.PageRequest) (board.PageReply, error) {
	page, err := s.searchPage(ctx, req)
	return board.PageReply{Rows: page.Rows, Total: page.Total}, err
}

type standing struct {
	podium []services.PublicStanding
	freeze *services.PublicFreeze
	view   board.View
	busy   bool
}

type boardQuery struct {
	svc    *services.Services
	userID string
	params board.Params
}

func (q boardQuery) standings(ctx context.Context, podium *services.PublicStandingsPage) (standing, error) {
	svc, userID := q.svc, q.userID
	reader := &standingsReader{svc: svc, userID: userID}
	if podium != nil {
		reader.pin = pinTo(podium.Freeze)
	}
	view, err := board.Load(ctx, q.params, reader.fetch)
	if err != nil {
		return standing{}, err
	}
	top := podium
	if top == nil {
		fetched, err := svc.PublicStandings(ctx, userID, reader.pin.apply(services.PublicStandingsRequest{Limit: board.PodiumSize}))
		if err != nil {
			return standing{}, err
		}
		top = &fetched
	}
	return standing{podium: top.Rows, freeze: top.Freeze, view: view, busy: reader.busy}, nil
}

func (q boardQuery) pinned(ctx context.Context) (standing, error) {
	podium, err := q.svc.PublicStandings(ctx, q.userID, services.PublicStandingsRequest{Limit: board.PodiumSize})
	if err != nil {
		return standing{}, err
	}
	result, err := q.standings(ctx, &podium)
	if err != nil && rpc.CodeOf(err) == rpc.CodeConflict {
		return q.standings(ctx, nil)
	}
	return result, err
}

type standings struct {
	currencyName string
	podium       []services.PublicStanding
	view         board.View
	freeze       *services.PublicFreeze
	degraded     bool
	busy         bool
}

func emptyStandings(params board.Params, degraded bool) standings {
	return standings{currencyName: defaultCurrency, podium: []services.PublicStanding{}, view: board.Empty(params), degraded: degraded}
}

func (q boardQuery) load(ctx context.Context, loyalty loyaltyRead) standings {
	if loyalty.err != nil {
		return emptyStandings(q.params, true)
	}
	result, err := q.pinned(ctx)
	if err != nil {
		return emptyStandings(q.params, true)
	}
	name := loyalty.view.PointsName
	if name == "" {
		name = defaultCurrency
	}
	return standings{currencyName: name, podium: result.podium, view: result.view, freeze: result.freeze, busy: result.busy}
}

type loyaltyRead struct {
	view services.PublicLoyalty
	err  error
}

func parallel(tasks ...func()) {
	var wg sync.WaitGroup
	for _, task := range tasks {
		wg.Add(1)
		go func() {
			defer wg.Done()
			task()
		}()
	}
	wg.Wait()
}

func readVisibility(ctx context.Context, svc *services.Services, userID string, page services.Page) *bool {
	visible, err := svc.PublicPageVisible(ctx, userID, page)
	if err != nil {
		return nil
	}
	return &visible
}

func isFalse(flag *bool) bool { return flag != nil && !*flag }

func hasWinnerSection(giveaways services.PublicGiveaways) bool {
	return len(giveaways.Winners) > 0 || giveaways.Degraded
}

type features struct {
	boardVisible *bool
	commandsPage *bool
	showStandin  bool
	standings    standings
	giveaways    services.PublicGiveaways
}

func publicFeatures(ctx context.Context, svc *services.Services, channel directoryChannel, params board.Params) (features, bool) {
	var f features
	var loyalty loyaltyRead
	parallel(
		func() { f.boardVisible = readVisibility(ctx, svc, channel.userID, services.PageLeaderboard) },
		func() { f.commandsPage = readVisibility(ctx, svc, channel.userID, services.PageCommands) },
		func() { loyalty.view, loyalty.err = svc.PublicLoyalty(ctx, channel.userID) },
	)
	if isFalse(f.boardVisible) {
		return f, false
	}
	f.showStandin = loyalty.err != nil || loyalty.view.Enabled
	parallel(
		func() {
			f.standings = emptyStandings(params, false)
			if f.showStandin {
				f.standings = boardQuery{svc: svc, userID: channel.userID, params: params}.load(ctx, loyalty)
			}
		},
		func() {
			f.giveaways = services.PublicGiveaways{Winners: []services.PublicGiveawayWinner{}, Degraded: true}
			if f.boardVisible != nil {
				f.giveaways = svc.PublicGiveawayWinners(ctx, channel.userID)
			}
		},
	)
	return f, f.showStandin || hasWinnerSection(f.giveaways)
}

type directoryChannel struct {
	userID      string
	login       string
	channelName string
}

func devEnvironment(r *web.Request) bool { return config.From(r).App.Env == config.Local }

func searchOf(location string) string {
	_, search, found := strings.Cut(location, "?")
	if !found {
		return ""
	}
	return "?" + search
}

func enter(r *web.Request, e *edge) (string, *web.Response) {
	if !devEnvironment(r) && kit.SeoHostOf(r.Hostname()) != kit.SeoLeaderboard {
		return "", notFound(r, *e, edgeMissing)
	}
	segment := r.PathValue("user")
	login := normalizeLogin(segment)
	if !isLogin(login) {
		return "", notFound(r, *e, edgeMissing)
	}
	e.tag = leaderboardTag(login)
	if redirect := canonicalRedirect(r, segment, login); redirect != nil {
		return "", redirect
	}
	return login, nil
}

func canonicalRedirect(r *web.Request, segment, login string) *web.Response {
	spelled := segment == login || segment == "@"+login
	canonical := board.CanonicalLocation(r.URL.EscapedPath(), board.ParseQuery(r.URL.RawQuery))
	if spelled && canonical == "" {
		return nil
	}
	search := searchOf(canonical)
	if canonical == "" && r.URL.RawQuery != "" {
		search = "?" + r.URL.RawQuery
	}
	path := r.URL.EscapedPath()
	if !spelled {
		path = "/" + login
	}
	return redirectTo(path + search)
}

func (e *edge) capAtFreeze(freeze *services.PublicFreeze) {
	if freeze == nil {
		return
	}
	remaining := time.Until(time.UnixMilli(freeze.ExpiresAt)) / time.Second
	e.capSec, e.capped = max(minimumCapSeconds, int(remaining)), true
}

func leaderboard(r *web.Request) *web.Response {
	svc := services.From(r.Context())
	e := edge{ttl: leaderboardTTL}
	login, early := enter(r, &e)
	if early != nil {
		return early
	}
	params := board.ParamsOf(board.ParseQuery(r.URL.RawQuery))
	found := svc.Identity().LookupLogin(r.Context(), login)
	if found.Kind != services.LoginFound {
		outcome := edgeOutcome("")
		if found.Kind == services.LoginMissing {
			outcome = edgeMissing
		}
		return notFound(r, e, outcome)
	}
	channel := directoryChannel{userID: found.Channel.UserID, login: login, channelName: cmp.Or(found.Channel.DisplayName, found.Channel.Username, login)}
	f, visible := publicFeatures(r.Context(), svc, channel, params)
	if !visible {
		return notFound(r, e, edgeHidden)
	}
	degraded := f.standings.degraded || f.standings.busy || f.giveaways.Degraded
	e.outcome = pageOutcome(degraded, f.boardVisible, f.commandsPage)
	e.capAtFreeze(f.standings.freeze)
	builder := lbBuilder{r: r, locale: middleware.RequestLocale(r)}
	head.Merge(r, builder.head(channel, f.showStandin))
	return e.apply(r, web.View(leaderboardPage, builder.view(channel, f)))
}
