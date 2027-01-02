// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package projection

import (
	"context"
	"slices"
	"strconv"
	"strings"
	"time"

	"ItsBagelBot/internal/domain/account"
	"ItsBagelBot/internal/domain/invalidate"
	"ItsBagelBot/internal/domain/lifecycle"
	"ItsBagelBot/pkg/bus"
	"ItsBagelBot/pkg/cache"

	"github.com/nats-io/nats.go"
	"go.uber.org/zap"
)

const (
	usersCacheCapacity   int64 = 4096
	moduleOutageCapacity int64 = 4096
	moduleCacheBytes     int64 = 16 << 20
	namedCacheBytes      int64 = 4 << 20

	moduleOutageBackoff = 2 * time.Second
)

type User struct {
	VoicePlan          string           `json:"voice_plan,omitempty"`
	AccountCreatedAt   int64            `json:"account_created_at,omitempty"`
	Lifecycle          *lifecycle.State `json:"lifecycle,omitempty"`
	Banned             bool             `json:"banned"`
	Status             string           `json:"status"`
	IsActive           bool             `json:"is_active"`
	Locale             string           `json:"locale,omitempty"`
	CommandsPageHidden bool             `json:"commands_page_hidden,omitempty"`

	LeaderboardPageHidden bool   `json:"leaderboard_page_hidden,omitempty"`
	SongQueuePageHidden   bool   `json:"songqueue_page_hidden,omitempty"`
	CreatorCode           string `json:"creator_code,omitempty"`
	Alpha                 bool   `json:"alpha,omitempty"`
}

func (u User) IsAlpha() bool { return u.Alpha }

func (u User) Premium() bool {
	return u.IsActive && account.Status(u.Status).Premium()
}

type commandEntry struct {
	cmd   Command
	found bool
}

type fetchEntry struct {
	fetch FetchView
	found bool
}

func commandBytes(entry commandEntry) int64 {
	c := entry.cmd
	size := len(c.Name) + len(c.Response) + len(c.AllowedUserID) + len(c.Perm) + len(c.BumpCounter)
	return namedBytes(size, c.Aliases)
}

func fetchBytes(entry fetchEntry) int64 {
	f := entry.fetch
	return namedBytes(len(f.Name)+len(f.URL)+len(f.KeyLabel), f.JSONPath)
}

func namedBytes(payload int, fields []string) int64 {
	const slotBytes, stringBytes = 512, 16
	payload += cap(fields) * stringBytes
	for _, field := range fields {
		payload += len(field)
	}
	return int64(slotBytes + payload)
}

type modulesReply struct {
	Modules []ModuleView `json:"modules"`
}

type commandsReply struct {
	Commands []Command `json:"commands"`
}

type fetchesReply struct {
	Fetches []FetchView `json:"fetches"`
}

type Command struct {
	CommandID        int      `json:"command_id,omitempty"`
	Revision         int      `json:"revision,omitempty"`
	Name             string   `json:"name"`
	Aliases          []string `json:"aliases,omitempty"`
	Response         string   `json:"response,omitempty"`
	IsActive         bool     `json:"is_active"`
	StreamOnlineOnly bool     `json:"stream_online_only"`
	Perm             string   `json:"perm,omitempty"`
	Cooldown         uint     `json:"cooldown,omitempty"`
	UserCooldown     uint     `json:"user_cooldown,omitempty"`
	AllowedUserID    string   `json:"allowed_user_id,omitempty"`
	Uses             int64    `json:"uses,omitempty,string"`
	BumpCounter      string   `json:"bump_counter,omitempty"`
}

type Reader interface {
	User(ctx context.Context, userID uint64) (User, error)
	Modules(ctx context.Context, userID uint64) (map[string]ModuleView, error)
	Module(ctx context.Context, userID uint64, name string) (ModuleView, bool, error)
	Command(ctx context.Context, userID uint64, name string) (Command, bool, error)
}

type Subjects struct {
	Users       string
	Modules     string
	Commands    string
	Fetches     string
	Automations string
}

type Client struct {
	store    *Store
	nc       *nats.Conn
	subjects Subjects
	log      *zap.Logger

	users         *cache.Keyed[uint64, User]
	modules       *cache.Keyed[uint64, *ModuleSnapshot]
	moduleOutages *cache.Keyed[uint64, moduleAttempt]
	commands      *cache.Cache[commandEntry]
	fetches       *cache.Cache[fetchEntry]

	automations *automationLists

	commandLookup perName[CommandView, commandEntry]
	fetchLookup   perName[FetchView, fetchEntry]

	rpcTimeout time.Duration
}

type Config struct {
	Store         *Store
	NC            *nats.Conn
	Subjects      Subjects
	TTL           time.Duration
	Log           *zap.Logger
	Invalidations cache.Feed
}

func eventID(e cache.Event) []uint64 { return []uint64{e.ID} }

