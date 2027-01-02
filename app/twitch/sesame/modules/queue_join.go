// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package modules

import (
	"context"
	"strconv"
	"strings"
	"time"

	"ItsBagelBot/app/twitch/sesame/engine/draw"
	"ItsBagelBot/app/twitch/sesame/engine/eligibility"
	"ItsBagelBot/app/twitch/sesame/module"
	"ItsBagelBot/internal/domain/i18n"
	"ItsBagelBot/internal/moderation"
	"ItsBagelBot/pkg/playqueue"

	"go.uber.org/zap"
)

func (h queueHost) viewer() playqueue.ViewerID { return playqueue.ViewerID(h.c.Env.ChatterUserID) }

func (h queueHost) join(ctx context.Context, args string, emit module.Emit) error {
	if h.viewer() == "" {
		return nil
	}
	spot, err := h.d.Queue.Spot(ctx, h.c.BroadcasterID, h.viewer())
	if err != nil {
		return err
	}
	request, refusal := h.admit(ctx, spot, h.cfg.Note(args))
	if refusal != "" {
		h.say(emit, refusal)
		return nil
	}
	result, err := h.d.Queue.Join(ctx, h.c.BroadcasterID, request)
	if err != nil {
		return err
	}
	h.say(emit, h.joinAnswer(result, spot.State, request.Entry.Note != ""))
	return nil
}

func (h queueHost) admit(ctx context.Context, spot playqueue.Spot, note string) (playqueue.JoinRequest, string) {
	env, standing := h.c.Env, queueStanding(h.c.Chatter())
	request := playqueue.JoinRequest{
		Entry: playqueue.Entry{ID: h.viewer(), Login: env.ChatterUserLogin, Name: env.ChatterName(), Note: note, Standing: standing},
		Seat:  h.cfg.Seat(standing), Limits: h.cfg.Limits(), Now: h.now,
	}
	if _, hit := moderation.CheckFloor(note); hit {
		return request, h.render("", "queue.join.note_refused")
	}
	if spot.Playing || spot.Position > 0 {
		return request, ""
	}
	if refusal := h.closedTo(spot.State, note); refusal != "" {
		return request, refusal
	}
	standing, refusal := h.qualify(ctx, h.cfg.EffectiveAccess(spot.Access))
	request.Entry.Standing, request.Seat = standing, h.cfg.Seat(standing)
	return request, refusal
}

func (h queueHost) closedTo(state playqueue.State, note string) string {
	switch {
	case h.cfg.Blocks(h.viewer()):
		return h.render("", "queue.join.blocked")
	case !state.Accepting(h.now):
		return h.render("", "queue.join.closed")
	case h.cfg.Notes == playqueue.NotesRequired && note == "":
		return h.render("", "queue.join.note", "prompt", orDefault(h.cfg.NotePrompt, i18n.T(h.c.Locale, "queue.join.prompt")))
	}
	return ""
}

func queueStanding(role module.Role) playqueue.Standing {
	switch {
	case role.Allows(module.RoleModerator):
		return playqueue.Moderator
	case role.Allows(module.RoleVIP):
		return playqueue.VIP
	case role.Allows(module.RoleSubscriber):
		return playqueue.Subscriber
	}
	return playqueue.Viewer
}

func (h queueHost) qualify(ctx context.Context, access playqueue.Access) (playqueue.Standing, string) {
	standing := queueStanding(h.c.Chatter())
	if !access.Allows(max(standing, playqueue.Follower)) {
		return standing, h.render("", "queue.join.access") + " " + h.accessLine(access)
	}
	if standing > playqueue.Viewer {
		return standing, ""
	}
	rules := eligibility.Rules{
		FollowersOnly: access == playqueue.AccessFollowers, MinFollowDays: int(h.cfg.FollowDays), MinAccountDays: int(h.cfg.AccountDays),
	}
	verdict, err := h.check(ctx, rules)
	switch {
	case err != nil:
		h.d.Log.Warn("queue: viewer check failed", h.c.BID(), zap.Error(err))
		return standing, h.render("", eligibilityLookupFailed)
	case !verdict.Pass:
		return standing, h.eligibilityRefusal(verdict)
	case rules.FollowersOnly || rules.MinFollowDays > 0 || h.prefersFollower(ctx):
		return playqueue.Follower, ""
	}
	return standing, ""
}

func (h queueHost) prefersFollower(ctx context.Context) bool {
	if h.cfg.Priority != playqueue.PriorityFollowers {
		return false
	}
	verdict, err := h.check(ctx, eligibility.Rules{FollowersOnly: true})
	return err == nil && verdict.Pass
}

