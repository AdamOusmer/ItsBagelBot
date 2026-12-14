// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package repository

import (
	"cmp"
	"context"
	"errors"
	"math"
	"strconv"
	"strings"
	"sync"
	"time"

	"ItsBagelBot/app/db/commands/ent"
	"ItsBagelBot/app/db/commands/ent/commands"
	"ItsBagelBot/app/db/commands/ent/predicate"
	"ItsBagelBot/internal/analytics"
	catalog "ItsBagelBot/internal/domain/analytics"
	"ItsBagelBot/internal/domain/event/data"
	"ItsBagelBot/internal/domain/invalidate"
	"ItsBagelBot/internal/domain/rpc/projection"
	"ItsBagelBot/internal/domain/validate"
	"ItsBagelBot/pkg/batch"
	"ItsBagelBot/pkg/bus"
	"ItsBagelBot/pkg/cache"
	"ItsBagelBot/pkg/db"
	"ItsBagelBot/pkg/entutil"
	"ItsBagelBot/pkg/monitor"
	"ItsBagelBot/pkg/tmpl"

	"github.com/newrelic/go-agent/v3/newrelic"
	"go.uber.org/zap"
	"golang.org/x/sync/semaphore"
)

func normalizeResponse(response string) string {
	response = strings.ReplaceAll(response, "\r\n", "\n")
	response = strings.ReplaceAll(response, "\r", "\n")
	lines := strings.Split(response, "\n")
	out := lines[:0]
	for _, line := range lines {
		line = strings.TrimRight(line, " \t")
		if line == "" {
			continue
		}
		out = append(out, line)
	}
	return strings.Join(out, "\n")
}

func normalizeAliases(aliases []string) []string {
	if len(aliases) == 0 {
		return aliases
	}
	out := make([]string, 0, len(aliases))
	seen := map[string]struct{}{}
	for _, a := range aliases {
		n := tmpl.NormalizeName(a)
		if n == "" {
			continue
		}
		if _, dup := seen[n]; dup {
			continue
		}
		seen[n] = struct{}{}
		out = append(out, n)
	}
	return out
}

const (
	commandsKeyPrefix = "commands:"

	commandsCacheTTL = 5 * time.Minute

	commandsCacheCapacity int64 = 4096

	flushInterval = 3 * time.Millisecond
	flushMaxSize  = 256
)

type CommandView = projection.CommandView

type commandKey struct {
	id     int
	userID uint64
	name   string
}

type Commands struct {
	instanceResolver func(context.Context, uint64) (int64, error)
	deliveryMu       sync.Mutex
	deliveryStopped  bool
	moveCall         MoveCall
	cancelDelivery   context.CancelFunc
	deliveryDone     chan struct{}
	draining         sync.Mutex
	deliveryGate     *semaphore.Weighted
	client           *ent.Client
	views            *cache.Cache[[]CommandView]
	pub              bus.Publisher
	invalidations    *bus.Invalidations
	edits            *batch.Group[commandEdit]
	editOrder        editOrders
	publications     *batch.Dirty[commandKey]
	app              *newrelic.Application
	log              *zap.Logger

	analytics *analytics.Recorder
}

func NewCommands(client *ent.Client, pub bus.Publisher, app *newrelic.Application, log *zap.Logger) *Commands {
	pub, h := bus.WithInvalidations(pub)

	r := &Commands{
		deliveryGate:  semaphore.NewWeighted(math.MaxInt64),
		client:        client,
		views:         cache.New[[]CommandView](commandsCacheCapacity, commandsCacheTTL, cache.StaleOnError(commandsCacheTTL)).InvalidateOn(h, cache.UserKeys(commandsKeyPrefix), data.SubjectCommandChanged, invalidate.ScopeCommands),
		invalidations: h,
		pub:           pub,
		app:           app,
		log:           log,
	}

	r.edits = batch.NewGroup(batch.GroupConfig[commandEdit]{
		Window: flushInterval, MaxRows: flushMaxSize, MaxBytes: 256 * 1024,
		Size: commandEditBytes, Key: commandEditKey, Attributable: commandEditError,
		AfterCommit: r.afterEdits, Timeout: time.Second, QueueTimeout: 250 * time.Millisecond,
		AfterCommitTimeout: 250 * time.Millisecond, Log: log,
	}, r.flush)
	r.publications = batch.NewDirty(r.publishDirtyUses, log)

	return r
}

