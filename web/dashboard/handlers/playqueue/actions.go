// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package playqueue

import (
	"cmp"
	"context"
	"errors"
	"net/http"
	"slices"
	"strconv"
	"strings"

	"go.laravel.com/web"

	drawrpc "ItsBagelBot/internal/domain/rpc/draw"
	"ItsBagelBot/internal/domain/validate"
	"ItsBagelBot/pkg/catalog"
	"ItsBagelBot/pkg/codec"
	"ItsBagelBot/pkg/playqueue"

	"ItsBagelBot/web/console/platform/forms"
	"ItsBagelBot/web/console/platform/rpc"
	"ItsBagelBot/web/dashboard/handlers/channelpoints"
	"ItsBagelBot/web/dashboard/handlers/commands"
	"ItsBagelBot/web/dashboard/handlers/viewers"
	"ItsBagelBot/web/dashboard/services"
)

const rewardPrompt = "Move up the play queue. Type !join in chat first."

var actions = map[string]func(*web.Request) *web.Response{
	"open":         act("open", command(drawrpc.VerbQueueOpen)),
	"close":        act("close", command(drawrpc.VerbQueueClose)),
	"next":         act("next", command(drawrpc.VerbQueueNext)),
	"rotate":       act("rotate", command(drawrpc.VerbQueueRotate)),
	"pick":         act("pick", command(drawrpc.VerbQueuePick)),
	"add":          act("add", add),
	"remove":       act("remove", command(drawrpc.VerbQueueRemove)),
	"move":         act("move", command(drawrpc.VerbQueueMove)),
	"shuffle":      act("shuffle", command(drawrpc.VerbQueueShuffle)),
	"clear":        act("clear", command(drawrpc.VerbQueueClear)),
	"block":        act("block", block),
	"unblock":      act("unblock", unblock),
	"saveReward":   act("reward", saveReward),
	"deleteReward": act("reward_delete", deleteReward),
}

func act(op string, run commands.ModuleMutation) func(*web.Request) *web.Response {
	return commands.ModuleAction(catalog.ModQueue, op, run, commands.ModuleActionOpts{})
}

func whole(form forms.Form, name string) (int, bool) {
	raw := form.Text(name)
	if raw == "" {
		return 0, true
	}
	value, err := strconv.Atoi(raw)
	return value, err == nil && value >= 0
}

func requestOf(call commands.ModuleCall) (drawrpc.QueueRequest, bool) {
	seconds, secondsOK := whole(call.Form, "seconds")
	count, countOK := whole(call.Form, "count")
	spot, spotOK := whole(call.Form, "spot")
	return drawrpc.QueueRequest{
		UserID: call.UserID, ActorID: call.Session.UserID, ActorName: call.Session.DisplayName,
		Access: call.Form.Text("access"), Players: call.Form.All("player"), Name: call.Form.Text("name"),
		Seconds: seconds, Count: count, Spot: int64(spot),
	}, secondsOK && countOK && spotOK
}

func command(verb string) commands.ModuleMutation {
	return func(call commands.ModuleCall) (commands.ModuleOutcome, error) {
		request, valid := requestOf(call)
		if !valid {
			return commands.ModuleOutcome{Invalid: true}, nil
		}
		return run(call, verb, request)
	}
}

func run(call commands.ModuleCall, verb string, request drawrpc.QueueRequest) (commands.ModuleOutcome, error) {
	ctx, svc := call.Request.Context(), services.From(call.Request.Context())
	err := svc.CommandPlayQueue(ctx, verb, request)
	var refused *services.DrawRefusal
	if errors.As(err, &refused) && refused.Reason != "" {
		return refusal(refused.Reason, currentLine(ctx, svc, call.UserID)), nil
	}
	if err != nil {
		return commands.ModuleOutcome{}, err
	}
	return commands.ModuleOutcome{Detail: cmp.Or(strings.Join(request.Players, ","), request.Player), Payload: map[string]any{"line": currentLine(ctx, svc, call.UserID)}}, nil
}

