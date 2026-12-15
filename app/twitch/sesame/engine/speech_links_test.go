// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package engine

import (
	"context"

	"testing"

	"ItsBagelBot/internal/moderation"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestScreenStripsLinks(t *testing.T) {
	tests := []struct {
		name, in, want string
	}{
		{"plain text is untouched", "gg well played", "gg well played"},
		{"url is removed", "see https://example.com/a now", "see now"},
		{"bare host is removed", "visit example.com today", "visit today"},
		{"clip link is removed", "watch https://clips.twitch.tv/AbCd-1 lol", "watch lol"},
		{"link only leaves nothing", "https://example.com", ""},
		{"ellipsis stays", "wait... what", "wait... what"},
		{"numbers stay", "scored 3.5 points", "scored 3.5 points"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, allowed, err := (SpeechQueue{}).Screen(context.Background(), SpeechSubject{}, moderation.SpeechInput{Message: tt.in})
			require.NoError(t, err)
			require.True(t, allowed)
			assert.Equal(t, tt.want, got)
		})
	}
}
