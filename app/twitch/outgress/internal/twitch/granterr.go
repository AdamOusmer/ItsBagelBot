// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package twitch

import (
	"errors"
	"fmt"
	"net/http"
)

var ErrNoRefreshToken = errors.New("no refresh token available")

type TokenError struct {
	Status int
	Body   string
}

func (e *TokenError) Error() string {
	return fmt.Sprintf("token request failed: %d %s", e.Status, e.Body)
}

func (e *TokenError) PermanentAuth() bool {
	switch e.Status {
	case http.StatusBadRequest, http.StatusUnauthorized, http.StatusForbidden:
		return true
	default:
		return false
	}
}

type Outcome uint8

const (
	Retryable Outcome = iota
	RateLimited
	Unauthorized
	DeadCredential
	Rejected
)

func Classify(err error) Outcome {
	if errors.Is(err, ErrMissingScope) || GrantDead(err) {
		return DeadCredential
	}
	var se *StatusError
	if !errors.As(err, &se) {
		return Retryable
	}
	return classifyStatus(se.Status)
}

func classifyStatus(status int) Outcome {
	switch {
	case status == http.StatusTooManyRequests:
		return RateLimited
	case status == http.StatusUnauthorized:
		return Unauthorized
	case status >= http.StatusBadRequest && status < http.StatusInternalServerError:
		return Rejected
	default:
		return Retryable
	}
}

func GrantDead(err error) bool {
	if errors.Is(err, ErrNoUserToken) || errors.Is(err, ErrNoRefreshToken) {
		return true
	}

	var te *TokenError
	if errors.As(err, &te) {
		return te.PermanentAuth()
	}
	return false
}
