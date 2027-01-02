// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package services_test

import (
	"cmp"
	"context"
	"maps"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	domain "ItsBagelBot/internal/domain/automation"
	"ItsBagelBot/internal/domain/rpc/manage"
	flow "ItsBagelBot/pkg/automation"
	"ItsBagelBot/pkg/bus/bustest"
	"ItsBagelBot/pkg/codec"

	"ItsBagelBot/web/console/consoletest"
	"ItsBagelBot/web/console/platform/fabric"
	"ItsBagelBot/web/dashboard/platform/edgepurge"
	"ItsBagelBot/web/dashboard/services"
)

type storedReply string

const (
	nothingStored storedReply = `{}`
	storeOffline  storedReply = `{"error":"offline","code":"unavailable"}`
)

func storedPage(name, configs string) storedReply {
	return storedReply(`{"modules":[{"name":"` + name + `","is_enabled":true,"configs":` + configs + `}]}`)
}

func hydratePage() storedReply {
	return storedPage("channelpoints", `{"rewards":[{"id":"rw-1","title":"Hydrate"}]}`)
}

func hydrateDefinition(reward services.RewardID) domain.Definition {
	params := `{"reward_id":"` + string(reward) + `","title":"Hydrate","cost":5,"on_redeem":"fulfill"}`
	return domain.Definition{
		Version: domain.Version,
		Trigger: domain.Trigger{Type: "reward", Params: codec.RawMessage(params)},
		Actions: []domain.Action{{Type: "chat", Params: codec.RawMessage(`{"text":"Drink up"}`)}},
	}
}

func hydrateRecipes(ids ...string) []domain.Automation {
	rows := []domain.Automation{}
	for _, id := range ids {
		rows = append(rows, domain.Automation{ID: id, Name: id, Enabled: true, Revision: 1, Definition: hydrateDefinition("rw-1")})
	}
	return rows
}

func storedRecipes(t *testing.T, ids ...string) storedReply {
	t.Helper()
	return storedReply(marshal(t, map[string]any{"automations": hydrateRecipes(ids...)}))
}

type recipeRewards struct {
	svc     *services.Services
	replies *consoletest.Replies
}

func newRecipeRewards(t *testing.T, pages, recipes storedReply) recipeRewards {
	t.Helper()
	return newRewardsOnTwitch(t, pages, recipes, nil)
}

func newRewardsOnTwitch(t *testing.T, pages, recipes storedReply, twitch map[string]string) recipeRewards {
	t.Helper()
	nc := bustest.NATS(t)
	svc := rewardClient(nc)
	svc.Fabric = fabric.New(4, "", nil, fabric.DashboardScopes())
	svc.EdgePurger = edgepurge.New(func(context.Context, string) (string, error) { return "", nil }, edgepurge.Zone{}, svc.Log)
	subjects := &svc.Config.Subjects
	subjects.Projector, subjects.Outgress, subjects.Commands = "rpc.projector", "outgress.system", "rpc.commands"
	own := marshal(t, map[string]any{"automation": hydrateRecipes("own")[0]})
	replies := consoletest.NewReplies(nc)
	answers := map[string]string{
		"rpc.commands.move":                      `{"applied":true,"command":{"name":"hydrate","response":"Drink up","is_active":true}}`,
		"rpc.modules.list":                       string(pages),
		"rpc.modules.automation.list":            string(recipes),
		"rpc.modules.automation.get":             own,
		"rpc.modules.automation.set_enabled":     own,
		"rpc.modules.automation.downgrade_alert": `{}`,
		"rpc.modules.automation.delete":          `{"deleted":true}`,
		"rpc.projector.modules.get":              string(storedPage("automations", `{}`)),
		"rpc.projector.commands.get":             `{}`,
		"rpc.outgress.channelpoints.list":        `{"rewards":[{"id":"rw-1","title":"Hydrate","cost":5}]}`,
		"rpc.outgress.channelpoints.create":      `{"reward":{"id":"rw-2","title":"Stretch","cost":5}}`,
		"rpc.outgress.channelpoints.update":      `{"reward":{"id":"rw-1","title":"Hydrate","cost":5}}`,
		"rpc.outgress.channelpoints.delete":      `{}`,
	}
	maps.Copy(answers, twitch)
	for subject, reply := range answers {
		replies.Answer(t, subject, reply)
	}
	replies.AnswerFunc(t, "rpc.modules.automation.upsert", savedAsSent)
	replies.AnswerFunc(t, "rpc.modules.automation.upgrade_alert", savedAsSent)
	return recipeRewards{svc: svc, replies: replies}
}

