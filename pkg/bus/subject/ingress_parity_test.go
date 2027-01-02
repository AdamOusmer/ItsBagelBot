// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package subject_test

import (
	"os"
	"testing"

	"ItsBagelBot/pkg/bus/subject"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestIngressPublishesTheSubjectsGoConsumes(t *testing.T) {
	source, err := os.ReadFile("../../../app/twitch/ingress/lib/ingress/subjects.ex")
	require.NoError(t, err)

	for _, name := range []string{
		subject.AuthzGranted,
		subject.AuthzRevoked,
		subject.AuthzSubRevoked,
		subject.AuthzUserUpdate,
		subject.AuthzBotModeration,
	} {
		assert.Contains(t, string(source), `"`+name+`"`)
	}
}
