//go:build dev

// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package devruntime

import (
	"fmt"
	"time"
)

func (rt *runtime) accountRoutes() map[string]route {
	dashboard, device := rt.sub.Dashboard, rt.sub.DashboardDevice
	return map[string]route{
		rt.sub.Broadcaster: func(object) any {
			return object{"broadcaster_id": ownerID, "tier": "vip", "banned": false, "runtime_allowed": true}
		},
		rt.sub.StreamInfo:                      func(object) any { return streamState() },
		rt.sub.OutgressRPC + ".streaminfo.get": func(object) any { return streamDetails() },
		dashboard + ".state_get":               func(object) any { return accountState() },
		dashboard + ".consent_set":             recordTerms,
		dashboard + ".marketing_set":           recordMarketing,
		dashboard + ".session_replay_set":      recordSessionReplay,
		dashboard + ".grant_has":               func(object) any { return object{"has_grant": true} },
		dashboard + ".login_resolve":           rt.resolveLogin,
		dashboard + ".marketing_token_get": func(object) any {
			return object{"status": "granted", "masked_email": "d***@example.com", "locale": "en"}
		},
		dashboard + ".marketing_token_set":  func(object) any { return object{"ok": true} },
		dashboard + ".lifecycle_retry":      func(object) any { return lifecycleRetried() },
		rt.sub.Delegation + ".get":          delegationToken,
		device + ".create_code":             func(object) any { return object{"code": fmt.Sprintf("demo-code-%d", time.Now().UnixMilli())} },
		device + ".list":                    func(object) any { return object{"grants": deviceGrants} },
		rt.sub.Notifications + ".list":      rt.listNotifications,
		rt.sub.Notifications + ".mark_read": rt.markRead,
		rt.sub.Delegation + ".list":         func(object) any { return object{"grants": delegationGiven} },
		rt.sub.Delegation + ".access":       func(object) any { return object{"grants": authorizedDashboards} },
		rt.sub.OutgressRPC + ".channel.get": func(object) any {
			return object{"found": true, "channel": object{"sub_state": "ok", "sub_error": "", "sub_checked_at": time.Now().UTC().Format(time.RFC3339)}}
		},
	}
}

func lifecycleRetried() object {
	return object{"state": object{}, "account_created_at": time.Now().Unix(), "state_revision": 1, "applied": true, "terms_accepted": true}
}

func delegationToken(body object) any {
	token := text(body, "token")
	for _, grant := range delegationGiven {
		if grant["token"] == token {
			return object{"owner_user_id": ownerID, "owner_login": ownerLogin, "sections": grant["sections"], "consumed": grant["consumed"]}
		}
	}
	return object{"owner_user_id": "", "owner_login": "", "sections": []string{}, "consumed": false}
}

func (rt *runtime) resolveLogin(body object) any {
	return object{"user_id": ownerID, "username": text(body, "login"), "display_name": ownerDisplay}
}

func (rt *runtime) listNotifications(object) any {
	unread := 0
	for _, row := range rt.notifications {
		if read, _ := row["read"].(bool); !read {
			unread++
		}
	}
	return object{"notifications": rt.notifications, "unread_count": unread}
}

func (rt *runtime) markRead(body object) any {
	want := text(body, "notification_id")
	for _, row := range rt.notifications {
		if fmt.Sprint(row["id"]) == want {
			row["read"] = true
		}
	}
	return object{"ok": true}
}
