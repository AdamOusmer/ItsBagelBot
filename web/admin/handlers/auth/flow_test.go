// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package auth

import (
	"fmt"
	"testing"

	"ItsBagelBot/web/dashboard/platform/oauth"
)

func TestExchangeFailureMapsClaimsToState(t *testing.T) {
	protocol, claims := reject(failOAuth), reject(failState)
	cases := []struct {
		err  error
		want any
	}{
		{oauth.ErrProtocol, protocol},
		{fmt.Errorf("wrapped: %w", oauth.ErrClaims), claims},
	}
	for _, c := range cases {
		if got := exchangeFailure(c.err, protocol, claims); got != c.want {
			t.Errorf("%v: got %p, want %p", c.err, got, c.want)
		}
	}
}
