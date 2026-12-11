// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package overlays

import (
	"bytes"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"

	"go.laravel.com/web"

	overlaysrpc "ItsBagelBot/internal/domain/rpc/overlays"
	"ItsBagelBot/pkg/codec"

	"ItsBagelBot/web/dashboard/platform/rpc"
	"ItsBagelBot/web/dashboard/platform/session"
	"ItsBagelBot/web/dashboard/services"
)

var (
	assetID = regexp.MustCompile(`^[A-Za-z0-9_-]{1,96}$`)
	ticket  = regexp.MustCompile(`^[A-Za-z0-9_.-]+$`)
	partNo  = regexp.MustCompile(`^[1-9][0-9]{0,3}$`)
)

var refusalStatus = map[rpc.Code]int{
	rpc.CodeInvalid:   http.StatusBadRequest,
	rpc.CodeForbidden: http.StatusForbidden,
	rpc.CodeNotFound:  http.StatusNotFound,
	rpc.CodeConflict:  http.StatusConflict,
}

type apiHandler func(r *web.Request, cur *session.Session) *web.Response

func refuse(code string, status int) *web.Response {
	return noStore(web.JSON(map[string]string{"error": code}).WithStatus(status))
}

func refusal(err error) *web.Response {
	var refused *rpc.Error
	if !errors.As(err, &refused) {
		return refuse("unavailable", http.StatusServiceUnavailable)
	}
	if refused.Message == "rate_limited" {
		return refuse(refused.Message, http.StatusTooManyRequests)
	}
	status, known := refusalStatus[refused.Code]
	if !known {
		status = http.StatusServiceUnavailable
	}
	return refuse(refused.Message, status)
}

func ownerAPI(handle apiHandler) web.Handler {
	return func(r *web.Request) *web.Response {
		cur := session.Current(r)
		if cur == nil {
			return refuse("not_signed_in", http.StatusUnauthorized)
		}
		if !session.HasOwnerAccess(cur) {
			return refuse("owner_only", http.StatusForbidden)
		}
		return handle(r, cur)
	}
}

func okJSON(value any) *web.Response { return noStore(web.JSON(value)) }

func listAssets(r *web.Request, cur *session.Session) *web.Response {
	assets, err := services.From(r.Context()).AssetList(r.Context(), cur)
	if err != nil {
		return refusal(err)
	}
	return okJSON(map[string]any{"assets": assets})
}

func deleteAsset(r *web.Request, cur *session.Session) *web.Response {
	id := r.URL.Query().Get("id")
	if !assetID.MatchString(id) {
		return refuse("invalid", http.StatusBadRequest)
	}
	svc := services.From(r.Context())
	if err := svc.AssetDelete(r.Context(), cur, id); err != nil {
		return refusal(err)
	}
	svc.AuditImpersonation(r.Context(), cur, "overlays:asset_delete", "")
	return okJSON(map[string]bool{"deleted": true})
}

type beginBody struct {
	DeclaredSize any `json:"declared_size"`
	Name         any `json:"name"`
	DryRun       any `json:"dry_run"`
}

func numberOf(value any) int64 {
	switch v := value.(type) {
	case float64:
		return int64(v)
	case string:
		n, _ := strconv.ParseFloat(strings.TrimSpace(v), 64)
		return int64(n)
	}
	return 0
}

func displayName(value any) string {
	if value == nil {
		return ""
	}
	return fmt.Sprint(value)
}

func beginTicket(r *web.Request, cur *session.Session, kind services.UploadKind, body beginBody) (overlaysrpc.UploadTicket, error) {
	svc := services.From(r.Context())
	if kind == services.UploadAssets {
		return svc.AssetBegin(r.Context(), cur, numberOf(body.DeclaredSize), displayName(body.Name))
	}
	return svc.ImportBegin(r.Context(), cur, numberOf(body.DeclaredSize), body.DryRun == true)
}