func NewClient(cfg Config) *Client {
	if cfg.TTL <= 0 {
		cfg.TTL = 30 * time.Second
	}
	commands := namedSection{scope: invalidate.ScopeCommands, prefix: "command:"}
	fetches := namedSection{scope: invalidate.ScopeFetches, prefix: "fetch:"}
	c := &Client{
		store:         cfg.Store,
		nc:            cfg.NC,
		subjects:      cfg.Subjects,
		log:           cfg.Log,
		users:         cache.NewKeyed[uint64, User](usersCacheCapacity, cfg.TTL, cache.BoundedFreshness()).InvalidateOn(cfg.Invalidations, eventID, invalidate.ScopeUserProjection, invalidate.ScopeLive),
		moduleOutages: cache.NewKeyed[uint64, moduleAttempt](moduleOutageCapacity, moduleOutageBackoff, cache.BoundedFreshness()).InvalidateOn(cfg.Invalidations, eventID, invalidate.ScopeModules),
		modules:       cache.NewByteSizedByID(moduleCacheBytes, cfg.TTL, moduleSnapshotBytes, cache.BoundedFreshness(), cache.StaleOnError(cfg.TTL)).InvalidateOn(cfg.Invalidations, eventID, invalidate.ScopeModules),
		commands:      bindNamedEntries(cache.NewByteSized(namedCacheBytes, cfg.TTL, commandBytes, cache.BoundedFreshness()), cfg.Invalidations, commands),
		fetches:       bindNamedEntries(cache.NewByteSized(namedCacheBytes, cfg.TTL, fetchBytes, cache.BoundedFreshness()), cfg.Invalidations, fetches),
		rpcTimeout:    1500 * time.Millisecond,
	}
	c.automations = newAutomationCache(cfg.TTL).InvalidateOn(cfg.Invalidations, eventID, invalidate.ScopeAutomations)
	c.commandLookup = perName[CommandView, commandEntry]{
		entries: c.commands,
		ttl:     cfg.TTL,
		section: commands,
		local:   c.store.GetCommand,
		entry:   commandEntryOf,
		remote:  c.commandsRPC,
	}
	c.fetchLookup = perName[FetchView, fetchEntry]{
		entries: c.fetches,
		ttl:     cfg.TTL,
		section: fetches,
		local:   c.store.GetFetch,
		entry:   fetchEntryOf,
		remote:  c.fetchesRPC,
	}
	return c
}

func (c *Client) Close() {
	c.users.Close()
	c.modules.Close()
	c.moduleOutages.Close()
	c.commands.Close()
	c.fetches.Close()
	c.automations.Close()
}

func (c *Client) StartOccupancyLogger(ctx context.Context, interval time.Duration) {
	cache.StartOccupancyLogger(ctx, c.log, interval, map[string]cache.OccupancySource{
		"projection_users":          c.users,
		"projection_modules":        c.modules,
		"projection_commands":       c.commands,
		"projection_fetches":        c.fetches,
		"projection_automations":    c.automations,
		"projection_module_outages": c.moduleOutages,
	})
}

type namedSection struct {
	scope  invalidate.Scope
	prefix string
}

func bindNamedEntries[V any](entries *cache.Cache[V], feed cache.Feed, section namedSection) *cache.Cache[V] {
	if feed == nil {
		return entries
	}
	feed.Watch(section.scope, func(e cache.Event) {
		userPrefix := cache.UserKey(section.prefix, e.ID) + ":"
		if len(e.Keys) == 0 {
			entries.InvalidateWhere(func(key string) bool { return strings.HasPrefix(key, userPrefix) })
			return
		}
		for _, name := range e.Keys {
			entries.Invalidate(userPrefix + strings.ToLower(name))
		}
	})
	feed.WatchGap(entries.Clear)
	return entries
}

func (c *Client) User(ctx context.Context, userID uint64) (User, error) {
	return c.users.GetOrLoad(ctx, userID, func(ctx context.Context) (User, error) {
		user, found, err := c.store.GetUserRuntime(ctx, userID)
		if err == nil && found {
			loadSource(ctx, "projection.user.source", "valkey")
			return user, nil
		}
		return c.userRPC(ctx, userID)
	})
}

func (c *Client) userRPC(ctx context.Context, userID uint64) (User, error) {
	reply, err := bus.RequestJSONTimeout[User](ctx, c.nc, c.subjects.Users, projectionRequest(userID), c.rpcTimeout)
	if bus.NotFoundReply(err) {
		loadSource(ctx, "projection.user.source", "standard_fallback")
		return User{Status: "standard"}, nil
	}
	if err != nil {
		loadSource(ctx, "projection.user.source", "rpc_error")
		return User{}, err
	}
	loadSource(ctx, "projection.user.source", "rpc")
	return reply, nil
}

func (c *Client) Modules(ctx context.Context, userID uint64) (map[string]ModuleView, error) {
	snapshot, err := c.moduleSnapshot(ctx, userID)
	return snapshot.views(), err
}

