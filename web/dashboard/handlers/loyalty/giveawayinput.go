// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package loyalty

import (
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"

	drawrpc "ItsBagelBot/internal/domain/rpc/draw"
	"ItsBagelBot/pkg/catalog"
	"ItsBagelBot/pkg/codec"
	"ItsBagelBot/pkg/importer"

	"ItsBagelBot/web/console/platform/forms"
	"ItsBagelBot/web/dashboard/services"
)

const (
	verbStart     services.DrawVerb = drawrpc.VerbGiveawayStart
	verbClose     services.DrawVerb = drawrpc.VerbGiveawayClose
	verbExtend    services.DrawVerb = drawrpc.VerbGiveawayExtend
	verbCancel    services.DrawVerb = drawrpc.VerbGiveawayCancel
	verbReroll    services.DrawVerb = drawrpc.VerbGiveawayReroll
	verbEndSlots  services.DrawVerb = drawrpc.VerbGiveawayEndSlots
	verbSkipRule  services.DrawVerb = drawrpc.VerbGiveawaySkipRule
	verbDelivered services.DrawVerb = drawrpc.VerbGiveawayMarkDelivered
)

var (
	namePattern = regexp.MustCompile(`^[a-z0-9-]+$`)
	uuidPattern = regexp.MustCompile(`^[a-f0-9]{8}(?:-[a-f0-9]{4}){3}-[a-f0-9]{12}$`)
	roles       = []string{string(catalog.PermEveryone), string(catalog.PermSub), string(catalog.PermVIP)}
	limits      = catalog.GiveawayLimits()

	roundOnlyVerbs     = []services.DrawVerb{verbClose, verbExtend, verbCancel}
	slotRequiredVerbs  = []services.DrawVerb{verbDelivered, verbSkipRule}
	toggleFormText     = map[string]string{"true": "on", "false": "off"}
	deliveredValues    = map[string]bool{"true": true, "false": false}
	numberSettingLimit = map[string][2]float64{
		"winners":       {1, float64(limits.MaxWinners)},
		"windowSeconds": {float64(limits.GiveawayMinEntryWindow), float64(limits.MaxOpen)},
	}
)

type giveawayPreset struct {
	Name  string         `json:"name"`
	Rules map[string]any `json:"rules"`
}

type giveawayConfig struct {
	Fields        map[string]string `json:"fields"`
	Presets       []giveawayPreset  `json:"presets"`
	DefaultPreset string            `json:"defaultPreset"`
}

func giveawayModuleDef() catalog.ModuleDef {
	def, _ := catalog.Module(catalog.ModGiveaway)
	return def
}

func configFields() []catalog.Field {
	return slices.DeleteFunc(slices.Clone(giveawayModuleDef().Settings), func(field catalog.Field) bool { return field.Hidden })
}

func giveawayDefaults() giveawayConfig {
	return giveawayConfig{
		Fields: map[string]string{
			"defaultPrize":  "",
			"winners":       strconv.Itoa(limits.GiveawayDefaultWinners),
			"windowSeconds": strconv.Itoa(limits.GiveawayEntryWindow),
			"claimSeconds":  strconv.Itoa(limits.ClaimWindowDefault),
		},
		Presets: []giveawayPreset{},
	}
}

func isPresetName(name string) bool {
	return len(name) <= limits.GiveawayPresetNameMax && namePattern.MatchString(name)
}

func inRange(value any, min, max float64) bool {
	n, ok := value.(float64)
	return ok && n == math.Trunc(n) && n >= min && n <= max
}

func validNumericRule(value any, rule catalog.GiveawayRuleNumber) bool {
	if !inRange(value, 0, float64(rule.Max)) {
		return false
	}
	if rule.Key != "sub_luck_percent" {
		return true
	}
	return value == float64(0) || value.(float64) >= float64(limits.LuckMin)
}

func validRule(key string, value any) bool {
	if key == "role" {
		role, ok := value.(string)
		return ok && slices.Contains(roles, role)
	}
	if slices.Contains(catalog.GiveawayRuleToggles(), key) {
		_, ok := value.(bool)
		return ok
	}
	for _, rule := range catalog.GiveawayRuleNumbers() {
		if rule.Key == key {
			return validNumericRule(value, rule)
		}
	}
	return false
}

func readRules(value any) (map[string]any, bool) {
	rules, ok := value.(map[string]any)
	if !ok {
		return nil, false
	}
	for key, rule := range rules {
		if !validRule(key, rule) {
			return nil, false
		}
	}
	return rules, true
}

func readPreset(value any) (giveawayPreset, bool) {
	obj, ok := value.(map[string]any)
	name, named := obj["name"].(string)
	if !ok || !named {
		return giveawayPreset{}, false
	}
	var rawRules any = map[string]any{}
	if rules, present := obj["rules"]; present && rules != nil {
		rawRules = rules
	}
	rules, valid := readRules(rawRules)
	name = strings.ToLower(strings.TrimSpace(name))
	if !isPresetName(name) || !valid {
		return giveawayPreset{}, false
	}
	return giveawayPreset{Name: name, Rules: rules}, true
}

func readPresets(value any) ([]giveawayPreset, bool) {
	items, ok := value.([]any)
	if !ok || len(items) > limits.GiveawayMaxPresets {
		return nil, false
	}
	presets := make([]giveawayPreset, 0, len(items))
	seen := map[string]bool{}
	for _, item := range items {
		preset, valid := readPreset(item)
		if !valid || seen[preset.Name] {
			return nil, false
		}
		seen[preset.Name] = true
		presets = append(presets, preset)
	}
	return presets, true
}

func stringSetting(value string, toggle bool) string {
	if !toggle {
		return value
	}
	if text, ok := toggleFormText[value]; ok {
		return text
	}
	return value
}

