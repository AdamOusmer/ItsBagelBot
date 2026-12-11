// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package resend_test

import (
	"slices"
	"testing"

	"ItsBagelBot/web/dashboard/handlers/public/resend"
)

func TestPlanFor(t *testing.T) {
	const to = `"to":["viewer@example.test"]`
	tests := []struct {
		name         string
		body         string
		suppressions []string
		delivery     string
	}{
		{"complaint", `{"type":"email.complained","data":{"email_id":"re_1",` + to + `}}`, []string{"complaint"}, ""},
		{"tagged complaint", `{"type":"email.complained","data":{"email_id":"re_1",` + to + `,"tags":{"category":"marketing"}}}`, []string{"complaint"}, "complained"},
		{"tagged permanent bounce with display name", `{"type":"email.bounced","data":{"email_id":"re_1","to":["Viewer <viewer@example.test>"],"tags":[{"name":"category","value":"marketing"}],"bounce":{"type":"Permanent"}}}`, []string{"hard_bounce"}, "bounced"},
		{"untagged transient bounce", `{"type":"email.bounced","data":{"email_id":"re_1",` + to + `,"bounce":{"type":"Transient"}}}`, nil, ""},
		{"tagged transient bounce", `{"type":"email.bounced","data":{"email_id":"re_1",` + to + `,"tags":{"category":"marketing"},"bounce":{"type":"Transient"}}}`, nil, "bounced"},
		{"suppression notice", `{"type":"email.suppressed","data":{"email_id":"re_1",` + to + `}}`, []string{"hard_bounce"}, ""},
		{"tagged delivery", `{"type":"email.delivered","data":{"email_id":"re_1",` + to + `,"tags":{"category":"marketing"}}}`, nil, "delivered"},
		{"untagged delivery", `{"type":"email.delivered","data":{"email_id":"re_1",` + to + `}}`, nil, ""},
		{"unrelated event", `{"type":"email.opened","data":{"email_id":"re_1",` + to + `,"tags":{"category":"marketing"}}}`, nil, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			event, ok := resend.Parse(tt.body)
			if !ok {
				t.Fatal("did not parse")
			}
			plan := resend.PlanFor(event)
			reasons, emails := suppressionFields(plan)
			if !slices.Equal(reasons, tt.suppressions) {
				t.Fatalf("suppression reasons %v, want %v", reasons, tt.suppressions)
			}
			if want := slices.Repeat([]string{"viewer@example.test"}, len(tt.suppressions)); !slices.Equal(emails, want) {
				t.Fatalf("suppression emails %v, want %v", emails, want)
			}
			if got := deliveryOf(plan); got != tt.delivery {
				t.Fatalf("delivery %q, want %q", got, tt.delivery)
			}
		})
	}
}

func suppressionFields(plan resend.Plan) (reasons, emails []string) {
	for _, suppression := range plan.Suppressions {
		reasons = append(reasons, string(suppression.Reason))
		emails = append(emails, suppression.Email)
	}
	return reasons, emails
}

func deliveryOf(plan resend.Plan) string {
	if plan.Delivery == nil {
		return ""
	}
	return string(plan.Delivery.Event)
}

func TestParseRejects(t *testing.T) {
	for _, body := range []string{"{", `{"data":{}}`, `{"type":3}`} {
		if _, ok := resend.Parse(body); ok {
			t.Errorf("parsed %q", body)
		}
	}
}