func savedAsSent(body []byte) string {
	var sent struct {
		Definition codec.RawMessage `json:"definition"`
	}
	_ = codec.Unmarshal(body, &sent)
	return `{"automation":{"id":"own","revision":2,"definition":` + string(sent.Definition) + `}}`
}

func (g recipeRewards) sentToTwitch() string {
	verbs := []string{}
	for _, verb := range []string{"create", "update", "delete"} {
		for range g.replies.Seen("rpc.outgress.channelpoints." + verb) {
			verbs = append(verbs, verb)
		}
	}
	return strings.Join(verbs, ",")
}

type recipeWrites struct{ twitch, storedReward string }

func (g recipeRewards) writes(t *testing.T) recipeWrites {
	t.Helper()
	ids := []string{}
	for _, body := range g.replies.Seen("rpc.modules.automation.upsert") {
		var saved struct {
			Definition domain.Definition `json:"definition"`
		}
		require.NoError(t, codec.Unmarshal([]byte(body), &saved))
		reward, _ := services.ManagedRewardOf(saved.Definition)
		ids = append(ids, reward.RewardID)
	}
	return recipeWrites{twitch: g.sentToTwitch(), storedReward: strings.Join(ids, ",")}
}

func TestNewRecipeRewardsNeedAFreeTitle(t *testing.T) {
	turnedOff := services.SaveFlowInput{Name: "Hydrate", Definition: hydrateDefinition("setup-required")}
	turnedOn, imported := turnedOff, turnedOff
	turnedOn.Enabled, imported.Imported = true, true
	cases := []struct {
		name           string
		pages, recipes storedReply
		input          services.SaveFlowInput
		reason         string
		writes         recipeWrites
	}{
		{"a Channel Points reward has it", hydratePage(), nothingStored, turnedOn, "duplicate_title", recipeWrites{}},
		{"a light has it", storedPage("govee", `{"bindings":[{"device":"lamp","sku":"H1","rewardId":"rw-1"}]}`), nothingStored, turnedOn, "duplicate_title", recipeWrites{}},
		{"a light group has it", storedPage("govee", `{"groups":[{"name":"Desk","rewardId":"rw-1","lights":[{"device":"lamp","sku":"H1"}]}]}`), nothingStored, turnedOn, "duplicate_title", recipeWrites{}},
		{"song requests have it", storedPage("songqueue", `{"redeem":{"rewardId":"rw-1"}}`), nothingStored, turnedOn, "duplicate_title", recipeWrites{}},
		{"the play queue has it", storedPage("queue", `{"rewardId":"rw-1"}`), nothingStored, turnedOn, "duplicate_title", recipeWrites{}},
		{"another recipe has it", nothingStored, storedRecipes(t, "other"), turnedOn, "duplicate_title", recipeWrites{}},
		{"a failed save left it over", nothingStored, nothingStored, turnedOn, "", recipeWrites{"update", "rw-1"}},
		{"a turned off recipe wants a taken one", hydratePage(), nothingStored, turnedOff, "duplicate_title", recipeWrites{}},
		{"an import wants one from Channel Points", hydratePage(), nothingStored, imported, "", recipeWrites{"", "setup-required"}},
		{"an import wants one from another recipe", nothingStored, storedRecipes(t, "other"), imported, "", recipeWrites{"", "setup-required"}},
		{"an import finds it free", nothingStored, nothingStored, imported, "", recipeWrites{"update", "rw-1"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			g := newRecipeRewards(t, c.pages, c.recipes)

			result := services.NewFlowStore(g.svc).Save(t.Context(), "streamer", c.input)

			require.Equal(t, c.reason, result.Error)
			require.Equal(t, c.reason == "", result.OK())
			require.Equal(t, c.writes, g.writes(t))
		})
	}
}