func (r *Commands) List(ctx context.Context, userID uint64) ([]CommandView, error) {

	return r.views.GetOrLoad(ctx, cache.UserKey(commandsKeyPrefix, userID), func(ctx context.Context) ([]CommandView, error) {
		reply, err := r.Snapshot(ctx, userID)
		return reply.Commands, err
	})
}

func commandView(row *ent.Commands) CommandView {
	return CommandView{
		AccountCreatedAt: row.AccountCreatedAt, CommandID: row.ID, Revision: row.Revision,
		Name:             row.Name,
		Aliases:          row.Aliases,
		Response:         row.Response,
		IsActive:         row.IsActive,
		StreamOnlineOnly: row.StreamOnlineOnly,
		Perm:             row.Perm,
		Cooldown:         row.Cooldown,
		UserCooldown:     row.UserCooldown,
		AllowedUserID:    formatAllowed(row.AllowedUserID),
		Uses:             row.Uses,
		BumpCounter:      row.BumpCounter,
		CreatedAt:        row.CreatedAt.Unix(),
	}
}

func commandState(row *ent.Commands) data.CommandChangedDTO {
	return data.CommandChangedDTO{
		AccountCreatedAt: row.AccountCreatedAt, CommandID: row.ID, Revision: row.Revision,
		UserID:           row.UserID,
		Name:             row.Name,
		Aliases:          row.Aliases,
		Response:         row.Response,
		IsActive:         row.IsActive,
		StreamOnlineOnly: row.StreamOnlineOnly,
		Perm:             row.Perm,
		Cooldown:         row.Cooldown,
		UserCooldown:     row.UserCooldown,
		AllowedUserID:    row.AllowedUserID,
		Uses:             row.Uses,
		BumpCounter:      row.BumpCounter,
		CreatedAt:        row.CreatedAt.Unix(),
	}
}

type commandEdit struct {
	data.CommandChangedDTO
	result *CommandView
}

type CommandSpec struct {
	accountCreatedAt int64
	ExpectedID       int
	ExpectedRev      int
	Result           *CommandView
	Name             string
	Aliases          []string
	Response         string
	IsActive         bool
	StreamOnlineOnly bool
	Perm             string
	Cooldown         uint
	UserCooldown     uint
	AllowedUserID    uint64
	BumpCounter      string
}

func (s *CommandSpec) normalize() {
	s.Name = tmpl.NormalizeName(s.Name)
	s.Aliases = normalizeAliases(s.Aliases)
	s.Response = normalizeResponse(s.Response)
	s.BumpCounter = tmpl.NormalizeName(s.BumpCounter)
}

func (s *CommandSpec) validate() error {
	if err := validate.CommandName(s.Name); err != nil {
		return err
	}
	if err := validate.CommandAliases(s.Aliases); err != nil {
		return err
	}
	if err := validate.CommandResponse(s.Response); err != nil {
		return err
	}
	if err := validate.Perm(s.Perm); err != nil {
		return err
	}
	if err := validate.Cooldown(s.Cooldown); err != nil {
		return err
	}
	if err := validate.Cooldown(s.UserCooldown); err != nil {
		return err
	}
	return validate.BumpCounter(validate.CounterName(s.BumpCounter))
}

func (s *CommandSpec) dto(userID uint64) data.CommandChangedDTO {
	return data.CommandChangedDTO{
		AccountCreatedAt: s.accountCreatedAt, CommandID: s.ExpectedID, Revision: s.ExpectedRev,
		UserID:           userID,
		Name:             s.Name,
		Aliases:          s.Aliases,
		Response:         s.Response,
		IsActive:         s.IsActive,
		StreamOnlineOnly: s.StreamOnlineOnly,
		Perm:             s.Perm,
		Cooldown:         s.Cooldown,
		UserCooldown:     s.UserCooldown,
		AllowedUserID:    s.AllowedUserID,
		BumpCounter:      s.BumpCounter,
	}
}

