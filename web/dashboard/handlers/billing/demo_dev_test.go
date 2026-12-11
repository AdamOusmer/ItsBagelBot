//go:build dev

// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package billing_test

import "testing"

func TestDemoCheckoutCompletesAPurchase(t *testing.T) {
	g := newRig(t, nil)
	g.client.Get("/billing/demo-checkout?kind=gift&plan=monthly&recipient=friend").AssertOK().
		AssertInertia("BillingDemoCheckout").AssertProp("kind", "gift").AssertProp("recipient", "friend").AssertProp("plan", "monthly")
	g.client.PostJSON("/billing/demo-checkout?/pay", map[string]string{"plan": "monthly", "kind": "premium"}).
		AssertRedirect("/billing?checkout=complete")
	g.client.Get("/billing").AssertOK().AssertProp("account.status", "paid").AssertProp("account.subscriptionRef", "tbx-r-demo")
}
