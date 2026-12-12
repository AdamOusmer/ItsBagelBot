// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package importer

import (
	"fmt"
	"strings"

	"ItsBagelBot/pkg/tmpl"
)

const (
	CodeManifestEmpty          = "manifest_empty"
	CodeUnsupportedSource      = "unsupported_source"
	CodeFileRequired           = "file_required"
	CodeFileDecodeFailed       = "file_decode_failed"
	CodeFileTooLarge           = "file_too_large"
	CodeFetchFailed            = "fetch_failed"
	CodeParseFailed            = "parse_failed"
	CodeCollisionLookupFailed  = "collision_lookup_failed"
	CodeNameInvalid            = "command_name_invalid"
	CodeAliasInvalid           = "command_alias_invalid"
	CodeResponseInvalid        = "command_response_invalid"
	CodeResponseTruncated      = "command_response_truncated"
	CodeResponseLineDropped    = "command_response_line_dropped"
	CodePermissionUnmapped     = "command_permission_unmapped"
	CodeCooldownClamped        = "command_cooldown_clamped"
	CodeVariableUnmapped       = "command_variable_unmapped"
	CodeIntervalClamped        = "timer_interval_clamped"
	CodeTimerGateInvalid       = "timer_gate_invalid"
	CodeTimerGateClamped       = "timer_gate_clamped"
	CodeTimerMessageEmpty      = "timer_message_empty"
	CodeTriggerInvalid         = "trigger_invalid"
	CodeQuoteTextInvalid       = "quote_text_invalid"
	CodeQuoteDateInvalid       = "quote_date_invalid"
	CodeAutomodTermsTooMany    = "automod_terms_too_many"
	CodeAutomodPremiumExcluded = "automod_premium_excluded"
	CodeModuleReadFailed       = "module_read_failed"
	CodeWriteFailed            = "write_failed"
	CodeCommandTooMany         = "command_too_many"
	CodeTimerTooMany           = "timer_too_many"
	CodeTriggerTooMany         = "trigger_too_many"
	CodeQuoteTooMany           = "quote_too_many"
	MaxResponseLineBytes       = 500
	MaxResponseLines           = 5
	MaxCooldownSeconds         = 86400
	MinTimerIntervalSeconds    = 30
	MaxAutomodTerms            = 200
	maxQuoteTextLen            = 450
	maxCommandNameLen          = 64
	maxCommandAliases          = 25
	responseLineDroppedMessage = "%d response line(s) dropped past the %d-line limit"
)

func MappedSpans(text string) []tmpl.Token {
	var out []tmpl.Token
	for _, t := range tmpl.Lex(text) {
		if t.Kind == tmpl.KindVar {
			out = append(out, t)
		}
	}
	return out
}

func NormalizeName(name string) string {
	return LowerJS(TrimJS(strings.TrimPrefix(TrimJS(name), "!")))
}

func ClampCooldown(seconds float64) float64 {
	if seconds <= 0 {
		return 0
	}
	return min(seconds, MaxCooldownSeconds)
}

func truncateBytes(s string, limit int) string {
	if len(s) <= limit {
		return s
	}
	cut := limit
	for cut > 0 && s[cut]&0xc0 == 0x80 {
		cut--
	}
	return s[:cut]
}

var lineBreaks = strings.NewReplacer("\r\n", "\n", "\r", "\n")

func CanonicalizeResponse(raw string, itemIndex int) ([]string, []Diagnostic) {
	diags := []Diagnostic{}
	lines := []string{}
	for _, piece := range strings.Split(lineBreaks.Replace(raw), "\n") {
		if line, ok := chatLine(piece, itemIndex, &diags); ok {
			lines = append(lines, line)
		}
	}
	if len(lines) > MaxResponseLines {
		extra := len(lines) - MaxResponseLines
		diags = append(diags, WarnDiag(itemIndex, CodeResponseLineDropped, fmt.Sprintf(responseLineDroppedMessage, extra, MaxResponseLines)))
		lines = lines[:MaxResponseLines]
	}
	return lines, diags
}

func chatLine(piece string, itemIndex int, diags *[]Diagnostic) (string, bool) {
	line := TrimJS(piece)
	if line == "" {
		return "", false
	}
	if len(line) > MaxResponseLineBytes {
		cut := truncateBytes(line, MaxResponseLineBytes)
		message := fmt.Sprintf("response line cut from %d to %d bytes (Twitch per-message limit)", len(line), len(cut))
		*diags = append(*diags, WarnDiag(itemIndex, CodeResponseTruncated, message))
		line = cut
	}
	return line, true
}

func StatsOf(m *Manifest) Stats {
	if m == nil {
		return Stats{}
	}
	return Stats{
		Commands: len(m.Commands),
		Timers:   len(m.Timers),
		Triggers: len(m.Triggers),
		Quotes:   len(m.Quotes),
	}
}

func IsEmptyStats(s Stats) bool {
	return s == Stats{}
}
