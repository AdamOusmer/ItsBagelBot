// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package trial_test

import (
	"os"
	"testing"

	"ItsBagelBot/internal/domain/trial"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestIngressDeclaresTheSameKeysAndStates(t *testing.T) {
	source, err := os.ReadFile("../../../app/twitch/ingress/lib/ingress/trials.ex")
	require.NoError(t, err)

	declarations := []string{
		`@members "` + trial.DesiredKey + `"`,
		`@history "` + trial.HistoryKey + `"`,
		`@channel_prefix "` + trial.BroadcasterID("").ChannelKey() + `"`,
	}
	for _, state := range []trial.State{
		trial.StatePending, trial.StateReceiving, trial.StateFailed,
		trial.StateStopping, trial.StateDisabled, trial.StatePromoted,
	} {
		declarations = append(declarations, string(state)+`: "`+string(state)+`"`)
	}
	for _, declaration := range declarations {
		assert.Contains(t, string(source), declaration)
	}
}
