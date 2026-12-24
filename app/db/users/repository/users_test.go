// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package repository_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"ItsBagelBot/app/db/dbtest"
	"ItsBagelBot/app/db/users/ent"
	"ItsBagelBot/app/db/users/ent/delegation"
	"ItsBagelBot/app/db/users/ent/enttest"
	"ItsBagelBot/app/db/users/ent/tokens"
	"ItsBagelBot/app/db/users/ent/user"
	"ItsBagelBot/app/db/users/repository"
	"ItsBagelBot/internal/domain/event/data"
	"ItsBagelBot/internal/domain/invalidate"
	"ItsBagelBot/pkg/bus/bustest"
	"ItsBagelBot/pkg/cache"
	"ItsBagelBot/pkg/codec"

	"ItsBagelBot/internal/testdb"

	_ "github.com/mattn/go-sqlite3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"go.uber.org/zap"
)

func setup(t *testing.T) (*ent.Client, *bustest.Publisher, *repository.Users) {
	t.Helper()
	cfg, pub := testUsersConfig(t)
	return cfg.Client, pub, openTestUsers(t, cfg)
}

func testUsersConfig(t *testing.T) (repository.UsersConfig, *bustest.Publisher) {
	t.Helper()
	client := testdb.Open(t, testdb.Name(t.Name()), func(d, dsn string) *ent.Client { return enttest.Open(t, d, dsn) })
	pub := bustest.NewPublisher()
	return repository.UsersConfig{Client: client, Packer: dbtest.NewPacker(t), Pub: pub, Log: zap.NewNop()}, pub
}

func openTestUsers(t *testing.T, cfg repository.UsersConfig) *repository.Users {
	t.Helper()
	repo := repository.NewUsers(cfg)
	t.Cleanup(func() { repo.Close(context.Background()) })
	return repo
}

func TestTokenRoundTrip(t *testing.T) {
	client, _, repo := setup(t)
	ctx := context.Background()

	require.NoError(t, repo.Register(ctx, repository.Registration{ID: 1001, Username: "Mavey", DisplayName: "Mavey", Email: "mavey@concordia.ca"}))

	plaintext := []byte("oauth-token-super-secret")
	refresh := []byte("refresh-token-super-secret")

	require.NoError(t, repo.UpsertToken(ctx, repository.TokenWrite{UserID: 1001, Type: tokens.TypeAccessToken, Platform: tokens.PlatformTwitch, AccessToken: plaintext, RefreshToken: refresh}))

	row := client.Tokens.Query().OnlyX(ctx)
	assert.NotEqual(t, plaintext, row.Token)
	assert.NotEqual(t, refresh, row.RefreshToken)

	token, err := repo.Token(ctx, 1001, tokens.TypeAccessToken, tokens.PlatformTwitch)
	require.NoError(t, err)
	assert.Equal(t, repository.StoredToken{AccessToken: plaintext, RefreshToken: refresh}, token)

	require.NoError(t, repo.UpsertToken(ctx, repository.TokenWrite{UserID: 1001, Type: tokens.TypeAccessToken, Platform: tokens.PlatformTwitch, AccessToken: []byte("new")}))

	token, err = repo.Token(ctx, 1001, tokens.TypeAccessToken, tokens.PlatformTwitch)
	require.NoError(t, err)
	assert.Equal(t, []byte("new"), token.AccessToken, "an upsert replaces the stored token")
}

func TestTokenExpiryPersistsAndClearsOnOverwrite(t *testing.T) {
	_, _, repo := setup(t)
	ctx := context.Background()

	require.NoError(t, repo.Register(ctx, repository.Registration{ID: 1001, Username: "Mavey", DisplayName: "Mavey", Email: "mavey@concordia.ca"}))

	expiresAt := ptrTime(time.Now().Add(4 * time.Hour).Truncate(time.Second))
	require.NoError(t, repo.UpsertToken(ctx, repository.TokenWrite{UserID: 1001, Type: tokens.TypeAccessToken, Platform: tokens.PlatformTwitch, AccessToken: []byte("first"), ExpiresAt: expiresAt}))

	token, err := repo.Token(ctx, 1001, tokens.TypeAccessToken, tokens.PlatformTwitch)
	require.NoError(t, err)
	require.NotNil(t, token.ExpiresAt)
	assert.True(t, expiresAt.Equal(*token.ExpiresAt))

	err = repo.UpsertToken(ctx, repository.TokenWrite{UserID: 1001, Type: tokens.TypeAccessToken, Platform: tokens.PlatformTwitch, AccessToken: []byte("second")})
	require.NoError(t, err)

	token, err = repo.Token(ctx, 1001, tokens.TypeAccessToken, tokens.PlatformTwitch)
	require.NoError(t, err)
	assert.Nil(t, token.ExpiresAt)
}

