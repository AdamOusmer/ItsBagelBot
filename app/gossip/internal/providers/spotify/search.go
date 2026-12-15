// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package spotify

import (
	"cmp"
	"context"
	"slices"
	"strings"
	"unicode/utf8"

	gossiprpc "ItsBagelBot/internal/domain/rpc/gossip"
	"ItsBagelBot/pkg/monitor"

	"go.uber.org/zap"
)

const maxTextSearchRequests = 4

type textSearchRequest struct {
	raw   matchText
	limit int
}

type textSearch struct {
	api       *api
	token     accessToken
	remaining int
	paginated bool
	sent      map[searchLookup]bool
	query     textQuery
	prior     []catalogTrack
	seen      int
	pool      []catalogTrack
	byID      map[string]int
	attempts  []string
	best      rankedWindow
	scorer    windowScorer
	name      string
}

type searchLookup struct {
	text   string
	offset int
}

type textQuery struct {
	raw      matchText
	sources  []sourceWords
	fields   []searchFields
	cleanup  []searchFields
	explicit []searchCandidate
	hints    []searchCandidate
}

func prepareTextQuery(raw matchText, plan []searchCandidate) textQuery {
	q := textQuery{raw: raw}
	source := raw.sourceWords()
	q.sources = source.variants()
	for i, words := range q.sources {
		v := queryVariant{words: words.words, titleOnly: source.allowsTitleOnly(i)}
		q.fields = append(q.fields, v.interpretations()...)
	}
	if alternate := raw.withoutChatSuffix(); alternate != raw {
		words := alternate.sourceWords().variants()
		v := queryVariant{words: words[len(words)-1].words, titleOnly: raw.emoteTitleOnly(alternate)}
		q.cleanup = v.interpretations()
		q.sources = append(q.sources, words...)
	}
	return q.withLookups(plan)
}

func (q textQuery) withLookups(plan []searchCandidate) textQuery {
	for _, candidate := range plan {
		if candidate.operators {
			q.cleanup = nil
			q.fields = []searchFields{candidate.fields()}
			q.explicit = []searchCandidate{candidate}
			return q
		}
		if !candidate.hasFields() {
			continue
		}
		q.fields = append(q.fields, candidate.fields())
		if candidate.inferred {
			q.hints = append(q.hints, candidate)
			continue
		}
		q.explicit = append(q.explicit, candidate)
	}
	return q
}

func (q textQuery) constrained() bool {
	return len(q.explicit) > 0 && q.explicit[0].operators
}

func (s sourceWords) allowsTitleOnly(variant int) bool {
	if variant == 0 {
		return true
	}
	content := s.words.contentRange()
	return fillerAllowsTitle(s.words[:content.start], s.words[content.end:])
}

func (p *api) searchText(ctx context.Context, tok accessToken, request textSearchRequest) (gossiprpc.SpotifySearchReply, error) {
	plan := planTextSearch(request.raw)
	s := textSearch{
		api: p, token: tok, remaining: maxTextSearchRequests,
		sent: make(map[searchLookup]bool), byID: make(map[string]int), name: viaText,
		scorer: windowScorer{credits: &creditMemo{matches: make(map[creditIdentity]artistMatch), queries: make(map[phraseSlice]artistQuery)}},
	}
	if len(plan) == 0 {
		return s.reply(request.limit), nil
	}
	s.query = prepareTextQuery(request.raw, plan)
	if len(s.query.hints) > 0 {
		plan = slices.DeleteFunc(plan, func(c searchCandidate) bool { return c.inferred })
	}
	err := s.resolve(ctx, plan)
	reply := s.reply(request.limit)
	if err == nil {
		s.logDecision(ctx, reply)
	}
	return reply, err
}

var refusalReasons = map[matchQuality]string{
	blockedRecording: "unasked_version",
	fallbackMatch:    "unasked_version",
	partialMatch:     "partial_artist",
	fuzzyMatch:       "low_confidence",
}

func (s *textSearch) logDecision(ctx context.Context, reply gossiprpc.SpotifySearchReply) {
	log := monitor.TxnLogger(ctx, s.api.log)
	if len(reply.Tracks) == 0 {
		log.Info("spotify search refused", s.refusalFields()...)
		return
	}
	picked := s.best.top()
	fields := append(s.decisionFields(),
		zap.String("track_id", picked.track.track.ID),
		zap.String("via", s.name),
		zap.Bool("alternate", picked.score.quality == alternateMatch),
		zap.Bool("recommended", picked.track.recommended),
		zap.Int("edits", picked.score.edits()))
	log.Info("spotify search matched", fields...)
}

