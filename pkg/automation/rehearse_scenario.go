// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package automation

import (
	"regexp"
	"strconv"
	"strings"

	domain "ItsBagelBot/internal/domain/automation"
	"ItsBagelBot/internal/domain/event/eventsub"
	"ItsBagelBot/pkg/codec"
)

const (
	broadcasterRole   = "broadcaster"
	broadcasterUserID = "40000000"
	countdownKind     = "countdown.finished"
	streamOnlineKind  = eventsub.StreamOnline
)

type ScenarioField struct {
	Key     string   `json:"key"`
	Kind    string   `json:"kind"`
	Default any      `json:"default"`
	Options []string `json:"options,omitempty"`
}

var (
	viewerFields = []ScenarioField{
		{Key: "user", Kind: "text", Default: "PrincessBarney"},
		{Key: "userId", Kind: "text", Default: "40000001"},
	}
	roleField  = ScenarioField{Key: "role", Kind: "role", Default: "viewer", Options: []string{"viewer", "sub", "vip", "mod", "lead_mod", "broadcaster"}}
	liveField  = ScenarioField{Key: "live", Kind: "toggle", Default: true}
	tierField  = ScenarioField{Key: "tier", Kind: "select", Default: "1000", Options: []string{"1000", "2000", "3000"}}
	streamInfo = []ScenarioField{
		{Key: "title", Kind: "text", Default: "A cozy stream"},
		{Key: "category", Kind: "text", Default: "Just Chatting"},
	}
)

func fieldsOf(groups ...[]ScenarioField) []ScenarioField {
	var out []ScenarioField
	for _, group := range groups {
		out = append(out, group...)
	}
	return out
}

func one(field ScenarioField) []ScenarioField { return []ScenarioField{field} }

type fieldKey string

func textField(key fieldKey, def string) []ScenarioField {
	return one(ScenarioField{Key: string(key), Kind: "text", Default: def})
}

func numberField(key fieldKey, def float64) []ScenarioField {
	return one(ScenarioField{Key: string(key), Kind: "number", Default: def})
}

func toggleField(key fieldKey, def bool) []ScenarioField {
	return one(ScenarioField{Key: string(key), Kind: "toggle", Default: def})
}

func ScenarioFields(kind string) ([]ScenarioField, bool) {
	live, offline := one(liveField), one(ScenarioField{Key: "live", Kind: "toggle", Default: false})
	table := map[string][]ScenarioField{
		"twitch.chat.command": fieldsOf(viewerFields, one(roleField), textField("message", ""), live),
		"twitch.chat.word":    fieldsOf(viewerFields, one(roleField), textField("message", ""), live),
		"twitch.follow":       fieldsOf(viewerFields, live),
		"twitch.sub.new":      fieldsOf(viewerFields, one(tierField), toggleField("isGift", false), live),
		"twitch.sub.resub": fieldsOf(viewerFields, one(tierField), numberField("months", 14), numberField("streak", 3),
			textField("message", "Glad to be back!"), live),
		"twitch.sub.gift": fieldsOf(viewerFields, one(tierField), numberField("giftCount", 5), numberField("total", 20),
			toggleField("anonymous", false), live),
		"twitch.cheer": fieldsOf(viewerFields, numberField("bits", 500), textField("message", "GG!"), toggleField("anonymous", false), live),
		"twitch.raid":  fieldsOf(viewerFields, numberField("viewers", 42), live),
		"twitch.reward": fieldsOf(viewerFields, textField("input", "lofi beats"), textField("reward", "VIP"),
			numberField("cost", 500), live),
		"twitch.unban_request":  fieldsOf(viewerFields, textField("requestText", "please unban me"), live),
		"twitch.stream.online":  fieldsOf(streamInfo, live),
		"twitch.stream.offline": offline,
		"twitch.channel_update": fieldsOf(streamInfo, live),
		"twitch.ad_break":       fieldsOf(numberField("seconds", 90), toggleField("automatic", false), live),
		"schedule.timer":        live,
		"schedule.manual":       fieldsOf(textField("args", ""), live),
		countdownKind:           live,
	}
	fields, ok := table[kind]
	return fields, ok
}

var eventScenarios = map[string]string{
	eventsub.ChannelFollow:       "twitch.follow",
	eventsub.ChannelSubscribe:    "twitch.sub.new",
	eventsub.ChannelSubMessage:   "twitch.sub.resub",
	eventsub.ChannelSubGift:      "twitch.sub.gift",
	eventsub.ChannelCheer:        "twitch.cheer",
	eventsub.ChannelRaid:         "twitch.raid",
	eventsub.ChannelUnbanRequest: "twitch.unban_request",
	eventsub.ChannelUpdate:       "twitch.channel_update",
	eventsub.ChannelAdBreakBegin: "twitch.ad_break",
	streamOnlineKind:             "twitch.stream.online",
	eventsub.StreamOffline:       "twitch.stream.offline",
}

