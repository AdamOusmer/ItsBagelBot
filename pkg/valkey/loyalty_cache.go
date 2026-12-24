// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package valkey

import (
	"context"
	"strconv"
	"strings"

	"ItsBagelBot/pkg/cache"
	valkey_go "github.com/valkey-io/valkey-go"
)

const (
	loyaltyBalancePrefix        = "loyal:bal:"
	loyaltyCounterChannelPrefix = "loyal:cnt:c:"
	loyaltyCounterViewerPrefix  = "loyal:cnt:v:"
)

func LoyaltyBalanceKey(broadcasterID, viewerID uint64) string {
	return cache.PairKey(loyaltyBalancePrefix, broadcasterID, strconv.FormatUint(viewerID, 10))
}

func LoyaltyCounterChannelKey(broadcasterID uint64, name string) string {
	return cache.PairKey(loyaltyCounterChannelPrefix, broadcasterID, name)
}

func LoyaltyCounterViewerKey(broadcasterID uint64, name string) string {
	return cache.PairKey(loyaltyCounterViewerPrefix, broadcasterID, name)
}

type LoyaltyCache struct{ Client valkey_go.Client }

func (c *LoyaltyCache) Drop(ctx context.Context, e cache.Event) error {
	if c == nil {
		return nil
	}
	if len(e.Keys) == 0 {
		return (ScanUnlink{Match: "loyal:*", Count: 500, Filter: loyaltyChannel(e.ID).matches}).Run(ctx, c.Client)
	}
	keys := make([]string, 0, len(e.Keys))
	for _, raw := range e.Keys {
		id, err := strconv.ParseUint(raw, 10, 64)
		if err == nil && id != 0 {
			keys = append(keys, LoyaltyBalanceKey(e.ID, id))
		}
	}
	return UnlinkAll(ctx, c.Client, keys)
}

type loyaltyChannel uint64

func (id loyaltyChannel) matches(key string) bool {
	for _, prefix := range []string{loyaltyBalancePrefix, loyaltyCounterChannelPrefix, loyaltyCounterViewerPrefix} {
		if strings.HasPrefix(key, cache.PairKey(prefix, uint64(id), "")) {
			return true
		}
	}
	return false
}
