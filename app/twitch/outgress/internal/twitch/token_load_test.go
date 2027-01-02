// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package twitch

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestStoredTokenLoadFailure(t *testing.T) {
	loadErr := errors.New("tokens get rpc: nats: timeout")
	future := time.Now().Add(time.Hour)
	stored := StoredLoad{StoredToken: StoredToken{AccessToken: "stored-access", AccessTokenExpiresAt: &future}}

	tests := []struct {
		name     string
		seed     string
		loads    []StoredLoad
		wantTok  string
		wantErr  error
		wantDead bool
	}{
		{"failed load is transient", "", []StoredLoad{{Err: loadErr}}, "", loadErr, false},
		{"failed load never mints from a known refresh token", "seed-refresh", []StoredLoad{{Err: loadErr}}, "", loadErr, false},
		{"nothing stored stays dead", "", []StoredLoad{{}}, "", ErrNoRefreshToken, true},
		{"next call retries the load", "", []StoredLoad{{Err: loadErr}, stored}, "stored-access", nil, false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var mints, persists, loadCalls int32
			fakeTokenHTTP(t, func(*http.Request) (*http.Response, error) {
				atomic.AddInt32(&mints, 1)
				return respond(http.StatusOK, `{"access_token":"minted","expires_in":14400}`), nil
			})
			src := NewStoredUserTokenSource(ClientCredentials{}, tc.seed, StoredTokenIO{
				Load: func(context.Context) StoredLoad {
					return tc.loads[atomic.AddInt32(&loadCalls, 1)-1]
				},
				Persist: func(context.Context, StoredToken) error {
					atomic.AddInt32(&persists, 1)
					return nil
				},
			}, MintLease{})

			var token string
			var err error
			for range tc.loads {
				token, err = src.Token(context.Background())
			}

			if token != tc.wantTok || !errors.Is(err, tc.wantErr) {
				t.Fatalf("Token() = %q, %v; want %q, %v", token, err, tc.wantTok, tc.wantErr)
			}
			if GrantDead(err) != tc.wantDead {
				t.Fatalf("GrantDead(%v) = %v, want %v", err, !tc.wantDead, tc.wantDead)
			}
			if m, p := atomic.LoadInt32(&mints), atomic.LoadInt32(&persists); m != 0 || p != 0 {
				t.Fatalf("mints = %d, persists = %d; a failed or empty load must not mint or persist", m, p)
			}
		})
	}
}

type loginStep struct {
	stored       StoredLoad
	whileWaiting *StoredLoad
	whileMinting *StoredLoad
	wantToken    string
	wantErr      error
}

type loginStore struct {
	mu       sync.Mutex
	step     loginStep
	persists int
	released chan struct{}
}

func (s *loginStore) begin(step loginStep) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.step = step
}

func (s *loginStore) load(context.Context) StoredLoad {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.step.stored
}

func (s *loginStore) persist(_ context.Context, token StoredToken) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.step.stored = StoredLoad{StoredToken: token}
	s.persists++
	return nil
}

func (s *loginStore) acquire(context.Context) (func(), bool, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.step.whileWaiting != nil {
		s.step.stored, s.step.whileWaiting = *s.step.whileWaiting, nil
		return nil, false, false
	}
	return func() { s.released <- struct{}{} }, true, false
}

func (s *loginStore) mint(req *http.Request) (*http.Response, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.step.whileMinting != nil {
		s.step.stored = *s.step.whileMinting
	}
	presented := req.PostFormValue("refresh_token")
	return respond(http.StatusOK, fmt.Sprintf(`{"access_token":"minted-with-%[1]s","refresh_token":"%[1]s","expires_in":0}`, presented)), nil
}

func (s *loginStore) persisted() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.persists
}

func TestStoredLoginDecidesWhatIsRefreshed(t *testing.T) {
	first := StoredLoad{StoredToken: StoredToken{RefreshToken: "first"}}
	second := StoredLoad{StoredToken: StoredToken{RefreshToken: "second"}}
	outage := StoredLoad{Err: errors.New("tokens get rpc: nats: timeout")}
	none := StoredLoad{}
	refreshed := loginStep{stored: first, wantToken: "minted-with-first"}
	signedOut := loginStep{stored: none, wantErr: ErrNoRefreshToken}

	tests := []struct {
		name         string
		seed         string
		steps        []loginStep
		wantPersists int
	}{
		{"a cleared login stays cleared", "", []loginStep{refreshed, signedOut, signedOut}, 1},
		{"signing in again after clearing refreshes the new login", "", []loginStep{refreshed, signedOut, {stored: second, wantToken: "minted-with-second"}}, 2},
		{"a configured seed refreshes without a stored login", "seed", []loginStep{{stored: none, wantToken: "minted-with-seed"}}, 1},
		{"a seeded source keeps its login when the stored one is missing", "seed", []loginStep{refreshed, {stored: none, wantToken: "minted-with-first"}}, 2},
		{"an unavailable store is retried on the next refresh", "", []loginStep{refreshed, {stored: outage, wantErr: outage.Err}, refreshed}, 2},
		{"an unavailable store while waiting for another replica keeps the login", "", []loginStep{{stored: first, whileWaiting: &outage, wantToken: "minted-with-first"}}, 1},
		{"a login cleared while waiting for another replica is not refreshed", "", []loginStep{{stored: first, whileWaiting: &none, wantErr: ErrNoRefreshToken}}, 0},
		{"a login cleared while Twitch answers is not stored again", "", []loginStep{{stored: first, whileMinting: &none, wantToken: "minted-with-first"}, signedOut}, 0},
		{"a login renewed while Twitch answers is kept", "", []loginStep{{stored: first, whileMinting: &second, wantToken: "minted-with-first"}}, 0},
		{"a login stored while Twitch answers a configured seed is kept", "seed", []loginStep{{stored: none, whileMinting: &second, wantToken: "minted-with-seed"}}, 0},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			store := &loginStore{released: make(chan struct{}, 1)}
			fakeTokenHTTP(t, store.mint)
			src := NewStoredUserTokenSource(ClientCredentials{}, tc.seed,
				StoredTokenIO{Load: store.load, Persist: store.persist}, MintLease{Acquire: store.acquire})

			for _, step := range tc.steps {
				store.begin(step)
				token, err := src.Token(t.Context())
				require.ErrorIs(t, err, step.wantErr)
				assert.Equal(t, step.wantToken, token)
				if step.wantErr == nil {
					<-store.released
				}
			}

			assert.Equal(t, tc.wantPersists, store.persisted())
		})
	}
}