func (r *Commands) prepareEdit(ctx context.Context, userID uint64, spec *CommandSpec) error {
	spec.normalize()
	if err := validate.UserID(userID); err != nil {
		return err
	}
	if err := spec.validate(); err != nil {
		return err
	}
	epoch, err := r.account(ctx, userID)
	spec.accountCreatedAt = epoch
	return err
}

func (r *Commands) Upsert(userID uint64, spec CommandSpec) error {
	return r.UpsertContext(context.Background(), userID, spec)
}

func (r *Commands) UpsertContext(ctx context.Context, userID uint64, spec CommandSpec) error {

	if err := r.prepareEdit(ctx, userID, &spec); err != nil {
		return err
	}

	waitCtx, cancel := context.WithTimeout(ctx, 250*time.Millisecond)
	defer cancel()
	unlock, err := r.editOrder.acquire(waitCtx, userID, false)
	if err != nil {
		return err
	}
	defer unlock()
	return r.edits.Submit(context.WithoutCancel(ctx), commandEdit{spec.dto(userID), spec.Result})
}

func (r *Commands) Restore(ctx context.Context, userID uint64, spec CommandSpec, uses int64) (bool, error) {

	if err := r.prepareEdit(ctx, userID, &spec); err != nil {
		return false, err
	}

	unlock, err := r.editOrder.acquire(ctx, userID, true)
	if err != nil {
		return false, err
	}
	defer unlock()
	var committed CommandView
	restored, err := db.WithQuery(ctx, func(ctx context.Context) (bool, error) {
		return withCommandTx(ctx, r.client, userID, func(tx *ent.Tx) (bool, error) {
			item := commandEdit{spec.dto(userID), &committed}
			item.Uses = uses
			return insertCommand(ctx, tx, item)
		})
	})
	if ent.IsConstraintError(err) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if spec.Result != nil {
		*spec.Result = committed
	}
	r.analytics.Count(catalog.CustomCommands, "created")
	r.Invalidate(userID)
	r.drainChanges(ctx)
	return restored, nil
}

func (r *Commands) Rename(ctx context.Context, userID uint64, oldName string, spec CommandSpec) error {

	oldName = tmpl.NormalizeName(oldName)
	if err := validate.CommandName(oldName); err != nil {
		return err
	}
	if err := r.prepareEdit(ctx, userID, &spec); err != nil {
		return err
	}

	unlock, err := r.editOrder.acquire(ctx, userID, true)
	if err != nil {
		return err
	}
	defer unlock()
	item := commandEdit{spec.dto(userID), spec.Result}
	item.PreviousName = oldName
	if err := r.flush(ctx, []commandEdit{item}); err != nil {
		return err
	}
	r.Invalidate(userID)
	r.drainChanges(ctx)
	return nil
}

func applyEdit(m *ent.CommandsMutation, item data.CommandChangedDTO) {
	m.SetAccountCreatedAt(item.AccountCreatedAt)
	m.SetAliases(item.Aliases)
	m.SetResponse(item.Response)
	m.SetIsActive(item.IsActive)
	m.SetStreamOnlineOnly(item.StreamOnlineOnly)
	m.SetPerm(item.Perm)
	m.SetCooldown(item.Cooldown)
	m.SetUserCooldown(item.UserCooldown)
	m.SetAllowedUserID(item.AllowedUserID)
	m.SetBumpCounter(item.BumpCounter)
}

type CommandTarget struct {
	accountCreatedAt int64
	Name             string
	ExpectedID       int
	ExpectedRev      int
}

var ErrCommandConflict = errors.New("command identity or revision changed")

