// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package twitch

import (
	"errors"
	"fmt"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestClassify(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want Outcome
	}{
		{"transport failure", errors.New("dial tcp: i/o timeout"), Retryable},
		{"server error", &StatusError{Status: http.StatusBadGateway}, Retryable},
		{"token endpoint outage", &TokenError{Status: http.StatusInternalServerError}, Retryable},
		{"rate limited", &StatusError{Status: http.StatusTooManyRequests}, RateLimited},
		{"unauthorized", &StatusError{Status: http.StatusUnauthorized}, Unauthorized},
		{"missing scope", ErrMissingScope, DeadCredential},
		{"no user token", ErrNoUserToken, DeadCredential},
		{"revoked refresh token", fmt.Errorf("twitch token: %w", &TokenError{Status: http.StatusBadRequest}), DeadCredential},
		{"forbidden", &StatusError{Status: http.StatusForbidden}, Rejected},
		{"bad request", fmt.Errorf("create: %w", &StatusError{Status: http.StatusBadRequest}), Rejected},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, Classify(tt.err))
		})
	}
}
