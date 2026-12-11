// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package services

import (
	"context"
	"errors"
	"strconv"

	loyaltyrpc "ItsBagelBot/internal/domain/rpc/loyalty"

	"ItsBagelBot/web/dashboard/platform/rpc"
)

const (
	botCounterNamespace = "0"
	botCounterScope     = "bot"
	botCounterVerbList  = "list"
	botCounterVerbNew   = "create"
	botCounterVerbSet   = "set"
	botCounterVerbDrop  = "delete"
)

var (
	errBotCounterValue   = errors.New("invalid counter value from loyalty")
	errBotCounterEmpty   = errors.New("empty counter reply")
	errBotCounterUnknown = &rpc.Error{Message: "unknown counter", Code: rpc.CodeNotFound}
)

type BotCounter struct {
	Name  string `json:"name"`
	Scope string `json:"scope"`
	Value string `json:"value"`
}

func botCounterOf(wire loyaltyrpc.Counter) (BotCounter, error) {
	if wire.Value < 0 {
		return BotCounter{}, errBotCounterValue
	}
	return BotCounter{Name: wire.Name, Scope: wire.Scope, Value: strconv.FormatInt(wire.Value, 10)}, nil
}

func (s *Services) botCounterAsk(ctx context.Context, verb string, req loyaltyrpc.Request) (loyaltyrpc.Reply, error) {
	req.UserID = botCounterNamespace
	return rpc.Request[loyaltyrpc.Reply](ctx, s.RPC, rpc.Call{
		Subject: s.Config.Subjects.Loyalty + ".counter." + verb, Body: req, Timeout: rpc.WriteTimeout,
	})
}

func (s *Services) BotCounterList(ctx context.Context) ([]BotCounter, error) {
	reply, err := s.botCounterAsk(ctx, botCounterVerbList, loyaltyrpc.Request{})
	if err != nil {
		return nil, err
	}
	counters := make([]BotCounter, 0, len(reply.Counters))
	for _, wire := range reply.Counters {
		counter, err := botCounterOf(wire)
		if err != nil {
			return nil, err
		}
		counters = append(counters, counter)
	}
	return counters, nil
}

func (s *Services) BotCounterCreate(ctx context.Context, name string) (BotCounter, error) {
	reply, err := s.botCounterAsk(ctx, botCounterVerbNew, loyaltyrpc.Request{Name: name, Scope: botCounterScope})
	if err != nil {
		return BotCounter{}, err
	}
	if reply.Counter == nil {
		return BotCounter{}, errBotCounterEmpty
	}
	return botCounterOf(*reply.Counter)
}

type BotCounterWrite struct {
	Name  string
	Value string
}

func (s *Services) BotCounterSet(ctx context.Context, write BotCounterWrite) error {
	reply, err := s.botCounterAsk(ctx, botCounterVerbSet, loyaltyrpc.Request{Name: write.Name, CounterValue: write.Value})
	if err != nil {
		return err
	}
	if !reply.Found {
		return errBotCounterUnknown
	}
	return nil
}

func (s *Services) BotCounterDelete(ctx context.Context, name string) error {
	_, err := s.botCounterAsk(ctx, botCounterVerbDrop, loyaltyrpc.Request{Name: name})
	return err
}
