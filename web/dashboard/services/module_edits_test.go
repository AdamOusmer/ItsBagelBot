// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package services_test

import (
	"cmp"
	"context"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"

	gossiprpc "ItsBagelBot/internal/domain/rpc/gossip"
	modulesrpc "ItsBagelBot/internal/domain/rpc/modules"
	contract "ItsBagelBot/internal/domain/rpc/projection"
	"ItsBagelBot/pkg/catalog"
	"ItsBagelBot/pkg/codec"

	"ItsBagelBot/web/console/consoletest"
	"ItsBagelBot/web/console/platform/rpc"
	"ItsBagelBot/web/dashboard/services"
)

func modulesHolding(t *testing.T, state contract.ModuleView, names ...string) string {
	t.Helper()
	lights, groups, rewards, timers := []any{}, []any{}, []any{}, []any{}
	for _, name := range names {
		light := map[string]any{"device": name, "sku": "H1", "rewardId": "light-" + name, "reward": map[string]any{"title": name}}
		lights = append(lights, light)
		groups = append(groups, map[string]any{"name": name, "rewardId": "group-" + name, "reward": map[string]any{"title": name}, "lights": []any{light}})
		rewards = append(rewards, map[string]any{"id": "reward-" + name, "title": name})
		timers = append(timers, map[string]any{"id": "timer-" + name, "message": name})
	}
	rows := []contract.ModuleView{}
	for module, configs := range map[string]any{
		"govee":         map[string]any{"bindings": lights, "groups": groups},
		"channelpoints": map[string]any{"rewards": rewards},
		"timers":        map[string]any{"timers": timers},
		"raffle":        map[string]any{},
	} {
		row := state
		row.Name, row.Configs = module, codec.RawMessage(marshal(t, configs))
		rows = append(rows, row)
	}
	return marshal(t, map[string]any{"modules": rows})
}

func servicesWithLaterEdits(t *testing.T, savesByOthers int) (*services.Services, *consoletest.Replies) {
	t.Helper()
	svc, nc := projectionServices(t)
	subjects := &svc.Config.Subjects
	subjects.OutgressRPC, subjects.Outgress, subjects.GoveeKey = "rpc.outgress", "outgress.system", "rpc.govee"
	replies := consoletest.NewReplies(nc)
	latest := modulesHolding(t, contract.ModuleView{Revision: 4}, "first", "later")
	newest := modulesHolding(t, contract.ModuleView{Revision: 5}, "first", "later", "newest")
	replies.AnswerFunc(t, "modules.list", func([]byte) string {
		if len(replies.Seen("modules.patch")) == 0 {
			return latest
		}
		return newest
	})
	replies.AnswerFunc(t, "modules.patch", func([]byte) string {
		if len(replies.Seen("modules.patch")) <= savesByOthers {
			return `{"conflict":true,"rev":5}`
		}
		return `{}`
	})
	for subject, reply := range map[string]string{
		"projector.modules.get":             modulesHolding(t, contract.ModuleView{IsEnabled: true, Revision: 3}, "first"),
		"projector.modules.replace":         `{}`,
		"rpc.govee.status":                  `{"present":true}`,
		"rpc.outgress.channelpoints.list":   `{}`,
		"rpc.outgress.channelpoints.create": `{"reward":{"id":"created","title":"Fresh","cost":5}}`,
		"rpc.outgress.channelpoints.update": `{"reward":{"title":"Fresh","cost":5}}`,
		"rpc.outgress.channelpoints.delete": `{}`,
	} {
		replies.Answer(t, subject, reply)
	}
	return svc, replies
}

type savedEntry struct {
	ID       string `json:"id"`
	RewardID string `json:"rewardId"`
	Title    string `json:"title"`
	Message  string `json:"message"`
	Reward   struct {
		Title string `json:"title"`
	} `json:"reward"`
}

func (e savedEntry) label() string {
	return cmp.Or(e.ID, e.RewardID) + "=" + cmp.Or(e.Title, e.Message, e.Reward.Title)
}

type savedLists map[string][]string

type savedModule struct {
	enabled  bool
	revision *int
	lists    savedLists
}

func savedModules(t *testing.T, replies *consoletest.Replies) []savedModule {
	t.Helper()
	saved := []savedModule{}
	for _, body := range replies.Seen("modules.patch") {
		var request modulesrpc.DashboardRequest
		require.NoError(t, codec.Unmarshal([]byte(body), &request))
		var configs map[string][]savedEntry
		require.NoError(t, codec.Unmarshal(request.Configs, &configs))
		lists := savedLists{}
		for name, entries := range configs {
			for _, entry := range entries {
				lists[name] = append(lists[name], entry.label())
			}
		}
		saved = append(saved, savedModule{enabled: request.IsEnabled, revision: request.ExpectedRev, lists: lists})
	}
	return saved
}