func (t CommandTarget) guarded() bool { return t.ExpectedID != 0 || t.ExpectedRev != 0 }
func (t CommandTarget) match(userID uint64) predicate.Commands {
	return commands.And(t.identity(userID), commands.MovingEQ(false))
}

func (t CommandTarget) identity(userID uint64) predicate.Commands {
	match := commands.And(commands.UserIDEQ(userID), commands.NameEQ(t.Name))
	if !t.guarded() {
		return match
	}
	return commands.And(match, commands.IDEQ(t.ExpectedID), commands.RevisionEQ(t.ExpectedRev))
}

func (r *Commands) Delete(ctx context.Context, userID uint64, name string) error {
	return r.DeleteCommand(ctx, userID, CommandTarget{Name: name})
}

func (r *Commands) DeleteCommand(ctx context.Context, userID uint64, target CommandTarget) error {
	name := tmpl.NormalizeName(target.Name)
	if err := validate.UserID(userID); err != nil {
		return err
	}
	if err := validate.CommandName(name); err != nil {
		return err
	}
	target.Name = name
	epoch, err := r.account(ctx, userID)
	if err != nil {
		return err
	}
	n, err := r.deleteMatching(ctx, userID, commands.And(target.identity(userID), accountMatch(epoch)), 0)
	if err != nil {
		return err
	}
	if target.guarded() && n == 0 {
		return ErrCommandConflict
	}
	return nil
}

func (r *Commands) deleteMatching(ctx context.Context, userID uint64, match predicate.Commands, epoch int64) (int, error) {
	unlock, err := r.editOrder.acquire(ctx, userID, true)
	if err != nil {
		return 0, err
	}
	defer unlock()
	n, err := db.WithQuery(ctx, func(ctx context.Context) (int, error) {
		return withCommandTx(ctx, r.client, userID, func(tx *ent.Tx) (int, error) {
			rows, err := tx.Commands.Query().Where(match, entutil.ForUpdate).All(ctx)
			if err != nil {
				return 0, err
			}
			if err := retireMoves(ctx, tx, data.UserDeletedDTO{UserID: userID, AccountCreatedAt: epoch}, rows); err != nil {
				return 0, err
			}
			return deleteRows(ctx, tx, rows)
		})
	})
	if err != nil {
		return 0, err
	}
	r.analytics.Add(catalog.CustomCommands, int64(n), "deleted")
	r.Invalidate(userID)
	r.drainChanges(ctx)
	return n, nil
}

func deleteRows(ctx context.Context, tx *ent.Tx, rows []*ent.Commands) (int, error) {
	if len(rows) == 0 {
		return 0, nil
	}
	ids := make([]int, 0, len(rows))
	for _, row := range rows {
		ids = append(ids, row.ID)
		change := data.CommandChangedDTO{UserID: row.UserID, CreatedAt: row.CreatedAt.Unix(), AccountCreatedAt: row.AccountCreatedAt, CommandID: row.ID, Revision: row.Revision + 1, Name: row.Name, Deleted: true}
		if err := queueChange(ctx, tx, change); err != nil {
			return 0, err
		}
	}
	return tx.Commands.Delete().Where(commands.IDIn(ids...)).Exec(ctx)
}

func (r *Commands) Invalidate(userID uint64) {
	r.views.Invalidate(cache.UserKey(commandsKeyPrefix, userID))
}

func (r *Commands) Close(ctx context.Context) error {
	deadline := time.Now().Add(30 * time.Second)
	if callerDeadline, ok := ctx.Deadline(); ok {
		deadline = minTime(deadline, callerDeadline)
	}
	drainCtx, cancel := context.WithDeadline(context.Background(), deadline)
	defer cancel()
	editErr := r.edits.Close(drainCtx)
	if err := r.stopDelivery(drainCtx); err != nil {
		return errors.Join(editErr, err)
	}
	if editErr != nil {
		return editErr
	}
	if err := r.publications.Close(drainCtx); err != nil {
		r.log.Error("command publication drain failed", zap.Error(err))
		return err
	}
	r.views.Close()
	return nil
}

