// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package repository

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"time"

	"ItsBagelBot/app/db/overlays/ent"
	entoverlay "ItsBagelBot/app/db/overlays/ent/overlay"
	"ItsBagelBot/app/db/overlays/ent/poweredoverlay"
	"ItsBagelBot/app/db/overlays/ent/predicate"
	catalog "ItsBagelBot/internal/domain/analytics"
	"ItsBagelBot/internal/domain/event/data"
	"ItsBagelBot/internal/domain/overlays"
	overlaysrpc "ItsBagelBot/internal/domain/rpc/overlays"
	"ItsBagelBot/pkg/bus"
	"ItsBagelBot/pkg/codec"
	"ItsBagelBot/pkg/db"
)

var (
	ErrUnknownTemplate = errors.New("unknown overlay template")
	ErrNotConfigurable = errors.New("overlay has no template config")
)

const migrateBatch = 200

type systemSettings struct {
	Widget *overlaysrpc.WidgetConfig
	Config *overlaysrpc.PoweredConfig
	Songs  *overlaysrpc.SongsConfig
}

type systemTemplate struct {
	name     string
	single   bool
	defaults func() systemSettings
	saved    func(overlaysrpc.OverlaySaveRequest) systemSettings
}

func widgetTemplate(kind overlays.WidgetKind, name string) systemTemplate {
	return systemTemplate{
		name: name,
		defaults: func() systemSettings {
			return systemSettings{Widget: &overlaysrpc.WidgetConfig{Kind: string(kind), Settings: map[string]any{}}}
		},
		saved: func(req overlaysrpc.OverlaySaveRequest) systemSettings { return systemSettings{Widget: req.Widget} },
	}
}

func onePerChannel(t systemTemplate) systemTemplate {
	t.single = true
	return t
}

var systemTemplates = map[overlays.Template]systemTemplate{
	overlays.TemplatePet:     onePerChannel(widgetTemplate(overlays.WidgetKind(overlays.TemplatePet), "Stream pet")),
	overlays.TemplateMCSR:    widgetTemplate(overlays.WidgetKind(overlays.TemplateMCSR), "MCSR Ranked"),
	overlays.TemplateChatbox: widgetTemplate(overlays.WidgetChatbox, "Chatbox"),
	overlays.TemplatePowered: {
		name:     "Powered by Bagel",
		defaults: func() systemSettings { return poweredSettings(overlaysrpc.DefaultPoweredConfig()) },
		saved:    func(req overlaysrpc.OverlaySaveRequest) systemSettings { return poweredSettings(req.Config) },
	},
	overlays.TemplateSongs: {
		name:     "Song requests",
		defaults: func() systemSettings { return songSettings(overlaysrpc.DefaultSongsConfig()) },
		saved:    func(req overlaysrpc.OverlaySaveRequest) systemSettings { return songSettings(req.Songs) },
	},
}

func poweredSettings(cfg overlaysrpc.PoweredConfig) systemSettings {
	return systemSettings{Config: &cfg}
}

func songSettings(cfg overlaysrpc.SongsConfig) systemSettings { return systemSettings{Songs: &cfg} }

type systemOverlay struct {
	Instance  bool
	UserID    uint64
	Template  overlays.Template
	TokenHash overlaysrpc.TokenHash
	Settings  systemSettings
	CreatedAt time.Time
}

func (s systemOverlay) createdAt() time.Time {
	if s.CreatedAt.IsZero() {
		return time.Now().UTC().Truncate(time.Microsecond)
	}
	return s.CreatedAt.UTC().Truncate(time.Microsecond)
}

func systemDocument(template overlays.Template, settings systemSettings, revision uint64) (codec.RawMessage, error) {
	doc := overlays.Document{
		Version: overlays.Version, Kind: overlays.KindSystem, ID: string(template), Name: systemTemplates[template].name,
		Rev: int64(revision), Template: template, Widget: settings.Widget, Config: settings.Config, Songs: settings.Songs,
	}
	if err := overlays.Validate(doc); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrInvalidConfig, err)
	}
	return codec.Marshal(doc)
}

