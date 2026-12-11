// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package public

import (
	"net/http"
	"slices"

	"go.laravel.com/web"

	"ItsBagelBot/web/dashboard/middleware"
)

type edgeOutcome string

const (
	edgePage    edgeOutcome = "page"
	edgeSkip    edgeOutcome = "skip"
	edgeHidden  edgeOutcome = "hidden"
	edgeMissing edgeOutcome = "missing"
)

type edgeTTL struct{ freshSec, swrSec int }

var (
	statsTTL       = edgeTTL{30, 300}
	leaderboardTTL = edgeTTL{30, 30}
	commandsTTL    = edgeTTL{3600, 3600}
	shortTTL       = edgeTTL{60, 60}
)

type edge struct {
	ttl       edgeTTL
	outcome   edgeOutcome
	tag       string
	capSec    int
	capped    bool
	needsRoot bool
}

func leaderboardTag(login string) string { return "lb:" + login }

func (e edge) effective() (edgeTTL, bool) {
	switch e.outcome {
	case edgeMissing:
		return shortTTL, true
	case edgePage, edgeHidden:
		if !e.capped {
			return e.ttl, true
		}
		fresh := min(e.ttl.freshSec, e.capSec)
		return edgeTTL{fresh, min(e.ttl.swrSec, e.capSec-fresh)}, true
	}
	return edgeTTL{}, false
}

func (e edge) rejectsQuery(r *web.Request) bool {
	return e.needsRoot && r.URL.RawQuery != ""
}

func (e edge) apply(r *web.Request, res *web.Response) *web.Response {
	ttl, ok := e.effective()
	if !ok || e.rejectsQuery(r) {
		return res
	}
	policy := middleware.EdgePolicy{
		FreshSec: ttl.freshSec, StaleSec: ttl.swrSec, Capped: e.capped,
		CacheNotFound: e.outcome == edgeHidden || e.outcome == edgeMissing,
	}
	if e.tag != "" {
		policy.Tags = []string{e.tag}
	}
	return middleware.EdgeShared(r, res, policy)
}

func pageOutcome(degraded bool, visibility ...*bool) edgeOutcome {
	if degraded || slices.Contains(visibility, nil) {
		return edgeSkip
	}
	return edgePage
}

func notFound(r *web.Request, e edge, outcome edgeOutcome) *web.Response {
	e.outcome = outcome
	return e.apply(r, web.Abortf(http.StatusNotFound, "Channel not found"))
}