func (h queueHost) check(ctx context.Context, rules eligibility.Rules) (draw.Verdict, error) {
	id, _ := strconv.ParseUint(h.c.Env.ChatterUserID, 10, 64)
	return h.d.Eligibility.Check(ctx, rules, eligibility.Member{Channel: h.c.BroadcasterID, Viewer: id})
}

func (h queueHost) accessLine(access playqueue.Access) string {
	return h.render("", "queue.access", "who", i18n.T(h.c.Locale, "queue.access."+string(access)))
}

var queueRefusals = map[playqueue.JoinOutcome]replyKey{
	playqueue.AlreadyPlaying: "queue.playing",
	playqueue.QueueClosed:    "queue.join.closed",
	playqueue.QueueFull:      "queue.join.full",
	playqueue.GamesUsed:      "queue.join.games",
	playqueue.Resting:        "queue.join.resting",
}

func (h queueHost) joinAnswer(result playqueue.JoinResult, state playqueue.State, noted bool) string {
	place := queuePlace{position: result.Position, total: result.Total, state: state}
	switch {
	case result.Outcome == playqueue.Joined:
		return h.placed(place, h.cfg.JoinMessage, "queue.join.ok")
	case result.Outcome == playqueue.AlreadyWaiting && noted:
		return h.placed(place, "", "queue.join.noted")
	case result.Outcome == playqueue.AlreadyWaiting:
		return h.placed(place, h.cfg.AlreadyMessage, "queue.join.already")
	}
	return h.render("", queueRefusals[result.Outcome],
		"count", i64(result.Total), "limit", strconv.Itoa(int(h.cfg.MaxGames)), "wait", i18n.CompactDuration(h.c.Locale, result.RestLeft))
}

type queuePlace struct {
	position int64
	total    int64
	state    playqueue.State
}

func (h queueHost) wait(place queuePlace) (time.Duration, bool) {
	return h.cfg.Wait(playqueue.Progress{Position: place.position, CalledAt: place.state.CalledAt, Now: h.now})
}

func (h queueHost) placed(place queuePlace, override string, key replyKey) string {
	wait, known := h.wait(place)
	compact := i18n.CompactDuration(h.c.Locale, wait)
	if override == "" && h.cfg.Order == playqueue.OrderRandom {
		key = "queue.draw.in"
	}
	line := h.render(override, key, "pos", i64(place.position), "count", i64(place.total), "wait", compact)
	switch {
	case override != "" || !known:
		return line
	case wait == 0:
		return line + " " + h.render("", "queue.wait.next")
	}
	return line + " " + h.render("", "queue.wait", "wait", compact)
}

func (h queueHost) leave(ctx context.Context, _ string, emit module.Emit) error {
	if h.viewer() == "" {
		return nil
	}
	removed, err := h.d.Queue.Remove(ctx, h.c.BroadcasterID, h.now, h.viewer())
	if err != nil {
		return err
	}
	if !removed {
		h.reply(emit, "", "queue.leave.not_in")
		return nil
	}
	h.reply(emit, h.cfg.LeaveMessage, "queue.leave.ok")
	return nil
}

func (h queueHost) position(ctx context.Context, _ string, emit module.Emit) error {
	spot, err := h.d.Queue.Spot(ctx, h.c.BroadcasterID, h.viewer())
	if err != nil {
		return err
	}
	switch {
	case spot.Playing:
		h.reply(emit, "", "queue.playing")
	case spot.Position == 0:
		h.reply(emit, "", "queue.leave.not_in")
	default:
		h.say(emit, h.placed(queuePlace{position: spot.Position, total: spot.Total, state: spot.State}, "", "queue.pos"))
	}
	return nil
}

func (h queueHost) status(ctx context.Context, _ string, emit module.Emit) error {
	snapshot, err := h.d.Queue.Snapshot(ctx, h.c.BroadcasterID, 1)
	if err != nil {
		return err
	}
	key := replyKey("queue.status.closed")
	details := ""
	if snapshot.Accepting(h.now) {
		key, details = "queue.status.open", h.openDetails(snapshot.State)
	}
	h.say(emit, h.render("", key, "count", i64(snapshot.Total))+details)
	return nil
}

func (h queueHost) openDetails(state playqueue.State) string {
	var details strings.Builder
	if access := h.cfg.EffectiveAccess(state.Access); access != playqueue.AccessEveryone {
		details.WriteString(" " + h.accessLine(access))
	}
	if !state.ClosesAt.IsZero() {
		details.WriteString(" " + h.closingLine(state.ClosesAt.Sub(h.now)))
	}
	return details.String()
}

func (h queueHost) closingLine(left time.Duration) string {
	return h.render("", "queue.closing", "wait", i18n.CompactDuration(h.c.Locale, left))
}