func (r *Overlays) systemCreate(s systemOverlay) (*ent.OverlayCreate, error) {
	template, known := systemTemplates[s.Template]
	if !known {
		return nil, ErrUnknownTemplate
	}
	document, err := systemDocument(s.Template, s.Settings, 1)
	if err != nil {
		return nil, err
	}
	create := r.client.Overlay.Create().
		SetUserID(s.UserID).
		SetKind(entoverlay.KindSystem).
		SetName(template.name).
		SetTokenHash(string(s.TokenHash)).
		SetDocument(document).
		SetRevision(1)
	if !s.Instance {
		create.SetTemplate(string(s.Template))
	}
	return create.SetCreatedAt(s.createdAt()), nil
}

func (r *Overlays) ListOverlays(ctx context.Context, userID uint64) ([]overlaysrpc.Overlay, error) {
	rows, err := db.WithQuery(ctx, func(ctx context.Context) ([]*ent.Overlay, error) {
		return r.client.Overlay.Query().Where(entoverlay.UserID(userID)).Order(ent.Asc(entoverlay.FieldID)).All(ctx)
	})
	list := make([]overlaysrpc.Overlay, len(rows))
	for i, row := range rows {
		list[i] = cloudOverlayOf(row)
	}
	return list, err
}

func (r *Overlays) GetOverlay(ctx context.Context, userID, id uint64) (overlaysrpc.Overlay, error) {
	return r.findOverlay(ctx, entoverlay.UserID(userID), entoverlay.ID(int(id)))
}

func (r *Overlays) OverlayByHash(ctx context.Context, hash overlaysrpc.TokenHash) (overlaysrpc.Overlay, error) {
	if !hash.Valid() {
		return overlaysrpc.Overlay{}, ErrNotFound
	}
	return r.findOverlay(ctx, entoverlay.TokenHash(string(hash)))
}

func (r *Overlays) OverlayByOwner(ctx context.Context, userID uint64, template overlays.Template) (overlaysrpc.Overlay, error) {
	return r.findOverlay(ctx, entoverlay.UserID(userID), entoverlay.Template(string(template)))
}

func (r *Overlays) findOverlay(ctx context.Context, where ...predicate.Overlay) (overlaysrpc.Overlay, error) {
	row, err := db.WithQuery(ctx, r.client.Overlay.Query().Where(where...).Only)
	if ent.IsNotFound(err) {
		return overlaysrpc.Overlay{}, ErrNotFound
	}
	if err != nil {
		return overlaysrpc.Overlay{}, err
	}
	return cloudOverlayOf(row), nil
}

func templateSettings(req overlaysrpc.OverlayAddTemplateRequest) (systemSettings, error) {
	system, known := systemTemplates[overlays.Template(req.Template)]
	if !known {
		return systemSettings{}, ErrUnknownTemplate
	}
	if system.single && req.Instance {
		return systemSettings{}, ErrInvalidConfig
	}
	settings := system.defaults()
	if req.Style == "" {
		return settings, nil
	}
	return settings.styled(req)
}

func (s systemSettings) styled(req overlaysrpc.OverlayAddTemplateRequest) (systemSettings, error) {
	switch {
	case !req.Instance:
		return systemSettings{}, ErrInvalidConfig
	case req.Template == string(overlays.TemplateMCSR):
		s.Widget.Settings["layout"] = string(req.Style)
	case s.Widget != nil:
		return systemSettings{}, ErrInvalidConfig
	case s.Config != nil:
		s.Config.Style = overlaysrpc.PoweredStyle(req.Style)
	default:
		s.Songs.Style = req.Style
	}
	return s, nil
}

func (r *Overlays) AddTemplate(ctx context.Context, userID uint64, req overlaysrpc.OverlayAddTemplateRequest) (overlaysrpc.Overlay, string, error) {
	settings, err := templateSettings(req)
	if err != nil {
		return overlaysrpc.Overlay{}, "", err
	}
	template := req.Template
	token := NewToken()
	create, err := r.systemCreate(systemOverlay{
		UserID: userID, Template: overlays.Template(template), TokenHash: overlaysrpc.HashToken(token), Settings: settings, Instance: req.Instance,
	})
	if err != nil {
		return overlaysrpc.Overlay{}, "", err
	}
	row, err := db.WithQuery(ctx, create.Save)
	if !req.Instance && ent.IsConstraintError(err) {
		existing, findErr := r.findOverlay(ctx, entoverlay.UserID(userID), entoverlay.Template(template))
		if findErr != nil {
			return existing, "", err
		}
		return existing, "", nil
	}
	if err != nil {
		return overlaysrpc.Overlay{}, "", err
	}
	created := cloudOverlayOf(row)
	r.recordInstall(catalog.OverlayAdds, created.Document)
	return created, token, r.announceOverlay(ctx, data.OverlayChangedDTO{Overlay: created})
}

