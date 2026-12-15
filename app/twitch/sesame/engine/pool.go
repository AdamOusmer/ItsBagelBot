// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package engine

import (
	"sync"

	"ItsBagelBot/app/twitch/sesame/module"
	"ItsBagelBot/internal/domain/event/lane"
)

var ctxPool = sync.Pool{New: func() any { return new(module.Context) }}

func GetContext() *module.Context {
	return ctxPool.Get().(*module.Context)
}

func PutContext(c *module.Context) {
	if c == nil {
		return
	}
	c.Reset()
	ctxPool.Put(c)
}

var envPool = sync.Pool{New: func() any { return new(lane.Envelope) }}

func GetEnvelope() *lane.Envelope {
	return envPool.Get().(*lane.Envelope)
}

func PutEnvelope(e *lane.Envelope) {
	if e == nil {
		return
	}
	resetEnvelope(e)
	envPool.Put(e)
}

func resetEnvelope(e *lane.Envelope) {
	clear(e.Badges[:cap(e.Badges)])
	*e = lane.Envelope{Badges: e.Badges[:0]}
}

var outPool = sync.Pool{New: func() any { return new(module.Output) }}

func GetOutput() *module.Output {
	return outPool.Get().(*module.Output)
}

func PutOutput(o *module.Output) {
	if o == nil {
		return
	}
	*o = module.Output{}
	outPool.Put(o)
}

var bufPool = sync.Pool{New: func() any { b := make([]byte, 0, 256); return &b }}

func GetBuf() []byte {
	bp := bufPool.Get().(*[]byte)
	return (*bp)[:0]
}

func PutBuf(b []byte) {
	b = b[:0]
	bufPool.Put(&b)
}

var execPool = sync.Pool{New: func() any { return new(actionExec) }}

func getActionExec() *actionExec { return execPool.Get().(*actionExec) }

func releaseActionExec(x *actionExec) {
	PutContext(x.tctx)
	pending, buf := x.pending, x.buf
	clear(pending[:cap(pending)])
	*x = actionExec{pending: pending[:0], buf: buf}
	execPool.Put(x)
}

var runPool = sync.Pool{New: func() any { return new(AutomationRun) }}

func getRun() *AutomationRun { return runPool.Get().(*AutomationRun) }

func putRun(r *AutomationRun) {
	*r = AutomationRun{}
	runPool.Put(r)
}

var emissionPool = sync.Pool{New: func() any { return new(emitState) }}

func putEmission(s *emitState) {
	*s = emitState{emit: s.emit}
	emissionPool.Put(s)
}
