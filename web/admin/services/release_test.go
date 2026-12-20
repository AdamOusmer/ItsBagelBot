// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package services

import (
	"context"
	"encoding/json/v2"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/httpclient"
	"go.laravel.com/laraveltest"

	"ItsBagelBot/internal/domain/rpc/deploy"
)

const (
	sourceRepo   = "/repos/example/source"
	actionsRepo  = "/repos/example/automation/actions"
	requestedSHA = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	publishedSHA = "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
	workflowSHA  = "cccccccccccccccccccccccccccccccccccccccc"
)

type releaseRig struct {
	*Services
	*http.ServeMux
	client *laraveltest.Client
	t      *testing.T
}

func newReleaseRig(t *testing.T, workflowRepo string) *releaseRig {
	t.Helper()
	cfg := LoadConfig(config.NewEnv(map[string]string{
		"RELEASE_GITHUB_OWNER": "example", "RELEASE_GITHUB_REPO": "source", "RELEASE_WORKFLOW_REPO": workflowRepo,
	}))
	rig := &releaseRig{Services: &Services{Config: cfg}, ServeMux: http.NewServeMux(), t: t}
	rig.client = laraveltest.New(t, laravel.Options{
		HTTP: func(client *httpclient.Client) *httpclient.Client {
			return client.Transport(rig)
		},
	})
	githubInstallation.store("test", time.Now().Add(time.Hour))
	t.Cleanup(func() {
		githubInstallation.store("", time.Time{})
	})
	return rig
}

func (r *releaseRig) RoundTrip(req *http.Request) (*http.Response, error) {
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code == http.StatusNotFound {
		r.t.Errorf("unexpected request %s %s", req.Method, req.URL)
	}
	return rec.Result(), nil
}

func (r *releaseRig) reply(route string, value any) {
	r.t.Helper()
	body, err := json.Marshal(value)
	require.NoError(r.t, err)
	r.HandleFunc(route, func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write(body)
	})
}

func releaseFixture(id int64) workflowRun {
	return workflowRun{
		ID: id, Path: ".github/workflows/release.yml", Event: "workflow_dispatch", HeadBranch: "main",
		DisplayTitle: "bump  by staff @" + requestedSHA, HeadSHA: workflowSHA, Status: "queued", CreatedAt: time.Now(),
	}
}

func TestDeployPlanReadsSourceAndWorkflowRepositories(t *testing.T) {
	rig := newReleaseRig(t, "example/automation")
	rig.reply("GET "+sourceRepo+"/branches/main", map[string]any{"commit": map[string]string{"sha": requestedSHA}})
	rig.reply("GET "+sourceRepo+"/git/ref/heads/deploy", map[string]any{"object": map[string]string{"sha": publishedSHA}})
	rig.reply("GET "+sourceRepo+"/git/matching-refs/tags/v", []githubRef{{Ref: "refs/tags/v1.0.0"}})
	rig.reply("GET "+sourceRepo+"/releases", []githubRelease{{TagName: "v1.0.0", TargetCommitish: publishedSHA}})
	rig.reply("GET "+sourceRepo+"/compare/"+publishedSHA+"..."+requestedSHA, map[string]any{
		"files": []map[string]string{
			{"filename": "app/twitch/ingress/mix.exs"},
			{"filename": "app/controls/gateway/mix.exs"},
			{"filename": "app/twitch/outgress/main.go"},
			{"filename": "app/twitch/sesame/main.go"},
			{"filename": "app/gossip/main.go"},
		},
	})
	pull := githubPull{Number: 7}
	pull.Head.SHA = requestedSHA
	rig.reply("GET "+sourceRepo+"/pulls", []githubPull{pull})
	rig.reply("GET "+sourceRepo+"/pulls/7", githubPullDetail{})
	rig.reply("GET "+sourceRepo+"/commits/"+requestedSHA+"/check-runs", githubCheckRuns{})
	foreign := releaseFixture(6)
	foreign.HeadBranch = "feature"
	rig.reply("GET "+actionsRepo+"/workflows/release.yml/runs", workflowRunList{WorkflowRuns: []workflowRun{foreign, releaseFixture(8)}})

	plan, err := rig.PlanDeploy(rig.client.Context())
	require.NoError(t, err)
	assert.Equal(t, []string{requestedSHA, publishedSHA, "v1.0.0", "8"}, []string{plan.MainSHA, plan.LiveSHA, plan.LiveVersion, plan.ActiveRunID})
	assert.Len(t, plan.PRs, 1)
	assert.Equal(t, deploy.ProtectedImages(), plan.Services)
}