func beginUpload(kind services.UploadKind) apiHandler {
	return func(r *web.Request, cur *session.Session) *web.Response {
		body, err := r.JSON[*beginBody]()
		if err != nil || body == nil {
			return refuse("invalid", http.StatusBadRequest)
		}
		issued, err := beginTicket(r, cur, kind, *body)
		if err != nil {
			return refusal(err)
		}
		services.From(r.Context()).AuditImpersonation(r.Context(), cur, "overlays:"+string(kind)+"_upload", "")
		return okJSON(issued)
	}
}

func partQuery(q url.Values) (string, bool) {
	if part := q.Get(overlaysrpc.PartQuery); q.Has(overlaysrpc.PartQuery) {
		return overlaysrpc.PartQuery + "=" + part, partNo.MatchString(part)
	}
	if q.Get(overlaysrpc.DoneQuery) != "1" {
		return "", false
	}
	if q.Get(overlaysrpc.DryRunQuery) == "1" {
		return overlaysrpc.DoneQuery + "=1&" + overlaysrpc.DryRunQuery + "=1", true
	}
	return overlaysrpc.DoneQuery + "=1", true
}

func lengthOf(r *web.Request) int64 {
	raw := r.Header.Get("Content-Length")
	if raw == "" {
		return 0
	}
	size, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || size < 0 {
		return -1
	}
	return size
}

func validUpload(id string, size int64) bool {
	return size >= 0 && validTicket(id)
}

func validTicket(id string) bool {
	return len(id) >= 16 && len(id) <= 1024 && ticket.MatchString(id)
}

func parsePart(r *web.Request, kind services.UploadKind) (services.UploadPart, *web.Response) {
	q := r.URL.Query()
	query, queryOK := partQuery(q)
	size := lengthOf(r)
	id := q.Get("ticket")
	if !queryOK || !validUpload(id, size) {
		return services.UploadPart{}, refuse("invalid", http.StatusBadRequest)
	}
	if strings.HasPrefix(query, overlaysrpc.PartQuery+"=") && size == 0 {
		return services.UploadPart{}, refuse("length_required", http.StatusLengthRequired)
	}
	return services.UploadPart{Kind: kind, Ticket: id, Query: query, Size: size, Body: r.Body}, nil
}

func relayPart(kind services.UploadKind) apiHandler {
	return func(r *web.Request, _ *session.Session) *web.Response {
		part, refused := parsePart(r, kind)
		if refused != nil {
			return refused
		}
		status, body, err := services.From(r.Context()).RelayUploadPart(r.Context(), part)
		if err != nil {
			return refuse("unavailable", http.StatusServiceUnavailable)
		}
		return noStore(web.Text(string(body)).WithStatus(status).WithHeader("Content-Type", "application/json"))
	}
}

type controlBody struct {
	Action any              `json:"action"`
	Args   codec.RawMessage `json:"args"`
}

type control struct {
	action overlaysrpc.FeedAction
	args   overlaysrpc.FeedControlArgs
}

func readControl(body *controlBody) (control, bool) {
	name, isText := body.Action.(string)
	action := overlaysrpc.FeedAction(name)
	if !isText || !action.Valid() {
		return control{}, false
	}
	raw := bytes.TrimSpace(body.Args)
	if len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return control{action: action}, true
	}
	var args overlaysrpc.FeedControlArgs
	if raw[0] != '{' || codec.Unmarshal(raw, &args) != nil {
		return control{}, false
	}
	return control{action: action, args: args}, true
}

func controlFeed(r *web.Request, cur *session.Session) *web.Response {
	body, err := r.JSON[*controlBody]()
	if err != nil || body == nil {
		return refuse("invalid", http.StatusBadRequest)
	}
	picked, valid := readControl(body)
	if !valid {
		return refuse("invalid", http.StatusBadRequest)
	}
	svc := services.From(r.Context())
	state, err := svc.FeedControl(r.Context(), cur, picked.action, picked.args)
	if err != nil {
		return refusal(err)
	}
	svc.AuditImpersonation(r.Context(), cur, "overlays:feed_"+string(picked.action), "")
	return okJSON(state)
}
