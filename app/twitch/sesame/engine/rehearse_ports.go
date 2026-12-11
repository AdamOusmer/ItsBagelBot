// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package engine

import (
	"context"
	"errors"
	"hash/fnv"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"ItsBagelBot/app/twitch/sesame/engine/scope"
	"ItsBagelBot/app/twitch/sesame/module"
	"ItsBagelBot/internal/channelruntime"
	"ItsBagelBot/internal/domain/automation"
	gossiprpc "ItsBagelBot/internal/domain/rpc/gossip"
	loyaltyrpc "ItsBagelBot/internal/domain/rpc/loyalty"
	"ItsBagelBot/internal/moderation"
	autocore "ItsBagelBot/pkg/automation"
	"ItsBagelBot/pkg/codec"
	"ItsBagelBot/pkg/tmpl"
)

var errRehearsalUnsupported = errors.New("not available in rehearsal")

type rehearsalChat struct {
	p     *Pipeline
	lines []module.Output
}

func (c *rehearsalChat) prepareCommand(o module.Output) (module.Output, bool) {
	prepared, ok := c.p.prepareCommand(o)
	if ok {
		c.lines = append(c.lines, prepared)
	}
	return prepared, ok
}

func (c *rehearsalChat) appendChatLines(dst []module.Output, o module.Output) []module.Output {
	out := c.p.appendChatLines(dst, o)
	c.lines = append(c.lines, out[len(dst):]...)
	return out
}

type rehearsalScope struct{ p *Pipeline }

func (s rehearsalScope) automationContext(ctx context.Context, run *AutomationRun) *module.Context {
	return s.p.automationContext(ctx, run)
}

func (rehearsalScope) namespaceModule(tmpl.Token) (module.Module, bool) {
	return module.Module{}, false
}

func (s rehearsalScope) commandChain(_ context.Context, run commandRun, _ []tmpl.Token) autocore.Chain {
	return autocore.Chain{
		autocore.Pure{Locale: run.c.Locale}, messageVars(run), scope.Uses{Count: run.uses},
		scope.Store{Peeks: newCounterPeeks(s.p, run)},
	}
}

type rehearsalSpeech struct{}

func (rehearsalSpeech) Premium(context.Context, uint64) bool          { return true }
func (rehearsalSpeech) Allowed(context.Context, uint64) (bool, error) { return true, nil }
func (rehearsalSpeech) Publish(context.Context, SpeechRequest) error  { return nil }

func (rehearsalSpeech) Screen(_ context.Context, _ SpeechSubject, in moderation.SpeechInput, _ moderation.SpeechPolicy) (string, bool, error) {
	return in.Message, true, nil
}

type rehearsalSource struct{ index *automation.TriggerIndex }

func newRehearsalSource(plan *automation.Plan) rehearsalSource {
	return rehearsalSource{index: automation.CompileIndex(runTargets(plan.Steps))}
}

func runTargets(steps []automation.Step) []automation.Automation {
	var out []automation.Automation
	for _, s := range steps {
		if p, ok := s.Params.(automation.RunAction); ok && strings.TrimSpace(p.AutomationID) != "" {
			out = append(out, automation.Automation{ID: p.AutomationID, Name: p.AutomationID, Enabled: true})
		}
		for _, branch := range s.Branches {
			out = append(out, runTargets(branch)...)
		}
	}
	return out
}

func (s rehearsalSource) Automations(context.Context, uint64) ([]automation.Automation, error) {
	return nil, errRehearsalUnsupported
}

func (s rehearsalSource) AutomationIndex(context.Context, uint64) (*automation.TriggerIndex, error) {
	return s.index, nil
}

type rehearsalAccounts struct{}

func (rehearsalAccounts) ResolveLogin(_ context.Context, login string) (string, bool, error) {
	return strconv.FormatUint(rehearsalLoginID(login), 10), true, nil
}

func rehearsalLoginID(login string) uint64 {
	h := fnv.New32a()
	_, _ = h.Write([]byte(strings.ToLower(login)))
	return uint64(h.Sum32())%800_000_000 + 100_000_000
}

type rehearsalRuntime struct{}

func (rehearsalRuntime) Get(context.Context, uint64) (channelruntime.Snapshot, error) {
	return channelruntime.Snapshot{Registered: true, AccountCreatedAt: 1}, nil
}

type rehearsalLive bool

func (l rehearsalLive) IsLive(context.Context, uint64) (bool, error) { return bool(l), nil }

type rehearsalVariables struct {
	mu     sync.Mutex
	values map[autocore.VariableOwner]map[string]string
}

func newRehearsalVariables(seed *autocore.StateSeed, owner autocore.VariableOwner, viewer autocore.VariableOwner) *rehearsalVariables {
	v := &rehearsalVariables{values: map[autocore.VariableOwner]map[string]string{}}
	if seed != nil {
		v.values[owner] = cloneStrings(seed.ChannelVars)
		v.values[viewer] = cloneStrings(seed.ViewerVars)
	}
	return v
}

