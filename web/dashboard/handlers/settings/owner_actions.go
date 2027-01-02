// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package settings

import (
	"context"
	"net/http"
	"strings"
	"time"

	"go.laravel.com/cookie"
	"go.laravel.com/web"

	"ItsBagelBot/web/console/platform/forms"
	"ItsBagelBot/web/console/platform/rpc"
	"ItsBagelBot/web/console/platform/session"
	"ItsBagelBot/web/dashboard/services"
)

const deletedCookieTTL = time.Minute

func pageToggle(page services.Page) handler {
	return func(c *call) *web.Response {
		if refused := c.requireOwner(policyQuiet); refused != nil {
			return refused
		}
		enabled := c.form.Enabled == "on" || c.form.Enabled == "true"
		ctx := c.r.Context()
		scope := pageScope(page)
		if err := c.svc.SetPageHidden(ctx, page, c.s.UserID, !enabled); err != nil {
			return c.upstreamFailed(err, upstream{op: scope + ":set", message: c.text("Could not update. Try again in a moment.")})
		}
		c.audit(scope+":set", "enabled="+boolText(enabled))
		delayed := !c.svc.EdgePurger.PurgeChannelPages(ctx, c.s.UserID)
		return forms.Ok(c.r, map[string]any{"ok": true, "action": scope, "edgeDelayed": delayed})
	}
}

func boolText(value bool) string {
	if value {
		return "true"
	}
	return "false"
}

func deleteAccount(c *call) *web.Response {
	if refused := c.requireOwner(policyAccount); refused != nil {
		return refused
	}
	ctx := context.WithoutCancel(c.r.Context())
	if err := c.svc.DeleteSelf(ctx, c.s.UserID); err != nil {
		return c.upstreamFailed(err, upstream{op: "account:delete", message: c.text("Could not delete account.")})
	}
	c.svc.Revocations.RevokeAll(ctx, c.s.UserID, session.TTL)
	c.audit("account:delete", "")
	c.r.Session().Invalidate()
	return web.Redirect("/goodbye").WithStatus(http.StatusFound).
		WithCookie(cookie.New(session.DeletedCookie, "1", deletedCookieTTL))
}

func signOutEverywhere(c *call) *web.Response {
	if refused := c.requireOwner(policyQuiet); refused != nil {
		return refused
	}
	ctx := context.WithoutCancel(c.r.Context())
	if err := c.svc.DeviceGrantRevokeAll(ctx, c.s.UserID, "user"); err != nil {
		return c.upstreamFailed(err, upstream{op: "sign_out_everywhere", message: c.text("Could not revoke your devices.")})
	}
	c.svc.Revocations.RevokeAll(ctx, c.s.UserID, session.TTL)
	if c.s.SID != "" {
		c.svc.Revocations.Revoke(ctx, c.s.SID, time.Until(time.Unix(c.s.ExpiresAt, 0)))
	}
	c.audit("sign_out_everywhere", "")
	c.r.Session().Invalidate()
	return web.Redirect("/login?e=revoked").WithStatus(http.StatusSeeOther)
}

func createGrant(c *call) (*web.Response, error) {
	sections, err := c.sections()
	if err != nil {
		return nil, err
	}
	if len(sections) == 0 {
		return c.fail(http.StatusBadRequest, "Pick at least one section."), nil
	}
	token, err := c.svc.DelegationCreate(c.r.Context(), services.Owner{ID: c.s.UserID, Login: c.s.Login}, sections)
	if err != nil {
		return nil, err
	}
	c.audit("delegation:create", "sections="+strings.Join(sections, ","))
	grant := services.DelegationGrant{Token: token, Sections: sections, DelegateLogin: "", Consumed: false}
	return forms.Ok(c.r, map[string]any{"ok": true, "action": "created", "createdGrant": grant}), nil
}

func (c *call) grantFailed(err error) (*web.Response, error) {
	if rpc.CodeOf(err) != rpc.CodeNotFound {
		return nil, err
	}
	message := c.svc.Catalog.Translate(c.locale, "settings.grantGone", nil)
	return forms.Fail(c.r, http.StatusNotFound, map[string]any{"ok": false, "error": message}), nil
}

func updateSections(c *call) (*web.Response, error) {
	if c.form.Token == "" {
		return c.fail(http.StatusBadRequest, "Missing grant."), nil
	}
	sections, err := c.sections()
	if err != nil {
		return nil, err
	}
	if len(sections) == 0 {
		return c.fail(http.StatusBadRequest, "Pick at least one section."), nil
	}
	if err := c.svc.DelegationUpdate(c.r.Context(), services.GrantRef{OwnerID: c.s.UserID, Token: c.form.Token}, sections); err != nil {
		return c.grantFailed(err)
	}
	c.audit("delegation:update", tokenLabel(c.form.Token)+" sections="+strings.Join(sections, ","))
	return forms.Ok(c.r, map[string]any{"ok": true, "action": "updated", "updatedToken": c.form.Token, "updatedSections": sections}), nil
}

func revokeGrant(c *call) (*web.Response, error) {
	if c.form.Token == "" {
		return c.fail(http.StatusBadRequest, "Missing token."), nil
	}
	if err := c.svc.DelegationRevoke(c.r.Context(), services.GrantRef{OwnerID: c.s.UserID, Token: c.form.Token}); err != nil {
		return c.grantFailed(err)
	}
	c.audit("delegation:revoke", tokenLabel(c.form.Token))
	return forms.Ok(c.r, map[string]any{"ok": true, "action": "revoked"}), nil
}

func optOut(c *call) (*web.Response, error) {
	if c.form.OwnerUserID == "" {
		return c.fail(http.StatusBadRequest, "Missing dashboard."), nil
	}
	if err := c.svc.DelegationOptOut(c.r.Context(), c.s.UserID, c.form.OwnerUserID); err != nil {
		return nil, err
	}
	c.audit("delegation:opt_out", "owner="+c.form.OwnerUserID)
	return forms.Ok(c.r, map[string]any{"ok": true, "action": "opted_out"}), nil
}

func revokeDevice(c *call) (*web.Response, error) {
	if c.form.GrantID == "" {
		return c.fail(http.StatusBadRequest, "Missing device."), nil
	}
	ctx := c.r.Context()
	if err := c.svc.DeviceGrantRevoke(ctx, c.s.UserID, c.form.GrantID); err != nil {
		return nil, err
	}
	c.audit("device:revoke", c.form.GrantID)
	grants, err := c.svc.DeviceGrantList(ctx, c.s.UserID)
	if err != nil {
		grants = []services.DeviceGrantView{}
	}
	return forms.Ok(c.r, map[string]any{"ok": true, "action": "device_revoked", "deviceGrants": nonNil(grants)}), nil
}

func revokeAllDevices(c *call) (*web.Response, error) {
	if err := c.svc.DeviceGrantRevokeAll(c.r.Context(), c.s.UserID, "user"); err != nil {
		return nil, err
	}
	c.audit("device:revoke_all", "")
	return forms.Ok(c.r, map[string]any{"ok": true, "action": "devices_revoked_all", "deviceGrants": []services.DeviceGrantView{}}), nil
}
