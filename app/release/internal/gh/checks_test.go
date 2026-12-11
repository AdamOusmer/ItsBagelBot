// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package gh

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"ItsBagelBot/app/release/internal/ports"
	"ItsBagelBot/internal/domain/rpc/deploy"
	"ItsBagelBot/pkg/codec"
)

const (
	unitTests = "Run Unit Tests"
	publish   = "Publish manifest"
	pages     = "Cloudflare Pages: itsbagelbot"
)

var codesceneRule = reply(http.StatusOK, `[{"type":"required_status_checks","parameters":{
	"strict_required_status_checks_policy":true,
	"required_status_checks":[{"context":"`+codescene+`"}]}}]`)

type ghRun struct {
	Name       string    `json:"name"`
	Status     string    `json:"status"`
	Conclusion string    `json:"conclusion,omitempty"`
	Output     *ghOutput `json:"output,omitempty"`
	DetailsURL string    `json:"details_url,omitempty"`
}

type ghOutput struct {
	Summary string `json:"summary"`
}

type ghStatus struct {
	Context string `json:"context"`
	State   string `json:"state"`
}

var (
	codesceneGreen = ghRun{Name: codescene, Status: "completed", Conclusion: "success"}
	codesceneRed   = ghRun{Name: codescene, Status: "completed", Conclusion: "failure"}
	unitGreen      = ghRun{Name: unitTests, Status: "completed", Conclusion: "success"}
	unitRed        = ghRun{Name: unitTests, Status: "completed", Conclusion: "failure"}
	unitQueued     = ghRun{Name: unitTests, Status: "queued"}
	publishSkipped = ghRun{Name: publish, Status: "completed", Conclusion: "skipped"}
)

type checksFixture struct {
	PRHead   bool
	Rules    http.HandlerFunc
	Runs     []ghRun
	Statuses []ghStatus
}

func (f checksFixture) routes() routes {
	runs, _ := codec.Marshal(map[string]any{"total_count": len(f.Runs), "check_runs": f.Runs})
	statuses, _ := codec.Marshal(map[string]any{"statuses": f.Statuses})
	pulls := `[{"number":3,"state":"closed","merged_at":"2026-09-20T00:00:00Z","head":{"sha":"feature"}}]`
	if f.PRHead {
		pulls = `[{"number":4,"state":"open","head":{"sha":"abc"}}]`
	}
	rt := routes{
		"GET /repos/o/r/commits/abc/pulls":      reply(http.StatusOK, pulls),
		"GET /repos/o/r/commits/abc/check-runs": reply(http.StatusOK, string(runs)),
		"GET /repos/o/r/commits/abc/status":     reply(http.StatusOK, string(statuses)),
	}
	if f.Rules != nil {
		rt["GET /repos/o/r/rules/branches/main"] = f.Rules
	}
	return rt
}

type checksOutcome struct {
	State     deploy.CheckState
	CodeScene deploy.CheckState
	Required  []string
}

func observeChecks(sum ports.CheckSummary) checksOutcome {
	out := checksOutcome{State: sum.State, CodeScene: sum.CodeScene}
	for _, ch := range sum.Checks {
		if ch.Required {
			out.Required = append(out.Required, ch.Name)
		}
	}
	return out
}

func TestChecks(t *testing.T) {
	cases := []struct {
		name string
		fx   checksFixture
		want checksOutcome
	}{
		{
			name: "pr head gates on the ruleset only",
			fx:   checksFixture{PRHead: true, Rules: codesceneRule, Runs: []ghRun{codesceneGreen, unitRed}},
			want: checksOutcome{deploy.ChecksSuccess, deploy.ChecksSuccess, []string{codescene}},
		},
		{
			name: "pr head waits for codescene to report",
			fx:   checksFixture{PRHead: true, Rules: codesceneRule, Runs: []ghRun{unitGreen}},
			want: checksOutcome{deploy.ChecksPending, deploy.ChecksNone, nil},
		},
		{
			name: "pr head fails on red codescene",
			fx:   checksFixture{PRHead: true, Rules: codesceneRule, Runs: []ghRun{codesceneRed, unitGreen}},
			want: checksOutcome{deploy.ChecksFailure, deploy.ChecksFailure, []string{codescene}},
		},
		{
			name: "pr head without rulesets gates every check that ran",
			fx: checksFixture{PRHead: true, Rules: reply(http.StatusOK, `[]`),
				Runs: []ghRun{codesceneGreen, unitRed, publishSkipped}},
			want: checksOutcome{deploy.ChecksFailure, deploy.ChecksSuccess, []string{codescene, unitTests}},
		},
		{
			name: "pr head with rulesets hidden falls back to every check",
			fx: checksFixture{PRHead: true, Rules: reply(http.StatusForbidden, `{"message":"Resource not accessible by integration"}`),
				Runs: []ghRun{codesceneGreen, unitQueued}},
			want: checksOutcome{deploy.ChecksPending, deploy.ChecksSuccess, []string{codescene, unitTests}},
		},
		{
			name: "main commit ignores the ruleset",
			fx:   checksFixture{Runs: []ghRun{unitGreen, publishSkipped}},
			want: checksOutcome{deploy.ChecksSuccess, deploy.ChecksNone, []string{unitTests}},
		},
		{
			name: "main commit fails on a red status",
			fx:   checksFixture{Runs: []ghRun{unitGreen}, Statuses: []ghStatus{{Context: pages, State: "failure"}}},
			want: checksOutcome{deploy.ChecksFailure, deploy.ChecksNone, []string{unitTests, pages}},
		},
		{
			name: "main commit waits on a pending status",
			fx:   checksFixture{Runs: []ghRun{unitGreen}, Statuses: []ghStatus{{Context: pages, State: "pending"}}},
			want: checksOutcome{deploy.ChecksPending, deploy.ChecksNone, []string{unitTests, pages}},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c, _, _ := newClient(t, tc.fx.routes())
			sum, err := c.Checks(t.Context(), "abc")
			require.NoError(t, err)
			assert.Equal(t, tc.want, observeChecks(sum))
		})
	}
}

