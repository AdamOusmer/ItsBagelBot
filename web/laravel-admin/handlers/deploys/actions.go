// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package deploys

import (
	"context"
	"encoding/json/v2"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"go.laravel.com/web"

	"ItsBagelBot/internal/domain/rpc/deploy"
	"ItsBagelBot/pkg/importer"

	"ItsBagelBot/web/laravel/platform/forms"

	"ItsBagelBot/web/laravel-admin/access"
	"ItsBagelBot/web/laravel-admin/actions"
	"ItsBagelBot/web/laravel-admin/handlers/engagement"
	"ItsBagelBot/web/laravel-admin/services"
)

const shaPrefixLen = 12

type deployForm struct {
	Kind       string
	Version    string
	TargetSHA  string
	Changelog  string
	RollbackTo string
	RunID      string
	Stage      string
	Rerun      string
	Tier       string
	Service    string
	Tag        string
	PR         []string
}

func readDeployForm(r *web.Request) (deployForm, error) {
	form, err := forms.ReadForm(r)
	if err != nil {
		return deployForm{}, err
	}
	return deployForm{
		Kind:       form.Text("kind"),
		Version:    form.Text("version"),
		TargetSHA:  form.Text("target_sha"),
		Changelog:  form.Text("changelog"),
		RollbackTo: form.Text("rollback_to"),
		RunID:      form.Text("run_id"),
		Stage:      form.Text("stage"),
		Rerun:      form.Text("rerun"),
		Tier:       form.Text("tier"),
		Service:    form.Text("service"),
		Tag:        form.Text("tag"),
		PR:         form.All("pr"),
	}, nil
}

func (f deployForm) trimmed() deployForm {
	for _, field := range []*string{&f.Kind, &f.Version, &f.TargetSHA, &f.Changelog, &f.RollbackTo, &f.RunID, &f.Stage, &f.Rerun, &f.Tier, &f.Service, &f.Tag} {
		*field = importer.TrimJS(*field)
	}
	prs := []string{}
	for _, raw := range f.PR {
		if text := importer.TrimJS(raw); text != "" {
			prs = append(prs, text)
		}
	}
	f.PR = prs
	return f
}

type step func(r *web.Request, admin *access.Admin, form deployForm) *web.Response

func manage(run step) engagement.Action {
	return engagement.Action{Key: access.DeploysManage, Run: func(r *web.Request, admin *access.Admin) *web.Response {
		form, err := readDeployForm(r)
		if err != nil {
			return web.Fail(err)
		}
		return run(r, admin, form.trimmed())
	}}
}

func indexAction(r *web.Request) *web.Response { return engagement.Dispatch(r, indexTable) }

func runAction(r *web.Request) *web.Response { return engagement.Dispatch(r, runTable) }

var runTable = map[string]engagement.Action{
	"cancel":  manage(runVerb(services.VerbCancel)),
	"resume":  manage(runVerb(services.VerbResume)),
	"approve": manage(runVerb(services.VerbApprove)),
}

var indexTable = buildIndexTable()

func buildIndexTable() map[string]engagement.Action {
	table := map[string]engagement.Action{
		"plan":  manage(planDeploy),
		"start": manage(startDeploy),
	}
	for name, action := range runTable {
		table[name] = action
	}
	for name, verb := range fluxVerbs {
		table[name] = manage(fluxStep(verb))
	}
	return table
}

func deployFailure(r *web.Request, err error) *web.Response {
	return actions.Fail(r, services.DeployStatus(err), err.Error())
}

func kindOf(form deployForm) (deploy.RunKind, *actions.Refusal) {
	kind := deploy.RunKind(form.Kind)
	if len(deploy.StagesFor(kind)) == 0 {
		return "", actions.BadRequest("invalid kind")
	}
	return kind, nil
}

func prsOf(form deployForm) ([]int, *actions.Refusal) {
	prs := []int{}
	for _, raw := range form.PR {
		number, ok := engagement.SafeInt(raw)
		if !ok || number <= 0 {
			return nil, actions.BadRequest("invalid pr number")
		}
		prs = append(prs, int(number))
	}
	return prs, nil
}

func hasTables(entry deploy.ChangelogEntry) bool {
	return entry.Title != nil && entry.Highlights != nil
}

func changelogOf(form deployForm) (*deploy.ChangelogEntry, *actions.Refusal) {
	if form.Changelog == "" {
		return nil, nil
	}
	var entry deploy.ChangelogEntry
	if err := json.Unmarshal([]byte(form.Changelog), &entry); err != nil || !hasTables(entry) {
		return nil, actions.BadRequest("invalid changelog")
	}
	return &entry, nil
}

