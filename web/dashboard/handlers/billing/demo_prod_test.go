//go:build !dev

// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package billing_test

import "testing"

func TestProductionHasNoDemoCheckout(t *testing.T) {
	g := newRig(t, nil)
	g.stub(t, "free", false, "")
	g.client.Get("/billing/demo-checkout?plan=monthly").AssertRedirect("/not-found")
	g.client.PostJSON("/billing/demo-checkout?/pay", map[string]string{"plan": "monthly"}).AssertNotFound()
}
