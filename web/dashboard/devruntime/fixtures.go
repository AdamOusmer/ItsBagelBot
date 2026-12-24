//go:build dev

// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package devruntime

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"ItsBagelBot/internal/domain/consent"
)

type object = map[string]any

const (
	ownerID       = "424242"
	ownerLogin    = "itsmavey"
	ownerDisplay  = "Mavey"
	overlayIDBase = 100
)

func ago(d time.Duration) string { return time.Now().Add(-d).UTC().Format(time.RFC3339) }

var choices = struct {
	sync.Mutex
	terms, marketing string
	sessionReplay    bool
}{terms: consent.TermsVersion, marketing: "withdrawn"}

func accountState() object {
	choices.Lock()
	defer choices.Unlock()
	return object{
		"active": true, "status": "vip", "onboarded": true, "alpha": true,
		"terms_version": choices.terms, "marketing_status": choices.marketing,
		"marketing_reachable": true, "session_replay": choices.sessionReplay,
		"creator_code": "MAVEY10", "username": "demo", "display_name": "Demo",
	}
}

func recordTerms(body object) any {
	choices.Lock()
	defer choices.Unlock()
	choices.terms = text(body, "terms_version")
	return object{"ok": true}
}

func recordMarketing(body object) any {
	choices.Lock()
	defer choices.Unlock()
	choices.marketing = "withdrawn"
	if text(body, "status") == "granted" {
		choices.marketing = "granted"
	}
	return object{"ok": true}
}

func recordSessionReplay(body object) any {
	choices.Lock()
	defer choices.Unlock()
	on, _ := body["session_replay"].(bool)
	choices.sessionReplay = on
	return object{"ok": true}
}

func seedNotifications() []object {
	return []object{
		{
			"id": 2, "scope": "broadcast", "title": "Scheduled maintenance tonight",
			"body":  "The bot will restart briefly around midnight UTC. Commands may pause for a few seconds.",
			"level": "warning", "created_by_login": ownerLogin, "created_at": ago(2 * time.Hour), "read": false,
		},
		{
			"id": 1, "scope": "direct", "title": "Welcome aboard",
			"body":  "Thanks for joining ItsBagelBot, let us know if you run into anything.",
			"level": "info", "created_by_login": ownerLogin, "created_at": ago(26 * time.Hour), "read": true,
		},
	}
}

var authorizedDashboards = []object{
	{"owner_user_id": "42", "owner_login": "ferret_king", "sections": []string{"commands"}},
	{"owner_user_id": "77", "owner_login": "bagel_queen", "sections": []string{"commands"}},
}

var delegationGiven = []object{
	{"token": "demo-pending-token-1234", "sections": []string{"commands", "modules"}, "delegate_login": "", "consumed": false},
	{"token": "demo-consumed-token-5678", "sections": []string{"commands"}, "delegate_login": "trusty_mod", "consumed": true},
}

var deviceGrants = []object{
	{
		"grant_id": "demo-grant-1", "device_id": "demo-device-1", "device_name": "Mavey's MacBook", "platform": "macos",
		"created_at": "2026-10-20T10:00:00Z", "last_used_at": "2026-11-05T09:30:00Z", "expires_at": "2027-01-18T10:00:00Z",
	},
	{
		"grant_id": "demo-grant-2", "device_id": "demo-device-2", "device_name": "Stream PC", "platform": "windows",
		"created_at": "2026-09-02T08:00:00Z", "expires_at": "2027-03-01T08:00:00Z",
	},
}

func seedQuotes() []object {
	return []object{
		{"number": 1, "text": "I meant to do that.", "added_by": "mod_amy", "created_at": "2026-06-02T20:14:00Z"},
		{"number": 3, "text": "The bagels are sentient and I welcome them.", "added_by": "mod_amy", "created_at": "2026-06-19T02:41:00Z"},
		{"number": 4, "text": "Never trust a ferret with a keyboard.", "added_by": "streamer", "created_at": "2026-07-01T18:03:00Z"},
	}
}

func seedCounters() []object {
	return []object{
		{"name": "deaths", "scope": "channel", "value": "137"},
		{"name": "hugs", "scope": "viewer", "value": "0"},
		{"name": "raids", "scope": "command", "value": "0"},
		{"name": "redeems", "scope": "viewer_command", "value": "0"},
	}
}