func TestImportsReportWhatTwitchRefuses(t *testing.T) {
	cases := []struct {
		reason string
		reply  storedReply
	}{
		{"duplicate_title", `{"error":"duplicate reward title","code":"conflict"}`},
		{"missing_scope", `{"error":"reconnect required","code":"forbidden","missing_scope":true}`},
		{"not_affiliate", `{"error":"broadcaster not affiliate","code":"forbidden","not_affiliate":true}`},
	}
	for _, c := range cases {
		t.Run(c.reason, func(t *testing.T) {
			nc := bustest.NATS(t)
			bustest.Respond(t, nc, "rpc.modules.automation.list", string(nothingStored))
			bustest.Respond(t, nc, "rpc.outgress.channelpoints.list", string(nothingStored))
			bustest.Respond(t, nc, "rpc.outgress.channelpoints.create", string(c.reply))
			input := services.SaveFlowInput{Name: "Hydrate", Imported: true, Definition: hydrateDefinition("setup-required")}

			result := services.NewFlowStore(rewardClient(nc)).Save(t.Context(), "streamer", input)

			require.Equal(t, c.reason, result.Error)
		})
	}
}

func TestRecipesManageOnlyTheirOwnReward(t *testing.T) {
	own := flow.FlowRef{Layer: "automation", ID: "own"}
	actions := []struct {
		name, verb, notice string
		run                func(context.Context, *services.FlowStore) services.FlowResult
	}{
		{"saving", "update", "reward_shared", func(ctx context.Context, store *services.FlowStore) services.FlowResult {
			return store.Save(ctx, "streamer", ownRecipeAs(hydrateDefinition("rw-1")))
		}},
		{"switching off", "update", "reward_shared", func(ctx context.Context, store *services.FlowStore) services.FlowResult {
			return store.SetEnabled(ctx, "streamer", own, services.FlowToggle{})
		}},
		{"deleting", "delete", "", func(ctx context.Context, store *services.FlowStore) services.FlowResult {
			return store.Delete(ctx, "streamer", own)
		}},
	}
	states := []struct {
		name           string
		pages, recipes storedReply
		sent, notices  int
		ok             bool
	}{
		{"with its own reward", nothingStored, storedRecipes(t, "own"), 1, 0, true},
		{"with a Channel Points reward", hydratePage(), storedRecipes(t, "own"), 0, 1, true},
		{"with a reward another recipe uses", nothingStored, storedRecipes(t, "own", "other"), 0, 1, true},
		{"while the pages are offline", storeOffline, storedRecipes(t, "own"), 0, 0, false},
		{"while the recipes are offline", nothingStored, storeOffline, 0, 0, false},
	}
	for _, action := range actions {
		for _, state := range states {
			t.Run(action.name+" "+state.name, func(t *testing.T) {
				g := newRecipeRewards(t, state.pages, state.recipes)

				result := action.run(t.Context(), services.NewFlowStore(g.svc))

				require.Equal(t, state.ok, result.OK(), result.Error)
				require.Equal(t, strings.Repeat(action.verb, state.sent), g.sentToTwitch())
				require.Equal(t, strings.Repeat(action.notice, state.notices), strings.Join(result.Warnings, ","))
			})
		}
	}
}

func sentHidden(request manage.RewardRequest) bool {
	if request.Reward != nil {
		return !request.Reward.IsEnabled
	}
	return request.IsEnabled != nil && !*request.IsEnabled
}

func (g recipeRewards) hidden(t *testing.T) string {
	t.Helper()
	ids := []string{}
	sent := append(g.replies.Seen("rpc.outgress.channelpoints.create"), g.replies.Seen("rpc.outgress.channelpoints.update")...)
	for _, body := range sent {
		var request manage.RewardRequest
		require.NoError(t, codec.Unmarshal([]byte(body), &request))
		if sentHidden(request) {
			ids = append(ids, cmp.Or(request.RewardID, "new"))
		}
	}
	return strings.Join(ids, ",")
}

func hydrateOn(trigger domain.TriggerType, params codec.RawMessage) domain.Definition {
	definition := hydrateDefinition("rw-1")
	definition.Trigger = domain.Trigger{Type: trigger, Params: params}
	return definition
}

func hydrateCommand() domain.Definition {
	return flow.CommandDefinition(flow.SimpleCommand{Name: "hydrate", Response: "Drink up", Perm: "everyone"})
}