func (s *textSearch) decisionFields() []zap.Field {
	score := s.best.top().score
	return []zap.Field{
		zap.Int("searches", len(s.attempts)),
		zap.Int("unique_tracks", len(s.pool)),
		zap.Int("title_points", score.evidence.title),
		zap.Int("artist_points", score.evidence.credit),
		zap.Int("provider_points", score.evidence.provider),
		zap.Int("identity", score.identity()),
		zap.Int("runner_up", s.best.runnerUp),
		zap.String("rejected_id", s.best.rejected.id),
		zap.String("rejected_reason", s.best.rejected.reason),
		zap.Int("rejected_points", s.best.rejected.points),
		zap.Int("lead", s.best.lead()),
	}
}

func (s *textSearch) refusalReason() string {
	if s.best.ambiguous {
		return "ambiguous"
	}
	if len(s.pool) == 0 {
		return "no_results"
	}
	if s.best.top().score.quality == noMatch {
		return cmp.Or(s.best.rejected.reason, "no_match")
	}
	return cmp.Or(refusalReasons[s.best.top().score.quality], "no_match")
}

func (s *textSearch) refusalFields() []zap.Field {
	top := s.best.top()
	fields := append(s.decisionFields(),
		zap.String("broadcaster", s.token.broadcaster),
		zap.String("query", string(s.query.raw)),
		zap.String("reason", s.refusalReason()),
		zap.Int("tracks_seen", s.seen),
		zap.Strings("lookups", s.attempts),
		zap.Bool("ambiguous", s.best.ambiguous))
	if top.track.track.ID != "" {
		fields = append(fields, zap.String("closest", top.track.track.Name+" - "+strings.Join(top.track.artistNames, ", ")))
	}
	for i, track := range s.pool[:min(3, len(s.pool))] {
		key := []string{"first_result", "second_result", "third_result"}[i]
		fields = append(fields, zap.String(key, track.track.Name+" - "+strings.Join(track.artistNames, ", ")))
	}
	return fields
}

func (s *textSearch) resolve(ctx context.Context, plan []searchCandidate) error {
	done, err := s.runPlan(ctx, plan)
	if done || err != nil {
		return err
	}
	if s.remaining == 0 {
		return nil
	}
	recovery := s.recoveryPlan()
	if retry, ok := s.catalogRetry(); ok {
		recovery = slices.Insert(recovery, 0, retry)
	}
	_, err = s.runPlan(ctx, recovery)
	return err
}

func (s *textSearch) runPlan(ctx context.Context, plan []searchCandidate) (bool, error) {
	for _, candidate := range plan {
		if !candidate.validLookup() || s.used(candidate) {
			continue
		}
		done, err := s.attempt(ctx, candidate)
		if shouldStop(done, err) || s.remaining == 0 {
			return done, err
		}
	}
	return false, nil
}

func (c searchCandidate) validLookup() bool {
	return c.q != "" && utf8.RuneCountInString(c.q) <= 250
}

func shouldStop(done bool, err error) bool { return done || err != nil }

func (s *textSearch) used(candidate searchCandidate) bool {
	return s.sent[searchLookup{candidate.q, candidate.offset}]
}

func (s *textSearch) attempt(ctx context.Context, candidate searchCandidate) (bool, error) {
	window, err := s.fetch(ctx, candidate)
	if err != nil {
		return false, err
	}
	ranked := s.rankIntent()
	s.confirmArtists(ranked, candidate, window)
	s.best = ranked
	if slices.ContainsFunc(window, ranked.top().track.sameID) {
		s.name = candidate.name
	}
	if s.canPaginate(candidate, window) && ranked.unaskedVersion() {
		return s.nextPage(ctx, candidate)
	}
	return !candidate.checkPlain && ranked.decisive(candidate, window), nil
}

func (s *textSearch) rankIntent() rankedWindow {
	ranked := s.scorer.rank(s.pool, s.query.fields)
	if len(s.query.cleanup) > 0 && ranked.top().score.quality != exactMatch {
		clean := s.scorer.rank(s.pool, s.query.cleanup)
		if clean.top().score.compare(ranked.top().score) > 0 {
			ranked = clean
		}
	}
	return ranked
}

func (s *textSearch) canPaginate(candidate searchCandidate, window []catalogTrack) bool {
	if s.paginated || s.remaining == 0 {
		return false
	}
	return len(window) >= maxSearchLimit && candidate.startsPageSearch()
}

func (c searchCandidate) startsPageSearch() bool {
	return c.offset == 0 && !c.checkPlain
}

func (w rankedWindow) unaskedVersion() bool {
	top := w.top().score
	if top.quality == alternateMatch && top.preference >= studioPreference {
		return false
	}
	if top.quality == exactMatch {
		return false
	}
	return slices.ContainsFunc(w.matches, func(m windowMatch) bool {
		return m.score.unaskedVersion()
	})
}

func (s matchScore) unaskedVersion() bool {
	if s.quality < blockedRecording || s.quality > fallbackMatch {
		return false
	}
	return s.artist.level == artistNone || s.artist.exact()
}

func (s *textSearch) nextPage(ctx context.Context, candidate searchCandidate) (bool, error) {
	s.paginated = true
	candidate.offset = maxSearchLimit
	return s.attempt(ctx, candidate)
}

