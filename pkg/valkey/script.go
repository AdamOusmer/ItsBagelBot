// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package valkey

import (
	"context"
	"crypto/sha1"
	"encoding/hex"
	"slices"

	valkey_go "github.com/valkey-io/valkey-go"
)

type Script struct {
	body string
	sha  string
}

func NewScript(body string) Script {
	sum := sha1.Sum([]byte(body))
	return Script{body: body, sha: hex.EncodeToString(sum[:])}
}

func (s Script) Body() string { return s.body }

func (s Script) SHA1() string { return s.sha }

// Exec runs the script against keys and args as a single EVALSHA call, falling back to EVAL on a NOSCRIPT miss.
// Unlike RunScripts, this never pipelines: a caller intercepting single Do calls (routing, tracing, tests) sees
// exactly one command, matching how a *valkey_go.Lua script runs.
func (s Script) Exec(ctx context.Context, client valkey_go.Client, keys, args []string) valkey_go.ValkeyResult {
	call := ScriptCall{Script: s, Args: args}
	if len(keys) > 0 {
		call.Key, call.Also = keys[0], keys[1:]
	}
	result := client.Do(ctx, call.evalsha(client))
	if err, ok := valkey_go.IsValkeyErr(result.Error()); ok && err.IsNoScript() {
		return client.Do(ctx, call.eval(client))
	}
	return result
}

type ScriptCall struct {
	Script Script
	Key    string
	Also   []string
	Args   []string
}

func (c ScriptCall) evalsha(client valkey_go.Client) valkey_go.Completed {
	return client.B().Evalsha().Sha1(c.Script.sha).Numkeys(1 + int64(len(c.Also))).Key(c.Key).Key(c.Also...).Arg(c.Args...).Build()
}

func (c ScriptCall) eval(client valkey_go.Client) valkey_go.Completed {
	return client.B().Eval().Script(c.Script.body).Numkeys(1 + int64(len(c.Also))).Key(c.Key).Key(c.Also...).Arg(c.Args...).Build()
}

// The server runs a whole pipeline before serving other clients, so long ones stall chat.
const scriptsPerPipeline = bulkPipeline

// RunScripts pipelines the calls in order as EVALSHA and resends only the NOSCRIPT misses as EVAL.
func RunScripts(ctx context.Context, client valkey_go.Client, calls []ScriptCall) []valkey_go.ValkeyResult {
	results := make([]valkey_go.ValkeyResult, 0, len(calls))
	for batch := range slices.Chunk(calls, scriptsPerPipeline) {
		results = append(results, runScriptPipeline(ctx, client, batch)...)
	}
	return results
}

func runScriptPipeline(ctx context.Context, client valkey_go.Client, calls []ScriptCall) []valkey_go.ValkeyResult {
	commands := make([]valkey_go.Completed, len(calls))
	for i, call := range calls {
		commands[i] = call.evalsha(client)
	}
	results := client.DoMulti(ctx, commands...)
	missing := missingScripts(results)
	if len(missing) == 0 {
		return results
	}
	reload := make([]valkey_go.Completed, len(missing))
	for i, index := range missing {
		reload[i] = calls[index].eval(client)
	}
	for i, result := range client.DoMulti(ctx, reload...) {
		results[missing[i]] = result
	}
	return results
}

func missingScripts(results []valkey_go.ValkeyResult) []int {
	var missing []int
	for i, result := range results {
		if err, ok := valkey_go.IsValkeyErr(result.Error()); ok && err.IsNoScript() {
			missing = append(missing, i)
		}
	}
	return missing
}
