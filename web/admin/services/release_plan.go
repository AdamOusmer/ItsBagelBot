// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package services

import (
	"context"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"go.laravel.com/task"

	"ItsBagelBot/internal/domain/rpc/deploy"
)

const (
	deployBranch  = "deploy"
	codeSceneName = "CodeScene Code Health Review (main)"
	planPRs       = 20
)

var (
	releaseTag = regexp.MustCompile(`^v(\d+)\.(\d+)\.(\d+)(-beta)?$`)
	serviceDir = regexp.MustCompile(`^app/(?:db/|twitch/)?([a-z-]+)/`)
	prSuffix   = regexp.MustCompile(`\(#(\d+)\)$`)
)

type githubBranch struct {
	Commit struct {
		SHA string `json:"sha"`
	} `json:"commit"`
}

type githubRef struct {
	Ref    string `json:"ref"`
	Object struct {
		SHA string `json:"sha"`
	} `json:"object"`
}

type githubRelease struct {
	TagName         string `json:"tag_name"`
	TargetCommitish string `json:"target_commitish"`
	HTMLURL         string `json:"html_url"`
	PublishedAt     string `json:"published_at"`
}

type githubCompare struct {
	Commits []struct {
		SHA     string `json:"sha"`
		HTMLURL string `json:"html_url"`
		Commit  struct {
			Message string `json:"message"`
			Author  struct {
				Name string `json:"name"`
			} `json:"author"`
		} `json:"commit"`
	} `json:"commits"`
	Files []struct {
		Filename string `json:"filename"`
	} `json:"files"`
}

type githubPull struct {
	Number  int    `json:"number"`
	Title   string `json:"title"`
	HTMLURL string `json:"html_url"`
	Draft   bool   `json:"draft"`
	User    struct {
		Login string `json:"login"`
	} `json:"user"`
	Head struct {
		SHA string `json:"sha"`
	} `json:"head"`
}

type githubPullDetail struct {
	Mergeable      *bool  `json:"mergeable"`
	MergeableState string `json:"mergeable_state"`
}

type githubCheckRuns struct {
	CheckRuns []struct {
		Name       string `json:"name"`
		Status     string `json:"status"`
		Conclusion string `json:"conclusion"`
	} `json:"check_runs"`
}

type deployRelease struct {
	Version     string `json:"version"`
	SHA         string `json:"sha"`
	URL         string `json:"url"`
	PublishedAt string `json:"published_at"`
}

type DeployPlan struct {
	LiveSHA     string          `json:"live_sha,omitempty"`
	LiveVersion string          `json:"live_version,omitempty"`
	LastTag     string          `json:"last_tag,omitempty"`
	NextVersion string          `json:"next_version,omitempty"`
	MainSHA     string          `json:"main_sha"`
	InSync      bool            `json:"in_sync"`
	Commits     []deploy.Commit `json:"commits"`
	PRs         []deploy.PRInfo `json:"prs"`
	Releases    []deployRelease `json:"releases"`
	Services    []string        `json:"services"`
	ActiveRunID string          `json:"active_run_id,omitempty"`
}

type DeployPlanResult struct {
	Plan      *DeployPlan `json:"plan"`
	PlanError *string     `json:"planError"`
}

type planSources struct {
	main     githubBranch
	live     *githubRef
	tags     []githubRef
	releases []githubRelease
	pulls    []githubPull
	runs     workflowRunList
}

type taggedVersion struct {
	tag     string
	numbers [4]int
}

func versionOf(tag string) (taggedVersion, bool) {
	match := releaseTag.FindStringSubmatch(tag)
	if match == nil {
		return taggedVersion{}, false
	}
	version := taggedVersion{tag: tag}
	for i := range 3 {
		version.numbers[i], _ = strconv.Atoi(match[i+1])
	}
	if match[4] == "" {
		version.numbers[3] = 1
	}
	return version, true
}

func newestFirst(a, b taggedVersion) int {
	return slices.Compare(b.numbers[:], a.numbers[:])
}

func latestTag(refs []githubRef) (taggedVersion, bool) {
	versions := []taggedVersion{}
	for _, ref := range refs {
		if version, ok := versionOf(strings.TrimPrefix(ref.Ref, "refs/tags/")); ok {
			versions = append(versions, version)
		}
	}
	if len(versions) == 0 {
		return taggedVersion{}, false
	}
	return slices.MinFunc(versions, newestFirst), true
}

func nextVersion(latest taggedVersion) string {
	n := latest.numbers
	next := "v" + strconv.Itoa(n[0]) + "." + strconv.Itoa(n[1]) + "." + strconv.Itoa(n[2]+1)
	if strings.HasSuffix(latest.tag, "-beta") {
		return next + "-beta"
	}
	return next
}

func commitsOf(compare githubCompare) []deploy.Commit {
	commits := make([]deploy.Commit, 0, len(compare.Commits))
	for _, c := range slices.Backward(compare.Commits) {
		title, _, _ := strings.Cut(c.Commit.Message, "\n")
		commit := deploy.Commit{SHA: deploy.SHA(c.SHA), Title: title, Author: c.Commit.Author.Name, URL: c.HTMLURL}
		if match := prSuffix.FindStringSubmatch(title); match != nil {
			commit.PR, _ = strconv.Atoi(match[1])
		}
		commits = append(commits, commit)
	}
	return commits
}

func checkStateOf(runs githubCheckRuns, keep func(name string) bool) deploy.CheckState {
	state := deploy.ChecksNone
	for _, run := range runs.CheckRuns {
		if !keep(run.Name) {
			continue
		}
		switch {
		case run.Conclusion == "failure" || run.Conclusion == "timed_out":
			return deploy.ChecksFailure
		case run.Status != "completed":
			state = deploy.ChecksPending
		case state == deploy.ChecksNone:
			state = deploy.ChecksSuccess
		}
	}
	return state
}

