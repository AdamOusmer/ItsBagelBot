// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package public

import (
	"net/url"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/head"
	"go.laravel.com/web"

	"ItsBagelBot/pkg/tmpl"
	"ItsBagelBot/web/dashboard/handlers/public/board"
	"ItsBagelBot/web/dashboard/kit"
	"ItsBagelBot/web/dashboard/middleware"
	"ItsBagelBot/web/dashboard/services"
)

const (
	leaderboardSite = "https://leaderboard.itsbagelbot.com/"
	longTitle       = 16
	midTitle        = 9
	isoLayout       = "2006-01-02T15:04:05.000Z"
	clockOffset     = 11
	clockWidth      = 5
	podiumFirst     = 1
)

var podiumOrder = []int{1, 0, 2}

type lbSpot struct {
	Rank                          int
	Name, Points, Hours, Currency string
	Face                          kit.Face
	First                         bool
}

type lbRow struct {
	Rank, Name, Art, Hours, Points string
	Share                          float64
}

type lbFrozen struct {
	Before, After, ISO, Clock string
}

type lbWinner struct {
	Prize, Login, ISO, Date string
}

type lbPager struct {
	Label, PrevHref, NextHref  string
	PrevDisabled, NextDisabled bool
}

type lbView struct {
	kit.Frame
	ChannelName, Login, Path, Currency, Query string
	TitleWords                                []string
	TitleSize                                 string
	ShowStandings, CommandsPage, Degraded     bool
	ChannelHref                               string
	Frozen                                    *lbFrozen
	Podium                                    []lbSpot
	Rows                                      []lbRow
	ResultsLine                               string
	Pager                                     lbPager
	EmptyTitle, EmptyBody                     string
	Winners                                   []lbWinner
	WinnersDegraded, ShowWinners              bool
}

type lbBuilder struct {
	r      *web.Request
	locale kit.Locale
}

func (b lbBuilder) t(key msgKey, pairs ...string) string {
	return middleware.Translate(b.r, string(key), pairs...)
}

func (b lbBuilder) number(value int) string { return kit.FormatInt(int64(value), b.locale) }

func titleSize(name string) string {
	switch n := len([]rune(name)); {
	case n > longTitle:
		return "long"
	case n > midTitle:
		return "mid"
	}
	return ""
}

func viewerName(b lbBuilder, viewer services.PublicStanding) string {
	return cmpOr(viewer.ViewerName, cmpOr(viewer.ViewerLogin, b.t("leaderboard.anonymousViewer")))
}

func artName(viewer services.PublicStanding) string {
	return cmpOr(viewer.ViewerLogin, viewer.ViewerID)
}

func pointsShare(points, top string) float64 {
	topValue, err := strconv.ParseFloat(top, 64)
	if err != nil || topValue <= 0 {
		return 0
	}
	value, _ := strconv.ParseFloat(points, 64)
	return max(minShare, value/topValue)
}

func (b lbBuilder) spots(podium []services.PublicStanding, currency string) []lbSpot {
	spots := []lbSpot{}
	for _, index := range podiumOrder {
		if index >= len(podium) {
			continue
		}
		viewer, rank := podium[index], index+1
		size := 84
		if rank == podiumFirst {
			size = 110
		}
		spots = append(spots, lbSpot{
			Rank: rank, Name: viewerName(b, viewer), Points: kit.FormatCount(viewer.Points, b.locale),
			Hours:    kit.FormatHours(viewer.WatchSeconds, b.locale) + " " + b.t("leaderboard.watchUnit"),
			Currency: currency, Face: kit.IdleFace(artName(viewer), size, ""), First: rank == podiumFirst,
		})
	}
	return spots
}

func (b lbBuilder) rows(rows []services.PublicStanding, top string) []lbRow {
	out := make([]lbRow, 0, len(rows))
	for _, viewer := range rows {
		rank := ""
		if viewer.Rank > 0 {
			rank = strconv.FormatInt(viewer.Rank, 10)
		}
		out = append(out, lbRow{
			Rank: rank, Name: viewerName(b, viewer), Art: artName(viewer), Hours: kit.FormatHours(viewer.WatchSeconds, b.locale),
			Points: kit.FormatCount(viewer.Points, b.locale), Share: pointsShare(viewer.Points, top),
		})
	}
	return out
}

type emptyState struct {
	query      string
	degraded   bool
	busy       bool
	podiumSize int
}

type emptyCopy struct{ title, body msgKey }

func (s emptyState) lines() (emptyCopy, bool) {
	switch {
	case s.degraded:
		return emptyCopy{}, false
	case s.query != "" && s.busy:
		return emptyCopy{"noMatchesTitle", "searchBusyBody"}, true
	case s.query != "":
		return emptyCopy{"noMatchesTitle", "noMatchesBody"}, true
	case s.podiumSize == 0:
		return emptyCopy{"emptyTitle", "emptyBody"}, true
	case s.podiumSize == 1:
		return emptyCopy{body: "soloNote"}, true
	}
	return emptyCopy{body: "podiumOnlyNote"}, true
}

