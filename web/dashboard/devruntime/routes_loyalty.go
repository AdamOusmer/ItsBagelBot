//go:build dev

// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package devruntime

import (
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"
)

const (
	minLoginLength = 4
	unknownIDBase  = 100000
)

var unknownLogins = []string{"nobody", "nosuchuser"}

func (rt *runtime) loyaltyRoutes() map[string]route {
	loyalty := func(verb string) string { return rt.sub.Loyalty + "." + verb }
	return map[string]route{
		loyalty("counter.list"):                func(object) any { return object{"counters": rt.counters} },
		loyalty("counter.create"):              rt.createCounter,
		loyalty("counter.get"):                 func(body object) any { return counterReply(rt.counter(text(body, "name"))) },
		loyalty("counter.set"):                 rt.setCounter,
		loyalty("counter.rename"):              rt.renameCounter,
		loyalty("counter.delete"):              rt.deleteCounter,
		loyalty("counter.entry.delete"):        func(object) any { return object{"found": true} },
		loyalty("counter.entries"):             func(body object) any { return object{"entries": counterEntries(text(body, "name"))} },
		loyalty("top.get"):                     rt.topGet,
		loyalty("freeze.get"):                  rt.freezeGet,
		loyalty("freeze.set"):                  rt.freezeSet,
		loyalty("freeze.release"):              func(object) any { rt.freeze = nil; return object{"released": true} },
		loyalty("balance.reset"):               func(object) any { return object{"total": len(boardViewers())} },
		"rpc.draw.raffle.status":               func(object) any { return refusal("unavailable", "unavailable") },
		rt.sub.OutgressRPC + ".accountage.get": rt.accountAge,
	}
}

func (rt *runtime) counter(name string) object {
	for _, row := range rt.counters {
		if row["name"] == name {
			return row
		}
	}
	return nil
}

func counterReply(row object) any {
	if row == nil {
		return object{"found": false}
	}
	return object{"found": true, "counter": row}
}

func (rt *runtime) createCounter(body object) any {
	row := object{"name": text(body, "name"), "scope": body["scope"], "value": "0"}
	rt.counters = append(rt.counters, row)
	return counterReply(row)
}

func (rt *runtime) setCounter(body object) any {
	row := rt.counter(text(body, "name"))
	if row == nil {
		return object{"found": false}
	}
	if text(body, "viewer_id") == "" && text(body, "command") == "" {
		row["value"] = strconv.Itoa(number(body, "counter_value"))
	}
	return object{"found": true}
}

func (rt *runtime) renameCounter(body object) any {
	row := rt.counter(text(body, "name"))
	if row == nil {
		return object{"found": false}
	}
	row["name"] = text(body, "new_name")
	return object{"found": true}
}

func (rt *runtime) deleteCounter(body object) any {
	name := text(body, "name")
	before := len(rt.counters)
	rt.counters = slices.DeleteFunc(rt.counters, func(row object) bool { return row["name"] == name })
	return object{"found": len(rt.counters) < before}
}

func (rt *runtime) ranked() []object {
	viewers := boardViewers()
	slices.SortStableFunc(viewers, func(a, b standing) int {
		if a.points != b.points {
			return int(b.points - a.points)
		}
		left, _ := strconv.Atoi(a.id)
		right, _ := strconv.Atoi(b.id)
		return left - right
	})
	rows := make([]object, 0, len(viewers))
	for index, viewer := range viewers {
		login := viewer.login
		if renamed, ok := rt.reconciled[viewer.id]; ok {
			login = renamed
		}
		rows = append(rows, object{
			"viewer_id": viewer.id, "viewer_login": login, "viewer_name": viewer.name,
			"points_exact": strconv.FormatInt(viewer.points, 10), "points": viewer.points,
			"watch_seconds": viewer.watch, "rank": index + 1,
		})
	}
	return rows
}

func (rt *runtime) searched(body object) []object {
	id, login := text(body, "viewer_id"), text(body, "viewer_login")
	if id != "" && login != "" {
		rt.reconciled[id] = login
	}
	var found []object
	for _, row := range rt.ranked() {
		if matchesViewer(row, id, login) {
			found = append(found, row)
		}
	}
	return found
}

func matchesViewer(row object, id, login string) bool {
	if id != "" {
		return row["viewer_id"] == id
	}
	return row["viewer_login"] == login
}

func (rt *runtime) topGet(body object) any {
	if text(body, "viewer_id") != "" || text(body, "viewer_login") != "" {
		rows := rt.searched(body)
		return object{"top": rows, "total": len(rows)}
	}
	board := rt.ranked()
	offset := min(number(body, "offset"), len(board))
	limit := number(body, "limit")
	if limit == 0 {
		limit = 10
	}
	return object{"top": board[offset:min(offset+limit, len(board))], "total": len(board)}
}

func (rt *runtime) freezeGet(object) any {
	if rt.freeze == nil || rt.freeze["expires_at"].(int64) <= time.Now().UnixMilli() {
		rt.freeze = nil
		return object{"active": false}
	}
	return object{"active": true, "freeze_id": rt.freeze["freeze_id"], "frozen_as_of": rt.freeze["frozen_as_of"], "expires_at": rt.freeze["expires_at"]}
}

func (rt *runtime) freezeSet(body object) any {
	now := time.Now().UnixMilli()
	rt.freeze = object{"freeze_id": "demo-freeze-" + strconv.FormatInt(now, 10), "frozen_as_of": now, "expires_at": now + int64(number(body, "minutes"))*60000}
	return object{"freeze_id": rt.freeze["freeze_id"], "frozen_as_of": now, "expires_at": rt.freeze["expires_at"]}
}

func (rt *runtime) accountAge(body object) any {
	login := strings.ToLower(text(body, "target_login"))
	if len(login) < minLoginLength || slices.Contains(unknownLogins, login) {
		return object{"user_found": false}
	}
	sum := 0
	for _, char := range login {
		sum += int(unicode.ToLower(char))
	}
	id := strconv.Itoa(unknownIDBase + sum)
	for _, row := range rt.ranked() {
		if row["viewer_login"] == login {
			id = row["viewer_id"].(string)
		}
	}
	return object{"user_found": true, "target_id": id, "login": login, "display_name": login}
}