func twitchChanges(replies *consoletest.Replies) int {
	changes := 0
	for _, verb := range []string{"create", "update", "delete"} {
		changes += len(replies.Seen("rpc.outgress.channelpoints." + verb))
	}
	return changes
}

func rewardOutcome(failure *services.RewardFailure, err error) error {
	if failure != nil {
		return rpc.Refusal(fmt.Sprintf("refused: %+v", *failure), failure.Code)
	}
	return err
}

type moduleEdit func(context.Context, *services.Services) error

const editedAccount = "streamer"

var (
	freshDraft   = services.RewardDraft{RewardCore: services.RewardCore{Title: "Fresh", Cost: 5, OnRedeem: "fulfill"}}
	storedLights = []string{"light-first=first", "light-later=later"}
	storedGroups = []string{"group-first=first", "group-later=later"}
	switchedOff  = []savedModule{{lists: savedLists{}}}
)

func savedOn(revision int, lists savedLists) savedModule {
	return savedModule{revision: &revision, lists: lists}
}

func onLatest(lists savedLists) []savedModule {
	return []savedModule{savedOn(4, lists)}
}

func rewardsOnLatestThenNewest(latest, newest []string) []savedModule {
	return []savedModule{savedOn(4, savedLists{"rewards": latest}), savedOn(5, savedLists{"rewards": newest})}
}

func saveLight(device string, linked services.RewardID) moduleEdit {
	return func(ctx context.Context, svc *services.Services) error {
		return rewardOutcome(svc.GoveeStore(editedAccount).SaveReward(ctx, gossiprpc.GoveeDevice{Device: device, SKU: "H1"}, linked, freshDraft))
	}
}

func unlinkLight(device string, linked services.RewardID) moduleEdit {
	return func(ctx context.Context, svc *services.Services) error {
		return rewardOutcome(svc.GoveeStore(editedAccount).DeleteReward(ctx, device, &linked))
	}
}

func saveGroup(id services.RewardID) moduleEdit {
	return func(ctx context.Context, svc *services.Services) error {
		group := services.GoveeGroupInput{RewardID: string(id), Name: "first", Lights: []services.GoveeLight{{Device: "first", SKU: "H1"}}}
		return rewardOutcome(svc.GoveeStore(editedAccount).SaveGroup(ctx, group, freshDraft))
	}
}

func removeGroup(id string) moduleEdit {
	return func(ctx context.Context, svc *services.Services) error {
		return rewardOutcome(svc.GoveeStore(editedAccount).DeleteGroup(ctx, id))
	}
}

func saveTimer(id string) moduleEdit {
	return func(ctx context.Context, svc *services.Services) error {
		return svc.UpdateTimer(ctx, editedAccount, services.TimerEdit{Draft: services.TimerDef{ID: id, Message: "Fresh"}})
	}
}

func switchTimer(id string) moduleEdit {
	return func(ctx context.Context, svc *services.Services) error {
		return svc.SetTimerEnabled(ctx, editedAccount, id, false)
	}
}

