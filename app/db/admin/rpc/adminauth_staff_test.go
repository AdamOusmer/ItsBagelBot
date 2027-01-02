// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package rpc_test

import (
	"fmt"
	"testing"

	"ItsBagelBot/app/db/admin/ent/adminuser"
	"ItsBagelBot/app/db/admin/rpc"
	usersrpc "ItsBagelBot/internal/domain/rpc/users"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func TestRemoveStaffKeepsTheLastActiveOwner(t *testing.T) {
	h := newHarness(t)
	h.staff(
		staffFixture{101, adminuser.RoleOwner, true},
		staffFixture{103, adminuser.RoleOwner, false},
	)

	reply := h.auth(t, "remove", usersrpc.AuthRequest{ActorID: "101", UserID: "103"})

	assert.Equal(t, "cannot remove the last owner", reply.Error)
	assert.True(t, h.client.AdminUser.GetX(t.Context(), 101).Active)
}

func TestRemoveStaffRefusesSelfAndMissingTarget(t *testing.T) {
	h := newHarness(t)
	h.staff(staffFixture{101, adminuser.RoleOwner, true})

	assert.Equal(t, "forbidden: cannot remove yourself", h.auth(t, "remove", usersrpc.AuthRequest{ActorID: "101", UserID: "101"}).Error)
	assert.Equal(t, "staff not found", h.auth(t, "remove", usersrpc.AuthRequest{ActorID: "101", UserID: absentTarget}).Error)
}

func TestUpsertStaffGuardsExistingTargets(t *testing.T) {
	const (
		ownerRoleKept = "forbidden: an owner's role cannot be changed"
		peerAdminKept = "forbidden: admins cannot change another admin"
		ownersOnly    = "forbidden: only an owner can grant owner"
	)
	for _, c := range []struct {
		name, actor string
		role        adminuser.Role
		restore     bool
		refused     string
		login       string
		want        staffFixture
	}{
		{"admin changes an owner", "100", adminuser.RoleAdmin, false, ownerRoleKept, "staff-101", staffFixture{101, adminuser.RoleOwner, true}},
		{"admin changes another admin", "100", adminuser.RoleModerator, false, peerAdminKept, "staff-110", staffFixture{110, adminuser.RoleAdmin, true}},
		{"admin restores a moderator", "100", adminuser.RoleModerator, true, "", "back", staffFixture{200, adminuser.RoleModerator, true}},
		{"admin restores an owner", "100", adminuser.RoleOwner, true, ownersOnly, "staff-102", staffFixture{102, adminuser.RoleOwner, false}},
		{"owner restores an owner", "101", adminuser.RoleOwner, true, "", "back", staffFixture{102, adminuser.RoleOwner, true}},
		{"owner restores an owner as admin", "101", adminuser.RoleAdmin, true, ownerRoleKept, "staff-102", staffFixture{102, adminuser.RoleOwner, false}},
		{"owner saves an owner without a restore", "101", adminuser.RoleOwner, false, ownerRoleKept, "staff-102", staffFixture{102, adminuser.RoleOwner, false}},
	} {
		t.Run(c.name, func(t *testing.T) {
			h := newHarness(t)
			h.staff(
				staffFixture{100, adminuser.RoleAdmin, true},
				staffFixture{101, adminuser.RoleOwner, true},
				staffFixture{102, adminuser.RoleOwner, false},
				staffFixture{110, adminuser.RoleAdmin, true},
				staffFixture{200, adminuser.RoleModerator, false},
			)

			reply := h.auth(t, "upsert", usersrpc.AuthRequest{ActorID: c.actor, UserID: fmt.Sprint(c.want.id), Login: "back", Role: string(c.role), Restore: c.restore})

			assert.Equal(t, c.refused, reply.Error)
			assert.Equal(t, c.want, h.storedStaff(t, c.want.id))
			assert.Equal(t, c.login, h.client.AdminUser.GetX(t.Context(), c.want.id).Login)
		})
	}
}

func TestUpsertStaffRoleChangeKeepsStoredAccess(t *testing.T) {
	h := newHarness(t)
	h.staff(
		staffFixture{101, adminuser.RoleOwner, true},
		staffFixture{200, adminuser.RoleModerator, false},
		staffFixture{201, adminuser.RoleModerator, true},
	)

	for _, want := range []staffFixture{
		{200, adminuser.RoleAdmin, false},
		{201, adminuser.RoleAdmin, true},
	} {
		reply := h.auth(t, "upsert", usersrpc.AuthRequest{ActorID: "101", UserID: fmt.Sprint(want.id), Login: "crumbs", Role: string(want.role)})
		require.Empty(t, reply.Error)
		assert.Equal(t, want, h.storedStaff(t, want.id))
	}
}

func TestSeedStaffKeepsStoredAccess(t *testing.T) {
	h := newHarness(t)
	h.staff(
		staffFixture{101, adminuser.RoleOwner, false},
		staffFixture{200, adminuser.RoleModerator, false},
		staffFixture{201, adminuser.RoleModerator, true},
	)

	seed := rpc.StaffSeed{Owners: []uint64{101, 102}, Admins: []uint64{200, 201}}
	require.NoError(t, rpc.SeedStaff(t.Context(), h.client, seed, zap.NewNop()))

	for _, want := range []staffFixture{
		{101, adminuser.RoleOwner, false},
		{102, adminuser.RoleOwner, true},
		{200, adminuser.RoleAdmin, false},
		{201, adminuser.RoleAdmin, true},
	} {
		assert.Equal(t, want, h.storedStaff(t, want.id))
	}
}

func (h harness) storedStaff(t *testing.T, id uint64) staffFixture {
	t.Helper()
	stored := h.client.AdminUser.GetX(t.Context(), id)
	return staffFixture{stored.ID, stored.Role, stored.Active}
}
