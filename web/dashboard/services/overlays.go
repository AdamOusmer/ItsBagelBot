// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package services

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"io"
	"net/http"
	"sync"

	"ItsBagelBot/internal/domain/overlays"
	overlaysfeed "ItsBagelBot/internal/domain/overlays/feed"
	domainrpc "ItsBagelBot/internal/domain/rpc"
	overlaysrpc "ItsBagelBot/internal/domain/rpc/overlays"
	"ItsBagelBot/pkg/codec"

	"ItsBagelBot/web/dashboard/platform/rpc"
	"ItsBagelBot/web/dashboard/platform/session"
)

type UploadKind string

const (
	UploadAssets  UploadKind = "assets"
	UploadImports UploadKind = "imports"
)

var uploadPaths = map[UploadKind]string{
	UploadAssets:  overlaysrpc.AssetUploadPath,
	UploadImports: overlaysrpc.ImportUploadPath,
}

type OverlayView struct {
	Songs    *overlaysrpc.SongsConfig `json:"songs,omitempty"`
	ID       uint64                   `json:"id"`
	Kind     string                   `json:"kind"`
	Template string                   `json:"template,omitempty"`
	Name     string                   `json:"name"`
	Revision uint64                   `json:"revision"`
	URL      string                   `json:"url,omitempty"`
}

type SystemSettings struct {
	ID       uint64                    `json:"id"`
	Config   overlaysrpc.PoweredConfig `json:"config"`
	Songs    overlaysrpc.SongsConfig   `json:"songs"`
	Revision uint64                    `json:"revision"`
}

type SystemSave struct {
	ID       uint64
	Config   overlaysrpc.PoweredConfig
	Songs    overlaysrpc.SongsConfig
	Revision uint64
}

type CustomOverlay struct {
	ID       uint64           `json:"id"`
	Name     string           `json:"name"`
	Revision uint64           `json:"revision"`
	Document codec.RawMessage `json:"document"`
	URL      string           `json:"url,omitempty"`
}

type CustomSave struct {
	ID       uint64
	Document overlays.Document
}

type FeedState struct {
	Control  overlaysfeed.Control  `json:"control"`
	Subathon overlaysfeed.Subathon `json:"subathon"`
}

type UploadPart struct {
	Kind   UploadKind
	Ticket string
	Query  string
	Size   int64
	Body   io.Reader
}

func (s *Services) overlaySubject(verb string) string { return s.Config.Subjects.Overlays + "." + verb }

func overlayOwner(cur *session.Session) overlaysrpc.OverlayUserRequest {
	return overlaysrpc.OverlayUserRequest{UserID: cur.EffectiveID()}
}

func overlayRef(cur *session.Session, id uint64) overlaysrpc.OverlayRefRequest {
	return overlaysrpc.OverlayRefRequest{OverlayUserRequest: overlayOwner(cur), ID: id}
}

func overlayViewOf(wire overlaysrpc.OverlayView) OverlayView {
	return OverlayView{Songs: wire.Songs, ID: wire.ID, Kind: wire.Kind, Template: wire.Template, Name: wire.Name, Revision: wire.Revision, URL: wire.URL}
}

type systemDocument struct {
	Config *overlaysrpc.PoweredConfig `json:"config"`
	Songs  *overlaysrpc.SongsConfig   `json:"songs"`
}

func systemSettingsOf(wire overlaysrpc.OverlayView) SystemSettings {
	settings := SystemSettings{ID: wire.ID, Revision: wire.Revision, Config: overlaysrpc.DefaultPoweredConfig(), Songs: overlaysrpc.DefaultSongsConfig()}
	var document systemDocument
	if len(wire.Document) == 0 || codec.Unmarshal(wire.Document, &document) != nil {
		return settings
	}
	if document.Config != nil {
		settings.Config = *document.Config
	}
	if document.Songs != nil {
		settings.Songs = *document.Songs
	}
	return settings
}

func customOverlayOf(wire overlaysrpc.OverlayView) CustomOverlay {
	return CustomOverlay{ID: wire.ID, Name: wire.Name, Revision: wire.Revision, Document: wire.Document, URL: wire.URL}
}