func TestTokenCiphertextBoundToOwner(t *testing.T) {
	client, _, repo := setup(t)
	ctx := context.Background()

	require.NoError(t, repo.Register(ctx, repository.Registration{ID: 1, Username: "Alice", DisplayName: "Alice", Email: "alice@test.com"}))
	require.NoError(t, repo.Register(ctx, repository.Registration{ID: 2, Username: "Bob", DisplayName: "Bob", Email: "bob@test.com"}))

	require.NoError(t, repo.UpsertToken(ctx, repository.TokenWrite{UserID: 1, Type: tokens.TypeAccessToken, Platform: tokens.PlatformTwitch, AccessToken: []byte("alice-token")}))

	stolen := client.Tokens.Query().OnlyX(ctx).Token

	client.Tokens.Create().
		SetUserID(2).
		SetType(tokens.TypeAccessToken).
		SetPlatform(tokens.PlatformTwitch).
		SetToken(stolen).
		ExecX(ctx)

	_, err := repo.Token(ctx, 2, tokens.TypeAccessToken, tokens.PlatformTwitch)
	assert.Error(t, err, "a ciphertext moved between users must not decrypt")
}

func TestSetStatusRefreshesViewAndPublishes(t *testing.T) {
	_, pub, repo := setup(t)
	ctx := context.Background()

	require.NoError(t, repo.Register(ctx, repository.Registration{ID: 1001, Username: "Mavey", DisplayName: "Mavey", Email: "mavey@concordia.ca"}))

	view, err := repo.Get(ctx, 1001)
	require.NoError(t, err)
	assert.Equal(t, "free", view.Status)

	require.NoError(t, repo.SetStatus(ctx, 1001, user.StatusVip))

	view, err = repo.Get(ctx, 1001)
	require.NoError(t, err)
	assert.Equal(t, "vip", view.Status, "status change must be visible immediately, not after TTL")

	assert.Len(t, pub.On(data.SubjectUserChanged), 2, "register and status change must both announce state")
}

func TestSetPageHiddenWritesThroughAndPublishes(t *testing.T) {
	tests := []struct {
		name string
		page repository.PublicPage
		get  func(repository.UserView) bool
		dto  func(data.UserChangedDTO) bool
	}{
		{
			name: "commands page",
			page: repository.PageCommands,
			get:  func(v repository.UserView) bool { return v.CommandsPageHidden },
			dto:  func(d data.UserChangedDTO) bool { return d.CommandsPageHidden },
		},
		{
			name: "leaderboard page",
			page: repository.PageLeaderboard,
			get:  func(v repository.UserView) bool { return v.LeaderboardPageHidden },
			dto:  func(d data.UserChangedDTO) bool { return d.LeaderboardPageHidden },
		},
		{
			name: "song queue page",
			page: repository.PageSongQueue,
			get:  func(v repository.UserView) bool { return v.SongQueuePageHidden },
			dto:  func(d data.UserChangedDTO) bool { return d.SongQueuePageHidden },
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, pub, repo := setup(t)
			ctx := context.Background()

			require.NoError(t, repo.Register(ctx, repository.Registration{ID: 1001, Username: "Mavey", DisplayName: "Mavey", Email: "mavey@concordia.ca"}))

			view, err := repo.Get(ctx, 1001)
			require.NoError(t, err)
			assert.False(t, tc.get(view), "default is visible (D2)")

			require.NoError(t, repo.SetPageHidden(ctx, 1001, tc.page, true))

			view, err = repo.Get(ctx, 1001)
			require.NoError(t, err)
			assert.True(t, tc.get(view), "the committed value must be visible immediately")

			msgs := pub.On(data.SubjectUserChanged)
			require.Len(t, msgs, 2, "register and the flag change must both announce state")

			var dto data.UserChangedDTO
			require.NoError(t, codec.Unmarshal(msgs[1].Payload, &dto))
			assert.True(t, tc.dto(dto), "publishChanged must carry the new value")
		})
	}
}

