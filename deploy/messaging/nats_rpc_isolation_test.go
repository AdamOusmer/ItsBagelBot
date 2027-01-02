// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package messaging

import (
	"slices"
	"strings"
	"testing"

	drawrpc "ItsBagelBot/internal/domain/rpc/draw"
	modulesrpc "ItsBagelBot/internal/domain/rpc/modules"
	sesamerpc "ItsBagelBot/internal/domain/rpc/sesame"
	"ItsBagelBot/internal/natsacl"

	"github.com/stretchr/testify/assert"
)

type workerGrantCase struct {
	subject string
	grant   rpcGrant
	private bool
}

func TestDashboardWorkerRPCIsolation(t *testing.T) {
	draw := rpcGrant{kind: "service", subject: "rpc.draw.>"}
	voice := rpcGrant{kind: "service", subject: sesamerpc.VoiceTestSubject}
	localVoice := rpcGrant{kind: "service", subject: sesamerpc.VoiceTestSubject + ".node.*"}
	cases := []workerGrantCase{
		{drawrpc.RaffleStatusSubject, draw, false},
		{drawrpc.RaffleStatusSubject + ".node.n1", draw, false},
		{sesamerpc.VoiceTestSubject, voice, true},
		{sesamerpc.VoiceTestSubject + ".node.n1", localVoice, true},
	}
	for _, account := range loadRPCCatalog(t).accounts {
		for _, tc := range cases {
			tc.assertGrant(t, account)
		}
	}
}

func (tc workerGrantCase) assertGrant(t *testing.T, account rpcAccount) {
	t.Helper()
	subject, grant := tc.subject, tc.grant
	wantImports := map[string]rpcImport{"DASHBOARD_RPC": {rpcGrant: grant, account: "WORKER_RPC"}}
	if tc.private {
		grant.accounts = []string{"DASHBOARD_RPC"}
	}
	wantExports := map[string]rpcGrant{"WORKER_RPC": grant}
	export, _ := account.exportCovering(subject)
	imp, _ := account.importCovering(subject)
	assert.Equal(t, wantExports[account.name], export, "%s export: %s", account.name, subject)
	assert.Equal(t, wantImports[account.name], imp, "%s import: %s", account.name, subject)
}

func TestChannelGiveawayWinnersRPCIsolation(t *testing.T) {
	verbs := []string{
		modulesrpc.VerbGiveawayRecord, modulesrpc.VerbGiveawayDeliver,
		modulesrpc.VerbGiveawayRecent, modulesrpc.VerbGiveawayWonWithin,
	}
	for _, account := range loadRPCCatalog(t).accounts {
		for _, verb := range verbs {
			assertGiveawayImport(t, account, "rpc.modules"+modulesrpc.GiveawaySuffix+"."+verb)
		}
	}
}

func assertGiveawayImport(t *testing.T, account rpcAccount, subject string) {
	t.Helper()
	allowed := account.name == "DASHBOARD_RPC" || account.name == "WORKER_RPC"
	for _, candidate := range []string{subject, subject + ".node.n1"} {
		grant, imported := account.importCovering(candidate)
		assert.Equal(t, allowed, imported, "%s: %s", account.name, candidate)
		if imported {
			assert.Equal(t, "MODULES_RPC", grant.account)
		}
	}
}

func TestGiveawayGrantCustody(t *testing.T) {
	for _, verb := range []string{"pool", "coverage", "prepare", "commit", "cancel"} {
		subject := "rpc.internal.users.giveaway." + verb
		for _, account := range loadRPCCatalog(t).accounts {
			if account.name == "TRANSACTIONS_RPC" || account.name == "USERS_RPC" {
				continue
			}
			for _, candidate := range []string{subject, subject + ".node.n1"} {
				_, imported := account.importCovering(candidate)
				assert.False(t, imported, "%s must not import giveaway eligibility or grant custody: %s", account.name, candidate)
			}
		}
	}
}

func TestAnalyticsLevelsOnlyImportedByAdminService(t *testing.T) {
	for _, service := range []string{"users", "modules", "commands"} {
		for _, account := range loadRPCCatalog(t).accounts {
			for _, suffix := range []string{"", ".node.n1"} {
				subject := "rpc.internal." + service + ".analytics.levels" + suffix
				_, imported := account.importCovering(subject)
				assert.Equal(t, account.name == "ADMIN_SERVICE_RPC", imported, "%s: %s", account.name, subject)
			}
		}
	}
}

func TestDashboardCannotAdministerGiveaways(t *testing.T) {
	catalog := loadRPCCatalog(t)
	dashboard := catalog.byUser["dashboard_rpc"]
	subjects := []string{"rpc.admin.premium.grant_email"}
	for _, verb := range []string{"create", "preview", "freeze", "draw", "get", "list", "retry", "alerts", "history", "capabilities", "include", "exclude"} {
		subjects = append(subjects, "rpc.admin.giveaways."+verb)
	}
	for _, subject := range subjects {
		for _, candidate := range []string{subject, subject + ".node.n1"} {
			_, imported := dashboard.importCovering(candidate)
			assert.False(t, imported, "dashboard can reach privileged subject %s", candidate)
		}
	}

	assert.Empty(t, catalog.crossAccountProblem(dashboard, "rpc.transactions.giveaways.mine"))
}

func TestExactRPCGrantsIncludeNodeLocalVariant(t *testing.T) {
	counts := map[string]int{}
	for _, spec := range committedACL(t).Accounts {
		for _, subject := range serviceSubjects(spec) {
			counts[subject]++
		}
	}
	exact := exactGrants(counts)

	for subject, count := range exact {
		local := subject + ".node.*"
		assert.GreaterOrEqual(t, counts[local], count, "exact service grant %q occurs %d times; local grant %q occurs %d times",
			subject, count, local, counts[local])
	}
	assert.GreaterOrEqual(t, len(exact), 10, "accounts.yaml likely lost its service grants")
}

func exactGrants(counts map[string]int) map[string]int {
	exact := map[string]int{}
	for subject, count := range counts {
		if !strings.HasSuffix(subject, ".>") && !strings.HasSuffix(subject, ".node.*") {
			exact[subject] = count
		}
	}
	return exact
}

func serviceSubjects(spec natsacl.AccountSpec) []string {
	var subjects []string
	for _, exp := range spec.Exports {
		subjects = append(subjects, exp.Service)
	}
	for _, imp := range spec.Imports {
		subjects = append(subjects, imp.Service)
	}
	return slices.DeleteFunc(subjects, func(s string) bool { return s == "" })
}

func TestDashboardSongQueueIsolation(t *testing.T) {
	catalog := loadRPCCatalog(t)
	dashboard := catalog.byUser["dashboard_rpc"]
	for _, suffix := range []string{"", ".node.n1"} {
		_, allowed := dashboard.importCovering("rpc.gossip.spotify.unqueue" + suffix)
		assert.True(t, allowed)
		for _, private := range []string{"rpc.gossip.spotify.requests", "rpc.internal.sesame.song"} {
			_, imported := dashboard.importCovering(private + suffix)
			assert.False(t, imported, private+suffix)
		}
	}
}
