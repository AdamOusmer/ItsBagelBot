// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package counters

import (
	"cmp"
	"context"
	"math"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	modulesrpc "ItsBagelBot/internal/domain/rpc/modules"
	"ItsBagelBot/pkg/catalog"
	"ItsBagelBot/pkg/importer"

	"ItsBagelBot/web/console/platform/forms"
	"ItsBagelBot/web/console/platform/rpc"
	"ItsBagelBot/web/dashboard/handlers/commands"
	"ItsBagelBot/web/dashboard/services"
)

const (
	quoteMax     = 450
	quoteDateFmt = "2006-01-02"
	isoMillis    = "2006-01-02T15:04:05.000Z"
)

var (
	quotePerms    = []string{string(catalog.PermMod), string(catalog.PermVIP), string(catalog.PermSub), string(catalog.PermEveryone)}
	quoteKinds    = map[string]services.QuoteKind{"add": services.QuoteAddPerm, "edit": services.QuoteEditPerm}
	quoteControls = regexp.MustCompile(`[\x00-\x1f]+`)
	quoteDateText = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)
)

func showQuotes(r *web.Request) *web.Response {
	return page{
		component: "Quotes",
		module:    catalog.ModQuotes,
		read: func(ctx context.Context, uid string) (inertia.Props, error) {
			view, err := services.From(ctx).ReadQuotes(ctx, uid)
			return inertia.Props{
				"enabled": view.Enabled, "addPerm": view.AddPerm, "editPerm": view.EditPerm,
				"disabledTriggers": view.DisabledTriggers, "quotes": view.Quotes,
			}, err
		},
		blank: func() inertia.Props {
			return inertia.Props{
				"enabled": false, "addPerm": catalog.PermMod, "editPerm": catalog.PermMod,
				"disabledTriggers": "", "quotes": []modulesrpc.Quote{},
			}
		},
	}.render(r)
}

func quoteText(raw string) (string, string) {
	text := strings.TrimSpace(quoteControls.ReplaceAllString(raw, " "))
	if text == "" {
		return "", "Enter a quote to save."
	}
	if importer.UTF16Len(text) > quoteMax {
		return "", "Quote is too long (max " + strconv.Itoa(quoteMax) + ")."
	}
	return text, ""
}

func quoteDate(raw string) (string, bool) {
	if !quoteDateText.MatchString(raw) {
		return "", false
	}
	parsed, err := time.Parse(quoteDateFmt, raw)
	return parsed.Add(12 * time.Hour).Format(isoMillis), err == nil
}

func quoteNumber(raw string) (uint64, bool) {
	n, ok := forms.JSFinite(raw)
	if !ok {
		return 0, false
	}
	whole := math.Trunc(n)
	if whole <= 0 || whole >= math.MaxInt64 {
		return 0, false
	}
	return uint64(whole), true
}

func badQuote(message string) outcome { return refuse(http.StatusBadRequest, message) }

type quoteDraft struct {
	text string
	date string
}

func readQuoteDraft(f forms.Form) (quoteDraft, outcome, bool) {
	text, problem := quoteText(f.Text("text"))
	if problem != "" {
		return quoteDraft{}, badQuote(problem), false
	}
	date, ok := quoteDate(f.Text("quote_date"))
	if !ok {
		return quoteDraft{}, badQuote("Choose a valid quote date."), false
	}
	return quoteDraft{text: text, date: date}, outcome{}, true
}

func addQuote(c call) (outcome, error) {
	draft, bad, ok := readQuoteDraft(c.Form)
	if !ok {
		return bad, nil
	}
	ctx, svc := environment(c)
	quote, err := svc.AddQuote(ctx, c.UserID, services.QuoteDraft{Text: draft.text, AddedBy: cmp.Or(c.Session.Login, "dashboard"), CreatedAt: draft.date})
	return outcome{Detail: strconv.FormatUint(quote.Number, 10), Payload: map[string]any{"action": "added", "quote": quote}}, err
}

func editQuote(c call) (outcome, error) {
	number, ok := quoteNumber(c.Form.Text("number"))
	if !ok {
		return badQuote("Invalid quote number."), nil
	}
	draft, bad, ok := readQuoteDraft(c.Form)
	if !ok {
		return bad, nil
	}
	ctx, svc := environment(c)
	quote, err := svc.EditQuote(ctx, c.UserID, number, services.QuoteDraft{Text: draft.text, CreatedAt: draft.date, Opened: openedQuote(c.Form)})
	if rpc.CodeOf(err) == rpc.CodeConflict {
		return changedElsewhere(), nil
	}
	return outcome{Detail: strconv.FormatUint(number, 10), Payload: map[string]any{"action": "edited", "quote": quote}}, err
}

func openedQuote(f forms.Form) *modulesrpc.QuoteOpened {
	text := f.Text("before_text")
	if text == "" {
		return nil
	}
	return &modulesrpc.QuoteOpened{Text: text, Date: f.Text("before_date")}
}

func deleteQuote(c call) (outcome, error) {
	number, ok := quoteNumber(c.Form.Text("number"))
	if !ok {
		return badQuote("Invalid quote number."), nil
	}
	ctx, svc := environment(c)
	err := svc.RemoveQuote(ctx, c.UserID, number, c.Form.Text("text"))
	return outcome{Detail: strconv.FormatUint(number, 10), Payload: map[string]any{"action": "deleted", "number": number}}, err
}

func toggleQuotes(c call) (outcome, error) {
	enabled := c.Form.Checked("is_enabled")
	ctx, svc := environment(c)
	err := svc.SetQuotesEnabled(ctx, c.UserID, enabled)
	return outcome{Detail: strconv.FormatBool(enabled), Payload: map[string]any{"enabled": enabled}}, err
}

func setQuotePerm(c call) (outcome, error) {
	kind, ok := quoteKinds[c.Form.Text("kind")]
	if !ok {
		return outcome{Refusal: &commands.ModuleRefusal{Status: http.StatusBadRequest, Data: map[string]any{"ok": false}}}, nil
	}
	perm := string(catalog.PermMod)
	if requested := c.Form.Text("perm"); slices.Contains(quotePerms, requested) {
		perm = requested
	}
	ctx, svc := environment(c)
	err := svc.SetQuotePerm(ctx, c.UserID, kind, perm)
	return outcome{Detail: perm, Verb: "perm:" + string(kind), Payload: map[string]any{"kind": kind, "perm": perm}}, err
}

var quoteActions = map[string]web.Handler{
	"add":      quotesModule.action("add", commands.ModuleActionOpts{Failure: "Could not save the quote."}, addQuote),
	"edit":     quotesModule.action("edit", commands.ModuleActionOpts{Failure: "Could not update the quote."}, editQuote),
	"delete":   quotesModule.action("delete", commands.ModuleActionOpts{Failure: "Could not delete the quote."}, deleteQuote),
	"toggle":   quotesModule.action("toggle", bareQuote, toggleQuotes),
	"perm":     quotesModule.action("perm", bareQuote, setQuotePerm),
	"triggers": quotesModule.action("triggers", bareQuote, commands.SaveTriggers(catalog.ModQuotes)),
}

var bareQuote = commands.ModuleActionOpts{Bare: true}

func quoteAction(r *web.Request) *web.Response {
	return dispatch(r, quoteActions)
}