func TestSetPageHiddenRejectsAnUnknownPage(t *testing.T) {
	_, pub, repo := setup(t)
	ctx := context.Background()

	require.NoError(t, repo.Register(ctx, repository.Registration{ID: 1001, Username: "Mavey", DisplayName: "Mavey", Email: "mavey@concordia.ca"}))
	require.Error(t, repo.SetPageHidden(ctx, 1001, repository.PublicPage("unknown"), true))
	assert.Len(t, pub.On(data.SubjectUserChanged), 1, "a refused page must not announce a change")
}

func TestSetCreatorCodeStoresTrimsClearsAndPublishes(t *testing.T) {
	client, pub, repo := setup(t)
	ctx := context.Background()

	require.NoError(t, repo.Register(ctx, repository.Registration{ID: 1001, Username: "Mavey", DisplayName: "Mavey", Email: "mavey@concordia.ca"}))

	require.NoError(t, repo.SetCreatorCode(ctx, 1001, "  MAVEY10  "))

	view, err := repo.Get(ctx, 1001)
	require.NoError(t, err)
	code := "MAVEY10"
	assert.Equal(t, &code, view.CreatorCode)
	assert.Equal(t, &code, client.User.GetX(ctx, 1001).CreatorCode)
	changed := decodeChanged(t, pub)
	assert.Equal(t, "MAVEY10", changed[len(changed)-1].CreatorCode, "the code must ride the user projection")

	require.NoError(t, repo.SetCreatorCode(ctx, 1001, ""))

	view, err = repo.Get(ctx, 1001)
	require.NoError(t, err)
	assert.Nil(t, view.CreatorCode)
	assert.Nil(t, client.User.GetX(ctx, 1001).CreatorCode)
	changed = decodeChanged(t, pub)
	assert.Len(t, changed, 3, "register, set and clear must announce state")
	assert.Empty(t, changed[len(changed)-1].CreatorCode, "a cleared code must clear the projected value")
}

func TestSetCreatorCodeRejectsTooLongValue(t *testing.T) {
	_, _, repo := setup(t)
	ctx := context.Background()

	require.NoError(t, repo.Register(ctx, repository.Registration{ID: 1001, Username: "Mavey", DisplayName: "Mavey", Email: "mavey@concordia.ca"}))

	err := repo.SetCreatorCode(ctx, 1001, strings.Repeat("A", repository.CreatorCodeMaxLen+1))
	require.Error(t, err)

	view, getErr := repo.Get(ctx, 1001)
	require.NoError(t, getErr)
	assert.Nil(t, view.CreatorCode)
}

func ptrTime(value time.Time) *time.Time { return &value }

func TestDeleteCascadesAndPublishes(t *testing.T) {
	client, pub, repo := setup(t)
	ctx := context.Background()

	require.NoError(t, repo.Register(ctx, repository.Registration{ID: 1001, Username: "Mavey", DisplayName: "Mavey", Email: "mavey@concordia.ca"}))
	require.NoError(t, repo.UpsertToken(ctx, repository.TokenWrite{UserID: 1001, Type: tokens.TypeAccessToken, Platform: tokens.PlatformTwitch, AccessToken: []byte("tok")}))

	err := repo.Delete(ctx, 1001)
	require.NoError(t, err)

	assert.Equal(t, [2]int{}, [2]int{client.User.Query().CountX(ctx), client.Tokens.Query().CountX(ctx)}, "tokens must cascade with the user")

	assert.Len(t, pub.On(data.SubjectUserDeleted), 1)
}

func TestDelegateCanOptOutOfConsumedDelegation(t *testing.T) {
	_, _, repo := setup(t)
	ctx := context.Background()

	require.NoError(t, repo.CreateDelegation(ctx, repository.DelegationLink{Token: "share-token", OwnerID: 1001, OwnerLogin: "owner", Sections: []string{"commands"}}))

	_, err := repo.ConsumeDelegation(ctx, "share-token", 2002, "delegate")
	require.NoError(t, err)

	access, err := repo.ListAccessByDelegate(ctx, 2002)
	require.NoError(t, err)
	require.Len(t, access, 1)

	require.Error(t, repo.OptOutDelegation(ctx, 9999, 2002), "delegate cannot drop a grant for another owner")
	err = repo.OptOutDelegation(ctx, 1001, 2002)
	require.NoError(t, err)

	access, err = repo.ListAccessByDelegate(ctx, 2002)
	require.NoError(t, err)
	assert.Empty(t, access)
}

