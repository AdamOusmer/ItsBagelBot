// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package services

import (
	"context"
	"slices"
	"strconv"
	"strings"
	"time"

	"golang.org/x/sync/errgroup"

	usersrpc "ItsBagelBot/internal/domain/rpc/users"

	"ItsBagelBot/web/dashboard/platform/fabric"
	"ItsBagelBot/web/dashboard/platform/rpc"
)

const (
	DefaultAnalyticsWindow = 30

	cohortSpan        = 120
	overlaysAt        = 5
	cohortLifecycleAt = 6
	maxSpan           = 400
	twoFullMonths     = 93
	weekSpan          = 28
	monthSpan         = 70
	dayLayout         = "2006-01-02"
)

var AnalyticsWindows = []int{1, 7, 30, 90, 365}

var (
	analyticsCounters = []string{
		"channels.active", "channels.live", "chat.messages", "chat.answered", "live.starts", "timer.fires",
		"lifecycle", "billing.events", "onboarding.preset", "command.uses", "module.events", "module.toggles",
		"custom.commands", "recipe.runs", "outgress.dropped", "provider.calls", "songs.requests",
		"command.blocked", "onboarding.steps", "import.runs", "dashboard.views", "billing.checkout",
		"timers.ticks", "automod.flags", "games.rounds", "games.entrants", "points.flows", "rewards.redeems", "auth.login", "signup.via",
	}
	analyticsLevels = []string{
		"accounts.total", "accounts.bot_enabled", "accounts.onboarded", "accounts.paid_source",
		"accounts.cancel_pending", "accounts.payment_failed", "accounts.locale", "accounts.pages_hidden",
		"accounts.by_signup_week", "accounts.paid_by_signup_week", "modules.rows", "modules.defaults", "modules.breadth",
		"integrations.connected", "custom.total", "custom.perm", "custom.flags", "custom.channels",
		"recipes.total", "accounts.delegating", "timers.total", "accounts.runtime", "accounts.inactive", "desktop.grants",
	}
	analyticsOverlays = []string{
		"overlay.opens", "overlay.seconds", "overlay.shows", "overlay.closes", "overlay.channels",
		"overlay.adds", "overlay.removes", "overlay.restyles",
	}
	analyticsWeekly  = []string{"channels.active", "channels.live", "module.active", "command.channels", "recipe.channels", "activation.age", "channels.size", "overlay.channels"}
	analyticsMonthly = []string{"channels.active", "channels.live", "channels.size"}
	cohortActive     = []string{"cohort.active"}
	cohortLifecycle  = []string{"lifecycle"}
)

type AnalyticsRows = []usersrpc.AdminAnalyticsRow

type AnalyticsReads struct {
	End         string        `json:"end"`
	Days        int           `json:"days"`
	Counters    AnalyticsRows `json:"counters"`
	Levels      AnalyticsRows `json:"levels"`
	Week        AnalyticsRows `json:"week"`
	Month       AnalyticsRows `json:"month"`
	CohortWeeks AnalyticsRows `json:"cohortWeeks"`
	CohortDays  AnalyticsRows `json:"cohortDays"`
}

type DateRange struct {
	From string `json:"from"`
	To   string `json:"to"`
}

type AnalyticsWindow struct {
	End  string
	Days int
}

func NewAnalyticsWindow(days int, now time.Time) AnalyticsWindow {
	return AnalyticsWindow{End: now.UTC().Format(dayLayout), Days: days}
}

func (w AnalyticsWindow) Period() DateRange {
	return DateRange{From: addDays(w.End, 1-w.Days), To: w.End}
}

func (w AnalyticsWindow) Empty() AnalyticsReads {
	return AnalyticsReads{
		End: w.End, Days: w.Days,
		Counters: AnalyticsRows{}, Levels: AnalyticsRows{}, Week: AnalyticsRows{},
		Month: AnalyticsRows{}, CohortWeeks: AnalyticsRows{}, CohortDays: AnalyticsRows{},
	}
}