func (v *rehearsalVariables) VariablesGet(_ context.Context, owner autocore.VariableOwner, names []string) (map[string]string, error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	out := make(map[string]string, len(names))
	for _, name := range names {
		if value, found := v.values[owner][name]; found {
			out[name] = value
		}
	}
	return out, nil
}

func (v *rehearsalVariables) VariableSet(_ context.Context, owner autocore.VariableOwner, name, value string) error {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.values[owner] == nil {
		v.values[owner] = map[string]string{}
	}
	v.values[owner][name] = value
	return nil
}

func (v *rehearsalVariables) VariableAdd(_ context.Context, owner autocore.VariableOwner, name string, amount int64) error {
	v.mu.Lock()
	defer v.mu.Unlock()
	next, ok := automation.VariableValue(v.values[owner][name]).Add(amount)
	if !ok {
		return ErrVariableLimit
	}
	if v.values[owner] == nil {
		v.values[owner] = map[string]string{}
	}
	v.values[owner][name] = next
	return nil
}

func (v *rehearsalVariables) VariableDelete(_ context.Context, owner autocore.VariableOwner, name string) error {
	v.mu.Lock()
	defer v.mu.Unlock()
	delete(v.values[owner], name)
	return nil
}

type rehearsalLoyalty struct {
	mu       sync.Mutex
	counters map[string]int64
	points   map[uint64]int64
}

const maxRehearsalPoints = 1_000_000_000

func newRehearsalLoyalty(seed *autocore.StateSeed, viewerID uint64) *rehearsalLoyalty {
	l := &rehearsalLoyalty{counters: map[string]int64{}, points: map[uint64]int64{}}
	if seed == nil {
		return l
	}
	for name, value := range seed.Counters {
		l.counters[strings.ToLower(name)] = int64(value)
	}
	l.points[viewerID] = int64(seed.Points)
	return l
}

func (l *rehearsalLoyalty) balance(viewerID uint64) loyaltyrpc.Balance {
	return loyaltyrpc.Balance{ViewerID: strconv.FormatUint(viewerID, 10), Points: l.points[viewerID]}
}

func (l *rehearsalLoyalty) settle(viewerID uint64, points int64) {
	l.points[viewerID] = min(max(points, 0), maxRehearsalPoints)
}

func (l *rehearsalLoyalty) Earn(PointEarning) {}

func (l *rehearsalLoyalty) CounterBump(_ context.Context, b CounterBump) (int64, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	name := strings.ToLower(b.Name)
	l.counters[name] += b.Delta
	return l.counters[name], nil
}

func (l *rehearsalLoyalty) CounterPeek(_ context.Context, t CounterTarget) (loyaltyrpc.Counter, bool, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return loyaltyrpc.Counter{Name: t.Name, Value: l.counters[strings.ToLower(t.Name)]}, true, nil
}

func (l *rehearsalLoyalty) CounterSet(_ context.Context, set CounterAssignment) (bool, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.counters[strings.ToLower(set.Name)] = set.Value
	return true, nil
}

func (l *rehearsalLoyalty) CounterCreate(context.Context, uint64, string, string) (loyaltyrpc.Counter, error) {
	return loyaltyrpc.Counter{}, errRehearsalUnsupported
}

func (l *rehearsalLoyalty) CounterDelete(context.Context, uint64, string) error {
	return errRehearsalUnsupported
}

func (l *rehearsalLoyalty) CounterList(context.Context, uint64) ([]loyaltyrpc.Counter, error) {
	return nil, errRehearsalUnsupported
}

func (l *rehearsalLoyalty) BalanceGet(_ context.Context, _, viewerID uint64) (loyaltyrpc.Balance, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.balance(viewerID), nil
}

func (l *rehearsalLoyalty) BalanceDebit(_ context.Context, d PointDebit) (DebitOutcome, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	spent := l.points[d.ViewerID] >= d.Value
	if spent {
		l.settle(d.ViewerID, l.points[d.ViewerID]-d.Value)
	}
	return DebitOutcome{Balance: l.balance(d.ViewerID), Spent: spent}, nil
}

func (l *rehearsalLoyalty) BalanceCredit(_ context.Context, c PointCredit) (CreditOutcome, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.settle(c.ViewerID, l.points[c.ViewerID]+c.Value)
	return CreditOutcome{Balance: l.balance(c.ViewerID)}, nil
}

func (l *rehearsalLoyalty) BalanceAdjustViewer(_ context.Context, a BalanceAdjustment) (loyaltyrpc.Balance, bool, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if a.Absolute {
		l.settle(a.ViewerID, a.Value)
	} else {
		l.settle(a.ViewerID, l.points[a.ViewerID]+a.Value)
	}
	return l.balance(a.ViewerID), true, nil
}

func (l *rehearsalLoyalty) BalanceWager(context.Context, PointWager) (WagerOutcome, error) {
	return WagerOutcome{}, errRehearsalUnsupported
}

func (l *rehearsalLoyalty) BalanceSnapshot(context.Context, BalanceSnapshotRequest) (loyaltyrpc.BalanceSnapshot, error) {
	return loyaltyrpc.BalanceSnapshot{}, errRehearsalUnsupported
}

