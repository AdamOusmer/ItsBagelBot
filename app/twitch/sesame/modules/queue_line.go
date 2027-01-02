// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package modules

import (
	"context"
	"errors"
	"slices"
	"strconv"
	"strings"
	"time"

	"ItsBagelBot/app/twitch/sesame/module"
	"ItsBagelBot/internal/domain/event/lane"
	"ItsBagelBot/internal/domain/i18n"
	"ItsBagelBot/internal/moderation"
	"ItsBagelBot/pkg/playqueue"

	"go.uber.org/zap"
)

const (
	queueListLen      = 10
	queueNamesPerLine = 15
	queueNotesPerLine = 4
)

var queueAccessWords = map[string]playqueue.Access{
	"":         "",
	"everyone": playqueue.AccessEveryone, "all": playqueue.AccessEveryone,
	"followers": playqueue.AccessFollowers, "follower": playqueue.AccessFollowers,
	"subs": playqueue.AccessSubs, "sub": playqueue.AccessSubs, "subscribers": playqueue.AccessSubs,
	"vips": playqueue.AccessVIPs, "vip": playqueue.AccessVIPs,
	"mods": playqueue.AccessMods, "mod": playqueue.AccessMods,
}

func (h queueHost) open(ctx context.Context, args string, emit module.Emit) error {
	access, known := queueAccessWords[strings.ToLower(args)]
	if !known {
		h.reply(emit, "", "queue.open.usage")
		return nil
	}
	return h.openFor(ctx, access, emit)
}

func (h queueHost) openFor(ctx context.Context, access playqueue.Access, emit module.Emit) error {
	if err := h.d.Queue.Open(ctx, h.c.BroadcasterID, playqueue.Opening{Access: access}); err != nil {
		return err
	}
	line := h.render(h.cfg.OpenedMessage, "queue.opened")
	if h.cfg.OpenedMessage == "" {
		line += h.openDetails(playqueue.State{Access: access})
	}
	h.say(emit, line)
	return nil
}

func parseQueueCountdown(args string) (time.Duration, error) {
	if args == "" {
		return 0, nil
	}
	if _, err := strconv.Atoi(args); err == nil {
		args += "s"
	}
	left, err := time.ParseDuration(strings.ReplaceAll(args, " ", ""))
	if err == nil && left < 0 {
		return 0, errors.New("queue: countdown is negative")
	}
	return left, err
}

func (h queueHost) close(ctx context.Context, args string, emit module.Emit) error {
	left, err := parseQueueCountdown(args)
	if err != nil {
		h.reply(emit, "", "queue.close.usage")
		return nil
	}
	return h.closeIn(ctx, left, emit)
}

func (h queueHost) closeIn(ctx context.Context, left time.Duration, emit module.Emit) error {
	if left == 0 {
		if err := h.d.Queue.Close(ctx, h.c.BroadcasterID, time.Time{}); err != nil {
			return err
		}
		h.reply(emit, h.cfg.ClosedMessage, "queue.closed")
		return nil
	}
	state, err := h.d.Queue.State(ctx, h.c.BroadcasterID)
	if err != nil {
		return err
	}
	if !state.Accepting(h.now) {
		h.reply(emit, h.cfg.ClosedMessage, "queue.closed")
		return nil
	}
	if err := h.d.Queue.Close(ctx, h.c.BroadcasterID, h.now.Add(left)); err != nil {
		return err
	}
	h.say(emit, h.closingLine(left))
	return nil
}

func (h queueHost) party(args string) int {
	count, err := strconv.Atoi(args)
	if err != nil || count < 1 {
		return h.cfg.Party()
	}
	return min(count, playqueue.MaxParty)
}

func (h queueHost) next(ctx context.Context, args string, emit module.Emit) error {
	return h.callGroup(ctx, playqueue.Call{Count: h.party(args)}, emit)
}

func (h queueHost) rotate(ctx context.Context, args string, emit module.Emit) error {
	return h.callGroup(ctx, playqueue.Call{Count: h.party(args), Rotate: true}, emit)
}

func (h queueHost) callGroup(ctx context.Context, call playqueue.Call, emit module.Emit) error {
	called, err := h.call(ctx, call, emit)
	switch {
	case err != nil:
		h.reportFailed(err, emit)
	case !called:
		h.reply(emit, "", "queue.next.empty")
	}
	return nil
}

func (h queueHost) reportFailed(err error, emit module.Emit) {
	h.d.Log.Warn("queue: line change failed", h.c.BID(), zap.Error(err))
	h.reply(emit, "", "loyalty.counter.err")
}

