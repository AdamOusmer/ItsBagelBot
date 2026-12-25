// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package worker

import (
	"cmp"
	"context"
	"net/http"
	"strconv"
	"sync/atomic"
	"testing"
	"time"

	"ItsBagelBot/internal/domain/lifecycle"
	"ItsBagelBot/internal/domain/rpc"
	usersrpc "ItsBagelBot/internal/domain/rpc/users"
	"ItsBagelBot/internal/valkeytest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	firstListedPage = `{"data":[
		{"id":"online-sub","type":"stream.online","status":"enabled","transport":{"conduit_id":"conduit"},"condition":{"broadcaster_user_id":"` + testBroadcaster + `"}},
		{"id":"other-conduit-sub","type":"stream.online","status":"enabled","transport":{"conduit_id":"other"},"condition":{"broadcaster_user_id":"` + testBroadcaster + `"}}
	],"pagination":{"cursor":"second"}}`
	lastListedPage = `{"data":[
		{"id":"raid-sub","type":"channel.raid","status":"enabled","transport":{"conduit_id":"conduit"},"condition":{"to_broadcaster_user_id":"` + testBroadcaster + `"}},
		{"id":"other-channel-sub","type":"channel.raid","status":"enabled","transport":{"conduit_id":"conduit"},"condition":{"to_broadcaster_user_id":"555"}}
	]}`
)

type subscriptionListing map[string]string

func (l subscriptionListing) page(cursor string) *http.Response {
	body, ok := l[cursor]
	if !ok {
		return subscriptionResponse(http.StatusServiceUnavailable, `{"message":"outage"}`)
	}
	return subscriptionResponse(http.StatusOK, body)
}

type erasureOutcome struct {
	deleted []string
	acked   bool
}

type erasureCase struct {
	name         string
	erased       usersrpc.LifecycleReply
	current      usersrpc.LifecycleReply
	listing      subscriptionListing
	deleteStatus int
	want         erasureOutcome
}

func (c erasureCase) run(t *testing.T) erasureOutcome {
	t.Helper()
	uid, err := strconv.ParseUint(testBroadcaster, 10, 64)
	require.NoError(t, err)
	var w *Worker
	var deleted []string
	var acked atomic.Bool
	w = verifyWorker(t, subscriptionTransport(func(r *http.Request) (*http.Response, error) {
		free, err := w.registry.AcquireEnrollLock(r.Context(), testBroadcaster, "peer", time.Minute)
		assert.NoError(t, err)
		assert.False(t, free, "an enrollment must wait for the removal")
		if r.Method == http.MethodGet {
			return c.listing.page(r.URL.Query().Get("after")), nil
		}
		deleted = append(deleted, r.URL.Query().Get("id"))
		return subscriptionResponse(cmp.Or(c.deleteStatus, http.StatusNoContent), ""), nil
	}), valkeytest.Spawn(t))
	w.runtime = &fakeRuntime{}
	w.lifecycleNC = serveLifecycle(t, func(_ context.Context, r usersrpc.LifecycleRequest) usersrpc.LifecycleReply {
		switch r.Action {
		case usersrpc.LifecycleGet:
			return c.current
		case usersrpc.LifecycleEraseAck:
			acked.Store(r.Reason == usersrpc.ErasedByOutgress)
		}
		return usersrpc.LifecycleReply{AccountCreatedAt: r.AccountCreatedAt, Applied: true}
	})

	w.reconcileErasure(t.Context(), usersrpc.LifecycleErasure{UserID: uid, AccountCreatedAt: c.erased.AccountCreatedAt, State: c.erased.State, NotificationsDone: true})

	return erasureOutcome{deleted: deleted, acked: acked.Load()}
}

func accountOwning(createdAt int64, ids ...string) usersrpc.LifecycleReply {
	return usersrpc.LifecycleReply{AccountCreatedAt: createdAt, State: lifecycle.State{OwnedSubscriptions: ids}}
}

func TestErasureRemovesEverySubscriptionExceptThoseOfANewerAccount(t *testing.T) {
	erased := accountOwning(123, "chat-sub", "follow-sub")
	noAccount := usersrpc.LifecycleReply{Refusal: rpc.Refused(rpc.CodeNotFound, "ent: user not found")}
	listed := subscriptionListing{"": firstListedPage, "second": lastListedPage}
	recorded := []string{"chat-sub", "follow-sub"}
	everything := erasureOutcome{deleted: []string{"chat-sub", "follow-sub", "online-sub", "raid-sub"}, acked: true}
	cases := []erasureCase{
		{name: "a newer account keeps what it took over", erased: erased, current: accountOwning(456, "chat-sub", "raid-sub"), listing: listed, want: erasureOutcome{deleted: []string{"follow-sub"}, acked: true}},
		{name: "a newer account without recorded subscriptions", erased: erased, current: accountOwning(456), listing: listed, want: erasureOutcome{deleted: recorded, acked: true}},
		{name: "no account", erased: erased, current: noAccount, listing: listed, want: everything},
		{name: "the erased account itself is still readable", erased: erased, current: erased, listing: listed, want: everything},
		{name: "subscriptions Twitch already dropped", erased: erased, current: noAccount, listing: listed, deleteStatus: http.StatusNotFound, want: everything},
		{name: "an account that never enrolled", erased: accountOwning(123), current: noAccount, listing: subscriptionListing{"": `{"data":[]}`}, want: erasureOutcome{acked: true}},
		{name: "a listing that fails half way postpones the rest", erased: erased, current: noAccount, listing: subscriptionListing{"": firstListedPage}, want: erasureOutcome{deleted: recorded}},
		{name: "an unreadable account postpones the removal", erased: erased, current: usersrpc.LifecycleReply{Refusal: rpc.Refused(rpc.CodeInternal, "database unavailable")}, listing: listed},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, tc.run(t))
		})
	}
}