func (l *rehearsalLoyalty) WatchStatus(context.Context) (loyaltyrpc.WatchStatus, error) {
	return loyaltyrpc.WatchStatus{}, errRehearsalUnsupported
}

func (l *rehearsalLoyalty) BalanceTransfer(context.Context, PointTransfer) (loyaltyrpc.Balance, bool, bool, error) {
	return loyaltyrpc.Balance{}, false, false, errRehearsalUnsupported
}

func (l *rehearsalLoyalty) Top(context.Context, uint64, int) ([]loyaltyrpc.Balance, error) {
	return nil, errRehearsalUnsupported
}

type rehearsalGossip struct{ run *rehearsalRun }

func (g rehearsalGossip) Call(_ context.Context, _ GossipRoute, req gossiprpc.Request, out any) error {
	switch reply := out.(type) {
	case *gossiprpc.CustomFetchReply:
		g.fetch(reply, req.Def)
	case *gossiprpc.GoveeControlReply:
		*reply = gossiprpc.GoveeControlReply{OK: true, SceneApplied: true}
	case *gossiprpc.GoveeRestoreReply:
		*reply = gossiprpc.GoveeRestoreReply{OK: true}
	}
	return nil
}

func (g rehearsalGossip) fetch(reply *gossiprpc.CustomFetchReply, def *gossiprpc.FetchDef) {
	path := g.run.at
	g.run.fetched = ""
	if g.run.overrides[path] == "failure" {
		reply.Status = gossiprpc.FetchUpstreamError
		reply.Error = g.run.overrides[path+".error"]
		return
	}
	reply.Status = gossiprpc.FetchOK
	response, found := g.run.overrides[path+".response"]
	if !found {
		return
	}
	var segments []string
	if def != nil {
		segments = def.JSONPath
	}
	value, err := scalarAt([]byte(response), segments)
	if err != nil {
		reply.Status = gossiprpc.FetchBadDef
		return
	}
	g.run.fetched = value
	reply.Values = []string{value}
}

func scalarAt(body []byte, segments []string) (string, error) {
	if len(segments) > 0 && !codec.Valid(body) {
		return "", errRehearsalUnsupported
	}
	return codec.ExtractScalar(body, codec.SegmentPath(segments))
}

type rehearsalFollowage struct{ run *rehearsalRun }

func (f rehearsalFollowage) Lookup(_ context.Context, q FollowageQuery) (FollowageResult, error) {
	return FollowageResult{TargetID: q.TargetID, UserFound: true, Following: f.run.overrides[f.run.at] != "no", FollowedAt: f.run.longAgo()}, nil
}

type rehearsalAccountAge struct{ run *rehearsalRun }

func (a rehearsalAccountAge) Lookup(_ context.Context, id, _ string) (AccountAgeResult, error) {
	return AccountAgeResult{TargetID: id, UserFound: a.run.overrides[a.run.at] != "no", CreatedAt: a.run.longAgo()}, nil
}

type rehearsalStreamInfo struct{ run *rehearsalRun }

func (s rehearsalStreamInfo) Lookup(context.Context, string, string) (StreamInfoResult, error) {
	r := s.run
	return StreamInfoResult{UserFound: true, Live: r.scenario.Live, Title: r.scenario.Title, GameName: r.assumedGame()}, nil
}

func (r *rehearsalRun) longAgo() time.Time { return r.base.AddDate(-100, 0, 0) }

func (r *rehearsalRun) assumedGame() string {
	if r.scenario.Game != "" {
		return r.scenario.Game
	}
	p, ok := r.categoryParams()
	if !ok {
		return ""
	}
	want := r.overrides[r.at] != "no"
	candidates := slices.Concat(p.Allow, p.Deny, []string{"", "other"})
	for _, game := range candidates {
		if autocore.ListPasses(game, p.Allow, p.Deny) == want {
			return game
		}
	}
	return ""
}

func (r *rehearsalRun) categoryParams() (automation.CategoryCondition, bool) {
	if r.cond == nil {
		return automation.CategoryCondition{}, false
	}
	p, ok := r.cond.Params.(automation.CategoryCondition)
	return p, ok
}

type rehearsalRand struct{ run *rehearsalRun }

func (r rehearsalRand) automationIntN(n int) int {
	s := r.run.current
	if s != nil && s.Type == "random_pick" {
		return r.run.pickRoll(s)
	}
	if r.run.chanceRefused(n) {
		return n
	}
	return 0
}

func (r *rehearsalRun) pickRoll(s step) int {
	requested, _ := strconv.Atoi(r.overrides[r.at+".path"])
	p, ok := s.Params.(automation.RandomPickAction)
	if !ok || !inRange(requested-1, len(p.Branches)) {
		return 0
	}
	start := 0
	for _, b := range p.Branches[:requested-1] {
		start += max(b.Weight, 0)
	}
	return start
}

func (r *rehearsalRun) forcedMiss(n int) bool {
	return n == 100 && r.overrides[r.at] == "no"
}

func (r *rehearsalRun) chanceRefused(n int) bool {
	if r.cond == nil || !r.forcedMiss(n) {
		return false
	}
	p, ok := r.cond.Params.(automation.ChanceCondition)
	return ok && p.Percent < 100
}