func counterEntries(name string) []object {
	if name == "raids" {
		return []object{
			{"viewer_id": "0", "command": "raid", "value": "41"},
			{"viewer_id": "0", "command": "so", "value": "12"},
		}
	}
	command := ""
	if name == "redeems" {
		command = "hydrate"
	}
	rows := []object{
		{"viewer_id": "503", "viewer_login": "sesame_sam", "viewer_name": "Sesame_Sam", "command": command, "value": "23"},
		{"viewer_id": "102", "viewer_login": "bagel_fan", "viewer_name": "Bagel_Fan", "command": command, "value": "9"},
	}
	for i := range 58 {
		login := "viewer_" + strconv.Itoa(i+1)
		rows = append(rows, object{"viewer_id": strconv.Itoa(9000 + i), "viewer_login": login, "viewer_name": login, "command": command, "value": "1"})
	}
	return rows
}

func seedCommands() []object {
	return []object{
		{"name": "dice", "aliases": []string{"roll"}, "response": "{user} rolls the dice… {random:1-6}!", "perm": "everyone", "cooldown": 5, "uses": "412", "is_active": true, "stream_online_only": true},
		{"name": "socials", "aliases": []string{"social", "links"}, "response": "Follow along → twitch.tv/itsmavey · @itsmavey everywhere", "perm": "everyone", "cooldown": 30, "uses": "288", "is_active": true},
		{"name": "bagel", "response": "{user} tosses a warm bagel to {target}. Toasty.", "perm": "everyone", "cooldown": 10, "uses": "1200", "is_active": true},
		{"name": "so", "response": "Go show some love to twitch.tv/{target}, absolute legend", "perm": "mod", "cooldown": 0, "uses": "96", "is_active": true},
		{"name": "debug", "response": "node={node} replica={id} lag={ms}ms", "perm": "broadcaster", "cooldown": 0, "uses": "14", "is_active": false},
		{"name": "lurk", "response": "{user} fades into the shadows. Thanks for the lurk.", "perm": "everyone", "cooldown": 5, "user_cooldown": 60, "uses": "521", "is_active": true},
		{"name": "deaths", "response": "{channel} has died {counter:deaths} times. {choice:F,RIP,ouch}", "perm": "sub", "cooldown": 15, "uses": "177", "is_active": true},
	}
}

func goveeBindings() []object {
	return []object{{
		"device": "AB:CD:EF:12:34:56", "sku": "H6159", "deviceName": "Desk strip", "onRedeem": "fulfill", "rewardId": "demo-reward",
		"reward":       object{"rewardId": "demo-reward", "title": "Colour the desk strip", "cost": 500, "color": "#9147ff", "cooldown": 0},
		"allowOffline": false, "allowOff": true, "replyMessage": "@{user} set the lights to {color}!",
	}}
}

func goveeGroups() []object {
	return []object{{
		"name": "Whole room",
		"lights": []object{
			{"device": "AB:CD:EF:12:34:56", "sku": "H6159", "name": "Desk strip"},
			{"device": "11:22:33:44:55:66", "sku": "H6072", "name": "Floor lamp"},
		},
		"onRedeem": "fulfill", "rewardId": "demo-group-reward",
		"reward":       object{"rewardId": "demo-group-reward", "title": "Colour the whole room", "cost": 1000, "color": "#9147ff", "cooldown": 0},
		"allowOffline": false, "allowOff": false, "replyMessage": "@{user} set the lights to {color}!",
	}}
}

func goveeDevices() []object {
	return []object{
		{"device": "AB:CD:EF:12:34:56", "sku": "H6159", "name": "Desk strip", "color": true},
		{"device": "11:22:33:44:55:66", "sku": "H6072", "name": "Floor lamp", "color": true},
		{"device": "99:88:77:66:55:44", "sku": "H5081", "name": "Smart plug", "color": false},
	}
}

const hueRoom = "0de50000-0000-4000-8000-000000000001"

func hueBindings() []object {
	return []object{{
		"device": hueRoom, "sku": "room", "deviceName": "Studio", "onRedeem": "fulfill", "rewardId": "demo-hue-reward",
		"reward":       object{"rewardId": "demo-hue-reward", "title": "Colour the studio", "cost": 750, "color": "#1f69ff", "cooldown": 0},
		"allowOffline": false, "allowOff": true, "replyMessage": "@{user} set the lights to {color}!",
	}}
}

func hueDevices() []object {
	return []object{
		{"device": hueRoom, "sku": "room", "name": "Studio", "color": true, "power": true, "brightness": true, "kelvin_min": 2000, "kelvin_max": 6500},
		{"device": "0de50000-0000-4000-8000-000000000002", "sku": "zone", "name": "Behind the desk", "color": true, "power": true, "brightness": true, "kelvin_min": 2000, "kelvin_max": 6500},
		{"device": "0de50000-0000-4000-8000-000000000003", "sku": "light", "name": "Hue Play left", "color": true, "power": true, "brightness": true, "kelvin_min": 2000, "kelvin_max": 6500},
		{"device": "0de50000-0000-4000-8000-000000000004", "sku": "light", "name": "Hallway bulb", "color": false, "power": true, "brightness": true},
	}
}

