// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package songqueue

import (
	"strconv"
	"strings"

	"go.laravel.com/head"
	"go.laravel.com/web"

	"ItsBagelBot/web/console/kit"
	"ItsBagelBot/web/dashboard/middleware"
)

const (
	maxQueueEntries = 100
	minShare        = 0.04
	queueSite       = "https://queue.itsbagelbot.com"
	webSite         = "https://itsbagelbot.com"
	twitchSite      = "https://www.twitch.tv/"
	longTitle       = 16
	midTitle        = 9
)

type boardKind struct {
	view        string
	page        string
	namespace   string
	kind        string
	pagePath    string
	featurePath string
	attribution string
	maxRows     int
	keys        kindKeys
	liveTexts   []string
}

type kindKeys struct {
	hint, next, nobody, count, col string
}

var (
	queueKind = boardKind{
		view: "public.queue", page: "queue", namespace: "queuePage", kind: "queue", pagePath: "/", featurePath: "/viewer-queue/",
		maxRows: maxQueueEntries, keys: kindKeys{"joinHint", "upNext", "nobodyYet", "inLine", "colViewer"},
		liveTexts: []string{"playingNow", "playsIn", "playsNext", "drawNext"},
	}
	songKind = boardKind{
		view: "public.songqueue", page: "songqueue", namespace: "songPage", kind: "song", pagePath: "/sr/", featurePath: "/song-requests/",
		attribution: "/spotify/spotify-logo-white.svg", maxRows: maxSongRows, keys: kindKeys{"requestHint", "nowPlaying", "nothingPlaying", "inQueue", "colSong"},
	}
)

type boardRow struct {
	Key, Rank, Name, Href, Detail, Face, Wait, Search string
	Share                                             float64
	Next, Playing                                     bool
}

type boardCard struct {
	Label, Value, Href, Meta, Face string
}

type boardLink struct {
	Href, Label string
	External    bool
}

type boardAbout struct {
	Title, Body string
	Links       []boardLink
}

type boardTexts struct {
	Eyebrow, Tagline, Hint, CountLabel, BoardTitle, BoardNote, ColName, ColWait string
	SearchLabel, SearchPlaceholder, SearchClear                                 string
}

type boardView struct {
	kit.Frame
	Kind        string
	Login       string
	ChannelName string
	Path        string
	PollURL     string
	TitleWords  []string
	TitleSize   string
	T           boardTexts
	Next        boardCard
	CountValue  string
	CountStatus string
	CountOpen   bool
	Rows        []boardRow
	Blank       boardRow
	Trouble     bool
	StatusLine  string
	EmptyTitle  string
	EmptyBody   string
	About       boardAbout
	Attribution string
	Config      any
}

type boardConfig struct {
	Locale   string         `json:"locale"`
	Kind     string         `json:"kind"`
	Snapshot any            `json:"snapshot"`
	Texts    map[string]any `json:"texts"`
}

type boardState struct {
	rows     []boardRow
	next     boardCard
	total    string
	open     bool
	degraded bool
	shown    int
	count    int64
}

type boardBuilder struct {
	r    *web.Request
	kind boardKind
}

func (b boardBuilder) t(key string, pairs ...string) string {
	return middleware.Translate(b.r, b.kind.namespace+"."+key, pairs...)
}

func (b boardBuilder) locale() kit.Locale { return middleware.RequestLocale(b.r) }

func (b boardBuilder) number(value int64) string { return kit.FormatInt(value, b.locale()) }

func (b boardBuilder) wait(seconds int64) string {
	return kit.FormatWait(seconds, b.locale(), b.t("justJoined"))
}

func shareOf(waits []int64) []float64 {
	longest := int64(1)
	for _, wait := range waits {
		longest = max(longest, wait)
	}
	shares := make([]float64, len(waits))
	for i, wait := range waits {
		shares[i] = max(minShare, float64(wait)/float64(longest))
	}
	return shares
}

func waitedSeconds(joinedAt, nowMs int64) int64 { return max(0, (nowMs-joinedAt)/1000) }

func titleSize(name string) string {
	switch n := len([]rune(name)); {
	case n > longTitle:
		return "long"
	case n > midTitle:
		return "mid"
	}
	return ""
}