func TestChecksIgnoreUngatedJobs(t *testing.T) {
	failedDependabot := ghRun{Name: "Dependabot", Status: "completed", Conclusion: "failure", DetailsURL: "https://github.com/o/r/actions/runs/79/job/3"}
	runningRelease := ghRun{Name: "preflight", Status: "in_progress", DetailsURL: "https://github.com/o/r/actions/runs/77/job/1"}
	failedRelease := ghRun{Name: "merge_prs", Status: "completed", Conclusion: "failure", DetailsURL: "https://github.com/o/r/actions/runs/76/job/9"}
	otherQueued := ghRun{Name: "Run Unit Tests", Status: "queued", DetailsURL: "https://github.com/o/r/actions/runs/78/job/2"}
	runningCodeQL := ghRun{Name: "Analyze (go)", Status: "in_progress", DetailsURL: "https://github.com/o/r/actions/runs/80/job/4"}
	cases := []struct {
		name string
		runs []ghRun
		want deploy.CheckState
	}{
		{"a running release job does not hold main back", []ghRun{unitGreen, runningRelease}, deploy.ChecksSuccess},
		{"an earlier failed release does not block the next", []ghRun{unitGreen, failedRelease}, deploy.ChecksSuccess},
		{"another workflow's job still gates", []ghRun{unitGreen, otherQueued}, deploy.ChecksPending},
		{"a failed Dependabot update does not block a green main", []ghRun{unitGreen, failedDependabot}, deploy.ChecksSuccess},
		{"a running CodeQL scan does not hold a green main", []ghRun{unitGreen, runningCodeQL}, deploy.ChecksSuccess},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rt := checksFixture{Runs: tc.runs}.routes()
			rt["GET /repos/o/r/actions/runs/76"] = reply(http.StatusOK, `{"id":76,"path":".github/workflows/release.yml"}`)
			rt["GET /repos/o/r/actions/runs/77"] = reply(http.StatusOK, `{"id":77,"path":".github/workflows/release.yml"}`)
			rt["GET /repos/o/r/actions/runs/78"] = reply(http.StatusOK, `{"id":78,"path":".github/workflows/main.yml"}`)
			rt["GET /repos/o/r/actions/runs/79"] = reply(http.StatusOK, `{"id":79,"path":"dynamic/dependabot/dependabot-updates"}`)
			rt["GET /repos/o/r/actions/runs/80"] = reply(http.StatusOK, `{"id":80,"path":"dynamic/github-code-scanning/codeql"}`)
			c, _, _ := newClient(t, rt)
			c.cfg.Deploy.ReleaseWorkflow = "release.yml"
			sum, err := c.Checks(t.Context(), "abc")
			require.NoError(t, err)
			assert.Equal(t, tc.want, sum.State)
		})
	}
}

func TestChecksSummary(t *testing.T) {
	red := codesceneRed
	red.Output = &ghOutput{Summary: "Bumpy Road: merge.go run"}
	green := unitGreen
	green.Output = &ghOutput{Summary: "all 412 tests passed"}
	c, _, _ := newClient(t, checksFixture{PRHead: true, Rules: codesceneRule, Runs: []ghRun{red, green}}.routes())
	sum, err := c.Checks(t.Context(), "abc")
	require.NoError(t, err)
	got := map[string]string{}
	for _, ch := range sum.Checks {
		got[ch.Name] = ch.Summary
	}
	assert.Equal(t, map[string]string{codescene: "Bumpy Road: merge.go run", unitTests: ""}, got)
}

func TestChecksCached(t *testing.T) {
	c, fake, clk := newClient(t, checksFixture{Runs: []ghRun{unitGreen}}.routes())
	var calls []int
	for _, step := range []int{0, 9, 1} {
		clk.at = clk.at.Add(secs(step))
		_, err := c.Checks(t.Context(), "abc")
		require.NoError(t, err)
		calls = append(calls, fake.count())
	}
	assert.Equal(t, []int{3, 3, 6}, calls)
}
