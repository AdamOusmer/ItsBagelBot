// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"ItsBagelBot/app/db/modules/ent"
	entautomation "ItsBagelBot/app/db/modules/ent/automation"
	"ItsBagelBot/app/db/modules/ent/giveawaywinner"
	"ItsBagelBot/app/db/modules/ent/goveecredential"
	"ItsBagelBot/app/db/modules/ent/huecredential"
	"ItsBagelBot/app/db/modules/ent/modules"
	"ItsBagelBot/app/db/modules/ent/predicate"
	"ItsBagelBot/app/db/modules/ent/quote"
	"ItsBagelBot/app/db/modules/ent/spotifycredential"
	"ItsBagelBot/internal/domain/cooldownmarker"
	"ItsBagelBot/internal/domain/event/data"
	"ItsBagelBot/internal/domain/invalidate"
	"ItsBagelBot/pkg/codec"
	"ItsBagelBot/pkg/db"
)

const accountInstanceKey = "__account_created_at"

var errStaleAccount = errors.New("loyalty module belongs to a different account instance")

type AccountInstanceResolver func(context.Context, uint64) (int64, error)

// SetAccountInstanceResolver must be installed before accepting requests.
func (r *Modules) SetAccountInstanceResolver(resolve AccountInstanceResolver) {
	r.instanceResolver = resolve
}
func accountInstanceMap(cfg map[string]codec.RawMessage) int64 {
	var epoch int64
	_ = codec.Unmarshal(cfg[accountInstanceKey], &epoch)
	if epoch < 0 {
		return 0
	}
	return epoch
}
func accountInstance(blob []byte) int64 { return accountInstanceMap(decodeConfig(blob)) }
func configRevision(blob []byte) int {
	var rev int
	_ = codec.Unmarshal(decodeConfig(blob)[revKey], &rev)
	return rev
}
func (r *Modules) stampLoyalty(ctx context.Context, id uint64, blob []byte) ([]byte, error) {
	cfg := decodeConfig(blob)
	delete(cfg, accountInstanceKey)
	if r.instanceResolver != nil {
		resolveCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
		defer cancel()
		epoch, err := r.instanceResolver(resolveCtx, id)
		if err != nil {
			return nil, fmt.Errorf("resolve loyalty account instance: %w", err)
		}
		if epoch <= 0 {
			return nil, errStaleAccount
		}
		cfg[accountInstanceKey], _ = codec.Marshal(epoch)
	}
	return codec.Marshal(cfg)
}
func (r *Modules) upsertLoyalty(ctx context.Context, item data.ModuleChangedDTO) error {
	epoch := accountInstance(item.Configs)
	if err := r.validateCapturedAccount(ctx, item.UserID, epoch); err != nil {
		return err
	}
	for attempt := 0; attempt < 4; attempt++ {
		done, err := r.upsertLoyaltyAttempt(ctx, item, epoch)
		if err != nil || done {
			return err
		}
	}
	return errors.New("loyalty module concurrent update; retry")
}

func (r *Modules) SetCooldownMarkers(markers *cooldownmarker.Store) {
	r.cooldownMarkers = markers
}

func (r *Modules) eraseCooldownMarkers(ctx context.Context, id uint64) error {
	if r.cooldownMarkers == nil {
		return nil
	}
	return r.cooldownMarkers.Erase(ctx, id)
}

// Fence cleanup by incarnation and captured row versions so replacement accounts survive.
func (r *Modules) DeleteAccount(ctx context.Context, id uint64, epoch int64) error {
	if epoch <= 0 || r.instanceResolver == nil {
		return nil
	}
	if err := r.retireCommandMoves(ctx, id, epoch); err != nil {
		return err
	}
	snapshot, err := db.WithRead(ctx, func(ctx context.Context) (accountCleanupSnapshot, error) {
		return r.captureAccountCleanup(ctx, id)
	})
	if err != nil {
		return err
	}
	allowed, err := r.authorizeAccountCleanup(ctx, id, epoch, snapshot)
	if err != nil || !allowed {
		return err
	}

	return r.applyAccountCleanup(ctx, id, epoch, snapshot)
}

func (r *Modules) applyAccountCleanup(ctx context.Context, id uint64, epoch int64, snapshot accountCleanupSnapshot) error {
	applied, err := db.WithQuery(ctx, func(ctx context.Context) (bool, error) {
		return r.deleteAccountSnapshot(ctx, id, epoch, snapshot)
	})
	if err != nil {
		return err
	}

	if !applied {
		return nil
	}
	return errors.Join(r.invalidations.Publish(invalidate.ScopeModules, id), r.invalidations.Publish(invalidate.ScopeSpotify, id), r.eraseCooldownMarkers(ctx, id))
}

