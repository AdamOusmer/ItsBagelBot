// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package rpc

import (
	"testing"

	modulesrpc "ItsBagelBot/internal/domain/rpc/modules"

	"github.com/stretchr/testify/assert"
)

func TestQuoteRemoveVerbMatchesTheNamedQuote(t *testing.T) {
	h := newStateHarness(t)
	for _, step := range []struct {
		name  string
		verb  string
		req   modulesrpc.QuoteRequest
		found bool
	}{
		{"a quote is saved", "add", modulesrpc.QuoteRequest{Text: "teh bagels"}, true},
		{"a number alone removes it", "remove", modulesrpc.QuoteRequest{Number: 1}, true},
		{"the next quote takes the number", "add", modulesrpc.QuoteRequest{Text: "the bagels"}, true},
		{"the old text removes nothing", "remove", modulesrpc.QuoteRequest{Number: 1, Text: "teh bagels"}, false},
		{"its own text removes it", "remove", modulesrpc.QuoteRequest{Number: 1, Text: "the bagels"}, true},
	} {
		step.req.UserID = "2"
		var reply modulesrpc.QuoteReply
		h.call(t, "quote."+step.verb, step.req, &reply)
		assert.Empty(t, reply.Error, step.name)
		assert.Equal(t, step.found, reply.Found, step.name)
	}
}
