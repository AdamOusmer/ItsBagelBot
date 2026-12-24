// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package songqueue

import (
	"context"
	"errors"
	"time"

	gossiprpc "ItsBagelBot/internal/domain/rpc/gossip"
	"ItsBagelBot/pkg/bus"
	"ItsBagelBot/pkg/valkey"

	"github.com/nats-io/nats.go"
)

var ErrAdmissionUnknown = errors.New("song admission could not be confirmed")

const ChannelSubject = "rpc.internal.sesame.song"

type ChannelRequest struct {
	Probe   bool
	Channel uint64
	Payment *valkey.SongSettlement
	Live    bool
}

type ChannelReply struct {
	Error        string `json:"error,omitempty"`
	Ready        bool
	ChatRequests bool
	Enabled      bool
	Live         bool
}

type action string

const (
	actionProbe    action = "probe"
	actionAdd      action = "add"
	actionRetract  action = "retract"
	actionRemove   action = "remove"
	actionClear    action = "clear"
	actionSnapshot action = "snapshot"
	actionWake     action = "wake"
	actionResolve  action = "resolve"
)

type Command struct {
	Channel   uint64
	Action    action
	Entry     SongEntry
	Limits    SongQueueLimits
	Number    int
	Requester string
}

type Result struct {
	Error    string `json:"error,omitempty"`
	Failure  string
	Entry    SongEntry
	Position int
	Found    bool
	Snapshot SongQueueSnapshot
}

type Client struct {
	NC      *nats.Conn
	Subject string
}

func (c Client) call(ctx context.Context, cmd Command) (Result, error) {
	ctx, cancel := context.WithTimeout(ctx, 12*time.Second)
	defer cancel()
	var result Result
	err := bus.RequestInto(ctx, c.NC, bus.RPCRequest{Subject: c.Subject, Body: cmd}, &result)
	if err != nil {
		return result, err
	}
	if result.Failure == "" {
		return result, nil
	}
	if refusal, known := admissionRefusals[result.Failure]; known {
		return result, refusal
	}
	return result, bus.RPCReplyError{Message: result.Failure}
}

func (c Client) CheckRollout(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	result, err := c.call(ctx, Command{Action: actionProbe})
	if err != nil {
		return err
	}
	if !result.Found {
		return errors.New("song queue RPC handshake failed")
	}
	return nil
}

func (c Client) Add(ctx context.Context, id uint64, e SongEntry, l SongQueueLimits) (int, error) {
	r, err := c.call(ctx, Command{Channel: id, Action: actionAdd, Entry: e, Limits: l})
	if err == nil {
		return r.Position, nil
	}
	if r.Failure != "" && e.Reward == nil {
		return r.Position, err
	}
	if errors.Is(err, nats.ErrNoResponders) && e.Reward == nil {
		return 0, bus.RPCReplyError{Message: gossiprpc.RefusalSpotifyUnreachable}
	}
	pos, checkErr := c.ResolveAdmission(ctx, AdmissionKey{Channel: id, RequestID: e.RequestID})
	if pos > 0 || checkErr != nil {
		return pos, checkErr
	}
	return 0, r.admissionError(err)
}

func (r Result) admissionError(err error) error {
	if r.Failure == "" {
		return ErrAdmissionUnknown
	}
	return err
}

type AdmissionKey struct {
	Channel   uint64
	RequestID string
}

func (c Client) ResolveAdmission(ctx context.Context, key AdmissionKey) (int, error) {
	check, cancel := context.WithTimeout(context.WithoutCancel(ctx), 2*time.Second)
	defer cancel()
	status, err := c.call(check, Command{Channel: key.Channel, Action: actionResolve, Entry: SongEntry{RequestID: key.RequestID}})
	if err != nil {
		return 0, ErrAdmissionUnknown
	}
	return status.Position, nil
}

func (c Client) RetractOwn(ctx context.Context, id uint64, requester string) (SongEntry, bool, error) {
	r, err := c.call(ctx, Command{Channel: id, Action: actionRetract, Requester: requester})
	r.Entry.Position = r.Position
	return r.Entry, r.Found, err
}

func (c Client) RemoveAt(ctx context.Context, id uint64, pos int) (SongEntry, bool, error) {
	r, err := c.call(ctx, Command{Channel: id, Action: actionRemove, Number: pos})
	r.Entry.Position = r.Position
	return r.Entry, r.Found, err
}

func (c Client) Clear(ctx context.Context, id uint64) error {
	_, err := c.call(ctx, Command{Channel: id, Action: actionClear})
	return err
}

func (c Client) Wake(ctx context.Context, id uint64) error {
	_, err := c.call(ctx, Command{Channel: id, Action: actionWake})
	return err
}

func (c Client) Snapshot(ctx context.Context, id uint64, n int) (SongQueueSnapshot, error) {
	r, err := c.call(ctx, Command{Channel: id, Action: actionSnapshot, Number: n})
	for i := range r.Snapshot.UpNext {
		r.Snapshot.UpNext[i].Position = i + 1
	}
	return r.Snapshot, err
}