func (b boardBuilder) queueState(snapshot QueueSnapshot) boardState {
	waits := make([]int64, len(snapshot.Entries))
	for i, entry := range snapshot.Entries {
		waits[i] = waitedSeconds(entry.JoinedAt, snapshot.At)
	}
	shares := shareOf(waits)
	state := boardState{total: b.number(snapshot.Total), open: snapshot.Open && !snapshot.Degraded, degraded: snapshot.Degraded, shown: len(snapshot.Entries), count: snapshot.Total}
	for _, player := range snapshot.Playing {
		state.rows = append(state.rows, boardRow{
			Key: "playing:" + player, Name: player, Face: player, Search: strings.ToLower(player), Detail: b.t("playingNow"), Playing: true,
		})
	}
	for i, entry := range snapshot.Entries {
		state.rows = append(state.rows, boardRow{
			Key: "waiting:" + entry.Login, Rank: b.rank(i, snapshot.Random), Name: entry.Login, Face: entry.Login, Search: strings.ToLower(entry.Login),
			Detail: b.turn(entry.Wait), Wait: b.wait(waits[i]), Share: shares[i], Next: i == 0 && !snapshot.Random,
		})
	}
	state.next = b.nextCard(snapshot, waits)
	return state
}

func (b boardBuilder) rank(index int, random bool) string {
	if random {
		return ""
	}
	return strconv.Itoa(index + 1)
}

func (b boardBuilder) turn(wait *int64) string {
	switch {
	case wait == nil:
		return ""
	case *wait < 60:
		return b.t("playsNext")
	}
	return b.t("playsIn", "wait", b.wait(*wait))
}

func (b boardBuilder) nextCard(snapshot QueueSnapshot, waits []int64) boardCard {
	label := b.t(b.kind.keys.next)
	switch {
	case len(snapshot.Entries) == 0:
		return boardCard{Label: label, Value: b.t(b.kind.keys.nobody), Meta: b.t("emptyTitle")}
	case snapshot.Random:
		return boardCard{Label: label, Value: b.t("drawNext")}
	}
	first := snapshot.Entries[0]
	return boardCard{Label: label, Value: first.Login, Meta: b.wait(waits[0]), Face: first.Login}
}

func credit(song SongRow) string {
	parts := []string{}
	for _, part := range []string{song.Artists, song.Requester} {
		if part != "" {
			parts = append(parts, part)
		}
	}
	return strings.Join(parts, " · ")
}

func faceOf(song SongRow, login string) string {
	if song.Requester != "" {
		return song.Requester
	}
	return login
}

func (b boardBuilder) songState(snapshot SongSnapshot, login string) boardState {
	waits := make([]int64, len(snapshot.Up))
	for i, song := range snapshot.Up {
		waits[i] = waitedSeconds(song.JoinedAt, snapshot.At)
	}
	shares := shareOf(waits)
	state := boardState{total: b.number(int64(snapshot.Total)), open: snapshot.Open && !snapshot.Degraded, degraded: snapshot.Degraded, shown: len(snapshot.Up), count: int64(snapshot.Total)}
	for i, song := range snapshot.Up {
		state.rows = append(state.rows, boardRow{
			Key: strconv.Itoa(i), Rank: strconv.Itoa(i + 1), Name: song.Title, Href: song.Href, Detail: credit(song), Face: faceOf(song, login),
			Search: strings.ToLower(song.Title + " " + song.Artists + " " + song.Requester), Wait: b.wait(waits[i]), Share: shares[i], Next: i == 0,
		})
	}
	state.next = boardCard{Label: b.t(b.kind.keys.next), Value: b.t(b.kind.keys.nobody), Meta: b.t("emptyTitle")}
	if current := snapshot.Current; current != nil {
		state.next = boardCard{Label: state.next.Label, Value: current.Title, Href: current.Href, Meta: credit(*current), Face: faceOf(*current, login)}
	}
	return state
}

func (b boardBuilder) state(channel boardChannel, snapshot any) boardState {
	if song, ok := snapshot.(SongSnapshot); ok {
		return b.songState(song, channel.login)
	}
	return b.queueState(snapshot.(QueueSnapshot))
}

func (b boardBuilder) countStatus(state boardState) string {
	switch {
	case state.degraded:
		return b.t("statusUnknown")
	case state.open:
		return b.t("statusOpen")
	}
	return b.t("statusClosed")
}