func TestProtectedImagesRequireRelease(t *testing.T) {
	rig := newReleaseRig(t, "automation")
	ctx, cancel := context.WithCancel(rig.client.Context())
	cancel()
	services := rig.ReadDeployFlux(ctx).Pinnable
	assert.Contains(t, services, "users")
	for _, name := range deploy.ProtectedImages() {
		assert.NotContains(t, services, name)
		err := rig.PinImage(ctx, name, "latest")
		require.ErrorContains(t, err, "release workflow")
	}
}

func TestDeployDispatchAndControlUseWorkflowRepository(t *testing.T) {
	rig := newReleaseRig(t, "automation")
	run, other, foreign := releaseFixture(8), releaseFixture(7), releaseFixture(6)
	other.DisplayTitle, other.Status = "bump  by staff @"+publishedSHA, "completed"
	foreign.Path = ".github/workflows/publish-images.yml"
	rig.reply("GET "+actionsRepo+"/workflows/release.yml/runs", workflowRunList{WorkflowRuns: []workflowRun{foreign, other, run}})
	rig.reply("GET "+actionsRepo+"/runs/8", run)
	rig.reply("GET "+actionsRepo+"/runs/8/jobs", workflowJobList{})
	rig.HandleFunc("POST "+actionsRepo+"/workflows/release.yml/dispatches", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Ref     string            `json:"ref"`
			Details bool              `json:"return_run_details"`
			Inputs  map[string]string `json:"inputs"`
		}
		assert.NoError(t, json.UnmarshalRead(r.Body, &req))
		assert.Equal(t, []string{"main", requestedSHA}, []string{req.Ref, req.Inputs["target_sha"]})
		assert.True(t, req.Details)
		_, _ = w.Write([]byte(`{"workflow_run_id":8}`))
	})
	var controls []string
	rig.HandleFunc("POST "+actionsRepo+"/runs/8/{verb}", func(w http.ResponseWriter, r *http.Request) {
		controls = append(controls, r.PathValue("verb"))
		w.WriteHeader(http.StatusAccepted)
	})

	req := DeployStart{ActorLogin: "staff", StartRequest: deploy.StartRequest{Kind: deploy.KindBump, TargetSHA: requestedSHA}}
	ctx := rig.client.Context()
	got, err := rig.StartDeploy(ctx, req)
	require.NoError(t, err)
	assert.Equal(t, []string{"8", "staff", requestedSHA}, []string{got.ID, got.Actor.Login, got.TargetSHA})
	list := rig.ReadDeployRuns(ctx)
	require.Nil(t, list.RunsError)
	require.Len(t, list.Runs, 2)
	assert.Equal(t, publishedSHA, list.Runs[0].TargetSHA)
	for _, verb := range []RunVerb{VerbCancel, VerbResume} {
		_, err := rig.DeployRunVerb(ctx, verb, got.ID)
		require.NoError(t, err)
	}
	assert.Equal(t, []string{"cancel", "rerun-failed-jobs"}, controls)
}