func (h queueHost) call(ctx context.Context, call playqueue.Call, emit module.Emit) (bool, error) {
	call.Order, call.Now = h.cfg.Order, h.now
	called, err := h.d.Queue.Next(ctx, h.c.BroadcasterID, call)
	h.announce(called, emit)
	return len(called.Players) > 0, err
}

func (h queueHost) callPicked(ctx context.Context, emit module.Emit, viewers ...playqueue.ViewerID) (bool, error) {
	called, err := h.d.Queue.Pick(ctx, h.c.BroadcasterID, h.now, viewers...)
	h.announce(called, emit)
	return len(called.Players) > 0, err
}

func (h queueHost) announce(called playqueue.Called, emit module.Emit) {
	for players := range slices.Chunk(called.Players, queueNamesPerLine) {
		h.say(emit, h.naming(players, h.cfg.NextMessage, "queue.next", "count", i64(called.Remaining)))
	}
}

var queueMentionTokens = strings.NewReplacer("@{target}", "{target}", "@{queue:target}", "{queue:target}")

func (h queueHost) naming(players []playqueue.Entry, override string, key replyKey, kv ...string) string {
	line := orDefault(override, i18n.T(h.c.Locale, string(key)))
	bare := queueMentionTokens.Replace(line)
	names := make([]string, len(players))
	for i, player := range players {
		names[i] = player.Handle()
		if bare != line && !player.ID.Guest() {
			names[i] = "@" + names[i]
		}
	}
	return h.render(bare, key, append(kv, "target", strings.Join(names, ", "))...)
}

type queueEdit func(entry playqueue.Entry) (reply string, done bool, err error)

type queueTarget struct {
	name  string
	usage replyKey
}

func (h queueHost) edit(ctx context.Context, target queueTarget, emit module.Emit, apply queueEdit) error {
	if target.name == "" {
		h.reply(emit, "", target.usage)
		return nil
	}
	entry, found, err := h.d.Queue.Find(ctx, h.c.BroadcasterID, target.name)
	if err != nil {
		return err
	}
	if !found {
		h.reply(emit, "", "queue.remove.not_found", "target", strings.TrimPrefix(target.name, "@"))
		return nil
	}
	reply, done, err := apply(entry)
	if err != nil {
		h.reportFailed(err, emit)
		return nil
	}
	if !done {
		reply = h.naming([]playqueue.Entry{entry}, "", "queue.not_waiting")
	}
	if reply != "" {
		h.say(emit, reply)
	}
	return nil
}

func (h queueHost) pick(ctx context.Context, args string, emit module.Emit) error {
	return h.edit(ctx, queueTarget{args, "queue.pick.usage"}, emit, func(entry playqueue.Entry) (string, bool, error) {
		done, err := h.callPicked(ctx, emit, entry.ID)
		return "", done, err
	})
}

func (h queueHost) remove(ctx context.Context, args string, emit module.Emit) error {
	return h.edit(ctx, queueTarget{args, "queue.remove.usage"}, emit, func(entry playqueue.Entry) (string, bool, error) {
		done, err := h.d.Queue.Remove(ctx, h.c.BroadcasterID, h.now, entry.ID)
		return h.naming([]playqueue.Entry{entry}, "", "queue.remove.ok"), done, err
	})
}

func parseQueueMove(args string) (name string, spot int64) {
	cut := strings.LastIndexByte(args, ' ')
	if cut < 0 {
		return "", 0
	}
	name, where := strings.TrimSpace(args[:cut]), strings.ToLower(args[cut+1:])
	switch where {
	case "next", "first", "top":
		return name, 1
	case "last", "back":
		return name, queueLastSpot
	}
	spot, err := strconv.ParseInt(where, 10, 64)
	if err != nil || spot < 1 {
		return "", 0
	}
	return name, spot
}

const queueLastSpot = 1 << 40

func (h queueHost) move(ctx context.Context, args string, emit module.Emit) error {
	name, spot := parseQueueMove(args)
	return h.edit(ctx, queueTarget{name, "queue.move.usage"}, emit, func(entry playqueue.Entry) (string, bool, error) {
		landed, err := h.d.Queue.Move(ctx, h.c.BroadcasterID, entry.ID, spot)
		return h.naming([]playqueue.Entry{entry}, "", "queue.move.ok", "pos", i64(landed)), landed > 0, err
	})
}

