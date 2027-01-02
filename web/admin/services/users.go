// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package services

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"sync"
	"time"

	"ItsBagelBot/internal/domain/outgress"
	"ItsBagelBot/internal/domain/rpc/manage"
	transactionsrpc "ItsBagelBot/internal/domain/rpc/transactions"
	usersrpc "ItsBagelBot/internal/domain/rpc/users"
	"ItsBagelBot/pkg/codec"

	"ItsBagelBot/web/console/kit"
	"ItsBagelBot/web/console/platform/fabric"
	"ItsBagelBot/web/console/platform/rpc"
)

const (
	subStateReadTimeout   = 2 * time.Second
	subStateVerifyTimeout = 8 * time.Second
)

type userVerb string

const (
	verbGet        userVerb = "get"
	verbOverview   userVerb = "overview"
	verbStats      userVerb = "stats"
	verbEnrollment userVerb = "enrollment"
	verbToken      userVerb = "token_status"
	verbTokenClear userVerb = "token_clear"
	verbDelete     userVerb = "delete"
	verbStatus     userVerb = "set_status"
	verbVoice      userVerb = "voice_usage_set"
	verbActive     userVerb = "set_active"
	verbCreator    userVerb = "set_creator_code"
	verbTest       userVerb = "test.set"
	verbAlpha      userVerb = "alpha.set"
	verbReset      userVerb = "reset"
	verbBan        userVerb = "ban"
	verbUnban      userVerb = "unban"
)

type UserRef struct {
	ActorID, UserID string
}

type VoiceUsageChange struct {
	Reset       bool
	UsedPercent int
}

type GrantEmailOutcome = transactionsrpc.GrantEmailOutcome

type ChannelSubState struct {
	State        manage.SubState      `json:"state"`
	Error        string               `json:"error"`
	CheckedAt    *string              `json:"checkedAt"`
	Verification *manage.Verification `json:"verification,omitempty"`
}

type UserProbe struct {
	User         usersrpc.AdminUserView `json:"user"`
	TokenPresent bool                   `json:"tokenPresent"`
	SubState     ChannelSubState        `json:"subState"`
}

type channelWire struct {
	Found   bool `json:"found"`
	Channel *struct {
		SubState     manage.SubState `json:"sub_state"`
		SubError     string          `json:"sub_error"`
		SubCheckedAt string          `json:"sub_checked_at"`
	} `json:"channel"`
	Verification *manage.Verification `json:"verification"`
}

var (
	userKey      = fabric.Key[usersrpc.AdminUserView]{Prefix: string(familyUser), Policy: fabric.PolicyAdminRead}
	userLoginKey = fabric.Key[usersrpc.AdminUserView]{Prefix: string(familyUserLogin), Policy: fabric.PolicyAdminRead}
	tokenKey     = fabric.Key[usersrpc.AdminTokenView]{Prefix: string(familyToken), Policy: fabric.PolicyAdminRead}
	statsKey     = fabric.Key[usersrpc.AdminStats]{Prefix: string(familyUsers), Policy: fabric.PolicyAdminPage}
	enrollKey    = fabric.Key[usersrpc.AdminEnrollmentView]{Prefix: string(familyUsers), Policy: fabric.PolicyAdminPage}

	errUserMissing = errors.New("user not found")
	errNoEnroll    = errors.New("enrollment unavailable")
)

func (s *Services) userRPC(verb userVerb, req usersrpc.AdminRequest, timeout time.Duration) rpc.Call {
	return rpc.Call{Subject: s.Config.Subjects.User + "." + string(verb), Body: req, Timeout: timeout}
}

func (s *Services) userCall(ctx context.Context, verb userVerb, req usersrpc.AdminRequest, timeout time.Duration) (usersrpc.AdminReply, error) {
	return rpc.Request[usersrpc.AdminReply](ctx, s.RPC, s.userRPC(verb, req, timeout))
}

func isDigits(text string) bool {
	return text != "" && !strings.ContainsFunc(text, func(r rune) bool { return r < '0' || r > '9' })
}

func userIDText(user usersrpc.AdminUserView) string {
	return strconv.FormatUint(user.ID, 10)
}

func (s *Services) invalidateUser(userID string) {
	s.Fabric.Invalidate(userKeys(userID, nil)...)
}

func (s *Services) refreshUser(userID string, user *usersrpc.AdminUserView) {
	s.invalidateUser(userID)
	if user != nil {
		fabric.Commit(s.Fabric, userKey, userIDText(*user), *user)
	}
}

func (s *Services) UserLookup(ctx context.Context, actorID, query string, fresh bool) (usersrpc.AdminUserView, error) {
	req := usersrpc.AdminRequest{ActorID: actorID, Username: query}
	key, id := userLoginKey, strings.ToLower(query)
	if isDigits(query) {
		req = usersrpc.AdminRequest{ActorID: actorID, UserID: query}
		key, id = userKey, query
	}
	read := func(ctx context.Context) (usersrpc.AdminUserView, error) {
		reply, err := s.userCall(ctx, verbGet, req, rpc.ReadTimeout)
		if err != nil {
			return usersrpc.AdminUserView{}, err
		}
		if reply.User == nil {
			return usersrpc.AdminUserView{}, errUserMissing
		}
		fabric.Commit(s.Fabric, userKey, userIDText(*reply.User), *reply.User)
		return *reply.User, nil
	}
	if fresh {
		return read(ctx)
	}
	return fabric.Read(ctx, s.Fabric, key, id, read)
}

