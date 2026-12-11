// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package board

import (
	"context"
	"net/url"
	"regexp"
	"strconv"
	"strings"

	"ItsBagelBot/internal/domain/validate"
	"ItsBagelBot/pkg/importer"

	"ItsBagelBot/web/dashboard/services"
)

const (
	PageSize       = 15
	PodiumSize     = 3
	maxQueryLength = 25
	maxIDLength    = 20
	maxPages       = 399
	maxPageDigits  = 6
)

var (
	digits    = regexp.MustCompile(`^\d+$`)
	pageDigit = regexp.MustCompile(`^\d{1,6}$`)
	leading   = regexp.MustCompile(`^(?:@|` + importer.ReSpace + `)+`)
)

type Params struct {
	Query string
	Page  int
}

type PageRequest struct {
	Limit  int
	Offset int
	Query  string
}

type PageReply struct {
	Rows  []services.PublicStanding
	Total int
}

type Range struct {
	From  int `json:"from"`
	To    int `json:"to"`
	Total int `json:"total"`
}

type View struct {
	Query string                    `json:"query"`
	Page  int                       `json:"page"`
	Pages int                       `json:"pages"`
	Rows  []services.PublicStanding `json:"rows"`
	Range Range                     `json:"range"`
}

type FetchPage func(ctx context.Context, req PageRequest) (PageReply, error)

func IsViewerID(query string) bool { return digits.MatchString(query) }

func IsSearchable(query string) bool {
	if IsViewerID(query) {
		return len(query) <= maxIDLength
	}
	return validate.LoginPattern.MatchString(query)
}

func cleanText(typed string) string {
	login := strings.Map(func(r rune) rune {
		if r >= 'A' && r <= 'Z' {
			return r + ('a' - 'A')
		}
		return r
	}, typed)
	if validate.LoginPattern.MatchString(login) {
		return login
	}
	return truncateUnits(typed, maxQueryLength+1)
}

func truncateUnits(text string, n int) string {
	units := 0
	for i, r := range text {
		width := 1
		if r > 0xFFFF {
			width = 2
		}
		if units+width > n {
			return text[:i]
		}
		units += width
	}
	return text
}

func CleanQuery(raw string) string {
	typed := importer.TrimJS(leading.ReplaceAllString(raw, ""))
	if IsViewerID(typed) {
		return truncateUnits(strings.TrimLeft(typed, "0"), maxIDLength+1)
	}
	return cleanText(typed)
}

func cleanPage(raw string) int {
	if raw == "" || !pageDigit.MatchString(raw) {
		return 1
	}
	number, _ := strconv.Atoi(raw)
	return min(max(number, 1), maxPages)
}

type pair struct{ key, value string }

type Query []pair

func ParseQuery(raw string) Query {
	var pairs Query
	for _, part := range strings.Split(raw, "&") {
		if part == "" {
			continue
		}
		key, value, _ := strings.Cut(part, "=")
		k, kErr := url.QueryUnescape(key)
		v, vErr := url.QueryUnescape(value)
		if kErr != nil || vErr != nil {
			k, v = key, value
		}
		pairs = append(pairs, pair{k, v})
	}
	return pairs
}

func (q Query) lookup(key string) (string, bool) {
	for _, p := range q {
		if p.key == key {
			return p.value, true
		}
	}
	return "", false
}

func (q Query) Get(key string) string {
	value, _ := q.lookup(key)
	return value
}

func ParamsOf(query Query) Params {
	return Params{Query: CleanQuery(query.Get("q")), Page: cleanPage(query.Get("page"))}
}

func (q Query) has(want pair) bool {
	got, present := q.lookup(want.key)
	if want.value == "" {
		return !present
	}
	return present && got == want.value
}

func pagingPairs(params Params) (pair, pair) {
	wantPage := ""
	if params.Page > 1 {
		wantPage = strconv.Itoa(params.Page)
	}
	return pair{"q", params.Query}, pair{"page", wantPage}
}

func isCanonical(query Query, params Params) bool {
	search, page := pagingPairs(params)
	return query.has(search) && query.has(page)
}

var queryFixes = strings.NewReplacer("%2A", "*", "~", "%7E")

func (p pair) encoded() string {
	return queryFixes.Replace(url.QueryEscape(p.key)) + "=" + queryFixes.Replace(url.QueryEscape(p.value))
}

func canonicalPairs(query Query, params Params) Query {
	next := Query{}
	for _, p := range query {
		if p.key != "q" && p.key != "page" {
			next = append(next, p)
		}
	}
	search, page := pagingPairs(params)
	for _, p := range []pair{search, page} {
		if p.value != "" {
			next = append(next, p)
		}
	}
	return next
}

func CanonicalLocation(path string, query Query) string {
	params := ParamsOf(query)
	if isCanonical(query, params) {
		return ""
	}
	next := canonicalPairs(query, params)
	if len(next) == 0 {
		return path
	}
	encoded := make([]string, len(next))
	for i, p := range next {
		encoded[i] = p.encoded()
	}
	return path + "?" + strings.Join(encoded, "&")
}

func rankBase(params Params) int {
	if params.Query != "" {
		return 0
	}
	return PodiumSize
}

func pageCount(matches int) int {
	return min(max(1, (matches+PageSize-1)/PageSize), maxPages)
}

func pageRequest(params Params) PageRequest {
	return PageRequest{Limit: PageSize, Offset: rankBase(params) + (params.Page-1)*PageSize, Query: params.Query}
}

func matchCount(params Params, reply PageReply) int { return max(0, reply.Total-rankBase(params)) }

func rangeOf(params Params, reply PageReply) Range {
	if len(reply.Rows) == 0 {
		return Range{Total: reply.Total}
	}
	from := rankBase(params) + (params.Page-1)*PageSize + 1
	return Range{From: from, To: from + len(reply.Rows) - 1, Total: reply.Total}
}

func viewOf(params Params, reply PageReply) View {
	rows := reply.Rows
	if rows == nil {
		rows = []services.PublicStanding{}
	}
	return View{Query: params.Query, Page: params.Page, Pages: pageCount(matchCount(params, reply)), Rows: rows, Range: rangeOf(params, reply)}
}

func Empty(params Params) View {
	return viewOf(Params{Query: params.Query, Page: 1}, PageReply{})
}

func Load(ctx context.Context, params Params, fetch FetchPage) (View, error) {
	first, err := fetch(ctx, pageRequest(params))
	if err != nil {
		return View{}, err
	}
	pages := pageCount(matchCount(params, first))
	if params.Page <= pages {
		return viewOf(params, first), nil
	}
	last := Params{Query: params.Query, Page: pages}
	reply, err := fetch(ctx, pageRequest(last))
	if err != nil {
		return View{}, err
	}
	return viewOf(last, reply), nil
}