func matchesWidget(template string, widget *overlaysrpc.WidgetConfig) bool {
	if widget == nil {
		return !slices.Contains([]overlays.Template{overlays.TemplateMCSR, overlays.TemplatePet}, overlays.Template(template))
	}
	return widget.Kind == template
}

func (r *Overlays) SaveOverlay(ctx context.Context, userID uint64, req overlaysrpc.OverlaySaveRequest) (overlaysrpc.Overlay, error) {
	current, err := r.GetOverlay(ctx, userID, req.ID)
	if err != nil {
		return current, err
	}
	system, known := systemTemplates[overlays.Template(current.Template)]
	if !known {
		return current, ErrNotConfigurable
	}
	if !matchesWidget(current.Template, req.Widget) {
		return current, ErrInvalidConfig
	}
	if current.Revision != req.Revision {
		return current, ErrRevisionConflict
	}
	next := current
	next.Document, err = systemDocument(overlays.Template(current.Template), system.saved(req), current.Revision+1)
	if err != nil {
		return current, err
	}
	return r.writeOverlay(ctx, current, next)
}

func (r *Overlays) RotateOverlay(ctx context.Context, userID, id uint64) (overlaysrpc.Overlay, string, error) {
	current, err := r.GetOverlay(ctx, userID, id)
	if err != nil {
		return current, "", err
	}
	token := NewToken()
	next := current
	next.TokenHash = overlaysrpc.HashToken(token)
	next.Generation = max(current.Generation+1, int(time.Now().UnixMicro()))
	saved, err := r.writeOverlay(ctx, current, next)
	return saved, token, err
}

func (r *Overlays) writeOverlay(ctx context.Context, previous, next overlaysrpc.Overlay) (overlaysrpc.Overlay, error) {
	n, err := db.WithQuery(ctx, func(ctx context.Context) (int, error) {
		return r.client.Overlay.Update().
			Where(entoverlay.ID(int(next.ID)), entoverlay.Revision(previous.Revision)).
			SetName(next.Name).
			SetTokenHash(string(next.TokenHash)).
			SetGeneration(next.Generation).
			SetDocument(next.Document).
			SetRevision(previous.Revision + 1).
			Save(ctx)
	})
	if err != nil {
		return overlaysrpc.Overlay{}, err
	}
	if n == 0 {
		return previous, ErrRevisionConflict
	}
	next.Revision = previous.Revision + 1
	if restyled(previous.Document, next.Document) {
		r.recordInstall(catalog.OverlayRestyles, next.Document)
	}
	change := data.OverlayChangedDTO{Overlay: next}
	if previous.TokenHash != next.TokenHash {
		change.PreviousTokenHash = previous.TokenHash
	}
	return next, r.announceOverlay(ctx, change)
}

func (r *Overlays) DeleteOverlay(ctx context.Context, userID, id uint64) error {
	current, err := r.GetOverlay(ctx, userID, id)
	if err != nil {
		return err
	}
	if err := r.removeOverlay(ctx, current); err != nil {
		return err
	}
	r.recordInstall(catalog.OverlayRemoves, current.Document)
	return r.releaseAssets(ctx, userID, current)
}

// releaseAssets deletes the removed overlay's assets that no remaining overlay references.
func (r *Overlays) releaseAssets(ctx context.Context, userID uint64, removed overlaysrpc.Overlay) error {
	if removed.Kind != string(overlays.KindCustom) {
		return nil
	}
	var doc overlays.Document
	if err := codec.Unmarshal(removed.Document, &doc); err != nil {
		return err
	}
	for _, id := range slices.Sorted(maps.Keys(doc.Assets)) {
		err := r.DeleteAsset(ctx, userID, id)
		if err != nil && !keepsAsset(err) {
			return err
		}
	}
	return nil
}

