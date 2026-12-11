// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package settings

import (
	"slices"
	"strconv"
	"strings"

	overlaysrpc "ItsBagelBot/internal/domain/rpc/overlays"
	"ItsBagelBot/internal/domain/voiceplan"
	"ItsBagelBot/pkg/catalog"

	"ItsBagelBot/web/dashboard/kit"
)

type Fields map[string]string

type ErrKey string

const (
	InvalidInput    ErrKey = "serverErrors.invalidInput"
	invalidStyle    ErrKey = "voice.invalidStyle"
	invalidVoice    ErrKey = "voice.invalidVoice"
	invalidMinBits  ErrKey = "voice.invalidMinBits"
	invalidMaxLen   ErrKey = "voice.invalidMaxLength"
	invalidCooldown ErrKey = "voice.invalidCooldown"
	invalidMaxChars ErrKey = "voice.invalidMaxChars"
)

const maxCooldownSeconds = 86_400

type check func(value string) ErrKey

type field struct {
	key   string
	check check
}

func unsigned(value string) (int, bool) {
	if value == "" || strings.Trim(value, "0123456789") != "" {
		return 0, false
	}
	parsed, err := strconv.ParseUint(value, 10, 64)
	if err != nil || parsed > kit.MaxSafeInteger {
		return 0, false
	}
	return int(parsed), true
}

func switchValue(value string) ErrKey {
	if value == "true" || value == "false" {
		return ""
	}
	return InvalidInput
}

func styleValue(value string) ErrKey {
	if voiceplan.Style(value) == "" {
		return invalidStyle
	}
	return ""
}

func strictVoice(value string) ErrKey {
	if voiceplan.ValidVoice(value) {
		return ""
	}
	return invalidVoice
}

func optionalVoice(value string) ErrKey {
	if value == "" {
		return ""
	}
	return strictVoice(value)
}

func minBits(value string) ErrKey {
	if _, ok := unsigned(value); !ok {
		return invalidMinBits
	}
	return ""
}

func between(number, low, high int) bool {
	return number >= low && number <= high
}

func inRange(low, high int, failure ErrKey) check {
	return func(value string) ErrKey {
		number, ok := unsigned(value)
		if ok && between(number, low, high) {
			return ""
		}
		return failure
	}
}

func permission(value string) ErrKey {
	if slices.Contains(catalog.Perms(), catalog.Perm(value)) {
		return ""
	}
	return InvalidInput
}

var alertKinds = []voiceplan.AlertKind{"sub", "cheer"}

func alertFields() []field {
	fields := []field{{"ttsLiveOnly", switchValue}, {"ttsMinBits", minBits}}
	for _, kind := range alertKinds {
		prefix := string(kind) + "Tts"
		fields = append(fields, field{prefix, switchValue}, field{prefix + "Style", styleValue}, field{prefix + "Voice", optionalVoice})
	}
	return fields
}

var (
	accountFields = []field{
		{"voice", strictVoice},
		{"enabled", switchValue},
		{"max_seconds", inRange(voiceplan.MinClipSeconds, voiceplan.MaxClipSeconds, invalidMaxLen)},
	}
	alertSchema   = alertFields()
	commandSchema = []field{
		{"enabled", switchValue},
		{"permission", permission},
		{"cooldown", inRange(0, maxCooldownSeconds, invalidCooldown)},
		{"userCooldown", inRange(0, maxCooldownSeconds, invalidCooldown)},
		{"maxChars", inRange(1, voiceplan.MaxSpeechRunes, invalidMaxChars)},
		{"prefixName", switchValue},
		{"replyDenied", switchValue},
		{"voice", optionalVoice},
		{"style", styleValue},
	}
)

func present(fields Fields, schema []field) map[string]string {
	values := map[string]string{}
	for _, entry := range schema {
		if value, ok := fields[entry.key]; ok {
			values[entry.key] = value
		}
	}
	return values
}

func firstError(values map[string]string, schema []field) ErrKey {
	for _, entry := range schema {
		value, ok := values[entry.key]
		if !ok {
			continue
		}
		if failure := entry.check(value); failure != "" {
			return failure
		}
	}
	return ""
}

func trimmed(values map[string]string) map[string]string {
	out := make(map[string]string, len(values))
	for key, value := range values {
		out[key] = strings.TrimSpace(value)
	}
	return out
}

type AccountPatch struct {
	Voice      *string
	Enabled    *bool
	MaxSeconds *int
}

func (p AccountPatch) Empty() bool {
	return p.Voice == nil && p.Enabled == nil && p.MaxSeconds == nil
}