func startOf(admin *access.Admin, form deployForm) (services.DeployStart, *actions.Refusal) {
	kind, refusal := kindOf(form)
	if refusal != nil {
		return services.DeployStart{}, refusal
	}
	prs, refusal := prsOf(form)
	if refusal != nil {
		return services.DeployStart{}, refusal
	}
	changelog, refusal := changelogOf(form)
	if refusal != nil {
		return services.DeployStart{}, refusal
	}
	return services.DeployStart{
		StartRequest: deploy.StartRequest{
			ActorID:    admin.ID,
			Kind:       kind,
			Version:    deploy.Version(form.Version),
			TargetSHA:  deploy.SHA(form.TargetSHA),
			PRs:        prs,
			Changelog:  changelog,
			RollbackTo: deploy.Version(form.RollbackTo),
		},
		ActorLogin: admin.Login,
	}, nil
}

type auditRef struct {
	action string
	target string
	detail string
}

func joinParts(parts ...string) string {
	return strings.Join(slices.DeleteFunc(parts, func(part string) bool { return part == "" }), " ")
}

func labelIf(condition bool, label string) string {
	if condition {
		return label
	}
	return ""
}

func startRef(req services.DeployStart) auditRef {
	subject := string(req.Version)
	if subject == "" {
		subject = string(req.RollbackTo)
	}
	action := "deploy_start"
	if req.Kind == deploy.KindRollback {
		action = "deploy_rollback"
	}
	sha := string(req.TargetSHA)
	prs := make([]string, len(req.PRs))
	for i, number := range req.PRs {
		prs[i] = strconv.Itoa(number)
	}
	return auditRef{
		action: action,
		target: joinParts(string(req.Kind), subject),
		detail: joinParts(
			string(req.Kind),
			subject,
			labelIf(sha != "", "sha "+sha[:min(len(sha), shaPrefixLen)]),
			labelIf(len(prs) > 0, "prs "+strings.Join(prs, ",")),
		),
	}
}

func recorded(r *web.Request, admin *access.Admin, ref auditRef, call func(context.Context) (*services.DeployRun, error)) (*services.DeployRun, error) {
	line := services.AuditLine{Action: ref.action, Target: ref.target, Detail: ref.detail}
	run, err := call(context.WithoutCancel(r.Context()))
	if err != nil {
		line.Error = err.Error()
		actions.Record(r, admin, line)
		return nil, err
	}
	line.Target, line.OK = run.ID, true
	actions.Record(r, admin, line)
	return run, nil
}

func planDeploy(r *web.Request, _ *access.Admin, form deployForm) *web.Response {
	if _, refusal := kindOf(form); refusal != nil {
		return actions.Refuse(r, refusal)
	}
	plan, err := services.From(r.Context()).PlanDeploy(r.Context())
	if err != nil {
		return deployFailure(r, err)
	}
	return forms.Ok(r, map[string]any{"plan": plan})
}

func startDeploy(r *web.Request, admin *access.Admin, form deployForm) *web.Response {
	req, refusal := startOf(admin, form)
	if refusal != nil {
		return actions.Refuse(r, refusal)
	}
	svc := services.From(r.Context())
	run, err := recorded(r, admin, startRef(req), func(ctx context.Context) (*services.DeployRun, error) {
		return svc.StartDeploy(ctx, req)
	})
	if err != nil {
		return deployFailure(r, err)
	}
	return web.Redirect("/deploys/" + url.PathEscape(run.ID)).WithStatus(http.StatusSeeOther)
}

func runVerb(verb services.RunVerb) step {
	return func(r *web.Request, admin *access.Admin, form deployForm) *web.Response {
		if form.RunID == "" {
			return actions.Refuse(r, actions.BadRequest("run_id required"))
		}
		if form.Stage != "" && !slices.Contains(deploy.StagesFor(deploy.KindRelease), deploy.StageID(form.Stage)) {
			return actions.Refuse(r, actions.BadRequest("invalid stage"))
		}
		ref := auditRef{
			action: "deploy_" + string(verb),
			target: form.RunID,
			detail: joinParts(form.Stage, labelIf(form.Rerun == "true", "rerun")),
		}
		svc := services.From(r.Context())
		run, err := recorded(r, admin, ref, func(ctx context.Context) (*services.DeployRun, error) {
			return svc.DeployRunVerb(ctx, verb, form.RunID)
		})
		if err != nil {
			return deployFailure(r, err)
		}
		return forms.Ok(r, map[string]any{"run": run})
	}
}