func assertRunRejected(t *testing.T, rig *releaseRig, id string, status int) {
	t.Helper()
	ctx := rig.client.Context()
	run, err := rig.DeployRun(ctx, id)
	assert.Nil(t, run)
	assert.Equal(t, status, DeployStatus(err))
	for _, verb := range []RunVerb{VerbCancel, VerbResume} {
		run, err = rig.DeployRunVerb(ctx, verb, id)
		assert.Nil(t, run)
		assert.Equal(t, status, DeployStatus(err))
	}
}

func TestDeployRejectsNonCanonicalRunIDsBeforeLookup(t *testing.T) {
	rig := newReleaseRig(t, "automation")
	for _, id := range []string{"", "0", "-8", "+8", "08", " 8", "8 ", "../8", "8/jobs", "9223372036854775808"} {
		t.Run(id, func(t *testing.T) {
			assertRunRejected(t, rig, id, http.StatusBadRequest)
		})
	}
}

func TestDeployRejectsUnrelatedRunsBeforeJobsOrControl(t *testing.T) {
	cases := []struct {
		name   string
		change func(*workflowRun)
	}{
		{"workflow", func(r *workflowRun) { r.Path = ".github/workflows/publish-images.yml" }},
		{"branch", func(r *workflowRun) { r.HeadBranch = "feature" }},
		{"event", func(r *workflowRun) { r.Event = "push" }},
		{"different id", func(r *workflowRun) { r.ID = 9 }},
		{"missing identity", func(r *workflowRun) { *r = workflowRun{ID: 8} }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rig := newReleaseRig(t, "automation")
			run := releaseFixture(8)
			tc.change(&run)
			rig.reply("GET "+actionsRepo+"/runs/8", run)
			assertRunRejected(t, rig, "8", http.StatusNotFound)
		})
	}
}

func TestDeployBuildUsesSourcePush(t *testing.T) {
	cases := []struct {
		name, title, ref, want string
		steps                  []workflowStep
		legacy                 bool
	}{
		{"bump", "bump  by staff @" + requestedSHA, "main", requestedSHA, nil, false},
		{"merged bump", "bump  by staff @" + requestedSHA, "main", publishedSHA, []workflowStep{{Name: "source " + publishedSHA}}, false},
		{"tagged build", "release v1.0.0 by staff @" + requestedSHA, "v1.0.0", publishedSHA, []workflowStep{{Name: "source " + publishedSHA}}, false},
		{"no source", "bump  by staff", "", "", nil, false},
		{"same repository", "bump  by staff", "main", requestedSHA, nil, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			name, actions, head := "automation", actionsRepo, workflowSHA
			if tc.legacy {
				name, actions, head = "", sourceRepo+"/actions", requestedSHA
			}
			rig := newReleaseRig(t, name)
			run := releaseFixture(8)
			run.DisplayTitle, run.HeadSHA, run.Status = tc.title, head, "in_progress"
			rig.reply("GET "+actions+"/runs/8", run)
			rig.reply("GET "+actions+"/runs/8/jobs", workflowJobList{Jobs: []workflowJob{{Name: "build", Status: "in_progress", Steps: tc.steps}}})
			if tc.ref != "" {
				rig.publishRun(tc.ref, tc.want, workflowJob{Name: "Build gossip", Status: "in_progress", HTMLURL: "https://example.test/job"})
			}
			got, err := rig.DeployRun(rig.client.Context(), "8")
			require.NoError(t, err)
			assert.Equal(t, tc.want, got.TargetSHA)
			if tc.ref != "" {
				stage := buildStage(t, got)
				require.Len(t, stage.Items, 1)
				assert.Equal(t, "https://example.test/job", stage.Items[0].URL)
			}
		})
	}
}

func TestDeployRejectsWorkflowRepoOutsideOwner(t *testing.T) {
	for _, repo := range []string{"other/automation", "../other/automation", "example/..", "example/one/two", "example/%2e%2e"} {
		t.Run(repo, func(t *testing.T) {
			rig := newReleaseRig(t, repo)
			_, err := rig.DeployRunVerb(rig.client.Context(), VerbCancel, "8")
			assert.Equal(t, http.StatusServiceUnavailable, DeployStatus(err))
			assert.ErrorContains(t, err, "configured owner")
		})
	}
}

