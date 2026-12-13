// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package repository_test

import (
	"testing"

	"ItsBagelBot/internal/domain/event/data"

	"github.com/stretchr/testify/require"
)

func TestPromoteTrial(t *testing.T) {
	for _, tc := range []struct {
		name              string
		decoded, answered int64
		retired           bool
	}{
		{"both", 120, 7, false}, {"missing answered", 4, 0, false}, {"empty", 0, 0, false}, {"retired", 5, 0, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo, client := newLoyaltyRepo(t)
			ctx := t.Context()
			if tc.retired {
				require.NoError(t, repo.DeleteAccount(ctx, 42, 100))
			}
			for name, value := range map[string]int64{data.CounterTrialDecoded: tc.decoded, data.CounterTrialAnswered: tc.answered, data.CounterMessagesProcessed: 5} {
				if value != 0 {
					require.NoError(t, client.Counter.Create().SetUserID(42).SetName(name).SetValue(value).Exec(ctx))
				}
			}
			for _, want := range []bool{!tc.retired, false} {
				promoted, err := repo.PromoteTrial(ctx, 42)
				require.NoError(t, err)
				require.Equal(t, want, promoted)
			}
			got := map[string]int64{}
			for _, row := range client.Counter.Query().AllX(ctx) {
				got[row.Name] = row.Value
			}
			if tc.retired {
				require.NotContains(t, got, data.CounterTrialPromoted)
				return
			}
			require.Equal(t, [4]int64{1, tc.decoded, 5 + tc.decoded, tc.answered}, [4]int64{got[data.CounterTrialPromoted], got[data.CounterEventsProcessed], got[data.CounterMessagesProcessed], got[data.CounterCommandsAnswered]})
		})
	}
}
