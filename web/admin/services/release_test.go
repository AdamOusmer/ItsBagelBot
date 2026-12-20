// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package services

import (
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

func TestDeployPlanReadsSourceAndWorkflowRepositories(t *testing.T) {
	rig := newReleaseRig(t, "example/automation")
	rig.reply("GET "+sourceRepo+"/branches/main", map[string]any{"commit": map[string]string{"sha": requestedSHA}})
	rig.reply("GET "+sourceRepo+"/git/ref/heads/deploy", map[string]any{"object": map[string]string{"sha": publishedSHA}})
	rig.reply("GET "+sourceRepo+"/git/matching-refs/tags/v", []githubRef{{Ref: "refs/tags/v1.0.0"}})
	rig.reply("GET "+sourceRepo+"/releases", []githubRelease{{TagName: "v1.0.0", TargetCommitish: publishedSHA}})
	rig.reply("GET "+sourceRepo+"/compare/"+publishedSHA+"..."+requestedSHA, githubCompare{})
	pull := githubPull{Number: 7}
	pull.Head.SHA = requestedSHA
	rig.reply("GET "+sourceRepo+"/pulls", []githubPull{pull})
	rig.reply("GET "+sourceRepo+"/pulls/7", githubPullDetail{})
	rig.reply("GET "+sourceRepo+"/commits/"+requestedSHA+"/check-runs", githubCheckRuns{})
	rig.reply("GET "+actionsRepo+"/workflows/release.yml/runs", workflowRunList{WorkflowRuns: []workflowRun{{ID: 8, Status: "queued"}}})

	plan, err := rig.PlanDeploy(rig.client.Context())
	require.NoError(t, err)
	assert.Equal(t, []string{requestedSHA, publishedSHA, "v1.0.0", "8"}, []string{plan.MainSHA, plan.LiveSHA, plan.LiveVersion, plan.ActiveRunID})
	assert.Len(t, plan.PRs, 1)
}

func TestDeployDispatchAndControlUseWorkflowRepository(t *testing.T) {
	rig := newReleaseRig(t, "automation")
	run := workflowRun{ID: 8, DisplayTitle: "bump  by staff @" + requestedSHA, HeadSHA: workflowSHA, Status: "queued", CreatedAt: time.Now()}
	other := workflowRun{ID: 7, DisplayTitle: "bump  by staff @" + publishedSHA, HeadSHA: workflowSHA, Status: "completed", CreatedAt: time.Now()}
	rig.reply("GET "+actionsRepo+"/workflows/release.yml/runs", workflowRunList{WorkflowRuns: []workflowRun{other, run}})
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
	rig.reply("POST "+actionsRepo+"/runs/8/cancel", nil)
	rig.reply("POST "+actionsRepo+"/runs/8/rerun-failed-jobs", nil)

	req := DeployStart{ActorLogin: "staff", StartRequest: deploy.StartRequest{Kind: deploy.KindBump, TargetSHA: requestedSHA}}
	ctx := rig.client.Context()
	got, err := rig.StartDeploy(ctx, req)
	require.NoError(t, err)
	assert.Equal(t, []string{"8", "staff", requestedSHA}, []string{got.ID, got.Actor.Login, got.TargetSHA})
	list := rig.ReadDeployRuns(ctx)
	require.Nil(t, list.RunsError)
	assert.Equal(t, publishedSHA, list.Runs[0].TargetSHA)
	for _, verb := range []RunVerb{VerbCancel, VerbResume} {
		_, err := rig.DeployRunVerb(ctx, verb, got.ID)
		require.NoError(t, err)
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
			rig.reply("GET "+actions+"/runs/8", workflowRun{ID: 8, DisplayTitle: tc.title, HeadSHA: head, Status: "in_progress"})
			rig.reply("GET "+actions+"/runs/8/jobs", workflowJobList{Jobs: []workflowJob{{Name: "build", Status: "in_progress", Steps: tc.steps}}})
			if tc.ref != "" {
				rig.publishRun(tc.ref, tc.want)
			}
			got, err := rig.DeployRun(rig.client.Context(), "8")
			require.NoError(t, err)
			assert.Equal(t, tc.want, got.TargetSHA)
			if tc.ref != "" {
				assertBuildLink(t, got)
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

func (r *releaseRig) publishRun(ref, sha string) {
	if ref != "main" {
		sha = ""
	}
	r.HandleFunc("GET "+sourceRepo+"/actions/workflows/publish-images.yml/runs", func(w http.ResponseWriter, req *http.Request) {
		q := req.URL.Query()
		assert.Equal(r.t, []string{"push", ref, sha}, []string{q.Get("event"), q.Get("branch"), q.Get("head_sha")})
		assert.NoError(r.t, json.MarshalWrite(w, workflowRunList{WorkflowRuns: []workflowRun{{ID: 12}}}))
	})
	r.reply("GET "+sourceRepo+"/actions/runs/12/jobs", workflowJobList{Jobs: []workflowJob{{Name: "Build gossip", Status: "in_progress", HTMLURL: "https://example.test/job"}}})
}

func assertBuildLink(t *testing.T, got *DeployRun) {
	t.Helper()
	for _, stage := range got.Stages {
		if stage.ID == deploy.StageBuild {
			require.Len(t, stage.Items, 1)
			assert.Equal(t, "https://example.test/job", stage.Items[0].URL)
			return
		}
	}
	t.Fatal("missing build stage")
}