func PickWindow(raw string, allowed []int, fallback int) int {
	requested, err := strconv.ParseFloat(strings.TrimSpace(raw), 64)
	if err != nil {
		return fallback
	}
	for _, days := range allowed {
		if float64(days) == requested {
			return days
		}
	}
	return fallback
}

func addDays(day string, n int) string {
	parsed, err := time.Parse(dayLayout, day)
	if err != nil {
		return day
	}
	return parsed.AddDate(0, 0, n).Format(dayLayout)
}

type seriesQuery struct {
	window  string
	metrics []string
	days    int
}

func (q seriesQuery) key() string {
	return "analytics:series:" + q.window + ":" + strconv.Itoa(q.days) + ":" + strings.Join(q.metrics, ",")
}

func (s *Services) analyticsSeries(ctx context.Context, actorID string, q seriesQuery) (AnalyticsRows, error) {
	return fabric.ReadKey(ctx, s.Fabric, q.key(), fabric.PolicyAdminPage, func(ctx context.Context) (AnalyticsRows, error) {
		reply, err := rpc.Request[usersrpc.AdminReply](ctx, s.RPC, rpc.Call{
			Subject: s.Config.Subjects.Analytics,
			Body:    usersrpc.AdminRequest{ActorID: actorID, Window: q.window, Metrics: q.metrics, Days: q.days},
			Timeout: rpc.ReadTimeout,
		})
		if err != nil {
			return AnalyticsRows{}, err
		}
		if reply.Analytics == nil || reply.Analytics.Rows == nil {
			return AnalyticsRows{}, nil
		}
		return reply.Analytics.Rows, nil
	})
}

func (w AnalyticsWindow) seriesQueries() []seriesQuery {
	counterSpan := min(max(2*w.Days, twoFullMonths), maxSpan)
	queries := []seriesQuery{
		{"d", analyticsCounters, counterSpan},
		{"d", analyticsLevels, w.Days},
		{"w", analyticsWeekly, weekSpan},
		{"m", analyticsMonthly, monthSpan},
		{"w", cohortActive, cohortSpan},
		{"d", analyticsOverlays, counterSpan},
	}
	if counterSpan < cohortSpan {
		queries = append(queries, seriesQuery{"d", cohortLifecycle, cohortSpan})
	}
	return queries
}

func (w AnalyticsWindow) lifecycleSince(counters AnalyticsRows) AnalyticsRows {
	from := addDays(w.End, -cohortSpan)
	return slices.DeleteFunc(slices.Clone(counters), func(row usersrpc.AdminAnalyticsRow) bool {
		return row.Metric != "lifecycle" || row.Start < from || row.Start > w.End
	})
}

func (s *Services) AnalyticsReads(ctx context.Context, actorID string, w AnalyticsWindow) (AnalyticsReads, error) {
	queries := w.seriesQueries()
	rows := make([]AnalyticsRows, len(queries))
	group, ctx := errgroup.WithContext(ctx)
	for i, q := range queries {
		group.Go(func() (err error) {
			rows[i], err = s.analyticsSeries(ctx, actorID, q)
			return err
		})
	}
	if err := group.Wait(); err != nil {
		return AnalyticsReads{}, err
	}
	return AnalyticsReads{
		End: w.End, Days: w.Days,
		Counters: slices.Concat(rows[0], rows[overlaysAt]), Levels: rows[1], Week: rows[2], Month: rows[3], CohortWeeks: rows[4], CohortDays: w.cohortLifecycle(rows),
	}, nil
}

func (w AnalyticsWindow) cohortLifecycle(rows []AnalyticsRows) AnalyticsRows {
	if len(rows) > cohortLifecycleAt {
		return rows[cohortLifecycleAt]
	}
	return w.lifecycleSince(rows[0])
}
