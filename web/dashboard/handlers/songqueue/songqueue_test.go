// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package songqueue_test

import (
	"testing"
	"time"

	gossiprpc "ItsBagelBot/internal/domain/rpc/gossip"
	"ItsBagelBot/pkg/codec"
	songs "ItsBagelBot/pkg/songqueue"
	pkgvalkey "ItsBagelBot/pkg/valkey"
	"github.com/stretchr/testify/require"

	"ItsBagelBot/web/console/platform/forms"
	"ItsBagelBot/web/console/platform/session"
	"ItsBagelBot/web/dashboard/handlers/songqueue"
	"ItsBagelBot/web/dashboard/tests"
)

const paidState = `{"status":"paid","active":true}`

func songRig(t *testing.T) *tests.Rig {
	t.Helper()
	g := tests.NewRig(t, nil)
	g.AnswerState(t, paidState)
	return g
}

func delegateWithoutSongs(t *testing.T) *tests.Rig {
	t.Helper()
	g := tests.NewDelegateRig(t, func(s *session.Session) { s.Sections = []string{"commands"} })
	g.AnswerState(t, paidState)
	return g
}

func TestSongqueueGateSendsDelegatesWithoutTheSectionHome(t *testing.T) {
	g := delegateWithoutSongs(t)
	g.Client.Get("/songqueue").AssertRedirect("/commands")
	g.Client.PostJSON("/songqueue?/toggle", map[string]string{}).AssertRedirect("/commands")
	g.Client.GetJSON("/songqueue/queue").AssertRedirect("/commands")
}

func TestSongqueuePageDegradesWhenTheModuleReadFails(t *testing.T) {
	g := songRig(t)
	g.Client.Get("/songqueue").AssertOK().AssertInertia("Songqueue").
		AssertProp("degraded", true).AssertProp("connected", false).AssertProp("redirectUri", "")
}

func TestSongqueueQueueRequiresASession(t *testing.T) {
	tests.New(t).WithoutRedirects().GetJSON("/songqueue/queue").AssertUnauthorized().AssertExactJSON(map[string]any{"queue": nil})
}

func TestSongqueueQueueIsNotCached(t *testing.T) {
	g := songRig(t)
	g.Client.GetJSON("/songqueue/queue").AssertOK().AssertHeader("Cache-Control", "no-store").AssertJSONPath("queue.up", []any{})
}

func TestSongqueueActionResults(t *testing.T) {
	cases := []struct {
		name, action string
		form         map[string]string
		status       int
		want         map[string]any
	}{
		{"empty selection", "unqueue", map[string]string{"requests": "[]"}, 400, map[string]any{"ok": false, "code": "invalid_selection"}},
		{"malformed credentials", "saveApp", map[string]string{"client_id": "short", "client_secret": "x"}, 400,
			map[string]any{"ok": false, "field": "client_id", "error": "Client ID must be 16 to 128 characters. Copy the full value."}},
		{"backend failure", "skip", map[string]string{}, 502, map[string]any{"ok": false, "error": "Could not update. Try again in a moment."}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			g := songRig(t)
			g.Client.PostJSON("/songqueue?/"+c.action, c.form).AssertStatus(c.status).
				AssertHeader(forms.ResultHeader, "failure").AssertExactJSON(c.want)
		})
	}
}

func TestSongqueueUnknownActionIsNotFound(t *testing.T) {
	songRig(t).Client.PostJSON("/songqueue?/nope", map[string]string{}).AssertNotFound()
}

func removalRig(t *testing.T) *tests.Rig {
	t.Helper()
	g := songRig(t)
	store := songs.NewValkeySongQueueStore(g.Svc.Valkey, time.Hour, nil)
	ctx := t.Context()
	g.AnswerFunc(t, g.Svc.Config.Subjects.Gossip+"."+gossiprpc.SpotifyUnqueue, func(body []byte) string {
		var req gossiprpc.SpotifyUnqueueRequest
		if codec.Unmarshal(body, &req) != nil || req.ChannelID != g.UID {
			return `{"error":"invalid channel"}`
		}
		raw, _ := codec.MarshalToString(store.Unqueue(ctx, req))
		return raw
	})
	return g
}

