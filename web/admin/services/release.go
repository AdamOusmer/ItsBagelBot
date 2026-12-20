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

	"ItsBagelBot/internal/domain/rpc/deploy"

	"ItsBagelBot/web/console/platform/rpc"
)

const (
	releaseWorkflow     = "release.yml"
	imageWorkflow       = "publish-images.yml"
	mainBranch          = "main"
	defaultRunListLimit = 30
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
	sourceSHA       = regexp.MustCompile(`^[0-9a-f]{40}$`)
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
	Path         string    `json:"path"`
	Event        string    `json:"event"`
	HeadBranch   string    `json:"head_branch"`
	DisplayTitle string    `json:"display_title"`
	Status       string    `json:"status"`
	Conclusion   string    `json:"conclusion"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
	HeadSHA      string    `json:"head_sha"`
}

func (run workflowRun) isRelease() bool {
	if run.ID <= 0 || run.Path != ".github/workflows/"+releaseWorkflow {
		return false
	}
	return run.Event == "workflow_dispatch" && run.HeadBranch == mainBranch
}

type workflowRunList struct {
	WorkflowRuns []workflowRun `json:"workflow_runs"`
}

type workflowStep struct {
	Name string `json:"name"`
}

type workflowJob struct {
	Name        string         `json:"name"`
	Status      string         `json:"status"`
	Conclusion  string         `json:"conclusion"`
	StartedAt   *time.Time     `json:"started_at"`
	CompletedAt *time.Time     `json:"completed_at"`
	HTMLURL     string         `json:"html_url"`
	Steps       []workflowStep `json:"steps"`
}

type workflowJobList struct {
	TotalCount int           `json:"total_count"`
	Jobs       []workflowJob `json:"jobs"`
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
	target  string
}

func parseTitle(title string) runTitle {
	head, login, _ := strings.Cut(title, " by ")
	login, target, _ := strings.Cut(login, " @")
	parsed := runTitle{kind: deploy.KindRelease, login: login}
	if sourceSHA.MatchString(target) {
		parsed.target = target
	}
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

func (app ReleaseApp) summaryOf(run workflowRun) deployRunSummary {
	title := parseTitle(run.DisplayTitle)
	if !app.separateWorkflows() {
		title.target = run.HeadSHA
	}
	return deployRunSummary{
		ID:        strconv.FormatInt(run.ID, 10),
		Kind:      title.kind,
		Version:   title.version,
		TargetSHA: title.target,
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

func (app ReleaseApp) runOf(run workflowRun, jobs, protected []workflowJob) *DeployRun {
	summary := app.summaryOf(run)
	done := !isActive(run)
	byName := make(map[string]*workflowJob, len(jobs))
	for i := range jobs {
		byName[jobs[i].Name] = &jobs[i]
	}
	if app.separateWorkflows() {
		summary.TargetSHA = cmp.Or(buildSource(byName[string(deploy.StageBuild)]), summary.TargetSHA)
	}
	stages := []deploy.Stage{}
	for _, id := range deploy.StagesFor(summary.Kind) {
		stage := stageOf(id, byName[string(id)], done)
		if id == deploy.StageBuild {
			includeProtected(&stage, protected)
			stage.Items = reusedImages(byName[string(id)])
		}
		stages = append(stages, stage)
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
	path := "/actions/workflows/" + releaseWorkflow + "/runs?event=workflow_dispatch&branch=" + mainBranch + "&per_page=" + strconv.Itoa(perPage)
	list, err := githubJSON[workflowRunList](ctx, s.Config.Release.workflows(), path)
	return slices.DeleteFunc(list.WorkflowRuns, func(run workflowRun) bool { return !run.isRelease() }), err
}

func runPath(id int64) string { return "/actions/runs/" + strconv.FormatInt(id, 10) }

func parseRunID(raw string) (int64, bool) {
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || id <= 0 {
		return 0, false
	}
	return id, strconv.FormatInt(id, 10) == raw
}

func (app ReleaseApp) releaseRun(ctx context.Context, runID string) (workflowRun, error) {
	id, ok := parseRunID(runID)
	if !ok {
		return workflowRun{}, statusErrorf(http.StatusBadRequest, "invalid release run ID")
	}
	run, err := githubJSON[workflowRun](ctx, app, runPath(id))
	if err != nil {
		return workflowRun{}, err
	}
	if run.ID != id || !run.isRelease() {
		return workflowRun{}, statusErrorf(http.StatusNotFound, "release run not found")
	}
	return run, nil
}

func (app ReleaseApp) runJobs(ctx context.Context, id int64) ([]workflowJob, error) {
	path := runPath(id) + "/jobs?per_page=100&page="
	var jobs []workflowJob
	for page := 1; ; page++ {
		result, err := githubJSON[workflowJobList](ctx, app, path+strconv.Itoa(page))
		if err != nil {
			return nil, err
		}
		jobs = append(jobs, result.Jobs...)
		if len(jobs) >= result.TotalCount {
			return jobs, nil
		}
		if len(result.Jobs) == 0 {
			return nil, statusErrorf(http.StatusBadGateway, "incomplete job list for run %d", id)
		}
	}
}

func (s *Services) DeployRun(ctx context.Context, runID string) (*DeployRun, error) {
	app := s.Config.Release.workflows()
	head, err := app.releaseRun(ctx, runID)
	if err != nil {
		return nil, err
	}
	jobs, err := app.runJobs(ctx, head.ID)
	if err != nil {
		return nil, err
	}
	protected := protectedJobs(jobs)
	run := s.Config.Release.runOf(head, jobs, protected)
	return run, s.addBuildItems(ctx, run, protected)
}

func protectedJobs(jobs []workflowJob) []workflowJob {
	var nested []workflowJob
	for _, job := range jobs {
		name, ok := strings.CutPrefix(job.Name, "protected / ")
		if !ok || job.Conclusion == "skipped" {
			continue
		}
		job.Name = name
		nested = append(nested, job)
	}
	return nested
}

func includeProtected(stage *deploy.Stage, jobs []workflowJob) {
	if len(jobs) == 0 || stage.State == deploy.StateFailed {
		return
	}
	stage.State = groupState(jobs)
	switch stage.State {
	case deploy.StateFailed:
		i := slices.IndexFunc(jobs, func(job workflowJob) bool { return jobStateOf(&job, false) == deploy.StateFailed })
		job := &jobs[i]
		stage.Failure, stage.EndedAt = failureOf(stage.ID, job), job.CompletedAt
		stage.Links = append(stage.Links, deploy.Link{Label: job.Name, URL: job.HTMLURL})
	case deploy.StateRunning, deploy.StatePending:
		stage.State, stage.EndedAt = deploy.StateRunning, nil
	default:
		stage.EndedAt = latestCompletion(stage.EndedAt, jobs)
	}
}

func latestCompletion(end *time.Time, jobs []workflowJob) *time.Time {
	for _, job := range jobs {
		if job.CompletedAt == nil {
			continue
		}
		if end == nil || job.CompletedAt.After(*end) {
			end = job.CompletedAt
		}
	}
	return end
}

func buildSource(job *workflowJob) string {
	sha := buildOutput(job, "source ")
	if sourceSHA.MatchString(sha) {
		return sha
	}
	return ""
}

func reusedImages(job *workflowJob) []deploy.Item {
	if job == nil || job.Conclusion != "success" {
		return nil
	}
	names := strings.Split(buildOutput(job, "reused "), ",")
	var items []deploy.Item
	for _, name := range deploy.ProtectedImages() {
		if slices.Contains(names, name) {
			items = append(items, deploy.Item{
				Key: name, Label: name, State: deploy.StateSucceeded, URL: job.HTMLURL,
				Progress: deploy.Progress{Done: 1, Total: 1},
			})
		}
	}
	return items
}

func buildOutput(job *workflowJob, prefix string) string {
	if job == nil {
		return ""
	}
	for _, step := range job.Steps {
		if value, ok := strings.CutPrefix(step.Name, prefix); ok {
			return value
		}
	}
	return ""
}

func imageRunFilter(run *DeployRun) string {
	switch {
	case run.Kind == deploy.KindBump && run.TargetSHA != "":
		return "branch=" + mainBranch + "&head_sha=" + run.TargetSHA
	case run.Version != "":
		return "branch=" + url.QueryEscape(run.Version)
	}
	return ""
}

func imageOf(job workflowJob) string {
	if job.Conclusion == "skipped" {
		return ""
	}
	if match := manifestJobName.FindStringSubmatch(job.Name); match != nil {
		return match[1]
	}
	if match := buildJobName.FindStringSubmatch(job.Name); match != nil && match[1] != "go-services" {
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
	case slices.Contains(states, deploy.StateCancelled) && completedJobs(jobs) == len(jobs):
		return deploy.StateCancelled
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
	if filter == "" {
		return nil, nil
	}
	app := s.Config.Release
	runs, err := githubJSON[workflowRunList](ctx, app, "/actions/workflows/"+imageWorkflow+"/runs?event=push&per_page=1&"+filter)
	if err != nil || len(runs.WorkflowRuns) == 0 {
		return nil, err
	}
	return app.runJobs(ctx, runs.WorkflowRuns[0].ID)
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

func (s *Services) addBuildItems(ctx context.Context, run *DeployRun, protected []workflowJob) error {
	stage := startedBuild(run)
	if stage == nil {
		return nil
	}
	jobs, err := s.buildJobs(ctx, imageRunFilter(run))
	if err != nil {
		return err
	}
	run.Seq += int64(completedJobs(jobs))
	stage.Items = append(stage.Items, imageItems(append(jobs, protected...))...)
	if len(stage.Items) == 0 {
		return nil
	}
	stage.Progress = deploy.Progress{Total: len(stage.Items)}
	for _, item := range stage.Items {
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
		summaries[i] = s.Config.Release.summaryOf(run)
	}
	return summaries, activeRunID(runs), nil
}

func activeRunID(runs []workflowRun) string {
	for _, run := range runs {
		if run.isRelease() && isActive(run) {
			return strconv.FormatInt(run.ID, 10)
		}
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

func (s *Services) StartDeploy(ctx context.Context, req DeployStart) (*DeployRun, error) {
	login := cmp.Or(req.ActorLogin, req.ActorID)
	inputs, err := dispatchInputs(req, login)
	if err != nil {
		return nil, err
	}
	body := map[string]any{"ref": mainBranch, "inputs": inputs, "return_run_details": true}
	call := githubCall{Method: http.MethodPost, Path: "/actions/workflows/" + releaseWorkflow + "/dispatches", Body: body}
	res, err := githubSend(ctx, s.Config.Release.workflows(), call)
	if err != nil {
		return nil, err
	}
	dispatched, err := res.JSON[struct {
		ID int64 `json:"workflow_run_id"`
	}]()
	if err != nil || dispatched.ID <= 0 {
		return nil, statusErrorf(http.StatusBadGateway, "release dispatch returned no run ID")
	}
	return s.DeployRun(ctx, strconv.FormatInt(dispatched.ID, 10))
}

func (s *Services) DeployRunVerb(ctx context.Context, verb RunVerb, runID string) (*DeployRun, error) {
	suffix, known := runVerbPaths[verb]
	if !known {
		return nil, statusErrorf(http.StatusConflict, "approve the production environment on the GitHub run page")
	}
	app := s.Config.Release.workflows()
	run, err := app.releaseRun(ctx, runID)
	if err != nil {
		return nil, err
	}
	call := githubCall{Method: http.MethodPost, Path: runPath(run.ID) + "/" + suffix}
	if _, err := githubSend(ctx, app, call); err != nil {
		return nil, err
	}
	return s.DeployRun(ctx, runID)
}