func hydrateTimer() domain.Definition {
	return hydrateOn("timer", codec.RawMessage(`{"interval_s":600}`))
}

func hydrateLinked() domain.Definition {
	return hydrateOn("reward", codec.RawMessage(`{"reward_id":"rw-1","on_redeem":"leave"}`))
}

func ownRecipeAs(definition domain.Definition) services.SaveFlowInput {
	return services.SaveFlowInput{Ref: &flow.FlowRef{Layer: "automation", ID: "own"}, Name: "Hydrate", Enabled: true, Definition: definition}
}

type recipeMove struct{ hidden, title, outcome, notice string }

func (g recipeRewards) move(t *testing.T, result services.FlowResult) recipeMove {
	t.Helper()
	var stored domain.RewardTrigger
	require.NoError(t, codec.Unmarshal(result.Flow.Definition.Trigger.Params, &stored))
	return recipeMove{hidden: g.hidden(t), title: stored.Title, outcome: stored.OnRedeem, notice: strings.Join(result.Warnings, ",")}
}

func TestARecipeHidesTheRewardItMovesAwayFrom(t *testing.T) {
	linked := hydrateOn("reward", codec.RawMessage(`{"reward_id":"rw-9","on_redeem":"leave"}`))
	cases := []struct {
		name  string
		pages storedReply
		saved domain.Definition
		want  recipeMove
	}{
		{"to a linked reward", nothingStored, linked, recipeMove{hidden: "rw-1", outcome: "leave"}},
		{"to a new reward", nothingStored, hydrateOn("reward", codec.RawMessage(`{"reward_id":"setup-required","title":"Stretch","cost":5}`)), recipeMove{hidden: "rw-1", title: "Stretch"}},
		{"to a command", nothingStored, hydrateCommand(), recipeMove{hidden: "rw-1"}},
		{"to an alert", nothingStored, flow.AlertDefinition("follow", "Welcome in"), recipeMove{hidden: "rw-1", notice: "alerts_module_turned_on"}},
		{"to a timer", nothingStored, hydrateTimer(), recipeMove{hidden: "rw-1"}},
		{"to the same reward linked", nothingStored, hydrateLinked(), recipeMove{title: "Hydrate", outcome: "leave"}},
		{"to the same reward linked with the same outcome", nothingStored, hydrateOn("reward", codec.RawMessage(`{"reward_id":"rw-1"}`)), recipeMove{title: "Hydrate", outcome: "fulfill"}},
		{"to the same reward linked while a page uses it", hydratePage(), hydrateLinked(), recipeMove{outcome: "leave"}},
		{"to a new reward with the same title", nothingStored, hydrateDefinition("setup-required"), recipeMove{title: "Hydrate", outcome: "fulfill"}},
		{"while a page uses the reward", hydratePage(), linked, recipeMove{outcome: "leave", notice: "reward_shared"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			g := newRecipeRewards(t, c.pages, storedRecipes(t, "own"))

			result := services.NewFlowStore(g.svc).Save(t.Context(), "streamer", ownRecipeAs(c.saved))

			require.True(t, result.OK(), "%s %s %v", result.Reason, result.Error, result.Issues)
			require.Equal(t, c.want, g.move(t, result))
		})
	}
}

func TestASavedRecipeReportsAnOldRewardThatStaysOn(t *testing.T) {
	cases := []struct {
		name, twitch string
		saved        domain.Definition
		ref          flow.FlowRef
	}{
		{"to a command without the scope", `{"error":"reconnect required","code":"forbidden","missing_scope":true}`, hydrateCommand(), flow.FlowRef{Layer: "command", Name: "hydrate"}},
		{"to a timer Twitch refuses to hide it for", `{"error":"twitch request failed","code":"internal"}`, hydrateTimer(), flow.FlowRef{Layer: "automation", ID: "own"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			hidden := newRecipeRewards(t, nothingStored, storedRecipes(t, "own"))
			kept := newRewardsOnTwitch(t, nothingStored, storedRecipes(t, "own"), map[string]string{"rpc.outgress.channelpoints.update": c.twitch})

			want := services.NewFlowStore(hidden.svc).Save(t.Context(), "streamer", ownRecipeAs(c.saved)).Flow
			result := services.NewFlowStore(kept.svc).Save(t.Context(), "streamer", ownRecipeAs(c.saved))

			require.Equal(t, c.ref, want.Ref)
			require.Equal(t, services.FlowResult{Flow: want, Warnings: []string{"reward_hide_failed"}}, result)
		})
	}
}