func refusal(reason string, line any) commands.ModuleOutcome {
	return commands.ModuleOutcome{Refusal: &commands.ModuleRefusal{
		Status: http.StatusConflict, Data: map[string]any{"ok": false, "reason": reason, "line": line},
	}}
}

func add(call commands.ModuleCall) (commands.ModuleOutcome, error) {
	request, valid := requestOf(call)
	if !valid {
		return commands.ModuleOutcome{Invalid: true}, nil
	}
	request.Players = nil
	if request.Name != "" && request.Name[0] == '@' {
		viewer, status := viewers.Find(call.Request.Context(), services.From(call.Request.Context()), request.Name)
		if status != http.StatusOK {
			return refusal(missingReason(status), nil), nil
		}
		request.Player, request.Login, request.Name = viewer.ID, viewer.Login, viewer.Name
	}
	return run(call, drawrpc.VerbQueueAdd, request)
}

func missingReason(status int) string {
	if status == http.StatusNotFound {
		return "missing"
	}
	return "lookup"
}

func editBlocked(ctx context.Context, userID string, edit func([]playqueue.BlockedViewer) []playqueue.BlockedViewer) (commands.ModuleOutcome, error) {
	err := services.From(ctx).EditModuleConfig(ctx, userID, catalog.ModQueue, func(stored codec.RawMessage) (map[string]any, error) {
		rules, _ := playqueue.ParseSettings(stored)
		return map[string]any{"blocked": edit(append([]playqueue.BlockedViewer{}, rules.Blocked...))}, nil
	})
	switch rpc.CodeOf(err) {
	case rpc.CodeConflict:
		return refusal("changed", nil), nil
	case rpc.CodeInvalid:
		return refusal("list_full", nil), nil
	}
	return commands.ModuleOutcome{}, err
}

func sameViewer(id playqueue.ViewerID) func(playqueue.BlockedViewer) bool {
	return func(viewer playqueue.BlockedViewer) bool { return viewer.ID == id }
}

func unknownID(viewer playqueue.BlockedViewer) bool {
	id, err := strconv.ParseUint(string(viewer.ID), 10, 64)
	return err != nil || validate.UserID(id) != nil
}

func blockTargets(call commands.ModuleCall) ([]playqueue.BlockedViewer, string) {
	if typed := call.Form.Text("name"); typed != "" {
		viewer, status := viewers.Find(call.Request.Context(), services.From(call.Request.Context()), typed)
		if status != http.StatusOK {
			return nil, missingReason(status)
		}
		return []playqueue.BlockedViewer{{ID: playqueue.ViewerID(viewer.ID), Name: viewer.Name}}, ""
	}
	var targets []playqueue.BlockedViewer
	err := codec.Unmarshal([]byte(call.Form.Text("entries")), &targets)
	if err != nil || slices.ContainsFunc(targets, unknownID) {
		return nil, "invalid"
	}
	return targets, ""
}

func withBlocked(list, added []playqueue.BlockedViewer) []playqueue.BlockedViewer {
	for _, viewer := range added {
		if !slices.ContainsFunc(list, sameViewer(viewer.ID)) {
			list = append(list, playqueue.BlockedViewer{ID: viewer.ID, Name: viewers.StoredName(viewer.Name)})
		}
	}
	return list
}

func block(call commands.ModuleCall) (commands.ModuleOutcome, error) {
	targets, reason := blockTargets(call)
	if reason != "" {
		return refusal(reason, nil), nil
	}
	outcome, err := editBlocked(call.Request.Context(), call.UserID, func(list []playqueue.BlockedViewer) []playqueue.BlockedViewer {
		return withBlocked(list, targets)
	})
	if err != nil || outcome.Refusal != nil {
		return outcome, err
	}
	return removeBlocked(call, targets)
}