func TestRemoveUpcomingSongRequests(t *testing.T) {
	g := removalRig(t)
	doc := pkgvalkey.SongQueueDoc{
		Current: ptr(entry("playing", "owner", 9)),
		Waiting: []pkgvalkey.SongQueueEntry{entry("same", "1", 10), entry("same", "2", 11), entry("new", "3", 12)},
	}
	raw, err := codec.MarshalToString(doc)
	require.NoError(t, err)
	tests.SeedValkey(t, g.Svc.Valkey, tests.Seed{Key: pkgvalkey.SongQueueDocument(g.UID).Key, Value: raw})
	up := songqueue.ShapeQueue(doc, nil, now).Up
	for _, step := range []struct {
		ids       []string
		remaining []pkgvalkey.SongQueueEntry
	}{
		{[]string{up[0].RequestID}, doc.Waiting[1:]},
		{[]string{up[1].RequestID, up[2].RequestID}, nil},
	} {
		ids, err := codec.MarshalToString(step.ids)
		require.NoError(t, err)
		g.Client.PostJSON("/songqueue?/unqueue", map[string]string{"requests": ids}).AssertOK().AssertJSONPath("ok", true)
		got := g.Svc.SongqueueDoc(t.Context(), g.UID)
		require.Equal(t, pkgvalkey.SongQueueDoc{Current: doc.Current, Waiting: step.remaining}, got)
	}
}

func TestUnconfirmedSongNeedsReviewBeforeDismissal(t *testing.T) {
	g := removalRig(t)
	sent := entry("same", "viewer", 10)
	sent.Unverified = true
	sent.SentAt = now
	sent.RepeatAfterMS = 170000
	doc := pkgvalkey.SongQueueDoc{Up: []pkgvalkey.SongQueueEntry{sent}}
	raw, err := codec.MarshalToString(doc)
	require.NoError(t, err)
	tests.SeedValkey(t, g.Svc.Valkey, tests.Seed{Key: pkgvalkey.SongQueueDocument(g.UID).Key, Value: raw})
	live := &gossiprpc.SpotifyQueueReply{Current: &gossiprpc.SpotifyTrack{ID: "same"}}
	checking := songqueue.ShapeQueue(doc, live, now+29999)
	require.Nil(t, checking.Current)
	require.Equal(t, "checking", checking.Up[0].Delivery)
	review := songqueue.ShapeQueue(doc, live, now+30000)
	require.Equal(t, "review", review.Up[0].Delivery)

	ids, err := codec.MarshalToString([]string{review.Up[0].RequestID})
	require.NoError(t, err)
	g.Client.PostJSON("/songqueue?/unqueue", map[string]string{"requests": ids}).AssertOK().AssertJSONPath("ok", true)
	require.True(t, g.Svc.SongqueueDoc(t.Context(), g.UID).Empty())
}

func TestSongQueueShowsConfirmedRepeat(t *testing.T) {
	head := entry("duplicate", "viewer", 10)
	head.Unverified = true
	head.Repeat = true
	head.RepeatAfterMS = 50000
	head.SentAt = 100
	doc := pkgvalkey.SongQueueDoc{Up: []pkgvalkey.SongQueueEntry{head}}
	live := player("duplicate", "duplicate")
	live.DurationMS = 70000
	live.ProgressMS = 55000
	waiting := songqueue.ShapeQueue(doc, live, now)
	require.Nil(t, waiting.Current)
	require.Equal(t, "sent", waiting.Up[0].Delivery)
	live.ProgressMS = 1000
	live.UpNext = nil
	playing := songqueue.ShapeQueue(doc, live, now)
	require.Equal(t, "duplicate", playing.Current.TID)
	require.Empty(t, playing.Up)
}
