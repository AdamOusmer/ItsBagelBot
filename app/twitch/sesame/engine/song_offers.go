// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package engine

import (
	"context"
	"strconv"
	"time"

	gossiprpc "ItsBagelBot/internal/domain/rpc/gossip"
	pkg_valkey "ItsBagelBot/pkg/valkey"

	"github.com/valkey-io/valkey-go"
)

const (
	songOfferPrefix = "songqueue:offer:"
	songOfferTTL    = 2 * time.Minute
)

type SongOfferKey struct {
	Channel uint64
	Viewer  string
}

func (k SongOfferKey) name() string {
	return songOfferPrefix + strconv.FormatUint(k.Channel, 10) + ":" + k.Viewer
}

type SongOffers interface {
	Offer(context.Context, SongOfferKey, gossiprpc.SpotifyTrack) error
	Take(context.Context, SongOfferKey) (gossiprpc.SpotifyTrack, bool, error)
}

type ValkeySongOffers struct{ client valkey.Client }

func NewValkeySongOffers(client valkey.Client) *ValkeySongOffers {
	return &ValkeySongOffers{client: pkg_valkey.Primary(client)}
}

func (s *ValkeySongOffers) Offer(ctx context.Context, key SongOfferKey, track gossiprpc.SpotifyTrack) error {
	return pkg_valkey.SetJSON(ctx, pkg_valkey.NewKV(s.client), pkg_valkey.Key{Name: key.name(), TTL: songOfferTTL}, track)
}

func (s *ValkeySongOffers) Take(ctx context.Context, key SongOfferKey) (gossiprpc.SpotifyTrack, bool, error) {
	track, found, err := pkg_valkey.ReadJSON[gossiprpc.SpotifyTrack](ctx, s.client, key.name())
	if err != nil || !found {
		return gossiprpc.SpotifyTrack{}, false, err
	}
	taken, err := pkg_valkey.NewKV(s.client).DelCount(ctx, key.name())
	return track, taken, err
}