func (s *Services) ProbeUser(ctx context.Context, actorID, query string) (UserProbe, error) {
	user, err := s.UserLookup(ctx, actorID, query, true)
	if err != nil {
		return UserProbe{}, err
	}
	probe := UserProbe{User: user}
	userID := userIDText(user)
	var group sync.WaitGroup
	group.Go(func() {
		token, err := s.TokenStatus(ctx, UserRef{ActorID: actorID, UserID: userID})
		probe.TokenPresent = err == nil && token.Present
	})
	group.Go(func() { probe.SubState = s.ChannelSubState(ctx, userID, user.Onboarded) })
	group.Wait()
	return probe, nil
}

func (s *Services) TokenStatus(ctx context.Context, ref UserRef) (usersrpc.AdminTokenView, error) {
	return fabric.Read(ctx, s.Fabric, tokenKey, ref.UserID, func(ctx context.Context) (usersrpc.AdminTokenView, error) {
		reply, err := s.userCall(ctx, verbToken, usersrpc.AdminRequest{ActorID: ref.ActorID, UserID: ref.UserID}, rpc.ReadTimeout)
		if err != nil || reply.Token == nil {
			return usersrpc.AdminTokenView{}, err
		}
		return *reply.Token, nil
	})
}

func (s *Services) BotConnected(ctx context.Context, actorID string) (bool, error) {
	if s.Config.Bot.UserID == "" {
		return false, nil
	}
	status, err := s.TokenStatus(ctx, UserRef{ActorID: actorID, UserID: s.Config.Bot.UserID})
	return status.Present, err
}

func (s *Services) UserStats(ctx context.Context, actorID string) (usersrpc.AdminStats, error) {
	return fabric.Read(ctx, s.Fabric, statsKey, "stats", func(ctx context.Context) (usersrpc.AdminStats, error) {
		reply, err := s.userCall(ctx, verbStats, usersrpc.AdminRequest{ActorID: actorID}, rpc.ReadTimeout)
		return statsOf(reply.Stats), err
	})
}

func (s *Services) UserEnrollment(ctx context.Context, actorID string, days int) (usersrpc.AdminEnrollmentView, error) {
	id := "enrollment:" + strconv.Itoa(days)
	return fabric.Read(ctx, s.Fabric, enrollKey, id, func(ctx context.Context) (usersrpc.AdminEnrollmentView, error) {
		reply, err := s.userCall(ctx, verbEnrollment, usersrpc.AdminRequest{ActorID: actorID, Days: days}, rpc.ReadTimeout)
		if err != nil {
			return usersrpc.AdminEnrollmentView{}, err
		}
		if reply.Enrollment == nil {
			return usersrpc.AdminEnrollmentView{}, errNoEnroll
		}
		return *reply.Enrollment, nil
	})
}

func (s *Services) userWrite(ctx context.Context, verb userVerb, req usersrpc.AdminRequest) (*usersrpc.AdminUserView, error) {
	reply, err := s.userCall(ctx, verb, req, rpc.WriteTimeout)
	if err != nil {
		return nil, err
	}
	s.refreshUser(req.UserID, reply.User)
	return reply.User, nil
}

func (s *Services) UserSetStatus(ctx context.Context, ref UserRef, status, expiresAt string) (*usersrpc.AdminUserView, error) {
	return s.userWrite(ctx, verbStatus, usersrpc.AdminRequest{ActorID: ref.ActorID, UserID: ref.UserID, Status: status, ExpiresAt: expiresAt})
}

func (s *Services) UserSetVoiceUsage(ctx context.Context, ref UserRef, change VoiceUsageChange) (*usersrpc.AdminUserView, error) {
	req := usersrpc.AdminRequest{ActorID: ref.ActorID, UserID: ref.UserID, Reset: change.Reset}
	if !change.Reset {
		req.UsedPercent = &change.UsedPercent
	}
	return s.userWrite(ctx, verbVoice, req)
}

func (s *Services) UserReset(ctx context.Context, ref UserRef) (*usersrpc.AdminUserView, error) {
	return s.userWrite(ctx, verbReset, usersrpc.AdminRequest{ActorID: ref.ActorID, UserID: ref.UserID})
}

func (s *Services) UserBan(ctx context.Context, ref UserRef) (*usersrpc.AdminUserView, error) {
	return s.userWrite(ctx, verbBan, usersrpc.AdminRequest{ActorID: ref.ActorID, UserID: ref.UserID})
}

func (s *Services) UserUnban(ctx context.Context, ref UserRef) (*usersrpc.AdminUserView, error) {
	return s.userWrite(ctx, verbUnban, usersrpc.AdminRequest{ActorID: ref.ActorID, UserID: ref.UserID})
}