func (p AccountPatch) Apply(base overlaysrpc.TtsSettings) overlaysrpc.TtsSettings {
	if p.Voice != nil {
		base.Voice = *p.Voice
	}
	if p.Enabled != nil {
		base.Enabled = *p.Enabled
	}
	if p.MaxSeconds != nil {
		base.MaxSeconds = *p.MaxSeconds
	}
	return base
}

func accountPatch(values map[string]string) AccountPatch {
	var patch AccountPatch
	if value, ok := values["voice"]; ok && voiceplan.ValidVoice(value) {
		patch.Voice = &value
	}
	if value, ok := values["enabled"]; ok {
		enabled := value == "true"
		patch.Enabled = &enabled
	}
	if value, ok := values["max_seconds"]; ok {
		seconds, _ := unsigned(value)
		patch.MaxSeconds = &seconds
	}
	return patch
}

type VoiceSave struct {
	Account     AccountPatch
	ExpectedRev *int
	Alerts      map[string]string
}

func revision(fields Fields) (*int, bool) {
	raw, ok := fields["expected_rev"]
	if !ok {
		return nil, true
	}
	parsed, valid := unsigned(raw)
	if !valid {
		return nil, false
	}
	return &parsed, true
}

func ParseVoice(fields Fields) (VoiceSave, ErrKey) {
	account := present(fields, accountFields)
	alerts := present(fields, alertSchema)
	expected, wellFormed := revision(fields)
	hasAlerts := len(alerts) > 0
	revisionFits := wellFormed && (expected != nil || !hasAlerts)
	empty := !hasAlerts && len(account) == 0
	if !revisionFits || empty {
		return VoiceSave{}, InvalidInput
	}
	if failure := firstOf(firstError(account, accountFields), firstError(alerts, alertSchema)); failure != "" {
		return VoiceSave{}, failure
	}
	return VoiceSave{Account: accountPatch(account), ExpectedRev: expected, Alerts: trimmed(alerts)}, ""
}

func firstOf(first, second ErrKey) ErrKey {
	if first != "" {
		return first
	}
	return second
}

type CommandSave struct {
	Enabled     *bool
	ExpectedRev int
	Partial     map[string]string
}

func ParseCommand(fields Fields) (CommandSave, ErrKey) {
	values := trimmed(present(fields, commandSchema))
	expected, wellFormed := revision(fields)
	hasRevision := wellFormed && expected != nil
	if len(values) == 0 || !hasRevision {
		return CommandSave{}, InvalidInput
	}
	if failure := firstError(values, commandSchema); failure != "" {
		return CommandSave{}, failure
	}
	save := CommandSave{ExpectedRev: *expected, Partial: values}
	if value, ok := values["enabled"]; ok {
		enabled := value == "true"
		save.Enabled = &enabled
	}
	delete(values, "enabled")
	return save, ""
}

func alertDefaults() map[string]string {
	defaults := map[string]string{
		"ttsLiveOnly": strconv.FormatBool(voiceplan.DefaultLiveOnly),
		"ttsMinBits":  strconv.Itoa(voiceplan.DefaultMinBits),
	}
	for _, kind := range alertKinds {
		prefix := string(kind) + "Tts"
		kindDefaults, _ := kind.Defaults()
		defaults[prefix] = strconv.FormatBool(kindDefaults.Enabled)
		defaults[prefix+"Style"] = kindDefaults.Style
		defaults[prefix+"Voice"] = ""
	}
	return defaults
}

func commandDefaults() map[string]string {
	return map[string]string{
		"cooldown":     "0",
		"userCooldown": strconv.Itoa(voiceplan.ChatDefaultUserCooldown),
		"maxChars":     strconv.Itoa(voiceplan.ChatDefaultMaxChars),
		"prefixName":   strconv.FormatBool(voiceplan.DefaultPrefixName),
		"voice":        "",
		"style":        voiceplan.DefaultSpeechStyle,
		"replyDenied":  "false",
	}
}

func withDefaults(stored, defaults map[string]string) map[string]string {
	config := make(map[string]string, len(defaults))
	for key, fallback := range defaults {
		if value, ok := stored[key]; ok {
			config[key] = value
			continue
		}
		config[key] = fallback
	}
	return config
}

func AlertConfig(stored map[string]string) map[string]string {
	return withDefaults(stored, alertDefaults())
}

func CommandConfig(stored map[string]string) map[string]string {
	return withDefaults(stored, commandDefaults())
}
