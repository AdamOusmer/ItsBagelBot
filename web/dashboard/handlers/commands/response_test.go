// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package commands

import (
	"encoding/json"
	"testing"

	"go.laravel.com/web"
)

func TestCommandResponsesOmitUnsetFields(t *testing.T) {
	for _, tc := range []struct {
		row   any
		field string
	}{
		{commandView{}, "created_at"},
		{bulkResult{}, "missing"},
	} {
		body := web.JSON(tc.row).Body
		var fields map[string]json.RawMessage
		if err := json.Unmarshal(body, &fields); err != nil {
			t.Fatal(err)
		}
		if _, present := fields[tc.field]; present {
			t.Errorf("unexpected %s in %s", tc.field, body)
		}
	}
}