func TestDelegateOptOutIgnoresPendingLinks(t *testing.T) {
	_, _, repo := setup(t)
	ctx := context.Background()
	expires := time.Now().Add(time.Hour)

	require.NoError(t, repo.CreateDelegation(ctx, repository.DelegationLink{Token: "pending-token", OwnerID: 1001, OwnerLogin: "owner", Sections: []string{"commands"}, ExpiresAt: &expires}))

	require.Error(t, repo.OptOutDelegation(ctx, 1001, 2002), "pending invite should remain owner-managed")
}

func TestConsumeReclaimsInsteadOfDuplicatingForSameBoard(t *testing.T) {
	_, _, repo := setup(t)
	ctx := context.Background()

	require.NoError(t, repo.CreateDelegation(ctx, repository.DelegationLink{Token: "link-one", OwnerID: 1001, OwnerLogin: "owner", Sections: []string{"commands"}}))
	require.NoError(t, repo.CreateDelegation(ctx, repository.DelegationLink{Token: "link-two", OwnerID: 1001, OwnerLogin: "owner", Sections: []string{"timers"}}))

	first, err := repo.ConsumeDelegation(ctx, "link-one", 2002, "delegate")
	require.NoError(t, err)

	second, err := repo.ConsumeDelegation(ctx, "link-two", 2002, "delegate")
	require.NoError(t, err)
	assert.Equal(t, first.Sections, second.Sections, "reclaim returns the existing grant, not the new link")

	access, err := repo.ListAccessByDelegate(ctx, 2002)
	require.NoError(t, err)
	require.Len(t, access, 1, "no duplicate grant for the same board")

	_, err = repo.GetDelegation(ctx, "link-two")
	require.Error(t, err, "the redundant link is discarded from the db")
}

func TestConsumeStillBindsDistinctBoards(t *testing.T) {
	_, _, repo := setup(t)
	ctx := context.Background()

	require.NoError(t, repo.CreateDelegation(ctx, repository.DelegationLink{Token: "board-a", OwnerID: 1001, OwnerLogin: "alpha", Sections: []string{"commands"}}))
	require.NoError(t, repo.CreateDelegation(ctx, repository.DelegationLink{Token: "board-b", OwnerID: 3003, OwnerLogin: "beta", Sections: []string{"timers"}}))

	_, err := repo.ConsumeDelegation(ctx, "board-a", 2002, "delegate")
	require.NoError(t, err)
	_, err = repo.ConsumeDelegation(ctx, "board-b", 2002, "delegate")
	require.NoError(t, err)

	access, err := repo.ListAccessByDelegate(ctx, 2002)
	require.NoError(t, err)
	assert.Len(t, access, 2, "different owners are separate grants, not a reclaim")
}

func TestCannotDelegateToYourself(t *testing.T) {
	_, _, repo := setup(t)
	ctx := context.Background()

	require.NoError(t, repo.CreateDelegation(ctx, repository.DelegationLink{Token: "self-token", OwnerID: 1001, OwnerLogin: "owner", Sections: []string{"commands"}}))

	_, err := repo.ConsumeDelegation(ctx, "self-token", 1001, "owner")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "cannot delegate to yourself")
}

func TestRevokeAndMutationReturnsConsumedDelegateID(t *testing.T) {
	_, _, repo := setup(t)
	ctx := context.Background()

	require.NoError(t, repo.CreateDelegation(ctx, repository.DelegationLink{Token: "token-a", OwnerID: 1001, OwnerLogin: "owner", Sections: []string{"commands"}}))
	require.NoError(t, repo.CreateDelegation(ctx, repository.DelegationLink{Token: "token-b", OwnerID: 1001, OwnerLogin: "owner", Sections: []string{"billing"}}))

	delID, err := repo.RevokeDelegation(ctx, "token-b", 1001)
	require.NoError(t, err)
	assert.Equal(t, uint64(0), delID, "unconsumed token has no delegateID")

	_, err = repo.ConsumeDelegation(ctx, "token-a", 2002, "delegate")
	require.NoError(t, err)

	delID, err = repo.UpdateDelegationSections(ctx, "token-a", 1001, []string{"commands", "modules"})
	require.NoError(t, err)
	assert.Equal(t, uint64(2002), delID)

	delID, err = repo.RevokeDelegation(ctx, "token-a", 1001)
	require.NoError(t, err)
	assert.Equal(t, uint64(2002), delID)
}