func (r *Modules) validateCapturedAccount(ctx context.Context, id uint64, epoch int64) error {
	if r.instanceResolver == nil {
		return nil
	}
	resolveCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	current, err := r.instanceResolver(resolveCtx, id)
	if err != nil {
		return err
	}
	if current <= 0 {
		return errStaleAccount
	}
	if current != epoch {
		return errStaleAccount
	}
	return nil
}

func (r *Modules) upsertLoyaltyAttempt(ctx context.Context, item data.ModuleChangedDTO, epoch int64) (bool, error) {
	row, err := r.client.Modules.Query().Where(modules.UserIDEQ(item.UserID), modules.NameEQ("loyalty")).Only(ctx)
	if ent.IsNotFound(err) {
		return r.createLoyaltyAttempt(ctx, item)
	}
	if err != nil {
		return false, err
	}
	if accountInstance(row.Configs) > epoch {
		return false, errStaleAccount
	}
	n, err := r.client.Modules.Update().Where(modules.IDEQ(row.ID), modules.RevisionEQ(row.Revision)).SetIsEnabled(item.IsEnabled).SetConfigs(item.Configs).AddRevision(1).Save(ctx)
	return n == 1, err
}

func (r *Modules) createLoyaltyAttempt(ctx context.Context, item data.ModuleChangedDTO) (bool, error) {
	err := r.client.Modules.Create().SetUserID(item.UserID).SetName("loyalty").SetIsEnabled(item.IsEnabled).SetConfigs(item.Configs).SetRevision(1).Exec(ctx)
	if ent.IsConstraintError(err) {
		return false, nil
	}
	return true, err
}

type accountCleanupSnapshot struct {
	modules     []*ent.Modules
	govee       []*ent.GoveeCredential
	hue         []*ent.HueCredential
	spotify     []*ent.SpotifyCredential
	quotes      []*ent.Quote
	automations []*ent.Automation
	winnerIDs   []int
}

func (r *Modules) captureAccountCleanup(ctx context.Context, id uint64) (accountCleanupSnapshot, error) {
	var snapshot accountCleanupSnapshot
	var err error
	snapshot.modules, err = r.client.Modules.Query().Where(modules.UserIDEQ(id)).All(ctx)
	if err != nil {
		return snapshot, err
	}
	snapshot.govee, err = r.client.GoveeCredential.Query().Where(goveecredential.UserIDEQ(id)).All(ctx)
	if err != nil {
		return snapshot, err
	}
	snapshot.hue, err = r.client.HueCredential.Query().Where(huecredential.UserIDEQ(id)).All(ctx)
	if err != nil {
		return snapshot, err
	}
	snapshot.spotify, err = r.client.SpotifyCredential.Query().Where(spotifycredential.UserIDEQ(id)).All(ctx)
	if err != nil {
		return snapshot, err
	}
	snapshot.quotes, err = r.client.Quote.Query().Where(quote.UserIDEQ(id)).All(ctx)
	if err != nil {
		return snapshot, err
	}
	snapshot.automations, err = r.client.Automation.Query().Where(entautomation.UserID(id)).All(ctx)
	if err != nil {
		return snapshot, err
	}
	snapshot.winnerIDs, err = r.client.GiveawayWinner.Query().Where(giveawaywinner.UserID(id)).
		Order(ent.Desc(giveawaywinner.FieldID)).Limit(1).IDs(ctx)
	return snapshot, err
}

func (r *Modules) authorizeAccountCleanup(ctx context.Context, id uint64, epoch int64, snapshot accountCleanupSnapshot) (bool, error) {
	resolveCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	current, err := r.instanceResolver(resolveCtx, id)
	if err != nil {
		return false, err
	}
	if current < 0 {
		return false, errors.New("invalid canonical account instance")
	}
	if current > 0 && current != epoch {
		return false, nil
	}
	return !snapshot.hasNewerLoyalty(epoch), nil
}

func (s accountCleanupSnapshot) hasNewerLoyalty(epoch int64) bool {
	for _, row := range s.modules {
		if newerLoyaltyRow(row, epoch) {
			return true
		}
	}
	return false
}

func (r *Modules) deleteAccountSnapshot(ctx context.Context, id uint64, epoch int64, snapshot accountCleanupSnapshot) (bool, error) {
	err := db.WithTx(ctx, r.client, func(tx *ent.Tx) error {
		newer, err := newerPersistedLoyalty(ctx, tx, id, epoch)
		if err != nil {
			return err
		}
		if newer {
			return errStaleAccount
		}
		if err := snapshot.deleteCapturedRows(ctx, tx); err != nil {
			return err
		}
		if err := r.recipeState.deleteChannelRows(ctx, tx, id); err != nil {
			return err
		}
		return snapshot.deleteGiveawayWinners(ctx, tx, id)
	})
	if errors.Is(err, errStaleAccount) {
		return false, nil
	}
	return err == nil, err
}