func formSetting(value any, toggle bool) (string, bool) {
	switch x := value.(type) {
	case string:
		return stringSetting(x, toggle), true
	case bool:
		return stringSetting(strconv.FormatBool(x), true), true
	case float64:
		return services.JSString(x), true
	}
	return "", false
}

func hasPreset(presets []giveawayPreset, name string) bool {
	return slices.ContainsFunc(presets, func(preset giveawayPreset) bool { return preset.Name == name })
}

func readGiveawayConfig(config map[string]any) giveawayConfig {
	result := giveawayDefaults()
	for _, field := range configFields() {
		text, ok := formSetting(config[field.Key], field.Type == catalog.FieldToggle)
		if _, defaulted := result.Fields[field.Key]; ok || !defaulted {
			result.Fields[field.Key] = text
		}
	}
	if presets, ok := readPresets(config["presets"]); ok {
		result.Presets = presets
	}
	defaultPreset := strings.ToLower(strings.TrimSpace(services.JSString(config["defaultPreset"])))
	if hasPreset(result.Presets, defaultPreset) {
		result.DefaultPreset = defaultPreset
	}
	return result
}

func presetPatch(f forms.Form) (map[string]any, bool) {
	var decoded any
	if codec.UnmarshalFromString(strings.TrimSpace(f.Text("presets")), &decoded) != nil {
		return nil, false
	}
	presets, ok := readPresets(decoded)
	defaultPreset := strings.ToLower(strings.TrimSpace(f.Text("default_preset")))
	if !ok || !knownDefault(presets, defaultPreset) {
		return nil, false
	}
	return map[string]any{"presets": presets, "defaultPreset": defaultPreset}, true
}

func knownDefault(presets []giveawayPreset, defaultPreset string) bool {
	return defaultPreset == "" || hasPreset(presets, defaultPreset)
}

func validNumberSetting(key, value string) bool {
	if value == "" {
		return true
	}
	n := parseNumber(value)
	if key == "claimSeconds" {
		return n == 0 || inRange(n, float64(limits.ClaimWindowMin), float64(limits.ClaimWindowMax))
	}
	bounds, ok := numberSettingLimit[key]
	return ok && inRange(n, bounds[0], bounds[1])
}

func fieldValue(field catalog.Field, value string) (any, bool) {
	switch field.Type {
	case catalog.FieldToggle:
		return value, value == "on" || value == "off"
	case catalog.FieldNumber:
		if !validNumberSetting(field.Key, value) {
			return nil, false
		}
		if value == "" {
			value = giveawayDefaults().Fields[field.Key]
		}
		return parseNumber(value), true
	}
	tooLong := field.Key == "defaultPrize" && importer.UTF16Len(value) > limits.GiveawayPrizeMaxLen
	return value, !tooLong
}

func settingPatch(f forms.Form) (map[string]any, bool) {
	key := strings.TrimSpace(f.Text("key"))
	i := slices.IndexFunc(configFields(), func(field catalog.Field) bool { return field.Key == key })
	if i < 0 {
		return nil, false
	}
	value, ok := fieldValue(configFields()[i], strings.TrimSpace(f.Text("value")))
	return map[string]any{key: value}, ok
}

func triggersPatch(f forms.Form) map[string]any {
	normalized := catalog.ToggleTriggersInList(strings.TrimSpace(f.Text(catalog.DisabledTriggersKey)), nil, true, giveawayModuleDef().AllowedTriggers())
	return map[string]any{catalog.DisabledTriggersKey: normalized}
}

func startInput(f forms.Form) (drawrpc.GiveawayRequest, bool) {
	preset := strings.ToLower(strings.TrimSpace(f.Text("preset")))
	prize := strings.TrimSpace(f.Text("prize"))
	winners := parseNumber(strings.TrimSpace(f.Text("winners")))
	window := parseNumber(strings.TrimSpace(f.Text("window_seconds")))
	valid := (preset == "" || isPresetName(preset)) &&
		importer.UTF16Len(prize) <= limits.GiveawayPrizeMaxLen &&
		inRange(winners, 0, float64(limits.MaxWinners)) && inRange(window, 0, float64(limits.MaxOpen))
	return drawrpc.GiveawayRequest{Preset: preset, Prize: prize, Winners: int(winners), WindowSeconds: int(window)}, valid
}

func slotInput(verb services.DrawVerb, f forms.Form) (drawrpc.GiveawayRequest, bool) {
	slot := parseNumber(strings.TrimSpace(f.Text("slot")))
	minSlot := 0.0
	if slices.Contains(slotRequiredVerbs, verb) {
		minSlot = 1
	}
	input := drawrpc.GiveawayRequest{Slot: int(slot)}
	if !inRange(slot, minSlot, float64(limits.MaxWinners)) {
		return input, false
	}
	if verb != verbDelivered {
		return input, true
	}
	delivered, ok := deliveredValues[strings.TrimSpace(f.Text("delivered"))]
	input.Delivered = &delivered
	return input, ok
}

func drawRoundID(f forms.Form) (string, bool) {
	id := strings.TrimSpace(f.Text("round_id"))
	return id, len(id) == limits.GiveawayRoundIDMaxLen && uuidPattern.MatchString(id)
}

func drawInput(verb services.DrawVerb, f forms.Form) (drawrpc.GiveawayRequest, bool) {
	if verb == verbStart {
		return startInput(f)
	}
	roundID, ok := drawRoundID(f)
	if !ok {
		return drawrpc.GiveawayRequest{}, false
	}
	if slices.Contains(roundOnlyVerbs, verb) {
		return drawrpc.GiveawayRequest{RoundID: roundID}, true
	}
	input, valid := slotInput(verb, f)
	input.RoundID = roundID
	return input, valid
}
