// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package engine

import (
	"testing"

	"ItsBagelBot/app/twitch/sesame/module"
	"ItsBagelBot/internal/domain/event/lane"

	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func TestEnvelopeResetClearsRecycledBadgeStorage(t *testing.T) {
	storage := []lane.Badge{{SetID: "subscriber", ID: "10"}, {SetID: "moderator", Info: "1"}}
	env := lane.Envelope{Text: "old message", Badges: storage[:1]}
	resetEnvelope(&env)
	require.Equal(t, lane.Envelope{Badges: []lane.Badge{}}, env)
	require.Equal(t, []lane.Badge{{}, {}}, storage)
}

func TestContextResetReleasesHandlerState(t *testing.T) {
	c := module.Context{
		Env: lane.Envelope{Text: "old message"}, Log: zap.NewNop(),
		Regress: module.RegressPremium, EffectContext: t.Context(), CommandState: "old command",
	}
	c.Reset()
	require.Equal(t, module.Context{}, c)
}
