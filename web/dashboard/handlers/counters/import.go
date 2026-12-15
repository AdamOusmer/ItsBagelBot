// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package counters

import (
	"net/http"
	"strconv"

	loyaltyrpc "ItsBagelBot/internal/domain/rpc/loyalty"
	"ItsBagelBot/internal/domain/validate"
	"ItsBagelBot/pkg/codec"
	"ItsBagelBot/pkg/importer/streamelements"

	"ItsBagelBot/web/console/platform/session"
	"ItsBagelBot/web/dashboard/platform/gate"
	"ItsBagelBot/web/dashboard/services"
)

type importIssue string

const (
	issueDuplicate importIssue = "duplicate"
	issueInvalid   importIssue = "invalid"
	issueUnknown   importIssue = "unknown"
	issueChanged   importIssue = "changed"
	issueExisting  importIssue = "existing"
)

type importRow struct {
	streamelements.CounterRow
	ViewerID string      `json:"viewerId,omitempty"`
	Issue    importIssue `json:"issue,omitempty"`
	Current  string      `json:"current,omitempty"`
}

func checkImportAccess(c call) *outcome {
	if !session.HasOwnerAccess(c.Session) {
		denied := refuse(http.StatusForbidden, "Not allowed.")
		return &denied
	}
	if gate.ImportLimited(c.Request.Context(), c.Session.UserID) {
		denied := refuse(http.StatusTooManyRequests, "Too many import attempts. Wait a minute and try again.")
		return &denied
	}
	return nil
}

func importTarget(c call) (loyaltyrpc.Request, error) {
	req := loyaltyrpc.Request{UserID: c.UserID, Name: services.NormalizeCounterName(c.Form.Text("name"))}
	ctx, svc := environment(c)
	counter, err := svc.GetCounter(ctx, c.UserID, req.Name)
	if err != nil || counter == nil {
		return req, err
	}
	req.Command, err = counterCommand(c, counter)
	if err != nil {
		return req, err
	}
	req.Scope = c.Form.Text("scope")
	return req, nil
}

func viewerDestination(req loyaltyrpc.Request) bool {
	switch services.CounterScope(req.Scope) {
	case services.ScopeViewer:
		return req.Command == ""
	case services.ScopeViewerCommand:
		return req.Command != ""
	}
	return false
}

func processEntries(apply bool) func(call) (outcome, error) {
	return func(c call) (outcome, error) {
		if denied := checkImportAccess(c); denied != nil {
			return *denied, nil
		}
		req, err := importTarget(c)
		if err != nil || !viewerDestination(req) {
			return invalid(), err
		}
		req.Apply = apply
		rows, err := readImportRows(c, apply)
		if err != nil || len(rows) == 0 {
			return refuse(http.StatusBadRequest, "import_failed"), nil
		}
		if err := resolveRows(c, rows, apply); err != nil {
			return outcome{}, err
		}
		req.Entries = eligibleEntries(rows)
		return finishEntries(c, req, rows)
	}
}

func readImportRows(c call, apply bool) ([]importRow, error) {
	var rows []importRow
	input := c.Form.Text("rows")
	if apply {
		err := codec.Unmarshal([]byte(input), &rows)
		return rows, err
	}
	source := streamelements.CounterSource{Input: input, Pattern: c.Form.Text("pattern"), Credential: c.Form.Text("credential")}
	parsed, err := source.Read(c.Request.Context())
	if err != nil {
		return nil, err
	}
	rows = make([]importRow, 0, len(parsed))
	for _, row := range parsed {
		rows = append(rows, importRow{CounterRow: row})
	}
	return rows, nil
}

func resolveRows(c call, rows []importRow, apply bool) error {
	ctx, svc := environment(c)
	ids, err := svc.ResolveViewerIDs(ctx, validLogins(rows))
	if err != nil {
		return err
	}
	seen := map[string]int{}
	for i := range rows {
		row := &rows[i]
		row.Issue = row.match(ids[row.Login], apply)
		if row.Issue != "" {
			continue
		}
		if previous, duplicate := seen[row.ViewerID]; duplicate {
			rows[previous].Issue = issueDuplicate
			row.Issue = issueDuplicate
		}
		seen[row.ViewerID] = i
	}
	return nil
}

func validLogins(rows []importRow) []string {
	logins := make([]string, 0, len(rows))
	seen := map[string]bool{}
	for i, row := range rows {
		value, ok := services.ParseCounterValue(row.Value)
		if !ok || validate.Login(row.Login) != nil {
			rows[i].Issue = issueInvalid
			continue
		}
		rows[i].Issue, rows[i].Value = "", value
		if !seen[row.Login] {
			logins = append(logins, row.Login)
			seen[row.Login] = true
		}
	}
	return logins
}

func (row *importRow) match(id string, apply bool) importIssue {
	if row.Issue != "" {
		return row.Issue
	}
	if id == "" || id == "0" {
		return issueUnknown
	}
	if apply && row.ViewerID != id {
		return issueChanged
	}
	row.ViewerID, row.Current = id, ""
	return ""
}

func (row importRow) entry() loyaltyrpc.CounterEntry {
	value, _ := strconv.ParseInt(row.Value, 10, 64)
	return loyaltyrpc.CounterEntry{ViewerID: row.ViewerID, ViewerLogin: row.Login, Value: value}
}

func eligibleEntries(rows []importRow) []loyaltyrpc.CounterEntry {
	entries := make([]loyaltyrpc.CounterEntry, 0, len(rows))
	for _, row := range rows {
		if row.Issue != "" {
			continue
		}
		entries = append(entries, row.entry())
	}
	return entries
}

func finishEntries(c call, req loyaltyrpc.Request, rows []importRow) (outcome, error) {
	result := outcome{Detail: req.Name, Payload: map[string]any{"rows": rows}}
	if len(req.Entries) == 0 {
		return result, nil
	}
	ctx, svc := environment(c)
	existing, err := svc.ImportCounterEntries(ctx, req)
	if err != nil {
		return outcome{}, err
	}
	for i := range rows {
		if value, found := existing[rows[i].ViewerID]; found {
			rows[i].Issue, rows[i].Current = issueExisting, value
		}
	}
	return result, nil
}
