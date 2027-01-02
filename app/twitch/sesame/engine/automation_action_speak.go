// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package engine

import (
	"strconv"

	"ItsBagelBot/internal/domain/automation"
	"ItsBagelBot/internal/domain/voiceplan"
	"ItsBagelBot/internal/moderation"
	"ItsBagelBot/pkg/bus"
)

func (x *actionExec) speak(s step, p automation.SpeakAction) error {
	if !x.ports.speech.Premium(x.ctx, x.run.BroadcasterID) {
		return limited("premium_required")
	}
	text := voiceplan.TrimRunes(voiceplan.PlainText(x.expand(p.Text)), voiceplan.MaxSpeechRunes)
	if !voiceplan.HasSpokenContent(text) {
		return skipped("speech_blocked")
	}
	req := x.speechRequest(s, p)
	text, ok, err := x.ports.speech.Screen(x.ctx, req.Subject(), moderation.SpeechInput{Message: text})
	if err != nil {
		return err
	}
	if !ok || !voiceplan.HasSpokenContent(text) {
		return skipped("speech_blocked")
	}
	allowed, err := x.ports.speech.Allowed(x.ctx, x.run.BroadcasterID)
	if err != nil {
		return err
	}
	if !allowed {
		return limited("voice_unavailable")
	}
	req.Text = voiceplan.StripControls(text)
	return x.ports.speech.Publish(x.ctx, req)
}

func (x *actionExec) speechRequest(s step, p automation.SpeakAction) SpeechRequest {
	req := SpeechRequest{
		Kind: voiceplan.SpeechRecipe, BroadcasterID: x.run.BroadcasterID, Source: voiceplan.SourceChannel,
		Identity: x.run.eventKey() + ":" + s.EffectKey + x.iter, TraceID: bus.OriginTraceID(x.ctx),
		Style: voiceplan.Style(p.Style), Voice: p.Voice,
	}
	if id := x.run.Viewer.ID; id != 0 && id != x.run.BroadcasterID {
		req.ViewerID, req.Source = strconv.FormatUint(id, 10), voiceplan.SourceViewer
	}
	return req
}