func (b boardBuilder) statusLine(state boardState) string {
	switch {
	case state.degraded:
		return b.t("degraded")
	case state.count > int64(state.shown):
		return b.t("moreNote", "shown", b.number(int64(state.shown)), "total", b.number(state.count))
	}
	return ""
}

func (b boardBuilder) empty(state boardState) (title, body string) {
	if state.degraded {
		return b.t("degradedTitle"), b.t("degraded")
	}
	return b.t("emptyTitle"), b.t("emptyBody")
}

func (b boardBuilder) about(channel boardChannel) boardAbout {
	ctx := []string{"channel", channel.name}
	webPath := webSite + b.kind.featurePath
	if locale := b.locale(); locale != kit.DefaultLocale {
		webPath = webSite + "/" + string(locale) + b.kind.featurePath
	}
	return boardAbout{
		Title: b.t("aboutTitle", ctx...),
		Body:  b.t("aboutBody", ctx...),
		Links: []boardLink{
			{Href: twitchSite + channel.login, Label: b.t("aboutTwitch", ctx...), External: true},
			{Href: webPath, Label: b.t("aboutLink")},
		},
	}
}

func (b boardBuilder) note(snapshot any) string {
	key := "boardNote"
	if line, ok := snapshot.(QueueSnapshot); ok && line.Random {
		key = "boardNoteRandom"
	}
	return b.t(key, "max", b.number(int64(b.kind.maxRows)))
}

func (b boardBuilder) texts(snapshot any) boardTexts {
	return boardTexts{
		Eyebrow: b.t("eyebrow"), Tagline: b.t("tagline"), Hint: b.t(b.kind.keys.hint), CountLabel: b.t(b.kind.keys.count),
		BoardTitle: b.t("boardTitle"), BoardNote: b.note(snapshot), ColName: b.t(b.kind.keys.col), ColWait: b.t("colWaited"),
		SearchLabel: b.t("searchLabel"), SearchPlaceholder: b.t("searchPlaceholder"), SearchClear: middleware.Translate(b.r, "common.searchClear"),
	}
}

func (b boardBuilder) config(snapshot any) boardConfig {
	texts := map[string]any{}
	for key, source := range map[string]string{
		"justJoined": "justJoined", "degraded": "degraded", "degradedTitle": "degradedTitle", "moreNote": "moreNote",
		"emptyTitle": "emptyTitle", "emptyBody": "emptyBody", "noMatchTitle": "noMatchTitle", "noMatchBody": "noMatchBody",
		"statusOpen": "statusOpen", "statusClosed": "statusClosed", "statusUnknown": "statusUnknown", "nobody": b.kind.keys.nobody,
	} {
		texts[key] = b.t(source)
	}
	for _, key := range b.kind.liveTexts {
		texts[key] = b.t(key)
	}
	return boardConfig{Locale: string(b.locale()), Kind: b.kind.kind, Snapshot: snapshot, Texts: texts}
}

func (b boardBuilder) pageURL(login string) string { return queueSite + b.kind.pagePath + login }

func (b boardBuilder) view(channel boardChannel, snapshot any) boardView {
	state := b.state(channel, snapshot)
	emptyTitle, emptyBody := b.empty(state)
	return boardView{
		Frame: kit.Frame{Page: b.kind.page}, Kind: b.kind.kind, Login: channel.login, ChannelName: channel.name,
		Path: middleware.OriginalPath(b.r), PollURL: strings.TrimRight(middleware.OriginalPath(b.r), "/") + "/data",
		TitleWords: strings.Split(channel.name, " "), TitleSize: titleSize(channel.name), T: b.texts(snapshot),
		Next: state.next, CountValue: state.total, CountStatus: b.countStatus(state), CountOpen: state.open,
		Rows: state.rows, Blank: boardRow{Share: minShare}, Trouble: state.degraded, StatusLine: b.statusLine(state),
		EmptyTitle: emptyTitle, EmptyBody: emptyBody, About: b.about(channel), Attribution: b.kind.attribution, Config: kit.ConfigJSON(b.config(snapshot)),
	}
}

func (b boardBuilder) head(channel boardChannel) head.Head {
	ctx := []string{"channel", channel.name}
	return kit.ChannelPage{
		PageHead:    kit.PageHead{Title: b.t("title", ctx...), Description: b.t("metaDescription", ctx...), URL: b.pageURL(channel.login)},
		Locale:      b.locale(),
		ChannelName: channel.name,
		Login:       channel.login,
	}.Head()
}