func demoReward(id, title string, cost int, extra object) object {
	reward := object{
		"id": id, "title": title, "cost": cost, "prompt": "", "backgroundColor": "", "isEnabled": true, "isPaused": false,
		"isUserInputRequired": false, "maxPerStreamEnabled": false, "maxPerStream": 1, "maxPerUserPerStreamEnabled": false,
		"maxPerUserPerStream": 1, "globalCooldownEnabled": false, "globalCooldownSeconds": 60, "action": "chat", "message": "",
		"onRedeem": "fulfill", "counter": "", "counterScope": "viewer_command", "points": 0, "liveOnly": false, "voice": "",
		"style": "", "prefixName": true,
	}
	for key, value := range extra {
		reward[key] = value
	}
	return reward
}

func seedModuleConfigs() map[string]object {
	return map[string]object{
		"timers": object{"timers": []object{{
			"id": "demo-1", "message": "Follow on socials: twitch.tv/yourchannel", "intervalSeconds": 900, "enabled": true,
			"minChatLines": 15, "chatWindowMinutes": 10, "allowOffline": false, "maxFiresPerStream": 0, "endsAt": "",
		}}},
		"govee": object{"bindings": goveeBindings(), "groups": goveeGroups()},
		"hue":   object{"bindings": hueBindings(), "groups": []object{}},
		"songqueue": object{
			"sr": object{"enabled": true, "perm": "everyone", "allowOffline": false},
			"redeem": object{
				"enabled": true, "rewardId": "demo-reward", "onRedeem": "fulfill", "replyMessage": "@{user} queued {track}!", "allowOffline": false,
				"reward": object{"rewardId": "demo-reward", "title": "Play a song", "cost": 500, "color": "#1db954", "cooldown": 0},
			},
			"rules":         object{"maxPerArtist": 2, "maxMinutes": 8, "refuseExplicit": false, "refuseDuplicates": true},
			"blocklist":     []object{{"k": "artist", "id": "0demoartist00000000001", "n": "The Proofers"}},
			"bannedViewers": []object{{"id": "900001", "n": "sleepyotter"}},
		},
		"loyalty": object{"pointsName": "bagels"},
		"channelpoints": object{"rewards": []object{
			demoReward("demo-1", "Say hi", 100, object{"message": "{user} says hi!"}),
			demoReward("hydrate", "Hydrate", 100, object{"counter": "redeems"}),
			demoReward("demo-2", "Pick the next map", 2500, object{
				"isUserInputRequired": true, "backgroundColor": "#1f69ff", "message": "{user} picked the next map: {input}",
				"maxPerStreamEnabled": true, "maxPerStream": 1,
			}),
		}},
	}
}

func demoTracks() []object {
	return []object{
		{"id": "0demotrack000000000001", "name": "Rise Slowly", "artists": []string{"The Proofers"}, "artist_ids": []string{"0demoartist00000000001"}, "album": "First Batch", "album_id": "0demoalbum000000000001"},
		{"id": "0demotrack000000000002", "name": "Oven Light", "artists": []string{"Night Bakery"}, "artist_ids": []string{"0demoartist00000000002"}, "album": "Late Shift", "album_id": "0demoalbum000000000002"},
	}
}

type standing struct {
	id, login, name string
	points, watch   int64
}

var crowdAdjectives = []string{"sleepy", "crispy", "salty", "toasty", "sneaky", "fuzzy", "cosmic", "gentle", "rusty", "lucky"}
var crowdNouns = []string{"otter", "waffle", "pickle", "falcon", "muffin", "badger", "cricket", "noodle"}

var leaderboardHead = []standing{
	{"501", "crumbcatcher", "CrumbCatcher", 48210, 612000},
	{"502", "toastedtomato", "ToastedTomato", 41377, 548400},
	{"503", "sesame_sam", "Sesame_Sam", 36904, 471900},
	{"504", "lox_and_load", "lox_and_load", 28850, 390600},
	{"505", "pixelpretzel", "PixelPretzel", 24512, 335100},
	{"506", "nightowl_nox", "NightOwl_Nox", 19800, 288000},
	{"507", "cream_cheese_kid", "cream_cheese_kid", 19800, 241200},
	{"508", "everythingbagel", "EverythingBagel", 15230, 205800},
	{"509", "mossy_mallow", "Mossy_Mallow", 11046, 162000},
	{"510", "quietquokka", "QuietQuokka", 7385, 98700},
	{"511", "rye_not", "rye_not", 3120, 41400},
	{"512", "lurkinglarry", "", 940, 9300},
}