func (r *releaseRig) publishRun(ref, sha string, jobs ...workflowJob) {
	if ref != "main" {
		sha = ""
	}
	r.HandleFunc("GET "+sourceRepo+"/actions/workflows/publish-images.yml/runs", func(w http.ResponseWriter, req *http.Request) {
		q := req.URL.Query()
		assert.Equal(r.t, []string{"push", ref, sha}, []string{q.Get("event"), q.Get("branch"), q.Get("head_sha")})
		assert.NoError(r.t, json.MarshalWrite(w, workflowRunList{WorkflowRuns: []workflowRun{{ID: 12}}}))
	})
	r.reply("GET "+sourceRepo+"/actions/runs/12/jobs", workflowJobList{Jobs: jobs})
}

func buildStage(t *testing.T, got *DeployRun) deploy.Stage {
	t.Helper()
	for _, stage := range got.Stages {
		if stage.ID == deploy.StageBuild {
			return stage
		}
	}
	t.Fatal("missing build stage")
	return deploy.Stage{}
}

func TestDeployAggregatesProtectedJobs(t *testing.T) {
	end := time.Now().UTC()
	build := workflowJob{Name: "build", Status: "completed", Conclusion: "success", CompletedAt: &end, Steps: []workflowStep{{Name: "source " + publishedSHA}}}
	cases := []struct {
		name, job, status, conclusion string
		want                          deploy.StageState
	}{
		{"no selection", "prepare", "completed", "skipped", deploy.StateSucceeded},
		{"successful checks", "checks / go", "completed", "success", deploy.StateSucceeded},
		{"queued", "prepare", "queued", "", deploy.StateRunning},
		{"active", "checks / go", "in_progress", "", deploy.StateRunning},
		{"check failure", "checks / go", "completed", "failure", deploy.StateFailed},
		{"image failure", "Build gossip Intel x86_64", "completed", "failure", deploy.StateFailed},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rig := newReleaseRig(t, "automation")
			nested := workflowJob{Name: "protected / " + tc.job, Status: tc.status, Conclusion: tc.conclusion, HTMLURL: "https://example.test/protected"}
			rig.reply("GET "+actionsRepo+"/runs/8", releaseFixture(8))
			rig.reply("GET "+actionsRepo+"/runs/8/jobs", workflowJobList{Jobs: []workflowJob{build, nested}})
			rig.publishRun("main", publishedSHA, workflowJob{Name: "Build users", Status: "completed", Conclusion: "success"})
			got, err := rig.DeployRun(rig.client.Context(), "8")
			require.NoError(t, err)
			stage := buildStage(t, got)
			assert.Equal(t, tc.want, stage.State)
			assert.Equal(t, publishedSHA, got.TargetSHA)
			switch tc.want {
			case deploy.StateFailed:
				require.NotNil(t, stage.Failure)
				assert.Equal(t, stage.Failure, got.Failure)
				assert.Equal(t, nested.HTMLURL, stage.Links[len(stage.Links)-1].URL)
			case deploy.StateRunning:
				assert.Nil(t, stage.EndedAt)
			case deploy.StateSucceeded:
				assert.Len(t, stage.Items, 1)
			}
		})
	}
}

