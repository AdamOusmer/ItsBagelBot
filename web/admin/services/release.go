// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package services

import (
	"cmp"
	"context"
	"encoding/json/v2"
	"errors"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/task"

	"ItsBagelBot/internal/domain/rpc/deploy"

	"ItsBagelBot/web/dashboard/platform/rpc"
)

const (
	releaseWorkflow     = "release.yml"
	imageWorkflow       = "publish-images.yml"
	mainBranch          = "main"
	defaultRunListLimit = 30
	findDispatchedTries = 10
	findDispatchedPage  = 10
	dispatchBackdate    = 5 * time.Second
)

const (
	runWaiting   deploy.RunState = "waiting"
	runCancelled deploy.RunState = "cancelled"

	actionRollback deploy.Action = "rollback"
)

var (
	activeStatuses    = []string{"queued", "in_progress", "waiting", "requested", "pending"}
	queuedJobStatuses = []string{"queued", "pending"}
	notStartedStates  = []deploy.StageState{deploy.StatePending, deploy.StateSkipped}
)

var conclusionStates = map[string]deploy.StageState{
	"success":   deploy.StateSucceeded,
	"skipped":   deploy.StateSkipped,
	"cancelled": deploy.StateCancelled,
}

var rpcStatuses = map[rpc.Code]int{
	rpc.CodeInvalid:     http.StatusBadRequest,
	rpc.CodeNotFound:    http.StatusNotFound,
	rpc.CodeForbidden:   http.StatusForbidden,
	rpc.CodeConflict:    http.StatusConflict,
	rpc.CodeUnavailable: http.StatusServiceUnavailable,
	rpc.CodeInternal:    http.StatusInternalServerError,
}

var (
	buildJobName    = regexp.MustCompile(`^Build (.+?)( Intel x86_64)?$`)
	manifestJobName = regexp.MustCompile(`^Publish manifest (.+)$`)
)

func DeployStatus(err error) int {
	var refused *statusError
	if errors.As(err, &refused) {
		return cleanedStatus(refused.status)
	}
	if status, known := rpcStatuses[rpc.CodeOf(err)]; known {
		return status
	}
	return http.StatusServiceUnavailable
}

func cleanedStatus(status int) int {
	if status == http.StatusUnprocessableEntity {
		return http.StatusBadRequest
	}
	return status
}

