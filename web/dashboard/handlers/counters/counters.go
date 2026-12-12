// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package counters

import (
	"cmp"
	"context"
	"net/http"
	"regexp"
	"slices"
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"ItsBagelBot/internal/domain/validate"
	"ItsBagelBot/pkg/catalog"

	"ItsBagelBot/web/dashboard/handlers/commands"
	"ItsBagelBot/web/dashboard/platform/forms"
	"ItsBagelBot/web/dashboard/platform/rpc"
	"ItsBagelBot/web/dashboard/platform/session"
	"ItsBagelBot/web/dashboard/services"
)

const entriesShown = 25

var viewerIDDigits = regexp.MustCompile(`^\d+$`)

var errUnknownCounter = &rpc.Error{Message: "unknown counter", Code: rpc.CodeNotFound}

func Register(r *routing.Router, _ *services.Services) {
	r.Get("/counters", showCounters)
	r.Post("/counters", counterAction)
	r.Get("/timers", showTimers)
	r.Post("/timers", timerAction)
	r.Get("/quotes", showQuotes)
	r.Post("/quotes", quoteAction)
}

func RegisterAPI(r *routing.Router, _ *services.Services) {
	r.Get("/counters/list", counterList)
}

func requireFound(found bool) error {
	if !found {
		return errUnknownCounter
	}
	return nil
}

func selectedEntries(ctx context.Context, uid string, selected services.CounterDef, props inertia.Props) {
	if rows, err := services.From(ctx).CounterEntries(ctx, uid, selected.Name, entriesShown); err == nil {
		props["entries"] = rows
	}
	if selected.Scope == services.ScopeViewer {
		return
	}
	id, _ := props["sourceID"].(string)
	options, err := counterSources(ctx, uid, selected)
	source, found := options.selected(id)
	props["sources"] = options
	props["sourceID"] = source.ID
	stale := id != "" && !found
	props["sourcesUnavailable"] = err != nil || stale
}

func showCounters(r *web.Request) *web.Response {
	selected := services.NormalizeCounterName(r.URL.Query().Get("c"))
	return page{
		component: "Counters",
		module:    catalog.ModCounters,
		read: func(ctx context.Context, uid string) (inertia.Props, error) {
			svc := services.From(ctx)
			counters, err := svc.ListCounters(ctx, uid)
			if err != nil {
				return nil, err
			}
			props := inertia.Props{
				"counters": counters, "selected": selected, "entries": []services.CounterEntryView{},
				"canImport": session.HasOwnerAccess(session.Current(r)),
				"sourceID":  r.URL.Query().Get("reward"),
			}

			for _, c := range counters {
				if c.Name == selected && c.Scope != services.ScopeChannel {
					selectedEntries(ctx, uid, c, props)
					break
				}
			}
			return props, nil
		},
		blank: func() inertia.Props {
			return inertia.Props{"counters": []services.CounterDef{}, "selected": "", "entries": []services.CounterEntryView{}}
		},
	}.render(r)
}

func delegateBlocked(s *session.Session) bool {
	if s == nil || s.DelegateOf == "" {
		return false
	}
	return !slices.Contains(s.Sections, "commands") && !slices.Contains(s.Sections, "modules")
}

type counterRef struct {
	Name  string                `json:"name"`
	Scope services.CounterScope `json:"scope"`
}

func counterList(r *web.Request) *web.Response {
	current := session.Current(r)
	empty := map[string]any{"counters": []counterRef{}}
	if delegateBlocked(current) {
		return web.JSON(empty).WithStatus(http.StatusForbidden)
	}
	if current == nil || current.EffectiveID() == "" {
		return web.JSON(empty).WithStatus(http.StatusUnauthorized)
	}
	counters, err := services.From(r.Context()).ListCounters(r.Context(), current.EffectiveID())
	if err != nil {
		return web.JSON(empty).WithStatus(http.StatusServiceUnavailable)
	}
	refs := make([]counterRef, 0, len(counters))
	for _, c := range counters {
		refs = append(refs, counterRef{Name: c.Name, Scope: c.Scope})
	}
	return web.JSON(map[string]any{"counters": refs})
}

type namedValue struct {
	name  string
	value string
}

func readNamedValue(f forms.Form) (namedValue, bool) {
	name := services.NormalizeCounterName(f.Text("name"))
	value, ok := services.ParseCounterValue(f.Text("value"))
	return namedValue{name: name, value: value}, name != "" && ok
}

func bucketTarget(f forms.Form) (services.CounterTarget, bool) {
	viewerID := strings.TrimSpace(f.Text("viewer_id"))
	if viewerID != "" && !viewerIDDigits.MatchString(viewerID) {
		return services.CounterTarget{}, false
	}
	return services.CounterTarget{ViewerID: viewerID, Command: services.NormalizeCounterName(f.Text("command"))}, true
}

func usableBucket(t services.CounterTarget, found bool) bool {
	return found && !emptyBucket(t)
}

func emptyBucket(t services.CounterTarget) bool {
	return t.ViewerID == "" && t.Command == ""
}

func validRename(name, newName string) bool {
	return name != "" && newName != "" && newName != name
}

func hasBuckets(c *services.CounterDef) bool {
	return c != nil && c.Scope != services.ScopeChannel
}