func (s *Services) OverlayList(ctx context.Context, cur *session.Session) ([]OverlayView, error) {
	reply, err := rpc.Request[overlaysrpc.OverlayListReply](ctx, s.RPC, rpc.Call{Subject: s.overlaySubject("overlay.list"), Body: overlayOwner(cur), Timeout: rpc.ReadTimeout})
	views := make([]OverlayView, 0, len(reply.Overlays))
	for _, wire := range reply.Overlays {
		views = append(views, overlayViewOf(wire))
	}
	return views, err
}

func (s *Services) overlayWrite(ctx context.Context, verb string, payload any) (overlaysrpc.OverlayView, error) {
	return rpc.Request[overlaysrpc.OverlayView](ctx, s.RPC, rpc.Call{Subject: s.overlaySubject(verb), Body: payload, Timeout: rpc.WriteTimeout})
}

func (s *Services) OverlayAddTemplate(ctx context.Context, cur *session.Session, req overlaysrpc.OverlayAddTemplateRequest) (OverlayView, error) {
	req.OverlayUserRequest = overlayOwner(cur)
	wire, err := s.overlayWrite(ctx, "overlay.add_template", req)
	return overlayViewOf(wire), err
}

func (s *Services) OverlayRotate(ctx context.Context, cur *session.Session, id uint64) (OverlayView, error) {
	wire, err := s.overlayWrite(ctx, "overlay.rotate", overlayRef(cur, id))
	return overlayViewOf(wire), err
}

func (s *Services) OverlayDelete(ctx context.Context, cur *session.Session, id uint64) error {
	_, err := s.overlayWrite(ctx, "overlay.delete", overlayRef(cur, id))
	return err
}

func (s *Services) overlayRead(ctx context.Context, cur *session.Session, id uint64) (overlaysrpc.OverlayView, error) {
	return rpc.Request[overlaysrpc.OverlayView](ctx, s.RPC, rpc.Call{Subject: s.overlaySubject("overlay.get"), Body: overlayRef(cur, id), Timeout: rpc.ReadTimeout})
}

func (s *Services) SystemGet(ctx context.Context, cur *session.Session, id uint64) (SystemSettings, error) {
	wire, err := s.overlayRead(ctx, cur, id)
	return systemSettingsOf(wire), err
}

func (s *Services) SystemSave(ctx context.Context, cur *session.Session, save SystemSave) (SystemSettings, error) {
	request := overlaysrpc.OverlaySaveRequest{OverlayRefRequest: overlayRef(cur, save.ID), Config: save.Config, Songs: save.Songs, Revision: save.Revision}
	wire, err := s.overlayWrite(ctx, "overlay.save", request)
	return systemSettingsOf(wire), err
}

func (s *Services) CustomGet(ctx context.Context, cur *session.Session, id uint64) (*CustomOverlay, error) {
	wire, err := s.overlayRead(ctx, cur, id)
	if err != nil || wire.Kind != string(overlays.KindCustom) {
		return nil, err
	}
	overlay := customOverlayOf(wire)
	return &overlay, nil
}

func overlayRefusal(refusal domainrpc.Refusal) error {
	if refusal.Error == "" {
		return nil
	}
	return rpc.Refusal(refusal.Error, refusal.Code)
}

func (s *Services) CustomSave(ctx context.Context, cur *session.Session, save CustomSave) (saved CustomOverlay, current *CustomOverlay, err error) {
	document, err := codec.Marshal(save.Document)
	if err != nil {
		return CustomOverlay{}, nil, err
	}
	request := overlaysrpc.OverlaySaveRequest{OverlayRefRequest: overlayRef(cur, save.ID), Document: document, Revision: uint64(save.Document.Rev)}
	reply, err := rpc.Reply[overlaysrpc.OverlayView](ctx, s.RPC, rpc.Call{Subject: s.overlaySubject("overlay.save"), Body: request, Timeout: rpc.WriteTimeout})
	if err != nil {
		return CustomOverlay{}, nil, err
	}
	refused := overlayRefusal(reply.Refusal)
	holdsConflict := reply.Code == domainrpc.CodeConflict && len(reply.Document) > 0
	if refused != nil && holdsConflict {
		held := customOverlayOf(reply)
		current = &held
	}
	return customOverlayOf(reply), current, refused
}

func (s *Services) CustomCreate(ctx context.Context, cur *session.Session, document overlays.Document) (CustomOverlay, error) {
	raw, err := codec.Marshal(document)
	if err != nil {
		return CustomOverlay{}, err
	}
	wire, err := s.overlayWrite(ctx, "overlay.create_custom", overlaysrpc.OverlayCreateCustomRequest{OverlayUserRequest: overlayOwner(cur), Document: raw})
	return customOverlayOf(wire), err
}