var directScenarios = map[domain.TriggerType]string{
	domain.TriggerReward: "twitch.reward", domain.TriggerCountdown: countdownKind,
	domain.TriggerTimer: "schedule.timer", domain.TriggerManual: "schedule.manual",
}

func triggerParams[T any](def Definition) T {
	params, _ := domain.DecodeParams[T](def.Trigger.Params)
	return params
}

func ScenarioKind(def Definition) string {
	if def.Trigger.Type == domain.TriggerCommand {
		return commandScenarioKind(triggerParams[domain.CommandTrigger](def))
	}
	if kind, ok := directScenarios[def.Trigger.Type]; ok {
		return kind
	}
	return eventScenarios[triggerParams[domain.EventTrigger](def).Kind]
}

func commandScenarioKind(t domain.CommandTrigger) string {
	if t.Match == "regex" || t.Match == "anywhere" {
		return "twitch.chat.word"
	}
	return "twitch.chat.command"
}

const (
	wordStart = `(?:^|[^\p{L}\p{N}_])`
	wordEnd   = `(?:$|[^\p{L}\p{N}_])`
)

var wordEscape = regexp.MustCompile(`\\x5c|\\(.)`)

func unescapeWord(body string) string {
	return wordEscape.ReplaceAllStringFunc(body, func(match string) string {
		if match == `\x5c` {
			return `\`
		}
		return match[1:]
	})
}

func sampleWord(t domain.CommandTrigger) string {
	if t.Match == "anywhere" {
		return t.Name
	}
	body := strings.TrimSuffix(strings.TrimPrefix(t.Name, wordStart), wordEnd)
	return unescapeWord(body)
}

func num(v float64) *float64 { return &v }

func flag(v bool) *bool { return &v }

func setDefault(s *Scenario, field ScenarioField) {
	texts := map[string]*string{
		"user": &s.User, "userId": &s.UserID, "role": &s.Role, "message": &s.Message, "args": &s.Args,
		"tier": &s.Tier, "input": &s.Input, "requestText": &s.RequestText, "reward": &s.Reward,
		"title": &s.Title, "category": &s.Category,
	}
	if target, ok := texts[field.Key]; ok {
		*target = field.Default.(string)
	}
	if field.Key == "live" {
		s.Live = field.Default.(bool)
	}
	setDefaultScalar(s, field)
}

func setDefaultScalar(s *Scenario, field ScenarioField) {
	numbers := map[string]**float64{
		"bits": &s.Bits, "viewers": &s.Viewers, "months": &s.Months, "streak": &s.Streak,
		"giftCount": &s.GiftCount, "total": &s.Total, "cost": &s.Cost, "seconds": &s.Seconds,
	}
	flags := map[string]**bool{"isGift": &s.IsGift, "anonymous": &s.Anonymous, "automatic": &s.Automatic}
	if target, ok := numbers[field.Key]; ok {
		*target = num(field.Default.(float64))
	}
	if target, ok := flags[field.Key]; ok {
		*target = flag(field.Default.(bool))
	}
}

func DefaultScenario(def Definition) Scenario {
	kind := ScenarioKind(def)
	fields, known := ScenarioFields(kind)
	if !known {
		fields = fieldsOf(viewerFields, one(liveField))
	}
	scenario := Scenario{Live: true}
	for _, field := range fields {
		setDefault(&scenario, field)
	}
	if dynamic, ok := dynamicDefaults[kind]; ok {
		dynamic(def, &scenario)
	}
	scenario.Args = scenarioArgs(def, scenario)
	return scenario
}

func eventFilters(def Definition) map[string]string {
	return triggerParams[domain.EventTrigger](def).Filters
}

func thresholdDefault(filters map[string]string, field string, fallback float64) *float64 {
	value, err := strconv.ParseFloat(filters[field], 64)
	if err != nil {
		value = 0
	}
	return num(max(fallback, value))
}

func lowerIs(filters map[string]string, key string) bool {
	return strings.EqualFold(filters[key], "true")
}

func orDefault(value, fallback string) string {
	if value == "" {
		return fallback
	}
	return value
}

func valueOr(p *float64) float64 {
	if p == nil {
		return 0
	}
	return *p
}

var dynamicDefaults = map[string]func(Definition, *Scenario){
	"twitch.chat.command": func(def Definition, s *Scenario) {
		t := triggerParams[domain.CommandTrigger](def)
		s.Message = t.Name + " @Lotti good luck"
		if t.Match == "exact" {
			s.Message = t.Name
		}
	},
	"twitch.chat.word": func(def Definition, s *Scenario) {
		s.Message = "I love " + sampleWord(triggerParams[domain.CommandTrigger](def))
	},
	"twitch.sub.new": func(def Definition, s *Scenario) {
		filters := eventFilters(def)
		s.Tier, s.IsGift = orDefault(filters["tier"], s.Tier), flag(lowerIs(filters, "is_gift"))
	},
	"twitch.sub.resub": func(def Definition, s *Scenario) {
		filters := eventFilters(def)
		s.Tier = orDefault(filters["tier"], s.Tier)
		s.Months = thresholdDefault(filters, "months", valueOr(s.Months))
		s.Streak = thresholdDefault(filters, "streak", valueOr(s.Streak))
	},
	"twitch.sub.gift": func(def Definition, s *Scenario) {
		filters := eventFilters(def)
		s.GiftCount = thresholdDefault(filters, "amount", valueOr(s.GiftCount))
		s.Total = num(max(*s.GiftCount, valueOr(s.Total)))
		s.Tier, s.Anonymous = orDefault(filters["tier"], s.Tier), flag(lowerIs(filters, "anonymous"))
	},
	"twitch.cheer": func(def Definition, s *Scenario) {
		filters := eventFilters(def)
		s.Bits, s.Anonymous = thresholdDefault(filters, "amount", valueOr(s.Bits)), flag(lowerIs(filters, "anonymous"))
	},
	"twitch.raid": func(def Definition, s *Scenario) {
		s.Viewers = thresholdDefault(eventFilters(def), "viewers", valueOr(s.Viewers))
	},
	"twitch.reward": func(def Definition, s *Scenario) {
		t := triggerParams[domain.RewardTrigger](def)
		s.RewardID, s.Reward = t.RewardID, orDefault(t.Title, s.Reward)
		if t.Cost > 0 {
			s.Cost = num(float64(t.Cost))
		}
	},
	"twitch.channel_update": func(def Definition, s *Scenario) {
		s.Category = orDefault(eventFilters(def)["category"], s.Category)
	},
	"twitch.ad_break": func(def Definition, s *Scenario) {
		s.Automatic = flag(lowerIs(eventFilters(def), "automatic"))
	},
	countdownKind: func(def Definition, s *Scenario) {
		s.Name = triggerParams[domain.CountdownTrigger](def).Name
		s.Role, s.UserID = broadcasterRole, broadcasterUserID
	},
}

func scenarioArgs(def Definition, s Scenario) string {
	if def.Trigger.Type != domain.TriggerCommand {
		return s.Args
	}
	args, _ := commandMatch(triggerParams[domain.CommandTrigger](def), s.Message)
	return args
}

func commandMatch(t domain.CommandTrigger, message string) (string, bool) {
	t.Sources = []string{"sub_message"}
	params, err := codec.Marshal(t)
	if err != nil {
		return "", false
	}
	automation := domain.Automation{ID: "rehearsal", Enabled: true, Definition: Definition{
		Version: domain.Version, Trigger: domain.Trigger{Type: domain.TriggerCommand, Params: params},
	}}
	triggers := domain.CompileIndex([]domain.Automation{automation}).SubMessage()
	if len(triggers) == 0 {
		return "", false
	}
	subject := domain.NewMatchText(message)
	return triggers[0].MatchSubMessage(&subject)
}

func fmtNumber(p *float64) (string, bool) {
	if p == nil {
		return "", false
	}
	return strconv.FormatFloat(*p, 'f', -1, 64), true
}

func fmtFlag(p *bool) (string, bool) {
	if p == nil {
		return "", false
	}
	return strconv.FormatBool(*p), true
}

func scenarioEvent(s Scenario, kind string) map[string]string {
	if kind == countdownKind {
		return map[string]string{"name": s.Name}
	}
	allowed := allowedEventFields(kind)
	event := map[string]string{}
	set := func(key, value string, present bool) {
		if present && allowed[key] {
			event[key] = value
		}
	}
	for key, value := range scenarioStrings(s) {
		set(key, value, value != "")
	}
	for key, source := range scenarioNumbers(s, kind) {
		value, ok := fmtNumber(source)
		set(key, value, ok)
	}
	for key, source := range map[string]*bool{"anonymous": s.Anonymous, "is_gift": s.IsGift, "automatic": s.Automatic} {
		value, ok := fmtFlag(source)
		set(key, value, ok)
	}
	if kind == eventsub.ChannelUnbanRequest {
		set("id", "unban-request-1", true)
	}
	return event
}

func allowedEventFields(kind string) map[string]bool {
	allowed := map[string]bool{}
	if known, ok := domain.LookupEventKind(kind); ok {
		for _, field := range known.Fields {
			allowed[field.Name] = true
		}
	}
	if kind == streamOnlineKind {
		allowed["title"], allowed["category"] = true, true
	}
	return allowed
}

func scenarioStrings(s Scenario) map[string]string {
	return map[string]string{
		"user": s.User, "login": strings.ToLower(s.User), "user_id": s.UserID, "tier": s.Tier, "input": s.Input,
		"text": s.RequestText, "message": s.Message, "reward_id": s.RewardID, "reward": s.Reward,
		"title": s.Title, "category": s.Category,
	}
}

func scenarioNumbers(s Scenario, kind string) map[string]*float64 {
	numbers := map[string]*float64{
		"months": s.Months, "viewers": s.Viewers, "streak": s.Streak, "total": s.Total, "cost": s.Cost, "seconds": s.Seconds,
	}
	switch kind {
	case eventsub.ChannelCheer:
		numbers["amount"] = s.Bits
	case eventsub.ChannelSubGift:
		numbers["amount"] = s.GiftCount
	}
	return numbers
}

func matchTrigger(def Definition, s Scenario) (bool, *Reason) {
	switch def.Trigger.Type {
	case domain.TriggerReward:
		return matchIdentity("reward_id", triggerParams[domain.RewardTrigger](def).RewardID, s.RewardID)
	case domain.TriggerCountdown:
		return matchIdentity("name", triggerParams[domain.CountdownTrigger](def).Name, s.Name)
	case domain.TriggerCommand:
		return matchCommand(triggerParams[domain.CommandTrigger](def), s)
	case domain.TriggerTimer:
		if !s.Live && !triggerParams[domain.TimerTrigger](def).OfflineOK {
			return false, &Reason{Reason: "trigger_offline", Values: map[string]string{}}
		}
	}
	return matchEvent(def, s)
}

func matchIdentity(field fieldKey, expected, actual string) (bool, *Reason) {
	if expected == actual {
		return true, nil
	}
	return false, &Reason{Reason: "trigger_filter", Values: map[string]string{"field": string(field), "expected": expected, "actual": actual}}
}

func matchCommand(t domain.CommandTrigger, s Scenario) (bool, *Reason) {
	if strings.TrimSpace(t.Name) == "" {
		return false, &Reason{Reason: "no_name", Values: map[string]string{}}
	}
	if _, ok := commandMatch(t, s.Message); ok {
		return true, nil
	}
	return false, &Reason{Reason: "trigger_message", Values: map[string]string{"expected": t.Name, "actual": s.Message}}
}

func matchEvent(def Definition, s Scenario) (bool, *Reason) {
	kindName := triggerParams[domain.EventTrigger](def).Kind
	event := scenarioEvent(s, kindName)
	kind, _ := domain.LookupEventKind(kindName)
	filters := eventFilters(def)
	key, missed := firstFilterMiss(kind, filters, event, authoredFilterKeys(def.Trigger.Params))
	if !missed {
		return true, nil
	}
	return false, &Reason{Reason: "trigger_filter", Values: map[string]string{"field": key, "expected": filters[key], "actual": event[key]}}
}

func scenarioIdentity(def Definition, s Scenario) Scenario {
	switch def.Trigger.Type {
	case domain.TriggerCommand:
		return s
	case domain.TriggerCountdown, domain.TriggerTimer, domain.TriggerManual:
		s.Role, s.UserID, s.User = broadcasterRole, broadcasterUserID, ""
		return s
	}
	s.Role = "viewer"
	if hidesViewer(def, s) {
		s.User, s.UserID = "", ""
	}
	return s
}

func hidesViewer(def Definition, s Scenario) bool {
	fields, known := ScenarioFields(ScenarioKind(def))
	viewer := !known
	for _, field := range fields {
		viewer = viewer || field.Key == "user"
	}
	kind := triggerParams[domain.EventTrigger](def).Kind
	anonymousKind := kind == eventsub.ChannelCheer || kind == eventsub.ChannelSubGift
	return (anonymousKind && s.Anonymous != nil && *s.Anonymous) || !viewer
}