func bucketLabel(t services.CounterTarget) string {
	if emptyBucket(t) {
		return ""
	}
	if t.Command != "" {
		return "[" + t.ViewerID + ":" + t.Command + "]"
	}
	return "[" + t.ViewerID + "]"
}

func resolveAddTarget(c call, scope services.CounterScope, login, command string) (services.CounterTarget, *outcome, error) {
	rejected := invalid()
	if scope != services.ScopeViewer && command == "" {
		return services.CounterTarget{}, &rejected, nil
	}
	if scope == services.ScopeCommand {
		return services.CounterTarget{Command: command}, nil, nil
	}
	if validate.Login(login) != nil {
		return services.CounterTarget{}, &rejected, nil
	}
	ctx, svc := environment(c)
	viewerID, err := svc.ResolveViewerID(ctx, login)
	if err != nil {
		return services.CounterTarget{}, nil, err
	}
	if viewerID == "" {
		unknown := refuse(http.StatusBadRequest, "unknown_user")
		return services.CounterTarget{}, &unknown, nil
	}
	return services.CounterTarget{ViewerID: viewerID, Command: command, ViewerLogin: login}, nil, nil
}

func createCounter(c call) (outcome, error) {
	name := services.NormalizeCounterName(c.Form.Text("name"))
	scope := "channel"
	if _, present := c.Form["scope"]; present {
		scope = c.Form.Text("scope")
	}
	if name == "" || !services.ValidCounterScope(scope) {
		return invalid(), nil
	}
	ctx, svc := environment(c)
	if _, err := svc.CreateCounter(ctx, c.UserID, name, services.CounterScope(scope)); err != nil {
		return outcome{}, err
	}
	return done(name + " (" + scope + ")"), nil
}

func setCounter(c call) (outcome, error) {
	nv, ok := readNamedValue(c.Form)
	target, targetOK := bucketTarget(c.Form)
	if !ok || !targetOK {
		return invalid(), nil
	}
	ctx, svc := environment(c)
	found, err := svc.SetCounter(ctx, c.UserID, services.CounterWrite{Name: nv.name, Value: nv.value, Target: target})
	if err == nil {
		err = requireFound(found)
	}
	return done(nv.name + bucketLabel(target) + "=" + nv.value), err
}

func addEntry(c call) (outcome, error) {
	nv, ok := readNamedValue(c.Form)
	if !ok {
		return invalid(), nil
	}
	ctx, svc := environment(c)
	counter, err := svc.GetCounter(ctx, c.UserID, nv.name)
	if err != nil || !hasBuckets(counter) {
		return invalid(), err
	}
	command, err := counterCommand(c, counter)
	if err != nil {
		return outcome{}, err
	}
	target, early, err := resolveAddTarget(c, counter.Scope, validate.NormalizeLogin(c.Form.Text("username")), command)
	if err != nil {
		return outcome{}, err
	}
	if early != nil {
		return *early, nil
	}
	found, err := svc.SetCounter(ctx, c.UserID, services.CounterWrite{Name: nv.name, Value: nv.value, Target: target})
	if err == nil {
		err = requireFound(found)
	}
	return done(nv.name + "[" + cmp.Or(target.ViewerID, target.Command) + "]=" + nv.value), err
}

func deleteEntry(c call) (outcome, error) {
	name := services.NormalizeCounterName(c.Form.Text("name"))
	target, ok := bucketTarget(c.Form)
	if name == "" || !usableBucket(target, ok) {
		return invalid(), nil
	}
	ctx, svc := environment(c)
	found, err := svc.DeleteCounterEntry(ctx, c.UserID, name, target)
	if err == nil {
		err = requireFound(found)
	}
	return done(name + bucketLabel(target) + " removed"), err
}

func renameCounter(c call) (outcome, error) {
	name := services.NormalizeCounterName(c.Form.Text("name"))
	newName := services.NormalizeCounterName(c.Form.Text("new_name"))
	if !validRename(name, newName) {
		return invalid(), nil
	}
	ctx, svc := environment(c)
	found, err := svc.RenameCounter(ctx, c.UserID, name, newName)
	if err == nil {
		err = requireFound(found)
	}
	return done(name + ">" + newName), err
}

func deleteCounter(c call) (outcome, error) {
	name := services.NormalizeCounterName(c.Form.Text("name"))
	if name == "" {
		return invalid(), nil
	}
	ctx, svc := environment(c)
	return done(name), svc.DeleteCounter(ctx, c.UserID, name)
}

var invalidCounter = commands.ModuleActionOpts{Invalid: "Invalid counter."}

var counterActions = map[string]web.Handler{
	"previewEntries": countersModule.action("previewEntries", invalidCounter, processEntries(false)),
	"importEntries":  countersModule.action("importEntries", invalidCounter, processEntries(true)),
	"create":         countersModule.action("create", invalidCounter, createCounter),
	"set":            countersModule.action("set", invalidCounter, setCounter),
	"addEntry":       countersModule.action("addEntry", invalidCounter, addEntry),
	"rename":         countersModule.action("rename", invalidCounter, renameCounter),
	"delete":         countersModule.action("delete", invalidCounter, deleteCounter),
	"deleteEntry":    countersModule.action("deleteEntry", invalidCounter, deleteEntry),
}

func counterAction(r *web.Request) *web.Response {
	return dispatch(r, counterActions)
}
