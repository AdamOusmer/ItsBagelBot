// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package account_test

import (
	"testing"

	"ItsBagelBot/internal/domain/account"

	"github.com/stretchr/testify/assert"
)

func TestStatus(t *testing.T) {
	for _, tc := range []struct {
		raw            string
		known, premium bool
	}{
		{raw: "free", known: true},
		{raw: "paid", known: true, premium: true},
		{raw: "vip", known: true, premium: true},
		{raw: "premium"},
		{raw: "VIP"},
		{raw: ""},
	} {
		status, ok := account.ParseStatus(tc.raw)
		assert.Equal(t, tc.known, ok, tc.raw)
		assert.Equal(t, tc.premium, status.Premium(), tc.raw)
	}
}
