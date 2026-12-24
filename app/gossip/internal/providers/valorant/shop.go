// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package valorant

import (
	"context"
	"net/http"
	"sort"
	"time"

	"ItsBagelBot/app/gossip/internal/core"
	"ItsBagelBot/app/gossip/internal/provider"
	gossiprpc "ItsBagelBot/internal/domain/rpc/gossip"

	"golang.org/x/sync/errgroup"
)

type featuredWire struct {
	Data struct {
		FeaturedBundle struct {
			Bundle featuredBundle `json:"Bundle"`
		} `json:"FeaturedBundle"`
	} `json:"data"`
}

type featuredBundle struct {
	DurationRemainingInSeconds float64        `json:"DurationRemainingInSeconds"`
	Items                      []featuredItem `json:"Items"`
}

// Prices arrive as JSON floats; an int64 field fails the whole store decode.
type featuredItem struct {
	Item struct {
		ItemTypeID string  `json:"ItemTypeID"`
		ItemID     string  `json:"ItemID"`
		Amount     float64 `json:"Amount"`
	} `json:"Item"`
	BasePrice       float64 `json:"BasePrice"`
	DiscountPercent float64 `json:"DiscountPercent"`
	DiscountedPrice float64 `json:"DiscountedPrice"`
}

type skinsWire struct {
	Data []skinAsset `json:"data"`
}

type skinAsset struct {
	UUID            string `json:"uuid"`
	DisplayName     string `json:"displayName"`
	DisplayIcon     string `json:"displayIcon"`
	ContentTierUUID string `json:"contentTierUuid"`
	Levels          []struct {
		UUID string `json:"uuid"`
	} `json:"levels"`
}

type tiersWire struct {
	Data []tierAsset `json:"data"`
}

type tierAsset struct {
	UUID            string `json:"uuid"`
	DisplayName     string `json:"displayName"`
	BackgroundColor string `json:"backgroundColor"`
}

const skinTTL = 24 * time.Hour

func (p *api) skinCatalogue(ctx context.Context) (map[string]skinAsset, error) {
	key := core.Key(providerName, "skins", "catalogue")
	return core.Cached(ctx, p.cache, key, skinTTL, negativeTTL, nil, func(ctx context.Context) (map[string]skinAsset, error) {
		var wire skinsWire
		if err := p.content.GetJSON(ctx, "/v1/weapons/skins", nil, &wire); err != nil {
			return nil, err
		}
		catalogue := make(map[string]skinAsset, len(wire.Data)*4)
		for _, asset := range wire.Data {
			catalogue[asset.UUID] = asset
			for _, level := range asset.Levels {
				catalogue[level.UUID] = asset
			}
		}
		return catalogue, nil
	})
}

func (p *api) contentTiers(ctx context.Context) (map[string]tierAsset, error) {
	key := core.Key(providerName, "tiers", "content")
	return core.Cached(ctx, p.cache, key, skinTTL, negativeTTL, nil, func(ctx context.Context) (map[string]tierAsset, error) {
		var wire tiersWire
		if err := p.content.GetJSON(ctx, "/v1/contenttiers", nil, &wire); err != nil {
			return nil, err
		}
		tiers := make(map[string]tierAsset, len(wire.Data))
		for _, asset := range wire.Data {
			tiers[asset.UUID] = asset
		}
		return tiers, nil
	})
}

func (p *api) shopFetch(ctx context.Context, _ gossiprpc.Request, _ provider.ID) (any, error) {
	var wire featuredWire
	var catalogue map[string]skinAsset
	var tiers map[string]tierAsset

	group, groupCtx := errgroup.WithContext(ctx)
	group.Go(func() error {
		return p.http.GetJSON(groupCtx, "/valorant/v1/store-featured", nil, &wire)
	})
	group.Go(func() error {
		var err error
		catalogue, err = p.skinCatalogue(groupCtx)
		return err
	})
	group.Go(func() error {
		var err error
		tiers, err = p.contentTiers(groupCtx)
		return err
	})
	if err := group.Wait(); err != nil {
		return nil, err
	}

	bundle := wire.Data.FeaturedBundle.Bundle
	if bundle.DurationRemainingInSeconds <= 0 {
		return nil, &core.UpstreamError{Status: http.StatusNotFound, Message: "the shop is unavailable right now"}
	}
	items := make([]gossiprpc.ValorantShopItem, 0, len(bundle.Items))
	for _, entry := range bundle.Items {
		skin, ok := catalogue[entry.Item.ItemID]
		if !ok {
			continue
		}
		effective := entry.BasePrice
		if entry.DiscountedPrice > 0 {
			effective = entry.DiscountedPrice
		}
		item := gossiprpc.ValorantShopItem{Name: skin.DisplayName, Price: int64(effective), Icon: skin.DisplayIcon}
		if tier, ok := tiers[skin.ContentTierUUID]; ok {
			item.Tier = tier.DisplayName
			item.Color = tier.BackgroundColor
		}
		items = append(items, item)
	}
	sort.SliceStable(items, func(i, j int) bool { return items[i].Price > items[j].Price })
	remaining := time.Duration(bundle.DurationRemainingInSeconds) * time.Second
	return gossiprpc.ValorantShopReply{
		ResetUnix: time.Now().Add(remaining).Unix(),
		Items:     items,
		Count:     len(items),
		Empty:     len(items) == 0,
	}, nil
}