func (c *Client) Module(ctx context.Context, userID uint64, name string) (ModuleView, bool, error) {
	views, err := c.Modules(ctx, userID)
	if err != nil {
		return ModuleView{}, false, err
	}
	view, ok := views[name]
	return view, ok, nil
}

type lookupName string

func (e commandEntry) present() bool { return e.found }
func (e fetchEntry) present() bool   { return e.found }

type lookupResult interface{ present() bool }

type perName[V any, E lookupResult] struct {
	ttl     time.Duration
	entries *cache.Cache[E]
	section namedSection
	local   func(context.Context, uint64, string) (V, bool, bool, error)
	entry   func(V, bool) E
	remote  func(context.Context, namedLookup) (E, error)
}

type namedLookup struct {
	userID uint64
	name   lookupName
}

func (l perName[V, E]) get(ctx context.Context, key namedLookup) (E, error) {
	var zero E
	if key.name == "" {
		return zero, nil
	}
	key.name = lookupName(strings.ToLower(string(key.name)))
	pair := cache.PairKey(l.section.prefix, key.userID, string(key.name))
	return l.entries.GetOrLoadTTL(ctx, pair, func(ctx context.Context) (E, time.Duration, error) {
		entry, err := l.read(ctx, key)
		if !entry.present() {
			return entry, min(l.ttl, 3*time.Second), err
		}
		return entry, l.ttl, err
	})
}

func (l perName[V, E]) read(ctx context.Context, key namedLookup) (E, error) {
	view, found, projected, err := l.local(ctx, key.userID, string(key.name))
	if err != nil {
		return l.remote(ctx, key)
	}
	if found || projected {
		return l.entry(view, found), nil
	}
	return l.remote(ctx, key)
}

func (c *Client) Command(ctx context.Context, userID uint64, name string) (Command, bool, error) {
	entry, err := c.commandLookup.get(ctx, namedLookup{userID, lookupName(name)})
	if err != nil {
		return Command{}, false, err
	}
	return entry.cmd, entry.found, nil
}

func commandEntryOf(view CommandView, found bool) commandEntry {
	if !found {
		return commandEntry{found: false}
	}
	return commandEntry{cmd: commandFromView(view), found: true}
}

func (c *Client) commandsRPC(ctx context.Context, key namedLookup) (commandEntry, error) {
	reply, err := bus.RequestJSONTimeout[commandsReply](ctx, c.nc, c.subjects.Commands, projectionRequest(key.userID), c.rpcTimeout)
	if err != nil {
		return commandEntry{}, err
	}
	return findCommand(reply.Commands, key.name), nil
}

func findCommand(commands []Command, lname lookupName) commandEntry {
	matches := func(name string) bool { return strings.ToLower(name) == string(lname) }
	at := slices.IndexFunc(commands, func(cmd Command) bool { return matches(cmd.Name) })
	if at < 0 {
		at = slices.IndexFunc(commands, func(cmd Command) bool { return slices.ContainsFunc(cmd.Aliases, matches) })
	}
	if at < 0 {
		return commandEntry{found: false}
	}
	return commandEntry{cmd: commands[at], found: true}
}

func commandFromView(v CommandView) Command {
	return Command{
		CommandID: v.CommandID, Revision: v.Revision,
		Name:             v.Name,
		Aliases:          v.Aliases,
		Response:         v.Response,
		IsActive:         v.IsActive,
		StreamOnlineOnly: v.StreamOnlineOnly,
		Perm:             v.Perm,
		Cooldown:         v.Cooldown,
		UserCooldown:     v.UserCooldown,
		AllowedUserID:    v.AllowedUserID,
		Uses:             v.Uses,
		BumpCounter:      v.BumpCounter,
	}
}

func projectionRequest(userID uint64) map[string]string {
	return map[string]string{"user_id": strconv.FormatUint(userID, 10)}
}

func (c *Client) FetchDefs(ctx context.Context, userID uint64, name string) (FetchView, bool, error) {
	entry, err := c.fetchLookup.get(ctx, namedLookup{userID, lookupName(name)})
	if err != nil {
		return FetchView{}, false, err
	}
	return entry.fetch, entry.found, nil
}

func fetchEntryOf(view FetchView, found bool) fetchEntry {
	return fetchEntry{fetch: view, found: found}
}

func (c *Client) fetchesRPC(ctx context.Context, key namedLookup) (fetchEntry, error) {
	reply, err := bus.RequestJSONTimeout[fetchesReply](ctx, c.nc, c.subjects.Fetches, projectionRequest(key.userID), c.rpcTimeout)
	if err != nil {
		return fetchEntry{}, err
	}
	return findFetch(reply.Fetches, key.name), nil
}

func findFetch(fetches []FetchView, lname lookupName) fetchEntry {
	for _, f := range fetches {
		if strings.ToLower(f.Name) == string(lname) {
			return fetchEntry{fetch: f, found: true}
		}
	}
	return fetchEntry{found: false}
}
