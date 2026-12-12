// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package valkey

import (
	"context"
	"time"

	valkey_go "github.com/valkey-io/valkey-go"
)

func (c *Client) Do(ctx context.Context, cmd valkey_go.Completed) valkey_go.ValkeyResult {
	return c.do(ctx, cmd, false)
}

func (c *Client) do(ctx context.Context, cmd valkey_go.Completed, primary bool) valkey_go.ValkeyResult {
	route := c.commandRoute(cmd.IsReadOnly(), primary)
	result := traceValkeyCall(ctx, route.single, func() valkey_go.ValkeyResult {
		return route.client.Do(ctx, cmd)
	}, classifyValkeyResult)
	if !route.local || result.NonValkeyError() == nil {
		return result
	}
	if ctx.Err() != nil {
		return result
	}
	c.markLocalFailure()
	return traceValkeyCall(ctx, "valkey.read_primary_fallback", func() valkey_go.ValkeyResult {
		return c.Client.Do(ctx, cmd)
	}, classifyValkeyResult)
}

func (c *Client) DoMulti(ctx context.Context, multi ...valkey_go.Completed) []valkey_go.ValkeyResult {
	return c.doMulti(ctx, multi, false)
}

func (c *Client) doMulti(ctx context.Context, multi []valkey_go.Completed, primary bool) []valkey_go.ValkeyResult {
	route := c.commandRoute(allReadOnly(multi), primary)
	results := traceValkeyCall(ctx, route.batch, func() []valkey_go.ValkeyResult {
		return route.client.DoMulti(ctx, multi...)
	}, classifyValkeyResults)
	if route.local && ctx.Err() == nil {
		c.retryFailedReads(ctx, multi, results)
	}
	return results
}

func (c *Client) retryFailedReads(ctx context.Context, multi []valkey_go.Completed, results []valkey_go.ValkeyResult) {
	failed := unansweredReads(multi, results)
	if len(failed) == 0 {
		return
	}
	c.markLocalFailure()
	retried := traceValkeyCall(ctx, "valkey.read_batch_primary_fallback", func() []valkey_go.ValkeyResult {
		return c.Client.DoMulti(ctx, failed...)
	}, classifyValkeyResults)
	for i, result := range results {
		if result.NonValkeyError() != nil {
			results[i], retried = retried[0], retried[1:]
		}
	}
}

// Valkey recycles successful commands before DoMulti returns. Replaying them can read unrelated keys.
func unansweredReads(multi []valkey_go.Completed, results []valkey_go.ValkeyResult) []valkey_go.Completed {
	var failed []valkey_go.Completed
	for i, result := range results {
		if result.NonValkeyError() != nil {
			failed = append(failed, multi[i])
		}
	}
	return failed
}

type valkeyRoute struct {
	client        valkey_go.Client
	single, batch string
	local         bool
}

func (c *Client) commandRoute(readOnly, primary bool) valkeyRoute {
	if !readOnly {
		return valkeyRoute{client: c.Client, single: "valkey.write", batch: "valkey.write_batch"}
	}
	route := valkeyRoute{client: c.Client, single: "valkey.read", batch: "valkey.read_batch"}
	if !primary && c.localAvailable() {
		route.client, route.local = c.local, true
	}
	return route
}

func (c *Client) localAvailable() bool {
	return c.local != nil && time.Now().UnixNano() >= c.localSkipUntil.Load()
}

func (c *Client) markLocalFailure() {
	c.localSkipUntil.Store(time.Now().Add(localFailureCooldown).UnixNano())
}

func allReadOnly(multi []valkey_go.Completed) bool {
	for i := range multi {
		if !multi[i].IsReadOnly() {
			return false
		}
	}
	return true
}

func Primary(client valkey_go.Client) valkey_go.Client {
	return clientViewFor(client, true, false)
}

func Throughput(client valkey_go.Client) valkey_go.Client {
	return clientViewFor(client, false, true)
}

func PrimaryThroughput(client valkey_go.Client) valkey_go.Client {
	return clientViewFor(client, true, true)
}

func IsPrimary(client valkey_go.Client) bool {
	view, ok := client.(*clientView)
	return ok && view.primary
}

type clientView struct {
	valkey_go.Client
	routed     *Client
	primary    bool
	throughput bool
}

func clientViewFor(client valkey_go.Client, primary, throughput bool) valkey_go.Client {
	if view, ok := client.(*clientView); ok {
		primary = primary || view.primary
		throughput = throughput || view.throughput
		client = view.Client
	}
	routed, _ := client.(*Client)
	return &clientView{
		Client:     client,
		routed:     routed,
		primary:    primary,
		throughput: throughput,
	}
}

func (v *clientView) Do(ctx context.Context, cmd valkey_go.Completed) valkey_go.ValkeyResult {
	pipelineable := !cmd.IsReadOnly() && !cmd.IsBlock()
	if v.throughput && pipelineable {
		cmd = cmd.ToPipe()
	}
	if v.routed != nil {
		return v.routed.do(ctx, cmd, v.primary)
	}
	return v.Client.Do(ctx, cmd)
}

func (v *clientView) DoMulti(ctx context.Context, multi ...valkey_go.Completed) []valkey_go.ValkeyResult {
	if v.routed != nil {
		return v.routed.doMulti(ctx, multi, v.primary)
	}
	return v.Client.DoMulti(ctx, multi...)
}

func (v *clientView) Close() {}
