// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package automation

import (
	"maps"
	"slices"
	"strings"
	"testing"

	domain "ItsBagelBot/internal/domain/automation"
)

func TestFlowShareReviewedListsCoverEveryRegisteredType(t *testing.T) {
	triggers, conditions, actions := domain.RegisteredTypes()
	groups := []struct {
		name       string
		registered []string
		rewritten  []string
		reviewed   []string
	}{
		{"trigger", triggers, fsShareRewrittenTrigger, fsShareReviewedTrigger},
		{"condition", conditions, fsShareRewrittenCondition, fsShareReviewedCondition},
		{"action", actions, fsShareRewrittenAction, fsShareReviewedAction},
	}
	for _, g := range groups {
		t.Run(g.name, func(t *testing.T) {
			known := fsSet(append(slices.Clone(g.rewritten), g.reviewed...)...)
			if got := slices.Sorted(maps.Keys(known)); !slices.Equal(got, g.registered) {
				t.Fatalf("shareable %v, registered %v", got, g.registered)
			}
			if both := slices.DeleteFunc(slices.Clone(g.rewritten), func(typ string) bool { return !slices.Contains(g.reviewed, typ) }); len(both) != 0 {
				t.Fatalf("listed as rewritten and reviewed: %v", both)
			}
		})
	}
}

func TestFlowShareScrubSecretsKnownLeaks(t *testing.T) {
	gh := "ghp_0123456789abcdefABCDEF0123456789abcd"
	cases := []struct {
		name   string
		secret string
		kind   ScrubKind
	}{
		{"GitHub", gh, ScrubKnownToken},
		{"OpenAI", "sk-proj-a1B2c3D4e5F6g7H8i9J0k1L2", ScrubKnownToken},
		{"Slack", "xoxb-1234567890-abcdefghijkl", ScrubKnownToken},
		{"AWS", "AKIAIOSFODNN7EXAMPLE", ScrubKnownToken},
		{"Twitch", "oauth:q6batx0epp608isickayubi39itsck", ScrubKnownToken},
		{"Bearer", "Bearer " + gh[4:], ScrubKnownToken},
		{"JWT", "eyJhbGciOiJIUzI1NiJ9.eyJzdWIiOiIxMjM0NTY3ODkwIn0.dozjgNryP4J3jVmNHl0w5N_XgL0n3I9PlFUP0THsR8U", ScrubJWT},
		{"random run", "q6batx0epp608isickayubi39itsckt", ScrubHighEntropy},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			out := ScrubSecrets("my key is " + tc.secret + " ok")
			if strings.Contains(out.Text, tc.secret) {
				t.Fatalf("secret survived: %q", out.Text)
			}
			if out.Text != "my key is  ok" {
				t.Fatalf("unexpected text: %q", out.Text)
			}
			if len(out.Kinds) != 1 || out.Kinds[0] != tc.kind {
				t.Fatalf("kinds=%v want [%v]", out.Kinds, tc.kind)
			}
		})
	}
}

func TestFlowShareScrubSecretsURLs(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  string
	}{
		{"userinfo", "see https://me:hunter2@example.org/a ok", "see https://example.org/a ok"},
		{"token param", "https://example.org/a?token=hunter2&page=2", "https://example.org/a?token=&page=2"},
		{"api key param", "https://example.org/a?page=2&api_key=hunter2", "https://example.org/a?page=2&api_key="},
		{"fragment token", "https://example.org/cb#access_token=hunter2", "https://example.org/cb#access_token="},
		{"stream url", "rtmp://me:hunter2@live.example.org/app", "rtmp://live.example.org/app"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			out := ScrubSecrets(tc.input)
			if out.Text != tc.want {
				t.Fatalf("got %q want %q", out.Text, tc.want)
			}
			if len(out.Kinds) == 0 || out.Kinds[0] != ScrubURLCredentials {
				t.Fatalf("kinds=%v want url_credentials first", out.Kinds)
			}
		})
	}
}

func TestFlowShareScrubSecretsHarmless(t *testing.T) {
	lines := []string{
		"gg wp everyone, thanks for the raid!",
		"hahahahahahahahahahahahahahahahahahahahahaha",
		"LULLULLULLULLULLULLULLULLULLULLULLUL",
		"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
		"The Bearer responsibilities are many",
		"oauth: please log in again",
		"sk-learn and task-management are fine",
		"https://www.youtube.com/watch?v=dQw4w9WgXcQ&t=30s",
		"https://example.org/my-very-long-article-title-about-streaming-setups-in-2026",
		"https://example.org/a?page=2&sort=new&monkey=banana",
		"https://example.org/a?token={token}&user={user}",
		"https://{user}@example.org/a",
		"Your token is {token}, {user}. Bearer {token}",
		"order 550e8400-e29b-41d4-a716-446655440000 shipped",
		"ThisIsMyVeryLongStreamTitleForTheYear2026Edition",
		"pneumonoultramicroscopicsilicovolcanoconiosis",
		"{choice:one|two|three} {random.1-100} {var:my_long_variable_name_here}",
		"1234567890123456789012345678901234567890",
	}
	for _, line := range lines {
		t.Run(line, func(t *testing.T) {
			out := ScrubSecrets(line)
			if out.Text != line {
				t.Fatalf("got %q want %q", out.Text, line)
			}
			if len(out.Kinds) != 0 {
				t.Fatalf("kinds=%v want none", out.Kinds)
			}
		})
	}
}

func TestFlowShareScrubSecretsPlaceholderSurvives(t *testing.T) {
	out := ScrubSecrets(setupURL)
	if len(out.Kinds) != 0 {
		t.Fatalf("kinds=%v want none", out.Kinds)
	}
	if out.Text != setupURL {
		t.Fatalf("got %q want %q", out.Text, setupURL)
	}
}