func (s accountCleanupSnapshot) deleteGiveawayWinners(ctx context.Context, tx *ent.Tx, id uint64) error {
	if len(s.winnerIDs) == 0 {
		return nil
	}
	_, err := tx.GiveawayWinner.Delete().Where(giveawaywinner.UserID(id), giveawaywinner.IDLTE(s.winnerIDs[0])).Exec(ctx)
	return err
}

func newerPersistedLoyalty(ctx context.Context, tx *ent.Tx, id uint64, epoch int64) (bool, error) {
	row, err := tx.Modules.Query().Where(modules.UserIDEQ(id), modules.NameEQ("loyalty")).Only(ctx)
	if ent.IsNotFound(err) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return accountInstance(row.Configs) > epoch, nil
}

func (s accountCleanupSnapshot) deleteCapturedRows(ctx context.Context, tx *ent.Tx) error {
	if err := s.deleteModules(ctx, tx); err != nil {
		return err
	}
	if err := s.deleteLights(ctx, tx); err != nil {
		return err
	}
	if err := s.deleteSpotify(ctx, tx); err != nil {
		return err
	}
	if err := s.deleteQuotes(ctx, tx); err != nil {
		return err
	}
	return s.deleteAutomations(ctx, tx)
}

func (s accountCleanupSnapshot) deleteAutomations(ctx context.Context, tx *ent.Tx) error {
	for _, row := range s.automations {
		if _, err := tx.Automation.Delete().Where(entautomation.ID(row.ID), entautomation.Revision(row.Revision)).Exec(ctx); err != nil {
			return err
		}
	}
	return nil
}

func (s accountCleanupSnapshot) deleteModules(ctx context.Context, tx *ent.Tx) error {
	for _, row := range s.modules {
		if _, err := tx.Modules.Delete().Where(modules.IDEQ(row.ID), modules.RevisionEQ(row.Revision), modules.UpdatedAtEQ(row.UpdatedAt)).Exec(ctx); err != nil {
			return err
		}
	}
	return nil
}

func (s accountCleanupSnapshot) deleteLights(ctx context.Context, tx *ent.Tx) error {
	for _, row := range s.govee {
		if _, err := tx.GoveeCredential.Delete().Where(goveecredential.IDEQ(row.ID), goveecredential.UpdatedAtEQ(row.UpdatedAt), goveecredential.KeyEncEQ(row.KeyEnc)).Exec(ctx); err != nil {
			return err
		}
	}
	return s.deleteHue(ctx, tx)
}

func (s accountCleanupSnapshot) deleteHue(ctx context.Context, tx *ent.Tx) error {
	for _, row := range s.hue {
		if _, err := tx.HueCredential.Delete().Where(huecredential.IDEQ(row.ID), huecredential.ConnectionEncEQ(row.ConnectionEnc)).Exec(ctx); err != nil {
			return err
		}
	}
	return nil
}

func (s accountCleanupSnapshot) deleteSpotify(ctx context.Context, tx *ent.Tx) error {
	for _, row := range s.spotify {
		if _, err := tx.SpotifyCredential.Delete().Where(spotifyCleanupConditions(row)...).Exec(ctx); err != nil {
			return err
		}
	}
	return nil
}

func spotifyCleanupConditions(row *ent.SpotifyCredential) []predicate.SpotifyCredential {
	conditions := []predicate.SpotifyCredential{spotifycredential.IDEQ(row.ID), spotifycredential.UpdatedAtEQ(row.UpdatedAt), spotifycredential.ClientIDEQ(row.ClientID), spotifycredential.ScopesEQ(row.Scopes)}
	if row.TokenEnc == nil {
		conditions = append(conditions, spotifycredential.TokenEncIsNil())
	} else {
		conditions = append(conditions, spotifycredential.TokenEncEQ(row.TokenEnc))
	}
	if row.ClientSecretEnc == nil {
		conditions = append(conditions, spotifycredential.ClientSecretEncIsNil())
	} else {
		conditions = append(conditions, spotifycredential.ClientSecretEncEQ(row.ClientSecretEnc))
	}
	return conditions
}

func (s accountCleanupSnapshot) deleteQuotes(ctx context.Context, tx *ent.Tx) error {
	for _, row := range s.quotes {
		if _, err := tx.Quote.Delete().Where(quote.IDEQ(row.ID), quote.CreatedAtEQ(row.CreatedAt), quote.TextEQ(row.Text), quote.AddedByEQ(row.AddedBy)).Exec(ctx); err != nil {
			return err
		}
	}
	return nil
}

func newerLoyaltyRow(row *ent.Modules, epoch int64) bool {
	if row.Name != "loyalty" {
		return false
	}
	return accountInstance(row.Configs) > epoch
}