func mentionedEntry(mentions []lane.Mention, name, note string) (playqueue.Entry, bool) {
	i := slices.IndexFunc(mentions, func(m lane.Mention) bool {
		return strings.EqualFold(m.UserLogin, name) || strings.EqualFold(m.UserName, name)
	})
	if i < 0 {
		return playqueue.Entry{}, false
	}
	m := mentions[i]
	return playqueue.Entry{ID: playqueue.ViewerID(m.UserID), Login: m.UserLogin, Name: orDefault(m.UserName, m.UserLogin), Note: playqueue.CleanNote(note)}, true
}

func (h queueHost) addTarget(args string) (playqueue.Entry, bool) {
	first, rest := splitFirst(args)
	if name, mentioned := strings.CutPrefix(first, "@"); mentioned {
		return mentionedEntry(h.c.Env.Mentions, name, rest)
	}
	guest := playqueue.GuestEntry(args)
	return guest, guest.Name != ""
}

func (h queueHost) add(ctx context.Context, args string, emit module.Emit) error {
	entry, ok := h.addTarget(args)
	if !ok {
		h.reply(emit, "", "queue.add.usage")
		return nil
	}
	result, allowed, err := h.addEntry(ctx, entry)
	if err != nil {
		return err
	}
	if !allowed {
		h.reply(emit, "", "queue.join.note_refused")
		return nil
	}
	key := replyKey("queue.add.ok")
	if result.Outcome != playqueue.Joined {
		key = "queue.add.already"
	}
	h.say(emit, h.naming([]playqueue.Entry{entry}, "", key, "pos", i64(result.Position)))
	return nil
}

func (h queueHost) addEntry(ctx context.Context, entry playqueue.Entry) (playqueue.JoinResult, bool, error) {
	if _, hit := moderation.CheckFloor(entry.Name + " " + entry.Note); hit {
		return playqueue.JoinResult{}, false, nil
	}
	result, err := h.d.Queue.Join(ctx, h.c.BroadcasterID, playqueue.JoinRequest{
		Entry: entry, Seat: h.cfg.Seat(entry.Standing), Force: true, Now: h.now,
	})
	return result, true, err
}

func (h queueHost) shuffle(ctx context.Context, _ string, emit module.Emit) error {
	if _, err := h.d.Queue.Shuffle(ctx, h.c.BroadcasterID); err != nil {
		return err
	}
	h.reply(emit, "", "queue.shuffled")
	return nil
}

func (h queueHost) clear(ctx context.Context, _ string, emit module.Emit) error {
	if err := h.d.Queue.Clear(ctx, h.c.BroadcasterID); err != nil {
		return err
	}
	h.reply(emit, "", "queue.cleared")
	return nil
}

func (h queueHost) notes(ctx context.Context, _ string, emit module.Emit) error {
	snapshot, err := h.d.Queue.Snapshot(ctx, h.c.BroadcasterID, h.cfg.Party())
	if err != nil {
		return err
	}
	players := snapshot.Playing
	if len(players) == 0 {
		players = snapshot.Waiting
	}
	players = slices.DeleteFunc(players, func(e playqueue.Entry) bool { return e.Note == "" })
	if len(players) == 0 {
		h.reply(emit, "", "queue.notes.empty")
		return nil
	}
	for batch := range slices.Chunk(players, queueNotesPerLine) {
		notes := make([]string, len(batch))
		for i, player := range batch {
			notes[i] = player.Handle() + ": " + player.Note
		}
		h.reply(emit, "", "queue.notes", "list", strings.Join(notes, " | "))
	}
	return nil
}

func queueNames(entries []playqueue.Entry) []string {
	names := make([]string, len(entries))
	for i, entry := range entries {
		names[i] = entry.Handle()
	}
	return names
}

func (h queueHost) list(ctx context.Context, _ string, emit module.Emit) error {
	snapshot, err := h.d.Queue.Snapshot(ctx, h.c.BroadcasterID, queueListLen)
	if err != nil {
		return err
	}
	if snapshot.Total == 0 {
		h.reply(emit, "", "queue.list.empty")
		return nil
	}
	names, key := queueNames(snapshot.Waiting), replyKey("queue.list")
	if h.cfg.Order == playqueue.OrderRandom {
		key = "queue.draw.list"
	} else {
		for i := range names {
			names[i] = strconv.Itoa(i+1) + ". " + names[i]
		}
	}
	more := snapshot.Total - int64(len(names))
	if more > 0 {
		key += ".more"
	}
	h.reply(emit, "", key, "list", strings.Join(names, ", "), "count", i64(more))
	return nil
}