func removeBlocked(call commands.ModuleCall, blocked []playqueue.BlockedViewer) (commands.ModuleOutcome, error) {
	players := make([]string, len(blocked))
	for i, viewer := range blocked {
		players[i] = string(viewer.ID)
	}
	outcome, err := run(call, drawrpc.VerbQueueRemove, drawrpc.QueueRequest{UserID: call.UserID, ActorID: call.Session.UserID, Players: players})
	if outcome.Refusal == nil {
		return outcome, err
	}
	return commands.ModuleOutcome{Detail: strings.Join(players, ","), Payload: map[string]any{"line": outcome.Refusal.Data["line"]}}, nil
}

func unblock(call commands.ModuleCall) (commands.ModuleOutcome, error) {
	target := playqueue.ViewerID(call.Form.Text("player"))
	return editBlocked(call.Request.Context(), call.UserID, func(list []playqueue.BlockedViewer) []playqueue.BlockedViewer {
		return slices.DeleteFunc(list, sameViewer(target))
	})
}

func storedReward(ctx context.Context, userID string) (services.RewardID, error) {
	rows, err := services.From(ctx).ListModulesForEditing(ctx, userID)
	return services.RewardID(rulesOf(rows).RewardID), err
}

func persistReward(ctx context.Context, userID, rewardID string) error {
	return services.From(ctx).PatchModuleConfig(ctx, userID, catalog.ModQueue, map[string]any{"rewardId": rewardID})
}

func rewardOutcome(failure *services.RewardFailure, detail string, err error) (commands.ModuleOutcome, error) {
	if err != nil || failure == nil {
		return commands.ModuleOutcome{Detail: detail}, err
	}
	status, body := failure.Refusal()
	return commands.ModuleOutcome{Refusal: &commands.ModuleRefusal{Status: status, Data: body}}, nil
}

func shownRewardFailure(form forms.Form, stored services.RewardID) *services.RewardFailure {
	shown := services.RewardID(strings.TrimSpace(form.Text("reward_id")))
	if shown == "" || shown == stored {
		return nil
	}
	return &services.RewardFailure{Code: rpc.CodeNotFound}
}

func saveReward(call commands.ModuleCall) (commands.ModuleOutcome, error) {
	draft, message := channelpoints.ParseRewardCore(call.Form.Text)
	if message != "" {
		return commands.ModuleOutcome{Refusal: &commands.ModuleRefusal{Status: http.StatusBadRequest, Data: map[string]any{"ok": false, "error": message}}}, nil
	}
	ctx := call.Request.Context()
	existing, err := storedReward(ctx, call.UserID)
	if err != nil {
		return commands.ModuleOutcome{}, err
	}
	if replaced := shownRewardFailure(call.Form, existing); replaced != nil {
		return rewardOutcome(replaced, "", nil)
	}
	save := services.RewardSave{
		Draft:  services.RewardSaveDraft{Title: draft.Title, Cost: float64(draft.Cost), Color: draft.Color, Cooldown: float64(draft.Cooldown)},
		Prompt: rewardPrompt, ExistingID: existing, Flags: services.RewardFlags{SkipUserInput: true},
	}
	failure, err := services.From(ctx).SaveRewardFlow(ctx, call.UserID, save, func(reward services.MirroredReward) error {
		return persistReward(ctx, call.UserID, reward.RewardID)
	})
	return rewardOutcome(failure, draft.Title, err)
}

func deleteReward(call commands.ModuleCall) (commands.ModuleOutcome, error) {
	ctx := call.Request.Context()
	existing, err := storedReward(ctx, call.UserID)
	if err != nil || existing == "" {
		return commands.ModuleOutcome{}, err
	}
	if replaced := shownRewardFailure(call.Form, existing); replaced != nil {
		return rewardOutcome(replaced, "", nil)
	}
	failure, err := services.From(ctx).DeleteRemoteReward(ctx, call.UserID, existing)
	if err == nil && failure == nil {
		err = persistReward(ctx, call.UserID, "")
	}
	return rewardOutcome(failure, string(existing), err)
}
