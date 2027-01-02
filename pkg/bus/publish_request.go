// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package bus

import (
	"context"
	"net/http"
	"sync"
	"time"

	"ItsBagelBot/pkg/monitor"

	"github.com/nats-io/nats.go"
	"github.com/nats-io/nuid"
	"github.com/newrelic/go-agent/v3/newrelic"
)

type publishRequest struct {
	msg        *nats.Msg
	confirmed  chan error
	sequence   uint64
	queuedAt   int64
	dispatchBy int64
}

func (r *publishRequest) setDispatchDeadline(ctx context.Context, budget time.Duration) {
	now := time.Now()
	r.queuedAt = now.UnixNano()
	r.dispatchBy = now.Add(budget).UnixNano()
	if deadline, ok := ctx.Deadline(); ok && r.confirmed != nil {
		r.dispatchBy = min(r.dispatchBy, deadline.UnixNano())
	}
}

type publishLane struct {
	stream string
	wire   wireMode
}

func (r publishRequest) lane(ctx context.Context, stream string, wire wireMode) publishLane {
	if r.confirmed != nil && ctx.Value(publishDeduplicationKey{}) == true {
		// A retried batch and a new batch must each get their own acknowledgement.
		wire = wireSingle
		r.msg.Header[nats.MsgIdHdr] = r.msg.Header[messageIDHeader]
	}
	return publishLane{stream: stream, wire: wire}
}

type publishCommand struct {
	ctx       context.Context
	stream    string
	topic     string
	msgID     string
	payload   []byte
	confirmed bool
}

var nuidPool = sync.Pool{New: func() any { return nuid.New() }}

var wireMsgPool = sync.Pool{New: func() any { return nats.NewMsg("") }}

func nextNUID() string {
	generator := nuidPool.Get().(*nuid.NUID)
	id := generator.Next()
	nuidPool.Put(generator)
	return id
}

func releaseUnadmittedRequest(request publishRequest) {
	request.msg.Subject = ""
	request.msg.Data = nil
	wireMsgPool.Put(request.msg)
	if request.confirmed != nil {
		putConfirmChan(request.confirmed)
	}
}

func resetWireHeader(h nats.Header) nats.Header {
	if h == nil {
		h = make(nats.Header, 2)
	} else {
		for k := range h {
			if k == messageIDHeader {
				continue
			}
			delete(h, k)
		}
	}
	id, ok := h[messageIDHeader]
	if !ok || cap(id) != 1 {
		id = make([]string, 1)
	} else {
		id = id[:1]
		id[0] = ""
	}
	h[messageIDHeader] = id
	return h
}

func attachTraceHeaders(wire *nats.Msg, ctx context.Context) {
	if txn := newrelic.FromContext(ctx); txn != nil {
		headers := http.Header{}
		txn.InsertDistributedTraceHeaders(headers)
		for key := range headers {
			wire.Header.Set(key, headers.Get(key))
		}
	}
}

func publishMessage(command publishCommand) *nats.Msg {
	wire := wireMsgPool.Get().(*nats.Msg)
	wire.Subject = command.topic
	wire.Reply = ""
	wire.Data = command.payload
	wire.Header = resetWireHeader(wire.Header)
	wire.Header[messageIDHeader][0] = command.msgID
	attachTraceHeaders(wire, command.ctx)
	return wire
}

func newPublishRequest(command publishCommand, wire *nats.Msg) publishRequest {
	request := publishRequest{msg: wire}
	if command.confirmed {
		request.confirmed = getConfirmChan()
	}
	return request
}

var confirmChanPool = sync.Pool{
	New: func() any { return make(chan error, 1) },
}

func getConfirmChan() chan error {
	confirmed := confirmChanPool.Get().(chan error)
	select {
	case <-confirmed:
	default:
	}
	return confirmed
}

func putConfirmChan(confirmed chan error) {
	confirmChanPool.Put(confirmed)
}

var confirmStage = monitor.NewStage("nats.confirm.wait")

func awaitPublishConfirmation(ctx context.Context, request publishRequest) (result error) {
	if request.confirmed == nil {
		return nil
	}
	start := time.Now()
	defer func() { confirmStage.Observe(time.Since(start), result != nil) }()
	var err error
	select {
	case err = <-request.confirmed:
	case <-ctx.Done():
		select {
		case err = <-request.confirmed:
		default:
			return ctx.Err()
		}
	}
	putConfirmChan(request.confirmed)
	return err
}