func (s *Services) UserSetActive(ctx context.Context, ref UserRef, active bool) (*usersrpc.AdminUserView, error) {
	return s.userWrite(ctx, verbActive, usersrpc.AdminRequest{ActorID: ref.ActorID, UserID: ref.UserID, Active: active})
}

func (s *Services) UserSetTestAccount(ctx context.Context, ref UserRef, enabled bool) (*usersrpc.AdminUserView, error) {
	return s.userWrite(ctx, verbTest, usersrpc.AdminRequest{ActorID: ref.ActorID, UserID: ref.UserID, TestAccount: enabled})
}

func (s *Services) UserSetAlpha(ctx context.Context, ref UserRef, enabled bool) (*usersrpc.AdminUserView, error) {
	return s.userWrite(ctx, verbAlpha, usersrpc.AdminRequest{ActorID: ref.ActorID, UserID: ref.UserID, Alpha: enabled})
}

func (s *Services) UserSetCreatorCode(ctx context.Context, ref UserRef, code string) (*usersrpc.AdminUserView, error) {
	return s.userWrite(ctx, verbCreator, usersrpc.AdminRequest{ActorID: ref.ActorID, UserID: ref.UserID, CreatorCode: code})
}

func (s *Services) TokenClear(ctx context.Context, ref UserRef) error {
	reply, err := s.userCall(ctx, verbTokenClear, usersrpc.AdminRequest{ActorID: ref.ActorID, UserID: ref.UserID}, rpc.WriteTimeout)
	if err != nil {
		return err
	}
	token := usersrpc.AdminTokenView{}
	if reply.Token != nil {
		token = *reply.Token
	}
	fabric.Commit(s.Fabric, tokenKey, ref.UserID, token)
	return nil
}

func (s *Services) UserDelete(ctx context.Context, ref UserRef) error {
	if _, err := s.userCall(ctx, verbDelete, usersrpc.AdminRequest{ActorID: ref.ActorID, UserID: ref.UserID}, rpc.WriteTimeout); err != nil {
		return err
	}
	s.invalidateUser(ref.UserID)
	return nil
}

func (s *Services) PremiumGrantEmail(ctx context.Context, ref UserRef, expiresAt time.Time) (GrantEmailOutcome, error) {
	reply, err := rpc.Request[transactionsrpc.GrantEmailReply](ctx, s.RPC, rpc.Call{
		Subject: transactionsrpc.GrantEmailSubject,
		Body:    transactionsrpc.GrantEmailRequest{ActorID: ref.ActorID, UserID: ref.UserID, ExpiresAt: expiresAt},
		Timeout: rpc.WriteTimeout,
	})
	return reply.Outcome, err
}

type eventSubPublish struct {
	userID string
	job    outgress.EventSubJob
	flush  bool
}

func (s *Services) publishEventSub(ctx context.Context, publish eventSubPublish) error {
	payload, err := codec.Marshal(publish.job)
	if err != nil {
		return err
	}
	message := outgress.Message{Type: outgress.TypeEventSub, BroadcasterID: publish.userID, Payload: payload}
	return s.RPC.PublishJSON(ctx, s.Config.Subjects.Outgress, message, publish.flush)
}

func (s *Services) RestartUserEventSub(ctx context.Context, userID string) error {
	if err := s.publishEventSub(ctx, eventSubPublish{userID: userID, job: outgress.EventSubJob{Mode: outgress.ModeReconnect}}); err != nil {
		return err
	}
	s.invalidateUser(userID)
	return nil
}

// Unenroll is flushed: unenroll-first mutations rely on it reaching NATS before their RPC.
func (s *Services) PublishUserEventSub(ctx context.Context, userID string, enabled bool) error {
	return s.publishEventSub(ctx, eventSubPublish{userID: userID, job: outgress.EventSubJob{Enabled: enabled}, flush: !enabled})
}

func unknownSubState() ChannelSubState {
	return ChannelSubState{State: kit.SubUnknown}
}

func subStateOf(reply channelWire) ChannelSubState {
	unknown := unknownSubState()
	unknown.Verification = reply.Verification
	if !reply.Found || reply.Channel == nil {
		return unknown
	}
	state := reply.Channel.SubState
	if !state.Known() {
		state = unknown.State
	}
	result := ChannelSubState{State: state, Error: reply.Channel.SubError, Verification: reply.Verification}
	if reply.Channel.SubCheckedAt != "" {
		result.CheckedAt = &reply.Channel.SubCheckedAt
	}
	return result
}

func (s *Services) ChannelSubState(ctx context.Context, broadcasterID string, verify bool) ChannelSubState {
	timeout := subStateReadTimeout
	if verify {
		timeout = subStateVerifyTimeout
	}
	reply, err := rpc.Request[channelWire](ctx, s.RPC, rpc.Call{
		Subject: s.Config.Subjects.OutgressRPC + ".channel.get",
		Body:    manage.ChannelRequest{BroadcasterID: broadcasterID, Verify: verify},
		Timeout: timeout,
	})
	if err != nil {
		return unknownSubState()
	}
	return subStateOf(reply)
}
