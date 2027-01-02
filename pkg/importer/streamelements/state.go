// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package streamelements

import "ItsBagelBot/pkg/importer"

const (
	codeCommandRegexSkipped       = "command_regex_skipped"
	codeCommandDisabledImported   = "command_disabled_imported"
	codeCommandUnparseable        = "command_unparseable_skipped"
	codeCommandAliasDropped       = "command_alias_dropped"
	codeCommandCostUnsupported    = "command_cost_unsupported"
	codeCommandTypeWhisper        = "command_type_whisper"
	codeCommandTypeReply          = "command_type_reply"
	codeCommandTypeUnknown        = "command_type_unknown"
	codeCommandOfflineOnlyWidened = "command_offline_only_widened"
	codeTimerDisabledSkipped      = "timer_disabled_skipped"
	codeTimerUnparseable          = "timer_unparseable_skipped"
	codeTimerOfflineOnlyWidened   = "timer_offline_only_widened"
	codeTimerOfflineIntervalDrop  = "timer_offline_interval_dropped"
	codeTimerMessageTruncated     = "timer_message_truncated"
	codeTimerLineDropped          = "timer_message_line_dropped"
	codeTriggerInvalidSkipped     = "trigger_invalid_skipped"
	codeTriggerAccessSkipped      = "trigger_access_skipped"
	codeTriggerResponseTruncated  = "trigger_response_truncated"
	codeTriggerResponseLineDrop   = "trigger_response_line_dropped"
	codeTriggerVariableUnmapped   = "trigger_variable_unmapped"
	codeTimerVariableUnmapped     = "timer_variable_unmapped"
)

type finding struct {
	code string
	text string
}

type parseState struct {
	manifest  importer.Manifest
	diags     []importer.Diagnostic
	fetchDefs *importer.FetchDefs
}

func newParseState() *parseState {
	return &parseState{fetchDefs: importer.NewFetchDefs()}
}

func (s *parseState) warn(itemIndex int, f finding) {
	s.diags = append(s.diags, importer.WarnDiag(itemIndex, f.code, f.text))
}

func (s *parseState) fail(itemIndex int, f finding) {
	s.diags = append(s.diags, importer.ErrDiag(itemIndex, f.code, f.text))
}

type noteSink struct {
	idx   int
	state *parseState
	notes []string
	fetch *fetchSlots
}

func (n *noteSink) add(f finding) {
	n.state.warn(n.idx, f)
	n.notes = append(n.notes, f.text)
}