var moduleEdits = []struct {
	name  string
	edit  moduleEdit
	saves []savedModule
}{
	{"saving a light", saveLight("first", "light-first"), onLatest(savedLists{"bindings": {"light-later=later", "light-first=Fresh"}, "groups": storedGroups})},
	{"linking a light", saveLight("new", ""), onLatest(savedLists{"bindings": {"light-first=first", "light-later=later", "created=Fresh"}, "groups": storedGroups})},
	{"unlinking a light", unlinkLight("first", "light-first"), onLatest(savedLists{"bindings": {"light-later=later"}, "groups": storedGroups})},
	{"unlinking a light linked later", unlinkLight("later", "light-later"), onLatest(savedLists{"bindings": {"light-first=first"}, "groups": storedGroups})},
	{"saving a light group", saveGroup("group-first"), onLatest(savedLists{"bindings": storedLights, "groups": {"group-first=Fresh", "group-later=later"}})},
	{"saving a light group added later", saveGroup("group-later"), onLatest(savedLists{"bindings": storedLights, "groups": {"group-first=first", "group-later=Fresh"}})},
	{"adding a light group", saveGroup(""), onLatest(savedLists{"bindings": storedLights, "groups": {"group-first=first", "group-later=later", "created=Fresh"}})},
	{"removing a light group", removeGroup("group-first"), onLatest(savedLists{"bindings": storedLights, "groups": {"group-later=later"}})},
	{"removing a light group added later", removeGroup("group-later"), onLatest(savedLists{"bindings": storedLights, "groups": {"group-first=first"}})},
	{"switching the lights off", func(ctx context.Context, svc *services.Services) error {
		return svc.GoveeStore(editedAccount).SetEnabled(ctx, false)
	}, switchedOff},
	{"switching off the games of a module", func(ctx context.Context, svc *services.Services) error {
		return svc.DisableChildren(ctx, editedAccount, catalog.ModLoyalty)
	}, switchedOff},
	{"adding a reward", func(ctx context.Context, svc *services.Services) error {
		result, err := svc.CreateReward(ctx, editedAccount, services.Reward{Title: "Fresh"})
		return rewardOutcome(result.Failure, err)
	}, rewardsOnLatestThenNewest(
		[]string{"reward-first=first", "reward-later=later", "created=Fresh"},
		[]string{"reward-first=first", "reward-later=later", "reward-newest=newest", "created=Fresh"},
	)},
	{"saving a reward", func(ctx context.Context, svc *services.Services) error {
		result, err := svc.UpdateReward(ctx, editedAccount, services.Reward{ID: "reward-first", Title: "Fresh"})
		return rewardOutcome(result.Failure, err)
	}, rewardsOnLatestThenNewest(
		[]string{"reward-first=Fresh", "reward-later=later"},
		[]string{"reward-first=Fresh", "reward-later=later", "reward-newest=newest"},
	)},
	{"deleting a reward", func(ctx context.Context, svc *services.Services) error {
		result, err := svc.DeleteReward(ctx, editedAccount, "reward-first")
		return rewardOutcome(result.Failure, err)
	}, rewardsOnLatestThenNewest([]string{"reward-later=later"}, []string{"reward-later=later", "reward-newest=newest"})},
	{"adding a timer", func(ctx context.Context, svc *services.Services) error {
		return svc.CreateTimer(ctx, editedAccount, services.TimerDef{ID: "timer-new", Message: "Fresh"}, false)
	}, onLatest(savedLists{"timers": {"timer-first=first", "timer-later=later", "timer-new=Fresh"}})},
	{"saving a timer", saveTimer("timer-first"), onLatest(savedLists{"timers": {"timer-first=Fresh", "timer-later=later"}})},
	{"switching a timer", switchTimer("timer-first"), onLatest(savedLists{"timers": {"timer-first=first", "timer-later=later"}})},
	{"deleting a timer", func(ctx context.Context, svc *services.Services) error {
		return svc.DeleteTimer(ctx, editedAccount, "timer-first")
	}, onLatest(savedLists{"timers": {"timer-later=later"}})},
}

func TestModuleEditsKeepLaterChanges(t *testing.T) {
	for _, c := range moduleEdits {
		for _, others := range []struct {
			name  string
			saves int
		}{
			{"on the latest settings", 0},
			{"while somebody else saves", 1},
			{"while others keep saving", 2},
		} {
			t.Run(c.name+" "+others.name, func(t *testing.T) {
				svc, replies := servicesWithLaterEdits(t, others.saves)
				refused := others.saves >= len(c.saves)

				err := c.edit(t.Context(), svc)

				require.Equal(t, refused, err != nil, err)
				require.Equal(t, refused, rpc.CodeOf(err) == rpc.CodeConflict, err)
				sent := c.saves[:min(len(c.saves), others.saves+1)]
				require.Equal(t, sent, savedModules(t, replies))
				require.LessOrEqual(t, twitchChanges(replies), 1)
			})
		}
	}
}

func TestEditsOfRemovedEntriesAreNotSaved(t *testing.T) {
	for _, c := range []struct {
		name string
		edit moduleEdit
	}{
		{"saving a timer", saveTimer("timer-gone")},
		{"switching a timer", switchTimer("timer-gone")},
		{"saving a light", saveLight("gone", "light-gone")},
		{"saving a light linked again since", saveLight("first", "light-gone")},
		{"unlinking a light linked again since", unlinkLight("first", "light-gone")},
		{"saving a light group", saveGroup("group-gone")},
	} {
		t.Run(c.name, func(t *testing.T) {
			svc, replies := servicesWithLaterEdits(t, 0)

			err := c.edit(t.Context(), svc)

			require.Equal(t, rpc.CodeNotFound, rpc.CodeOf(err), err)
			require.Empty(t, savedModules(t, replies))
			require.Zero(t, twitchChanges(replies))
		})
	}
}
