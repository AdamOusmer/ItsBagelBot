//go:build dev

// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package devruntime

import (
	"bytes"
	"encoding/json"
	"fmt"
	"maps"
	"strings"
	"sync"

	"ItsBagelBot/pkg/catalog"

	"ItsBagelBot/web/dashboard/services"
)

type route func(body object) any

type runtime struct {
	mu     sync.Mutex
	sub    services.Subjects
	cfg    services.Config
	routes map[string]route

	notifications []object
	commands      []object
	modules       []object
	quotes        []object
	counters      []object
	counterValues map[string][]object
	reconciled    map[string]string
	freeze        object
	fetchDefs     []object
	fetchKeys     []object
	keys          map[string]bool
	spotifyClient string
	rewardCount   int
	voice         object
	voiceRevision int
	blocked       []object
	systems       []*systemOverlay
	rotations     int
	customs       map[int]object
	assets        []object
	feed          object
	recipes       []object

	createdRecipes int
}

func newRuntime(cfg services.Config) *runtime {
	defs, keys := seedFetches()
	rt := &runtime{
		sub: cfg.Subjects, cfg: cfg,
		notifications: seedNotifications(), commands: seedCommands(), quotes: seedQuotes(), counters: seedCounters(),
		reconciled: map[string]string{}, fetchDefs: defs, fetchKeys: keys,
		keys:          map[string]bool{"govee": true, "spotify": true, "spotifyApp": true},
		spotifyClient: "demo-client-id",
		voice:         object{"enabled": true, "voice": "Kore", "max_seconds": 30}, voiceRevision: 1,
		blocked: []object{{"viewer_id": "9001", "viewer_login": "spamlord", "created_at": 1764000000}},
		systems: seedSystems(),
		customs: map[int]object{}, assets: seedAssets(),
		feed: object{"control": object{"paused": false, "muted": false, "skip": 0}, "subathon": object{"running": false, "remaining_seconds": 0}},
	}
	rt.counterValues = map[string][]object{}
	for _, name := range []string{"redeems", "hugs", "raids"} {
		rt.counterValues[name] = counterEntries(name)
	}
	rt.modules = rt.seedModules()
	rt.recipes = rt.seedRecipes()
	rt.routes = map[string]route{}
	for _, group := range []map[string]route{rt.accountRoutes(), rt.loyaltyRoutes(), rt.integrationRoutes(), rt.contentRoutes(), rt.overlayRoutes(), rt.flowRoutes()} {
		maps.Copy(rt.routes, group)
	}
	return rt
}

func (rt *runtime) seedModules() []object {
	configs := seedModuleConfigs()
	rows := []object{}
	for _, def := range catalog.Modules() {
		row := object{"name": def.ID, "is_enabled": true, "revision": 1}
		if config, ok := configs[def.ID]; ok {
			row["configs"] = config
		}
		rows = append(rows, row)
	}
	return rows
}

func (rt *runtime) reply(subject string, data []byte) []byte {
	body := object{}
	decoder := json.NewDecoder(bytes.NewReader(data))
	if subject == rt.sub.Commands+".restore" {
		decoder.UseNumber()
	}
	_ = decoder.Decode(&body)
	rt.mu.Lock()
	var out any = object{"ok": true}
	if handler, ok := rt.routes[subject]; ok {
		out = handler(body)
	}
	raw, err := json.Marshal(out)
	rt.mu.Unlock()
	if err != nil {
		return []byte(`{"error":"dev fixture encode failed","code":"internal"}`)
	}
	return raw
}

func text(body object, key string) string {
	value, ok := body[key]
	if !ok || value == nil {
		return ""
	}
	return strings.TrimSpace(fmt.Sprint(value))
}

func number(body object, key string) int {
	value, _ := body[key].(float64)
	return int(value)
}

func refusal(code, message string) object { return object{"error": message, "code": code} }

func (rt *runtime) subject(prefix string, verbs ...string) string {
	return prefix + "." + strings.Join(verbs, ".")
}