func anyCheck(string) bool { return true }

func isCodeScene(name string) bool { return name == codeSceneName }

func appWorkload(filename string) string {
	switch {
	case strings.HasPrefix(filename, "app/controls/gateway/"):
		return "controls-gateway"
	case strings.HasPrefix(filename, "app/twitch/ingress/"):
		return "twitch-ingress"
	}
	if match := serviceDir.FindStringSubmatch(filename); match != nil {
		return match[1]
	}
	return ""
}

func changedServices(compare githubCompare) []string {
	found := map[string]bool{}
	for _, file := range compare.Files {
		if workload := appWorkload(file.Filename); workload != "" {
			found[workload] = true
		}
		shared := strings.HasPrefix(file.Filename, "web/console/")
		if shared || strings.HasPrefix(file.Filename, "web/dashboard/") {
			found["console-dashboard"] = true
		}
		if shared || strings.HasPrefix(file.Filename, "web/admin/") {
			found["console-admin"] = true
		}
	}
	names := make([]string, 0, len(found))
	for name := range found {
		names = append(names, name)
	}
	slices.Sort(names)
	return names
}

func (s *Services) prInfo(ctx context.Context, pull githubPull) (deploy.PRInfo, error) {
	var checks githubCheckRuns
	var detail githubPullDetail
	app := s.Config.Release
	err := task.Run(ctx,
		githubInto(app, &checks, "/commits/"+pull.Head.SHA+"/check-runs?per_page=100"),
		githubInto(app, &detail, "/pulls/"+strconv.Itoa(pull.Number)),
	)
	return deploy.PRInfo{
		Number:    pull.Number,
		Title:     pull.Title,
		Author:    pull.User.Login,
		URL:       pull.HTMLURL,
		HeadSHA:   deploy.SHA(pull.Head.SHA),
		Draft:     pull.Draft,
		Checks:    checkStateOf(checks, anyCheck),
		CodeScene: checkStateOf(checks, isCodeScene),
		Mergeable: detail.Mergeable != nil && *detail.Mergeable,
		Behind:    detail.MergeableState == "behind",
	}, err
}

func (s *Services) readPlanSources(ctx context.Context) (planSources, error) {
	var src planSources
	app := s.Config.Release
	err := task.Run(ctx,
		githubInto(app, &src.main, "/branches/"+mainBranch),
		githubMaybeInto(app, &src.live, "/git/ref/heads/"+deployBranch),
		githubInto(app, &src.tags, "/git/matching-refs/tags/v"),
		githubInto(app, &src.releases, "/releases?per_page=10"),
		githubInto(app, &src.pulls, "/pulls?state=open&per_page="+strconv.Itoa(planPRs)),
		githubInto(app.workflows(), &src.runs, "/actions/workflows/"+releaseWorkflow+"/runs?per_page=10"),
	)
	return src, err
}

func (s *Services) readOpenPRs(ctx context.Context, pulls []githubPull) ([]deploy.PRInfo, error) {
	ready := slices.DeleteFunc(slices.Clone(pulls), func(p githubPull) bool { return p.Draft })
	if len(ready) == 0 {
		return []deploy.PRInfo{}, nil
	}
	return task.Map(ctx, ready, len(ready), s.prInfo)
}

func liveVersionOf(releases []githubRelease, liveSHA string) string {
	i := slices.IndexFunc(releases, func(r githubRelease) bool { return r.TargetCommitish == liveSHA })
	if i < 0 {
		return ""
	}
	return releases[i].TagName
}

func releasesOf(releases []githubRelease) []deployRelease {
	out := make([]deployRelease, len(releases))
	for i, r := range releases {
		out[i] = deployRelease{Version: r.TagName, SHA: r.TargetCommitish, URL: r.HTMLURL, PublishedAt: r.PublishedAt}
	}
	return out
}

func planOf(src planSources) *DeployPlan {
	plan := &DeployPlan{
		MainSHA:     src.main.Commit.SHA,
		Releases:    releasesOf(src.releases),
		ActiveRunID: activeRunID(src.runs.WorkflowRuns),
	}
	if src.live != nil {
		plan.LiveSHA = src.live.Object.SHA
		plan.LiveVersion = liveVersionOf(src.releases, plan.LiveSHA)
		plan.InSync = plan.LiveSHA == plan.MainSHA
	}
	if latest, found := latestTag(src.tags); found {
		plan.LastTag, plan.NextVersion = latest.tag, nextVersion(latest)
	}
	return plan
}

func (s *Services) compareLive(ctx context.Context, plan *DeployPlan) (githubCompare, error) {
	if plan.LiveSHA == "" {
		return githubCompare{}, nil
	}
	return githubJSON[githubCompare](ctx, s.Config.Release, "/compare/"+plan.LiveSHA+"..."+plan.MainSHA)
}

func (s *Services) PlanDeploy(ctx context.Context) (*DeployPlan, error) {
	src, err := s.readPlanSources(ctx)
	if err != nil {
		return nil, err
	}
	plan := planOf(src)
	compare, err := s.compareLive(ctx, plan)
	if err != nil {
		return nil, err
	}
	plan.Commits, plan.Services = commitsOf(compare), changedServices(compare)
	plan.PRs, err = s.readOpenPRs(ctx, src.pulls)
	return plan, err
}

func (s *Services) ReadDeployPlan(ctx context.Context) DeployPlanResult {
	plan, err := s.PlanDeploy(ctx)
	if err != nil {
		message := err.Error()
		return DeployPlanResult{PlanError: &message}
	}
	return DeployPlanResult{Plan: plan}
}
