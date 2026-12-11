// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package codec_test

import (
	"testing"

	"ItsBagelBot/pkg/codec"
)

type keyed struct {
	Name string `json:"name"`
}

func TestUnmarshalCaseSensitiveIgnoresMisCasedKeys(t *testing.T) {
	cases := []struct {
		name  string
		body  string
		sense bool
		want  string
	}{
		{"exact key, sensitive", `{"name":"a"}`, true, "a"},
		{"upper key, sensitive", `{"NAME":"a"}`, true, ""},
		{"title key, sensitive", `{"Name":"a"}`, true, ""},
		{"upper key, folding", `{"NAME":"a"}`, false, "a"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var got keyed
			decode := codec.Unmarshal
			if c.sense {
				decode = codec.UnmarshalCaseSensitive
			}
			if err := decode([]byte(c.body), &got); err != nil {
				t.Fatalf("decode: %v", err)
			}
			if got.Name != c.want {
				t.Errorf("name = %q, want %q", got.Name, c.want)
			}
		})
	}
}