func (s *textSearch) fetch(ctx context.Context, candidate searchCandidate) ([]catalogTrack, error) {
	s.remaining--
	s.sent[searchLookup{candidate.q, candidate.offset}] = true
	window, err := s.api.runSearch(ctx, s.token, candidate)
	s.prior = s.pool
	s.seen += len(window)
	s.attempts = append(s.attempts, candidate.q)
	focused := candidate.directFilter() && singleSong(window)
	for _, track := range window {
		pooled := s.collect(track)
		if focused {
			pooled.filters = append(pooled.filters, candidate.fields())
		}
	}
	s.scorer.parts = s.pool
	return window, err
}

func (s *textSearch) confirmArtists(ranked rankedWindow, candidate searchCandidate, window []catalogTrack) {
	if ranked.ambiguous {
		return
	}

	for i := range ranked.matches {
		match := &ranked.matches[i]
		if !slices.ContainsFunc(window, match.track.sameID) {
			continue
		}
		if s.confirmsPartial(*match, candidate, window) || match.confirmsFuzzyArtist(candidate.confirmCredit, window, s.prior) {
			match.score.confirmed = true
		}
	}

}

func (s *textSearch) confirmsPartial(match windowMatch, candidate searchCandidate, window []catalogTrack) bool {
	if match.score.quality != partialMatch || len(candidate.confirmCredit) == 0 {
		return false
	}
	top := s.best.top()
	if top.score.quality != partialMatch || !sameCompact(match.credit(), top.credit()) {
		return false
	}
	if !sameCompact(match.credit(), candidate.confirmCredit) || !match.sameTitleAndCorrections(top.track) {
		return false
	}
	return !match.competingPartialCredit(s.pool) && !slices.ContainsFunc(window, match.matchesOtherFuzzyCredit)
}

func (m windowMatch) confirmsFuzzyArtist(credit matchPhrase, window, prior []catalogTrack) bool {
	if m.score.quality != fuzzyMatch || m.score.artist.edits == 0 {
		return false
	}
	if slices.ContainsFunc(window, m.matchesOtherFuzzyCredit) {
		return false
	}
	if len(credit) == 0 {
		return slices.ContainsFunc(prior, m.sameTitleAndCorrections)
	}
	return m.score.title.edits == 0 && sameCompact(m.credit(), credit)
}

func (s *textSearch) reply(limit int) gossiprpc.SpotifySearchReply {
	reply := gossiprpc.SpotifySearchReply{ResolvedAs: viaText}
	if !s.canReply() {
		return reply
	}
	reply.ResolvedAs = s.name
	reply.Tracks = s.best.tracks()
	return truncateTracks(reply, limit)
}

func (s *textSearch) canReply() bool {
	top := s.best.top()
	if s.query.constrained() {
		return top.score.quality == exactMatch
	}
	if !s.best.confident() {
		return false
	}
	switch top.score.quality {
	case alternateMatch:
		return true
	case fallbackMatch:
		return !s.scorer.competingPart(top.track, top.score.title) && s.used(top.originalCandidate(s.query))
	case fuzzyMatch:
		return !s.best.ambiguous
	case partialMatch:
		return top.score.shorthandArtist()
	default:
		return top.score.quality > partialMatch
	}
}

func (s matchScore) shorthandArtist() bool {
	return s.confirmed || len(s.fields.artist.withoutArticle()) == 1
}

func (w rankedWindow) tracks() []gossiprpc.SpotifyTrack {
	quality := w.top().score.quality
	var tracks []gossiprpc.SpotifyTrack
	for _, m := range w.matches {
		if m.score.quality != quality {
			break
		}
		tracks = append(tracks, m.track.track)
	}
	return tracks
}

func singleSong(window []catalogTrack) bool {
	if len(window) == 0 {
		return false
	}
	first := windowMatch{track: window[0]}
	for _, t := range window[1:] {
		if !first.sameSong(windowMatch{track: t}) {
			return false
		}
	}
	return true
}

func (c searchCandidate) directFilter() bool {
	if c.corrected || c.offset != 0 {
		return false
	}
	return c.song != "" && c.artist != ""
}

func (s *textSearch) collect(track catalogTrack) *catalogTrack {
	id := track.track.ID
	idx, exists := s.byID[id]
	if !exists {
		idx = len(s.pool)
		s.byID[id] = idx
		s.pool = append(s.pool, track)
	}
	pooled := &s.pool[idx]
	pooled.recommended = pooled.recommended || track.recommended
	return pooled
}

func (w rankedWindow) decisive(c searchCandidate, window []catalogTrack) bool {
	top := w.top()
	if top.score.quality == exactMatch || top.score.confirmed {
		return true
	}
	if !c.corrected || w.ambiguous {
		return false
	}
	if top.score.quality != fuzzyMatch || !w.confident() {
		return false
	}
	return slices.ContainsFunc(window, top.track.sameID) && !slices.ContainsFunc(window, top.matchesOtherFuzzyCredit)
}