type storedDelegation struct {
	token  string
	owner  uint64
	helper uint64
}

func storeDelegations(t *testing.T, repo *repository.Users, stored ...storedDelegation) {
	t.Helper()
	for _, d := range stored {
		require.NoError(t, repo.CreateDelegation(t.Context(), repository.DelegationLink{Token: d.token, OwnerID: d.owner, OwnerLogin: "owner", Sections: []string{"commands"}}))
		if d.helper == 0 {
			continue
		}
		_, err := repo.ConsumeDelegation(t.Context(), d.token, d.helper, "helper")
		require.NoError(t, err)
	}
}

func TestDeleteRemovesHelpersInvitesAndHeldAccess(t *testing.T) {
	client, _, repo := setup(t)
	ctx := context.Background()
	reg := repository.Registration{ID: 1001, Username: "owner", DisplayName: "Owner", Email: "owner@example.com"}

	require.NoError(t, repo.Register(ctx, reg))
	storeDelegations(t, repo,
		storedDelegation{token: "tok-1", owner: 1001, helper: 2002},
		storedDelegation{token: "tok-2", owner: 1001, helper: 3003},
		storedDelegation{token: "tok-pending", owner: 1001},
		storedDelegation{token: "tok-other", owner: 4004, helper: 2002},
		storedDelegation{token: "tok-held", owner: 4004, helper: 1001},
	)
	grantsLeft := map[uint64]int{}
	repo.Invalidations().Watch(invalidate.ScopeDelegation, func(e cache.Event) {
		grantsLeft[e.ID] = client.Delegation.Query().Where(delegation.Or(delegation.OwnerIDEQ(1001), delegation.DelegateIDEQ(1001))).CountX(ctx)
	})

	require.NoError(t, repo.Delete(ctx, 1001))

	assert.Equal(t, map[uint64]int{1001: 0, 2002: 0, 3003: 0, 4004: 0}, grantsLeft, "the account, its helpers and the owners it helped refresh after the grants are gone")
	_, err := repo.ConsumeDelegation(ctx, "tok-pending", 5005, "late")
	assert.Error(t, err, "an open invite ends with its owner's account")

	grants, err := repo.ListDelegationsByOwner(ctx, 4004)
	require.NoError(t, err)
	require.Len(t, grants, 1, "a deleted account leaves the owner's helper list")
	assert.Equal(t, uint64(2002), grants[0].DelegateID, "another helper's grant stays")

	require.NoError(t, repo.Register(ctx, reg))
	for _, delegateID := range []uint64{1001, 3003} {
		access, err := repo.ListAccessByDelegate(ctx, delegateID)
		require.NoError(t, err)
		assert.Empty(t, access)
	}
}

func TestCleanupKeepsOnlyDelegationsBetweenExistingAccounts(t *testing.T) {
	client, _, repo := setup(t)
	ctx := t.Context()
	require.NoError(t, repo.Register(ctx, repository.Registration{ID: 1001, Username: "owner", DisplayName: "Owner", Email: "owner@example.com"}))
	require.NoError(t, repo.Register(ctx, repository.Registration{ID: 2002, Username: "helper", DisplayName: "Helper", Email: "helper@example.com"}))
	storeDelegations(t, repo,
		storedDelegation{token: "kept", owner: 1001, helper: 2002},
		storedDelegation{token: "open", owner: 1001},
		storedDelegation{token: "missing-helper", owner: 1001, helper: 3003},
		storedDelegation{token: "missing-owner", owner: 4004, helper: 2002},
	)
	var refreshed []uint64
	repo.Invalidations().Watch(invalidate.ScopeDelegation, func(e cache.Event) { refreshed = append(refreshed, e.ID) })

	removed, err := repo.CleanupDelegations(ctx, time.Now())
	require.NoError(t, err)
	assert.Equal(t, 2, removed)

	left := client.Delegation.Query().Select(delegation.FieldToken).StringsX(ctx)
	assert.ElementsMatch(t, []string{"kept", "open"}, left)
	assert.Subset(t, refreshed, []uint64{1001, 2002}, "the remaining owner and helper refresh")
}