func crowdStanding(index int) standing {
	noun := crowdNouns[index/len(crowdAdjectives)]
	adjective := crowdAdjectives[index%len(crowdAdjectives)]
	points := int64(14000*pow93(index)+0.5) + int64(index%7)
	login := adjective + "_" + noun
	if index%5 == 0 {
		login += strconv.Itoa(index)
	}
	name := strings.ToUpper(adjective[:1]) + adjective[1:] + strings.ToUpper(noun[:1]) + noun[1:]
	if index%3 == 0 {
		name = login
	}
	if index%11 == 10 {
		name = ""
	}
	return standing{id: strconv.Itoa(601 + index), login: login, name: name, points: points, watch: points*14 + int64(index)*37}
}

func pow93(exponent int) float64 {
	value := 1.0
	for range exponent {
		value *= 0.93
	}
	return value
}

func boardViewers() []standing {
	crowd := make([]standing, 0, len(crowdAdjectives)*len(crowdNouns))
	for index := range len(crowdAdjectives) * len(crowdNouns) {
		crowd = append(crowd, crowdStanding(index))
	}
	return append(append([]standing{}, leaderboardHead...), crowd...)
}

func seedFetches() ([]object, []object) {
	defs := []object{
		{"name": "weather", "url": "https://api.weatherdemo.example/v1/current?city=london", "json_path": []string{"forecast", "current", "temp_f"}, "is_active": true, "key_label": "weather_api"},
		{"name": "cat_fact", "url": "https://catfactdemo.example/fact", "json_path": []string{"fact"}, "is_active": true, "key_label": ""},
	}
	keys := []object{{"label": "weather_api", "last4": "9f2c", "created_at": "2026-01-01T00:00:00.000Z"}}
	return defs, keys
}

func fetchTestRun() object {
	sample := `{"forecast":{"current":{"temp_f":71.2,"temp_c":21.8,"condition":"Cloudy"},"updated":"2026-01-01T00:00:00Z"},"city":"London","ok":true}`
	return object{"status": "ok", "values": []string{"71.2"}, "ms": 214, "sample": sample}
}

func voiceAllowance() object {
	return object{
		"plan": "premium", "period": "2026-11", "limit_tokens": 90000, "used_tokens": 57300, "remaining_tokens": 32700,
		"resets_at": "2026-12-01T00:00:00Z", "reason": "ok",
	}
}

func demoLive() bool { return os.Getenv("DEMO_STREAM") != "offline" }

func streamState() object {
	return object{"broadcaster_id": ownerID, "live": demoLive(), "known": true}
}

func streamDetails() object {
	return object{
		"user_found": true, "live": demoLive(), "title": "Rain World: blind run, day three", "game_name": "Rain World",
		"viewer_count": 1284, "started_at": ago(222 * time.Minute),
	}
}

var pastStreams = []struct{ daysAgo, minutes, messages, answered, redemptions, points int }{
	{1, 245, 11420, 188, 34, 28500}, {2, 190, 8210, 131, 19, 14200}, {4, 312, 14980, 240, 52, 61000}, {5, 75, 2140, 36, 3, 1500},
	{8, 268, 12105, 177, 27, 22750}, {11, 221, 9034, 149, 18, 12400}, {13, 184, 7712, 118, 11, 7300}, {40, 150, 5120, 80, 6, 3000},
}

func streamHistory() object {
	streams := []object{}
	if demoLive() {
		streams = append(streams, object{"started_at_ms": time.Now().Add(-222 * time.Minute).UnixMilli()})
	}
	for _, past := range pastStreams {
		started := time.Now().Add(-time.Duration(past.daysAgo) * 24 * time.Hour)
		streams = append(streams, object{
			"started_at_ms": started.UnixMilli(), "ended_at_ms": started.Add(time.Duration(past.minutes) * time.Minute).UnixMilli(),
			"messages": past.messages, "answered": past.answered, "redemptions": past.redemptions, "points": past.points,
		})
	}
	return object{"streams": streams}
}

func systemLink(slug string, rotations int) string {
	return fmt.Sprintf("https://overlay.itsbagelbot.com/o#demo-%s-link-%d", slug, rotations)
}
