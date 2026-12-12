// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package commands

import (
	"encoding/json/v2"
	"testing"

	contract "ItsBagelBot/internal/domain/rpc/projection"
)

func TestCommandsEncodeAsInertiaProps(t *testing.T) {
	rows := mergeCommands([]contract.CommandView{{Name: "customtest", Uses: 9007199254740993}}, nil)
	body, err := json.Marshal(rows)
	if err != nil {
		t.Fatal(err)
	}
	var listed []struct {
		Name    string `json:"name"`
		Uses    string `json:"uses"`
		Builtin bool   `json:"builtin"`
	}
	if err := json.Unmarshal(body, &listed); err != nil {
		t.Fatal(err)
	}
	if len(listed) < 2 || !listed[0].Builtin {
		t.Fatal("missing built-in commands")
	}
	last := listed[len(listed)-1]
	if last.Name != "customtest" || last.Uses != "9007199254740993" {
		t.Fatalf("custom command = %+v", last)
	}
}