func (s *Services) AssetBegin(ctx context.Context, cur *session.Session, size int64, displayName string) (overlaysrpc.UploadTicket, error) {
	request := overlaysrpc.AssetBeginRequest{OverlayUserRequest: overlayOwner(cur), DisplayName: displayName, DeclaredSize: size}
	return rpc.Request[overlaysrpc.UploadTicket](ctx, s.RPC, rpc.Call{Subject: s.overlaySubject("assets.begin"), Body: request, Timeout: rpc.WriteTimeout})
}

func (s *Services) ImportBegin(ctx context.Context, cur *session.Session, size int64, dryRun bool) (overlaysrpc.UploadTicket, error) {
	request := overlaysrpc.ImportBeginRequest{OverlayUserRequest: overlayOwner(cur), DeclaredSize: size, DryRun: dryRun}
	return rpc.Request[overlaysrpc.UploadTicket](ctx, s.RPC, rpc.Call{Subject: s.overlaySubject("imports.begin"), Body: request, Timeout: rpc.WriteTimeout})
}

func (s *Services) AssetList(ctx context.Context, cur *session.Session) ([]overlaysrpc.AssetView, error) {
	reply, err := rpc.Request[overlaysrpc.AssetListReply](ctx, s.RPC, rpc.Call{Subject: s.overlaySubject("assets.list"), Body: overlayOwner(cur), Timeout: rpc.ReadTimeout})
	if reply.Assets == nil {
		reply.Assets = []overlaysrpc.AssetView{}
	}
	return reply.Assets, err
}

func (s *Services) AssetDelete(ctx context.Context, cur *session.Session, assetID string) error {
	request := overlaysrpc.AssetRefRequest{OverlayUserRequest: overlayOwner(cur), ID: assetID}
	_, err := rpc.Request[overlaysrpc.AssetDeleteReply](ctx, s.RPC, rpc.Call{Subject: s.overlaySubject("assets.delete"), Body: request, Timeout: rpc.WriteTimeout})
	return err
}

func (s *Services) FeedControl(ctx context.Context, cur *session.Session, action overlaysrpc.FeedAction, args overlaysrpc.FeedControlArgs) (FeedState, error) {
	request := overlaysrpc.FeedControlRequest{UserID: cur.EffectiveID(), Actor: cur.UserID, Action: action, Args: args}
	reply, err := rpc.Request[overlaysrpc.FeedControlReply](ctx, s.RPC, rpc.Call{Subject: s.overlaySubject("feed.control"), Body: request, Timeout: rpc.WriteTimeout})
	return FeedState{Control: reply.Control, Subathon: reply.Subathon}, err
}

var uploadClients sync.Map

func uploadClient(caPEM string) *http.Client {
	if cached, ok := uploadClients.Load(caPEM); ok {
		return cached.(*http.Client)
	}
	transport := http.DefaultTransport.(*http.Transport).Clone()
	if caPEM != "" {
		pool := x509.NewCertPool()
		pool.AppendCertsFromPEM([]byte(caPEM))
		transport.TLSClientConfig = &tls.Config{RootCAs: pool, MinVersion: tls.VersionTLS13}
	}
	client := &http.Client{Transport: transport}
	actual, _ := uploadClients.LoadOrStore(caPEM, client)
	return actual.(*http.Client)
}

var errUnknownUploadKind = errors.New("unknown upload kind")

func (s *Services) RelayUploadPart(ctx context.Context, part UploadPart) (int, []byte, error) {
	path, ok := uploadPaths[part.Kind]
	if !ok {
		return 0, nil, errUnknownUploadKind
	}
	body := io.Reader(http.NoBody)
	if part.Size > 0 {
		body = part.Body
	}
	target := s.Config.OverlaysInternal.URL + path + part.Ticket + "?" + part.Query
	req, err := http.NewRequestWithContext(ctx, http.MethodPut, target, body)
	if err != nil {
		return 0, nil, err
	}
	req.ContentLength = part.Size
	req.Header.Set("Content-Type", "application/octet-stream")
	res, err := uploadClient(s.Config.OverlaysInternal.CAPEM).Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer res.Body.Close()
	data, err := io.ReadAll(res.Body)
	return res.StatusCode, data, err
}
