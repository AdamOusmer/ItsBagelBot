// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package automations_test

import (
	"encoding/json"
	"testing"
)

func TestAutomationWritesReturnTheStoredRevision(t *testing.T) {
	tests := []struct {
		name, path, subject string
		form                map[string]string
	}{
		{"toggle", "/automations?/setEnabled", "set_enabled", map[string]string{"id": "qa", "revision": "8"}},
		{"save", "/automations/qa?/save", "upsert", map[string]string{
			"id": "qa", "name": "QA recipe", "revision": "8",
			"definition": `{"version":1,"trigger":{"type":"manual"},"actions":[]}`,
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g := premiumRig(t)
			g.Answer(t, g.Svc.Config.Subjects.Modules+".automation."+tt.subject,
				`{"automation":{"id":"qa","name":"QA recipe","revision":9,"enabled":false}}`)
			res := g.Client.PostJSON(tt.path, tt.form).AssertOK()
			var reply struct {
				OK       bool  `json:"ok"`
				Revision int64 `json:"revision"`
			}
			if err := json.Unmarshal([]byte(res.Body), &reply); err != nil {
				t.Fatal(err)
			}
			if !reply.OK || reply.Revision != 9 {
				t.Fatalf("got %s, want success with revision 9", res.Body)
			}
		})
	}
}

func TestAutomationActionsStayOnTheirOwnRoutes(t *testing.T) {
	g := premiumRig(t)
	for _, path := range []string{"/automations?/save", "/automations/qa?/setEnabled", "/automations/qa?/remove"} {
		g.Client.PostJSON(path, map[string]string{}).AssertNotFound()
	}
}