func TestAKeptRewardStaysAsEditedOnTwitch(t *testing.T) {
	edited := map[string]string{"rpc.outgress.channelpoints.list": `{"rewards":[{"id":"rw-1","title":"Renamed","cost":900}]}`}
	g := newRewardsOnTwitch(t, nothingStored, storedRecipes(t, "own"), edited)

	result := services.NewFlowStore(g.svc).Save(t.Context(), "streamer", ownRecipeAs(hydrateLinked()))

	require.True(t, result.OK(), result.Error)
	require.Contains(t, strings.Join(g.replies.Seen("rpc.outgress.channelpoints.update"), ""), `"title":"Renamed","cost":900`)
}

func TestOnlyASaveOfTheStoredVersionReachesTwitch(t *testing.T) {
	cases := []struct {
		name, revision string
		saved          domain.Definition
		reason, sent   string
	}{
		{"the stored version", "1", hydrateDefinition("rw-1"), "", "update"},
		{"another version", "7", hydrateDefinition("rw-1"), "conflict", ""},
		{"another version moved to a command", "7", hydrateCommand(), "conflict", ""},
		{"another version moved to an alert", "7", flow.AlertDefinition("follow", "Welcome in"), "conflict", ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			g := newRecipeRewards(t, nothingStored, storedRecipes(t, "own"))
			input := ownRecipeAs(c.saved)
			input.ExpectedRev, input.HasExpectedRev = c.revision, true

			result := services.NewFlowStore(g.svc).Save(t.Context(), "streamer", input)

			require.Equal(t, c.reason, result.Reason, result.Error)
			require.Equal(t, c.sent, g.sentToTwitch())
		})
	}
}

func TestARefusedRecipeSaveChangesNothingOnTwitch(t *testing.T) {
	stretch := hydrateDefinition("rw-9")
	stretch.Conditions = []domain.Condition{{Type: "cooldown", Params: codec.RawMessage(`{"global_s":60,"name":"nap","left_command":"!nap"}`)}}
	neighbor := domain.Automation{ID: "other", Name: "Stretch", Revision: 1, Definition: stretch}
	named := func(name string) services.SaveFlowInput {
		input := ownRecipeAs(hydrateDefinition("rw-1"))
		input.Name = name
		return input
	}
	cooling := func(params string) services.SaveFlowInput {
		definition := hydrateDefinition("rw-1")
		definition.Conditions = []domain.Condition{{Type: "cooldown", Params: codec.RawMessage(params)}}
		return ownRecipeAs(definition)
	}
	running := hydrateDefinition("rw-1")
	running.Actions = []domain.Action{{Type: "run", Params: codec.RawMessage(`{"automation_id":"gone"}`)}}
	added := services.SaveFlowInput{Name: "Posture", Definition: hydrateOn("reward", codec.RawMessage(`{"reward_id":"setup-required","title":"Posture","cost":5}`))}
	full := []string{}
	for i := range domain.MaxAutomationsPerChannel {
		full = append(full, "recipe "+strconv.Itoa(i))
	}
	beside := append(hydrateRecipes("own"), neighbor)
	cases := []struct {
		name   string
		stored []domain.Automation
		input  services.SaveFlowInput
		reason string
		issue  domain.Issue
	}{
		{"a name another recipe has", beside, named("stretch"), "conflict", domain.Issue{Path: "name", Code: "duplicate"}},
		{"a name that is too long", beside, named(strings.Repeat("a", domain.MaxNameLength+1)), "invalid", domain.Issue{Path: "name", Code: "too_long"}},
		{"a time left command another recipe has", beside, cooling(`{"global_s":60,"left_command":"nap"}`), "conflict", domain.Issue{Path: "left_command", Code: "command_exists"}},
		{"a timer another recipe has", beside, cooling(`{"global_s":60,"name":"nap"}`), "conflict", domain.Issue{Path: "cooldown_name", Code: "timer_exists"}},
		{"a step that runs a deleted recipe", beside, ownRecipeAs(running), "invalid", domain.Issue{Path: "actions[0].params.automation_id", Code: "unknown_automation"}},
		{"one recipe too many", hydrateRecipes(full...), added, "invalid", domain.Issue{Code: "too_many"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			g := newRecipeRewards(t, nothingStored, storedReply(marshal(t, map[string]any{"automations": c.stored})))

			result := services.NewFlowStore(g.svc).Save(t.Context(), "streamer", c.input)

			require.Equal(t, c.reason, result.Reason, result.Error)
			require.Equal(t, []domain.Issue{c.issue}, result.Issues)
			require.Empty(t, g.sentToTwitch())
		})
	}
}