func boardHref(query string, page int, path string) string {
	parts := []string{}
	if query != "" {
		parts = append(parts, "q="+url.QueryEscape(query))
	}
	if page > 1 {
		parts = append(parts, "page="+strconv.Itoa(page))
	}
	if len(parts) == 0 {
		return path
	}
	return path + "?" + strings.Join(parts, "&")
}

func splitAtVar(s, name string) (before, after string) {
	var parts [2]strings.Builder
	side := 0
	for _, tok := range tmpl.Lex(s) {
		if side == 0 && isVar(tok, name) {
			side = 1
			continue
		}
		parts[side].WriteString(tokenText(tok))
	}
	return parts[0].String(), parts[1].String()
}

func isVar(tok tmpl.Token, name string) bool { return tok.Kind == tmpl.KindVar && tok.Name == name }

func tokenText(tok tmpl.Token) string {
	if tok.Kind == tmpl.KindLiteral {
		return tok.Text
	}
	return tok.Raw
}

func (b lbBuilder) frozen(freeze *services.PublicFreeze) *lbFrozen {
	if freeze == nil {
		return nil
	}
	iso := time.UnixMilli(freeze.AsOf).UTC().Format(isoLayout)
	before, after := splitAtVar(b.t("leaderboard.frozen"), "time")
	return &lbFrozen{Before: before, After: after, ISO: iso, Clock: iso[clockOffset : clockOffset+clockWidth]}
}

func (b lbBuilder) winners(winners []services.PublicGiveawayWinner) []lbWinner {
	out := make([]lbWinner, 0, len(winners))
	for _, winner := range winners {
		moment := time.UnixMilli(winner.WonAt).UTC()
		out = append(out, lbWinner{
			Prize: winner.Prize, ISO: moment.Format(isoLayout), Date: moment.Format("Jan 2, 2006, 3:04 PM"),
			Login: cmpOr(winner.Login, b.t("giveaways.emptyCell")),
		})
	}
	return out
}

func (b lbBuilder) results(view board.View) string {
	if len(view.Rows) == 0 {
		return b.t("leaderboard.resultsNone")
	}
	key := msgKey("leaderboard.resultsRange")
	if view.Query != "" {
		key = "leaderboard.resultsMatches"
	}
	return b.t(key, "from", b.number(view.Range.From), "to", b.number(view.Range.To), "total", b.number(view.Range.Total))
}

func (b lbBuilder) pager(view board.View) lbPager {
	path := middleware.OriginalPath(b.r)
	return lbPager{
		Label:    b.t("leaderboard.pageOf", "page", b.number(view.Page), "pages", b.number(view.Pages)),
		PrevHref: boardHref(view.Query, view.Page-1, path), NextHref: boardHref(view.Query, view.Page+1, path),
		PrevDisabled: view.Page <= 1, NextDisabled: view.Page >= view.Pages,
	}
}

func (b lbBuilder) view(channel directoryChannel, f features) lbView {
	standings := f.standings
	view := standings.view
	top := "0"
	if len(standings.podium) > 0 {
		top = standings.podium[0].Points
	}
	result := lbView{
		Frame: kit.Frame{Page: "leaderboard"}, ChannelName: channel.channelName, Login: channel.login, Path: middleware.OriginalPath(b.r),
		Currency: standings.currencyName, Query: view.Query, TitleWords: strings.Split(channel.channelName, " "), TitleSize: titleSize(channel.channelName),
		ShowStandings: f.showStandin, CommandsPage: f.commandsPage == nil || *f.commandsPage, Degraded: standings.degraded,
		ChannelHref: commandsSite + channel.login, Frozen: b.frozen(standings.freeze),
		Podium: b.spots(standings.podium, standings.currencyName), Rows: b.rows(view.Rows, top),
		ResultsLine: b.results(view), Pager: b.pager(view), Winners: b.winners(f.giveaways.Winners),
		WinnersDegraded: f.giveaways.Degraded,
	}
	result.ShowWinners = len(result.Winners) > 0 || (!result.ShowStandings && result.WinnersDegraded)
	state := emptyState{query: view.Query, degraded: standings.degraded, busy: standings.busy, podiumSize: len(standings.podium)}
	if lines, ok := state.lines(); ok {
		if lines.title != "" {
			result.EmptyTitle = b.t("leaderboard." + lines.title)
		}
		result.EmptyBody = b.t("leaderboard."+lines.body, "channel", channel.channelName)
	}
	return result
}

func (b lbBuilder) head(channel directoryChannel, showStandings bool) head.Head {
	ctx := []string{"channel", channel.channelName}
	title, description := channel.channelName, b.t("giveaways.history", ctx...)
	if showStandings {
		title, description = b.t("leaderboard.title", ctx...), b.t("leaderboard.metaDescription", ctx...)
	}
	return kit.PageHead{Title: title, Description: description, URL: leaderboardSite + channel.login}.Head()
}