func minTime(a, b time.Time) time.Time {
	if a.Before(b) {
		return a
	}
	return b
}

func (r *Commands) flush(ctx context.Context, items []commandEdit) error {

	txn := r.app.StartTransaction("flush commands")
	defer txn.End()

	ctx = newrelic.NewContext(ctx, txn)
	err := db.RetryTx(ctx, func(ctx context.Context) error {
		return db.WithExec(ctx, func(ctx context.Context) error {
			return r.commitCommandBatch(ctx, items)
		})
	})
	monitor.NoticeError(txn, err)
	return err
}

func upsertCommand(ctx context.Context, tx *ent.Tx, item commandEdit) (bool, error) {
	target := CommandTarget{Name: cmp.Or(item.PreviousName, item.Name), ExpectedID: item.CommandID, ExpectedRev: item.Revision}
	n, err := item.update(ctx, tx, target)
	if err != nil {
		return false, err
	}
	if n == 0 {
		return item.insertMissing(ctx, tx, target)
	}
	return false, item.persistUpdate(ctx, tx)
}

func (item commandEdit) insertMissing(ctx context.Context, tx *ent.Tx, target CommandTarget) (bool, error) {
	if target.guarded() || item.PreviousName != "" {
		return false, ErrCommandConflict
	}
	created, err := insertCommand(ctx, tx, item)
	if created || !ent.IsConstraintError(err) {
		return created, err
	}
	n, err := item.update(ctx, tx, target)
	if err != nil {
		return false, err
	}
	if n == 0 {
		return false, ErrCommandConflict
	}
	return false, item.persistUpdate(ctx, tx)
}

func (item commandEdit) update(ctx context.Context, tx *ent.Tx, target CommandTarget) (int, error) {
	update := tx.Commands.Update().Where(target.match(item.UserID), accountMatch(item.AccountCreatedAt)).AddRevision(1)
	if item.PreviousName != "" {
		update.SetName(item.Name)
	}
	applyEdit(update.Mutation(), item.CommandChangedDTO)
	return update.Save(ctx)
}

func (item commandEdit) persistUpdate(ctx context.Context, tx *ent.Tx) error {
	row, err := tx.Commands.Query().Where(commands.UserIDEQ(item.UserID), commands.NameEQ(item.Name)).Only(ctx)
	if err != nil {
		return err
	}
	return item.persist(ctx, tx, row)
}

func insertCommand(ctx context.Context, tx *ent.Tx, item commandEdit) (bool, error) {
	b := tx.Commands.Create().SetUserID(item.UserID).SetName(item.Name).SetUses(item.Uses)
	applyEdit(b.Mutation(), item.CommandChangedDTO)
	row, err := b.Save(ctx)
	if err != nil {
		return false, err
	}
	return true, item.persist(ctx, tx, row)
}

func (item commandEdit) persist(ctx context.Context, tx *ent.Tx, row *ent.Commands) error {
	change := commandState(row)
	change.PreviousName = item.PreviousName
	if item.result != nil {
		*item.result = commandView(row)
	}
	return queueChange(ctx, tx, change)
}

func commandEditKey(item commandEdit) any {
	guarded := item.CommandID != 0 || item.Revision != 0
	if item.result != nil || guarded {
		return &item
	}
	return struct {
		key   commandKey
		epoch int64
	}{commandKey{userID: item.UserID, name: item.Name}, item.AccountCreatedAt}
}

func commandEditBytes(item commandEdit) int {
	size := len(item.Name) + len(item.Response) + len(item.Perm) + len(item.BumpCounter)
	for _, alias := range item.Aliases {
		size += len(alias) + 8
	}
	return 512 + 6*size
}

func commandEditError(err error) bool {
	if errors.Is(err, ErrCommandConflict) {
		return true
	}
	return ent.IsValidationError(err) || ent.IsConstraintError(err)
}

func formatAllowed(id uint64) string {
	if id == 0 {
		return ""
	}
	return strconv.FormatUint(id, 10)
}