func TestIDByUsernameResolvesLogins(t *testing.T) {
	_, _, repo := setup(t)
	ctx := context.Background()
	require.NoError(t, repo.Register(ctx, repository.Registration{ID: 4001, Username: "streamer", DisplayName: "streamer", Email: "streamer@test.com"}))

	for _, tc := range []struct {
		name  string
		login string
	}{
		{"resolves a known login", "streamer"},
		{"TestIDByUsernameNormalizesInput", "  STREAMER "},
	} {
		t.Run(tc.name, func(t *testing.T) {
			id, err := repo.IDByUsername(ctx, tc.login)

			require.NoError(t, err)
			assert.Equal(t, uint64(4001), id)
		})
	}

	t.Run("TestIDByUsernameUnknownAndInvalid", func(t *testing.T) {
		for _, login := range []string{"nobody", "not a login!", ""} {
			id, err := repo.IDByUsername(ctx, login)

			assert.Error(t, err, "an unresolvable login must not fall back to some other channel: %q", login)
			assert.Zero(t, id, login)
		}
	})
}

func TestIDByUsernameTakesFreshestRowOnCollision(t *testing.T) {
	client, _, repo := setup(t)
	ctx := context.Background()

	require.NoError(t, repo.Register(ctx, repository.Registration{ID: 4003, Username: "shared", DisplayName: "shared", Email: "stale@test.com"}))
	require.NoError(t, repo.Register(ctx, repository.Registration{ID: 4004, Username: "shared", DisplayName: "shared", Email: "fresh@test.com"}))

	now := time.Now()
	require.NoError(t, client.User.UpdateOneID(4003).SetUpdatedAt(now.Add(-48*time.Hour)).Exec(ctx))
	require.NoError(t, client.User.UpdateOneID(4004).SetUpdatedAt(now).Exec(ctx))

	id, err := repo.IDByUsername(ctx, "shared")
	require.NoError(t, err)
	assert.Equal(t, uint64(4004), id)
}

func TestUserEventsIdentifyAccountIncarnation(t *testing.T) {
	client, pub, repo := setup(t)
	ctx := context.Background()
	require.NoError(t, repo.Register(ctx, repository.Registration{ID: 1001, Username: "viewer", DisplayName: "Viewer", Email: "viewer@example.com"}))
	first := client.User.Query().Where(user.IDEQ(1001)).OnlyX(ctx)
	var changed data.UserChangedDTO
	require.NoError(t, codec.Unmarshal(pub.On(data.SubjectUserChanged)[0].Payload, &changed))
	require.Equal(t, first.CreatedAt.UnixMicro(), changed.AccountCreatedAt)
	require.Positive(t, changed.AccountCreatedAt)

	err := repo.SetPageHidden(ctx, 1001, repository.PageCommands, true)
	require.NoError(t, err)
	require.NoError(t, repo.Reproject(ctx))
	for _, msg := range pub.On(data.SubjectUserChanged) {
		var dto data.UserChangedDTO
		require.NoError(t, codec.Unmarshal(msg.Payload, &dto))
		require.Equal(t, changed.AccountCreatedAt, dto.AccountCreatedAt)
	}

	require.NoError(t, repo.Delete(ctx, 1001))
	var deleted data.UserDeletedDTO
	require.NoError(t, codec.Unmarshal(pub.On(data.SubjectUserDeleted)[0].Payload, &deleted))
	require.Equal(t, changed.AccountCreatedAt, deleted.AccountCreatedAt)
	erasure := client.LifecycleErasure.Query().OnlyX(ctx)
	require.True(t, erasure.DeletedAt.Equal(deleted.DeletedAt), "the event carries the erasure row's deletion time")

	client.User.Create().SetID(1001).SetUsername("viewer").SetEmail("viewer@example.com").
		SetCreatedAt(first.CreatedAt.Add(time.Second)).SaveX(ctx)
	require.NoError(t, repo.Register(ctx, repository.Registration{ID: 1001, Username: "viewer", DisplayName: "Viewer", Email: "viewer@example.com"}))
	msgs := pub.On(data.SubjectUserChanged)
	var recreated data.UserChangedDTO
	require.NoError(t, codec.Unmarshal(msgs[len(msgs)-1].Payload, &recreated))
	require.Greater(t, recreated.AccountCreatedAt, deleted.AccountCreatedAt)
}