func TestDeployGroupsProtectedImagesAlongsidePublicBuilds(t *testing.T) {
	rig := newReleaseRig(t, "automation")
	rig.reply("GET "+actionsRepo+"/runs/8", releaseFixture(8))
	jobs := []workflowJob{
		{Name: "build", Status: "completed", Conclusion: "success"},
		{Name: "protected / prepare", Status: "completed", Conclusion: "success"},
		{Name: "protected / Build gossip Intel x86_64", Status: "completed", Conclusion: "success", HTMLURL: "https://example.test/gossip"},
		{Name: "protected / Publish manifest gossip", Status: "in_progress"},
		{Name: "protected / Build other", Status: "completed", Conclusion: "skipped"},
	}
	rig.HandleFunc("GET "+actionsRepo+"/runs/8/jobs", func(w http.ResponseWriter, req *http.Request) {
		pages := map[string][]workflowJob{"1": jobs[:3], "2": jobs[3:]}
		page := pages[req.URL.Query().Get("page")]
		assert.NoError(t, json.MarshalWrite(w, workflowJobList{TotalCount: len(jobs), Jobs: page}))
	})
	rig.publishRun("main", requestedSHA,
		workflowJob{Name: "Build go-services Intel x86_64", Status: "completed", Conclusion: "success"},
		workflowJob{Name: "Publish manifest users", Status: "completed", Conclusion: "success"},
		workflowJob{Name: "Build console-dashboard Intel x86_64", Status: "completed", Conclusion: "success"},
		workflowJob{Name: "Publish manifest console-dashboard", Status: "completed", Conclusion: "success"},
	)
	got, err := rig.DeployRun(rig.client.Context(), "8")
	require.NoError(t, err)
	stage := buildStage(t, got)
	assert.Equal(t, deploy.Progress{Done: 2, Total: 3}, stage.Progress)
	assert.Equal(t, []deploy.Item{
		{Key: "users", Label: "users", State: deploy.StateSucceeded, Progress: deploy.Progress{Done: 1, Total: 1}},
		{Key: "console-dashboard", Label: "console-dashboard", State: deploy.StateSucceeded, Progress: deploy.Progress{Done: 2, Total: 2}},
		{Key: "gossip", Label: "gossip", State: deploy.StateRunning, Progress: deploy.Progress{Done: 1, Total: 2}, URL: "https://example.test/gossip"},
	}, stage.Items)
}

func TestDeployRunRejectsIncompleteJobList(t *testing.T) {
	rig := newReleaseRig(t, "automation")
	rig.reply("GET "+actionsRepo+"/runs/8", releaseFixture(8))
	rig.reply("GET "+actionsRepo+"/runs/8/jobs", workflowJobList{TotalCount: 4})
	_, err := rig.DeployRun(rig.client.Context(), "8")
	require.ErrorContains(t, err, "incomplete job list")
}

func TestDeployReusedImagesFromVerifiedBuild(t *testing.T) {
	for _, tc := range []struct {
		name   string
		reused string
		want   []string
	}{
		{"protected only", "reused sesame,controls-gateway", []string{"controls-gateway", "sesame"}},
		{"unknown and duplicate entries", "reused gossip,users,gossip", []string{"gossip"}},
		{"no image jobs", "source " + requestedSHA, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rig := newReleaseRig(t, "automation")
			rig.reply("GET "+actionsRepo+"/runs/8", releaseFixture(8))
			rig.reply("GET "+actionsRepo+"/runs/8/jobs", workflowJobList{Jobs: []workflowJob{
				{Name: "build", Status: "completed", Conclusion: "success", Steps: []workflowStep{{Name: tc.reused}}},
				{Name: "protected / prepare", Status: "completed", Conclusion: "skipped"},
			}})
			rig.publishRun("main", requestedSHA, workflowJob{Name: "Build go-services Intel x86_64", Status: "completed", Conclusion: "skipped"})
			run, err := rig.DeployRun(rig.client.Context(), "8")
			require.NoError(t, err)
			stage := buildStage(t, run)
			var names []string
			for _, item := range stage.Items {
				names = append(names, item.Key)
			}
			assert.Equal(t, tc.want, names)
			count := max(1, len(tc.want))
			assert.Equal(t, deploy.Progress{Done: count, Total: count}, stage.Progress)
		})
	}
}