func keepsAsset(err error) bool {
	return errors.Is(err, ErrAssetInUse) || errors.Is(err, ErrNotFound)
}

func (r *Overlays) removeOverlay(ctx context.Context, current overlaysrpc.Overlay) error {
	err := db.WithExec(ctx, func(ctx context.Context) error {
		return db.WithTx(ctx, r.client, func(tx *ent.Tx) error { return r.deleteOverlayRows(ctx, tx, current) })
	})
	if err != nil {
		return err
	}
	return r.announceOverlay(ctx, data.OverlayChangedDTO{Overlay: current, Deleted: true})
}

func (r *Overlays) deleteOverlayRows(ctx context.Context, tx *ent.Tx, current overlaysrpc.Overlay) error {
	n, err := tx.Overlay.Delete().Where(entoverlay.ID(int(current.ID)), entoverlay.Revision(current.Revision)).Exec(ctx)
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrRevisionConflict
	}
	if current.Template != string(overlays.TemplatePowered) {
		return nil
	}
	return r.deletePowered(ctx, tx.PoweredOverlay, poweredoverlay.UserID(current.UserID))
}

func (r *Overlays) deleteOverlays(ctx context.Context, userID uint64, cutoff time.Time) error {
	rows, err := db.WithQuery(ctx, func(ctx context.Context) ([]*ent.Overlay, error) {
		return r.client.Overlay.Query().Where(entoverlay.UserID(userID), entoverlay.CreatedAtLTE(cutoff.UTC().Truncate(time.Microsecond))).All(ctx)
	})
	if err != nil {
		return err
	}
	for _, row := range rows {
		if err := r.removeOverlay(ctx, cloudOverlayOf(row)); err != nil {
			return err
		}
	}
	return nil
}

func (r *Overlays) MigratePowered(ctx context.Context) error {
	after := 0
	for {
		rows, err := db.WithQuery(ctx, func(ctx context.Context) ([]*ent.PoweredOverlay, error) {
			return r.client.PoweredOverlay.Query().Where(poweredoverlay.IDGT(after)).Order(ent.Asc(poweredoverlay.FieldID)).Limit(migrateBatch).All(ctx)
		})
		if err != nil || len(rows) == 0 {
			return err
		}
		if err := r.importPowered(ctx, rows); err != nil {
			return err
		}
		after = rows[len(rows)-1].ID
	}
}

func (r *Overlays) importPowered(ctx context.Context, rows []*ent.PoweredOverlay) error {
	for _, row := range rows {
		create, err := r.systemCreate(systemOverlay{
			UserID: row.UserID, Template: overlays.TemplatePowered, TokenHash: overlaysrpc.HashToken(row.Token),
			Settings: poweredSettings(overlayOf(row).Config), CreatedAt: row.CreatedAt,
		})
		if err != nil {
			return err
		}
		insert := create.OnConflictColumns(entoverlay.FieldUserID, entoverlay.FieldTemplate).Ignore()
		if err := db.WithExec(ctx, insert.Exec); err != nil {
			return err
		}
	}
	return nil
}

func (r *Overlays) announceOverlay(ctx context.Context, change data.OverlayChangedDTO) error {
	return bus.PublishJSON(ctx, r.pub, data.SubjectOverlayChanged, change)
}

func cloudOverlayOf(row *ent.Overlay) overlaysrpc.Overlay {
	view := overlaysrpc.Overlay{
		ID: uint64(row.ID), UserID: row.UserID, Kind: string(row.Kind), Name: row.Name,
		TokenHash: overlaysrpc.TokenHash(row.TokenHash), Generation: row.Generation,
		Document: row.Document, Revision: row.Revision, CreatedAt: row.CreatedAt.UnixMicro(),
	}
	if row.Template != nil {
		view.Template = *row.Template
	} else if row.Kind == entoverlay.KindSystem {
		var doc struct {
			Template string `json:"template"`
		}
		if codec.Unmarshal(row.Document, &doc) == nil {
			view.Template = doc.Template
		}
	}
	return view
}