type workflowRun struct {
	ID           int64     `json:"id"`
	DisplayTitle string    `json:"display_title"`
	Status       string    `json:"status"`
	Conclusion   string    `json:"conclusion"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
	HeadSHA      string    `json:"head_sha"`
}

type workflowRunList struct {
	WorkflowRuns []workflowRun `json:"workflow_runs"`
}

type workflowJob struct {
	Name        string     `json:"name"`
	Status      string     `json:"status"`
	Conclusion  string     `json:"conclusion"`
	StartedAt   *time.Time `json:"started_at"`
	CompletedAt *time.Time `json:"completed_at"`
	HTMLURL     string     `json:"html_url"`
}

type workflowJobList struct {
	Jobs []workflowJob `json:"jobs"`
}

type DeployRun struct {
	ID        string          `json:"id"`
	Seq       int64           `json:"seq"`
	Kind      deploy.RunKind  `json:"kind"`
	Version   string          `json:"version,omitempty"`
	TargetSHA string          `json:"target_sha,omitempty"`
	Actor     deploy.Actor    `json:"actor"`
	State     deploy.RunState `json:"state"`
	Stages    []deploy.Stage  `json:"stages"`
	Outputs   struct{}        `json:"outputs"`
	Failure   *deploy.Failure `json:"failure,omitempty"`
	CreatedAt time.Time       `json:"created_at"`
	UpdatedAt time.Time       `json:"updated_at"`
}

type deployRunSummary struct {
	ID        string          `json:"id"`
	Kind      deploy.RunKind  `json:"kind"`
	Version   string          `json:"version,omitempty"`
	TargetSHA string          `json:"target_sha,omitempty"`
	State     deploy.RunState `json:"state"`
	Actor     deploy.Actor    `json:"actor"`
	CreatedAt time.Time       `json:"created_at"`
	UpdatedAt time.Time       `json:"updated_at"`
}

type DeployRunsResult struct {
	Runs      []deployRunSummary `json:"runs"`
	Active    *DeployRun         `json:"active"`
	RunsError *string            `json:"runsError"`
}

type DeployStart struct {
	deploy.StartRequest
	ActorLogin string
}

type RunVerb string

const (
	VerbResume  RunVerb = "resume"
	VerbCancel  RunVerb = "cancel"
	VerbApprove RunVerb = "approve"
)

var runVerbPaths = map[RunVerb]string{
	VerbResume: "rerun-failed-jobs",
	VerbCancel: "cancel",
}

type runTitle struct {
	kind    deploy.RunKind
	version string
	login   string
}

func parseTitle(title string) runTitle {
	head, login, _ := strings.Cut(title, " by ")
	parsed := runTitle{kind: deploy.KindRelease, login: login}
	fields := strings.Fields(head)
	if len(fields) > 0 && len(deploy.StagesFor(deploy.RunKind(fields[0]))) > 0 {
		parsed.kind = deploy.RunKind(fields[0])
	}
	if len(fields) > 1 {
		parsed.version = fields[1]
	}
	return parsed
}

func isActive(run workflowRun) bool { return slices.Contains(activeStatuses, run.Status) }

func runStateOf(run workflowRun) deploy.RunState {
	switch {
	case run.Status == "waiting":
		return runWaiting
	case isActive(run):
		return deploy.RunRunning
	case run.Conclusion == "success":
		return deploy.RunSucceeded
	case run.Conclusion == "cancelled":
		return runCancelled
	}
	return deploy.RunFailed
}

func missingJobState(runDone bool) deploy.StageState {
	if runDone {
		return deploy.StateSkipped
	}
	return deploy.StatePending
}

func inFlightState(status string) (deploy.StageState, bool) {
	switch {
	case status == "waiting":
		return deploy.StateWaiting, true
	case slices.Contains(queuedJobStatuses, status):
		return deploy.StatePending, true
	case status != "completed":
		return deploy.StateRunning, true
	}
	return "", false
}

func jobStateOf(job *workflowJob, runDone bool) deploy.StageState {
	if job == nil {
		return missingJobState(runDone)
	}
	if state, inFlight := inFlightState(job.Status); inFlight {
		return state
	}
	if state, known := conclusionStates[job.Conclusion]; known {
		return state
	}
	return deploy.StateFailed
}

func failureOf(id deploy.StageID, job *workflowJob) *deploy.Failure {
	actions := []deploy.Action{deploy.ActionResume, deploy.ActionCancel}
	if id == deploy.StagePromote {
		actions = []deploy.Action{deploy.ActionResume, actionRollback, deploy.ActionCancel}
	}
	conclusion := job.Conclusion
	if conclusion == "" {
		conclusion = "failed"
	}
	return &deploy.Failure{Code: deploy.FailGitHub, Message: string(id) + " " + conclusion, Actions: actions}
}

func stageOf(id deploy.StageID, job *workflowJob, runDone bool) deploy.Stage {
	state := jobStateOf(job, runDone)
	stage := deploy.Stage{ID: id, State: state, Progress: deploy.Progress{Total: 1}}
	if state == deploy.StateSucceeded {
		stage.Progress.Done = 1
	}
	if state == deploy.StateWaiting {
		stage.Waiting = "waiting for the production environment review on GitHub"
	}
	if job == nil {
		return stage
	}
	stage.StartedAt, stage.EndedAt = job.StartedAt, job.CompletedAt
	stage.Links = []deploy.Link{{Label: "GitHub", URL: job.HTMLURL}}
	if state == deploy.StateFailed {
		stage.Failure = failureOf(id, job)
	}
	return stage
}

func summaryOf(run workflowRun) deployRunSummary {
	title := parseTitle(run.DisplayTitle)
	return deployRunSummary{
		ID:        strconv.FormatInt(run.ID, 10),
		Kind:      title.kind,
		Version:   title.version,
		TargetSHA: run.HeadSHA,
		State:     runStateOf(run),
		Actor:     deploy.Actor{Login: title.login},
		CreatedAt: run.CreatedAt,
		UpdatedAt: run.UpdatedAt,
	}
}

func completedJobs(jobs []workflowJob) int {
	done := 0
	for _, job := range jobs {
		if job.Status == "completed" {
			done++
		}
	}
	return done
}

func firstFailure(stages []deploy.Stage) *deploy.Failure {
	for _, stage := range stages {
		if stage.Failure != nil {
			return stage.Failure
		}
	}
	return nil
}

func runOf(run workflowRun, jobs []workflowJob) *DeployRun {
	summary := summaryOf(run)
	done := !isActive(run)
	byName := make(map[string]*workflowJob, len(jobs))
	for i := range jobs {
		byName[jobs[i].Name] = &jobs[i]
	}
	stages := []deploy.Stage{}
	for _, id := range deploy.StagesFor(summary.Kind) {
		stages = append(stages, stageOf(id, byName[string(id)], done))
	}
	return &DeployRun{
		ID:        summary.ID,
		Seq:       run.UpdatedAt.UnixMilli() + int64(completedJobs(jobs)),
		Kind:      summary.Kind,
		Version:   summary.Version,
		TargetSHA: summary.TargetSHA,
		Actor:     summary.Actor,
		State:     summary.State,
		Stages:    stages,
		Failure:   firstFailure(stages),
		CreatedAt: summary.CreatedAt,
		UpdatedAt: summary.UpdatedAt,
	}
}

func (s *Services) workflowRuns(ctx context.Context, perPage int) ([]workflowRun, error) {
	list, err := githubJSON[workflowRunList](ctx, s.Config.Release, "/actions/workflows/"+releaseWorkflow+"/runs?per_page="+strconv.Itoa(perPage))
	return list.WorkflowRuns, err
}

func runPath(runID string) string { return "/actions/runs/" + url.PathEscape(runID) }

func (s *Services) DeployRun(ctx context.Context, runID string) (*DeployRun, error) {
	var head workflowRun
	var jobs workflowJobList
	app := s.Config.Release
	err := task.Run(ctx,
		githubInto(app, &head, runPath(runID)),
		githubInto(app, &jobs, runPath(runID)+"/jobs?per_page=50"),
	)
	if err != nil {
		return nil, err
	}
	run := runOf(head, jobs.Jobs)
	return run, s.addBuildItems(ctx, run, head)
}

func imageRunFilter(run *DeployRun, head workflowRun) string {
	switch {
	case run.Kind == deploy.KindBump:
		return "branch=" + mainBranch + "&head_sha=" + head.HeadSHA
	case run.Version != "":
		return "branch=" + url.QueryEscape(run.Version)
	}
	return ""
}

func imageOf(job workflowJob) string {
	if match := manifestJobName.FindStringSubmatch(job.Name); match != nil {
		return match[1]
	}
	if match := buildJobName.FindStringSubmatch(job.Name); match != nil {
		return match[1]
	}
	return ""
}

func groupState(jobs []workflowJob) deploy.StageState {
	states := make([]deploy.StageState, len(jobs))
	for i := range jobs {
		states[i] = jobStateOf(&jobs[i], false)
	}
	switch {
	case slices.Contains(states, deploy.StateFailed):
		return deploy.StateFailed
	case !slices.ContainsFunc(states, func(s deploy.StageState) bool { return s != deploy.StateSucceeded }):
		return deploy.StateSucceeded
	case slices.ContainsFunc(states, func(s deploy.StageState) bool { return s != deploy.StatePending }):
		return deploy.StateRunning
	}
	return deploy.StatePending
}

func imageItems(jobs []workflowJob) []deploy.Item {
	order := []string{}
	groups := map[string][]workflowJob{}
	for _, job := range jobs {
		image := imageOf(job)
		if image == "" {
			continue
		}
		if _, seen := groups[image]; !seen {
			order = append(order, image)
		}
		groups[image] = append(groups[image], job)
	}
	items := make([]deploy.Item, 0, len(order))
	for _, image := range order {
		group := groups[image]
		items = append(items, deploy.Item{
			Key:      image,
			Label:    image,
			State:    groupState(group),
			URL:      group[0].HTMLURL,
			Progress: deploy.Progress{Done: completedJobs(group), Total: len(group)},
		})
	}
	return items
}

func (s *Services) buildJobs(ctx context.Context, filter string) ([]workflowJob, error) {
	app := s.Config.Release
	runs, err := githubJSON[workflowRunList](ctx, app, "/actions/workflows/"+imageWorkflow+"/runs?event=push&per_page=1&"+filter)
	if err != nil || len(runs.WorkflowRuns) == 0 {
		return nil, err
	}
	jobs, err := githubJSON[workflowJobList](ctx, app, runPath(strconv.FormatInt(runs.WorkflowRuns[0].ID, 10))+"/jobs?per_page=100")
	return jobs.Jobs, err
}

func startedBuild(run *DeployRun) *deploy.Stage {
	for i := range run.Stages {
		stage := &run.Stages[i]
		if stage.ID == deploy.StageBuild && !slices.Contains(notStartedStates, stage.State) {
			return stage
		}
	}
	return nil
}

func (s *Services) addBuildItems(ctx context.Context, run *DeployRun, head workflowRun) error {
	stage := startedBuild(run)
	filter := imageRunFilter(run, head)
	if stage == nil || filter == "" {
		return nil
	}
	jobs, err := s.buildJobs(ctx, filter)
	if err != nil {
		return err
	}
	stage.Items = imageItems(jobs)
	stage.Progress = deploy.Progress{Total: len(stage.Items)}
	for _, item := range stage.Items {
		run.Seq += int64(item.Progress.Done)
		if item.State == deploy.StateSucceeded {
			stage.Progress.Done++
		}
	}
	return nil
}

func (s *Services) listDeployRuns(ctx context.Context) ([]deployRunSummary, string, error) {
	runs, err := s.workflowRuns(ctx, defaultRunListLimit)
	if err != nil {
		return nil, "", err
	}
	summaries := make([]deployRunSummary, len(runs))
	for i, run := range runs {
		summaries[i] = summaryOf(run)
	}
	return summaries, activeRunID(runs), nil
}

func activeRunID(runs []workflowRun) string {
	if i := slices.IndexFunc(runs, isActive); i >= 0 {
		return strconv.FormatInt(runs[i].ID, 10)
	}
	return ""
}

func (s *Services) ActiveDeployRunID(ctx context.Context) string {
	_, activeID, err := s.listDeployRuns(ctx)
	if err != nil {
		return ""
	}
	return activeID
}

func (s *Services) ReadDeployRuns(ctx context.Context) DeployRunsResult {
	summaries, activeID, err := s.listDeployRuns(ctx)
	if err != nil {
		return failedRuns(err)
	}
	result := DeployRunsResult{Runs: summaries}
	if activeID == "" {
		return result
	}
	if result.Active, err = s.DeployRun(ctx, activeID); err != nil {
		return failedRuns(err)
	}
	return result
}

func failedRuns(err error) DeployRunsResult {
	message := err.Error()
	return DeployRunsResult{Runs: []deployRunSummary{}, RunsError: &message}
}

func dispatchTitle(req DeployStart, login string) string {
	return string(req.Kind) + " " + cmp.Or(string(req.Version), string(req.RollbackTo)) + " by " + login
}

func joinInts(values []int) string {
	parts := make([]string, len(values))
	for i, value := range values {
		parts[i] = strconv.Itoa(value)
	}
	return strings.Join(parts, ",")
}

func dispatchInputs(req DeployStart, login string) (map[string]string, error) {
	changelog := ""
	if req.Changelog != nil {
		encoded, err := json.Marshal(req.Changelog)
		if err != nil {
			return nil, err
		}
		changelog = string(encoded)
	}
	return map[string]string{
		"kind":        string(req.Kind),
		"version":     string(req.Version),
		"rollback_to": string(req.RollbackTo),
		"target_sha":  string(req.TargetSHA),
		"prs":         joinInts(req.PRs),
		"services":    strings.Join(req.Services, ","),
		"changelog":   changelog,
		"actor":       login,
	}, nil
}

func (s *Services) findDispatched(ctx context.Context, title string, since time.Time) (workflowRun, error) {
	for range findDispatchedTries {
		runs, err := s.workflowRuns(ctx, findDispatchedPage)
		if err != nil {
			return workflowRun{}, err
		}
		i := slices.IndexFunc(runs, func(run workflowRun) bool {
			return run.DisplayTitle == title && !run.CreatedAt.Before(since)
		})
		if i >= 0 {
			return runs[i], nil
		}
		select {
		case <-ctx.Done():
			return workflowRun{}, ctx.Err()
		case <-time.After(time.Second):
		}
	}
	return workflowRun{}, statusErrorf(http.StatusGatewayTimeout, "the release workflow was dispatched but its run has not appeared yet")
}

func (s *Services) StartDeploy(ctx context.Context, req DeployStart) (*DeployRun, error) {
	login := cmp.Or(req.ActorLogin, req.ActorID)
	since := time.Now().Add(-dispatchBackdate)
	inputs, err := dispatchInputs(req, login)
	if err != nil {
		return nil, err
	}
	body := map[string]any{"ref": mainBranch, "inputs": inputs}
	call := githubCall{Method: http.MethodPost, Path: "/actions/workflows/" + releaseWorkflow + "/dispatches", Body: body}
	if _, err := githubSend(ctx, s.Config.Release, call); err != nil {
		return nil, err
	}
	dispatched, err := s.findDispatched(ctx, dispatchTitle(req, login), since)
	if err != nil {
		return nil, err
	}
	return s.DeployRun(ctx, strconv.FormatInt(dispatched.ID, 10))
}

func (s *Services) DeployRunVerb(ctx context.Context, verb RunVerb, runID string) (*DeployRun, error) {
	suffix, known := runVerbPaths[verb]
	if !known {
		return nil, statusErrorf(http.StatusConflict, "approve the production environment on the GitHub run page")
	}
	call := githubCall{Method: http.MethodPost, Path: runPath(runID) + "/" + suffix}
	if _, err := githubSend(ctx, s.Config.Release, call); err != nil {
		return nil, err
	}
	return s.DeployRun(ctx, runID)
}
