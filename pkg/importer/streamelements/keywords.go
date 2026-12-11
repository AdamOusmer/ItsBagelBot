// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package streamelements

import (
	"strings"

	"ItsBagelBot/pkg/importer"
)

type retitle struct {
	truncated   string
	lineDropped string
}

var (
	triggerRetitle = retitle{truncated: codeTriggerResponseTruncated, lineDropped: codeTriggerResponseLineDrop}
	timerRetitle   = retitle{truncated: codeTimerMessageTruncated, lineDropped: codeTimerLineDropped}
)

func (r retitle) apply(diags []importer.Diagnostic) {
	for i := range diags {
		switch diags[i].Code {
		case importer.CodeResponseTruncated:
			diags[i].Code = r.truncated
		case importer.CodeResponseLineDropped:
			diags[i].Code = r.lineDropped
		}
	}
}

func (s *parseState) keywordsToTriggers(d *commandDraft) {
	if disabledUpstream(d.c) {
		return
	}
	for _, kw := range d.c.keywords {
		s.appendKeywordTrigger(kw, d)
	}
}

func (s *parseState) appendKeywordTrigger(kw string, d *commandDraft) {
	phrase := importer.TrimJS(kw)
	if phrase == "" {
		return
	}
	idx := len(s.manifest.Triggers)
	text, warns := translateVariables(d.c.reply, nil)
	for _, tok := range warns {
		s.warn(idx, finding{codeTriggerVariableUnmapped,
			"keyword " + importer.Quote(phrase) + " response uses " + tok + ", " + unmappedClause(tok)})
	}

	lines, respDiags := importer.CanonicalizeResponse(text, idx)
	triggerRetitle.apply(respDiags)
	s.diags = append(s.diags, respDiags...)

	response := strings.Join(lines, " ")
	if response == "" {
		s.warn(-1, finding{codeTriggerInvalidSkipped,
			"keyword " + importer.Quote(kw) + " on command " + importer.Quote(d.name) + " has no usable phrase/response pair; skipped"})
		return
	}
	s.manifest.Triggers = append(s.manifest.Triggers, importer.ManifestTrigger{Phrase: phrase, Response: response})
}