type editorPush struct{ reason, sent, hidden string }

func TestUpdatingARewardFromTheEditor(t *testing.T) {
	cases := []struct {
		name    string
		pages   storedReply
		enabled bool
		title   string
		want    editorPush
	}{
		{"its own reward", nothingStored, true, "Hydrate", editorPush{sent: "update"}},
		{"its own reward while the recipe is off", nothingStored, false, "Hydrate", editorPush{sent: "update", hidden: "rw-1"}},
		{"a Channel Points reward", hydratePage(), true, "Hydrate", editorPush{reason: "duplicate_title"}},
		{"a Channel Points reward under a new title", hydratePage(), true, "Stretch", editorPush{sent: "create"}},
		{"a new title while the recipe is off", hydratePage(), false, "Stretch", editorPush{sent: "create", hidden: "new"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			recipe := hydrateRecipes("own")[0]
			recipe.Enabled = c.enabled
			stored := map[string]string{"rpc.modules.automation.get": marshal(t, map[string]any{"automation": recipe})}
			g := newRewardsOnTwitch(t, c.pages, storedRecipes(t, "own"), stored)
			owner := services.RewardOwner{UserID: "streamer", RecipeID: "own"}

			_, reason, err := g.svc.SaveManagedReward(t.Context(), owner, services.ManagedReward{RewardID: "rw-1", Title: c.title, Cost: 5})

			require.NoError(t, err)
			require.Equal(t, c.want, editorPush{reason: reason, sent: g.sentToTwitch(), hidden: g.hidden(t)})
		})
	}
}

func TestAnAlertSavedAsARewardRecipe(t *testing.T) {
	cases := []struct {
		name     string
		enabled  bool
		reward   services.RewardID
		revision string
		want     editorPush
		stored   string
	}{
		{"switched off", false, "rw-1", "", editorPush{sent: "update", hidden: "rw-1"}, "rw-1"},
		{"switched on with a reward still to create", true, "setup-required", "", editorPush{sent: "update"}, "rw-1"},
		{"over another version of the alert", true, "rw-1", "7", editorPush{reason: "conflict"}, ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			g := newRecipeRewards(t, nothingStored, nothingStored)
			input := services.SaveFlowInput{Ref: &flow.FlowRef{Layer: "alert", Alert: "follow"}, Name: "Hydrate", Enabled: c.enabled, Definition: hydrateDefinition(c.reward), ConfirmUpgrade: true}
			input.ExpectedRev, input.HasExpectedRev = c.revision, c.revision != ""

			result := services.NewFlowStore(g.svc).Save(t.Context(), "streamer", input)

			saved, _ := services.ManagedRewardOf(result.Flow.Definition)
			require.Equal(t, c.want, editorPush{reason: result.Reason, sent: g.sentToTwitch(), hidden: g.hidden(t)}, result.Error)
			require.Equal(t, c.stored, saved.RewardID)
			require.Empty(t, g.replies.Seen("rpc.modules.automation.upsert"))
		})
	}
}

func TestLinkedRewardsNeedNoLookup(t *testing.T) {
	g := newRecipeRewards(t, nothingStored, nothingStored)
	linked := domain.Definition{Trigger: domain.Trigger{Type: "reward", Params: codec.RawMessage(`{"reward_id":"rw-1"}`)}}

	reason, err := g.svc.DeleteManagedReward(t.Context(), services.RewardOwner{UserID: "streamer", RecipeID: "own"}, linked)

	require.NoError(t, err)
	require.Empty(t, reason+g.sentToTwitch())
	require.Empty(t, g.replies.Seen("rpc.modules.list"))
}
