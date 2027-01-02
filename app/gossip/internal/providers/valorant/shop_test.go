// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package valorant

import (
	"fmt"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"ItsBagelBot/app/gossip/internal/provider"
	"ItsBagelBot/app/gossip/internal/providertest"
	gossiprpc "ItsBagelBot/internal/domain/rpc/gossip"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const testBundleAssetID = "d087f4fd-4942-d782-c76c-5e84dc307a66"

const (
	skinsBody = `{"status":200,"data":[
	  {"uuid":"skin-a","displayName":"Reaver Vandal","displayIcon":"https://media.test/reaver.png","contentTierUuid":"tier-ultra",
	   "levels":[{"uuid":"level-a1","displayName":"Reaver Vandal Level 1"},{"uuid":"level-a2","displayName":"Reaver Vandal Level 2"}]},
	  {"uuid":"skin-b","displayName":"Prime Phantom","displayIcon":"https://media.test/prime.png","contentTierUuid":"tier-deluxe",
	   "levels":[{"uuid":"level-b1","displayName":"Prime Phantom Level 1"}]}
	]}`
	tiersBody = `{"status":200,"data":[
	  {"uuid":"tier-ultra","displayName":"ULTRA Edition","backgroundColor":"#b8903ce6"},
	  {"uuid":"tier-deluxe","displayName":"Deluxe Edition","backgroundColor":"#fd7d02e6"}
	]}`
)

var featuredBody = fmt.Sprintf(`{"status":200,"data":{"FeaturedBundle":{"Bundle":{
  "ID":"69f5f8ea-3022-40f0-9d62-aefb7d09dcaf",
  "DataAssetID":%q,
  "CurrencyID":"85ad13f7-3d1b-5128-9eb2-7cd8ee0b5741",
  "TotalDiscountPercent":0.451,
  "DurationRemainingInSeconds":874496,
  "Items":[
    {"Item":{"ItemTypeID":"e7c63390-97b1-4a2a-8a2b-0b5cbbde9697","ItemID":"level-a1","Amount":1},
     "BasePrice":4350.0,"DiscountPercent":0.45,"DiscountedPrice":2393},
    {"Item":{"ItemTypeID":"e7c63390-97b1-4a2a-8a2b-0b5cbbde9697","ItemID":"level-b1","Amount":1},
     "BasePrice":2175.0,"DiscountPercent":0.45,"DiscountedPrice":1196},
    {"Item":{"ItemTypeID":"dd3bf334-87f3-405d-8fd7-ac8064ae2756","ItemID":"buddy-1","Amount":1},
     "BasePrice":325.0,"DiscountPercent":0.0,"DiscountedPrice":0},
    {"Item":{"ItemTypeID":"e7c63390-97b1-4a2a-8a2b-0b5cbbde9697","ItemID":"level-unknown","Amount":1},
     "BasePrice":900.0,"DiscountPercent":0.0,"DiscountedPrice":0}
  ]
}}}}`,
	testBundleAssetID)

func newShopProvider(t *testing.T) (provider.Provider, func() [3]int) {
	t.Helper()
	var mu sync.Mutex
	skinHits, tierHits, storeHits := 0, 0, 0

	henrik := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		require.Equal(t, "/valorant/v1/store-featured", r.URL.Path)
		storeHits++
		fmt.Fprint(w, featuredBody)
	})
	content := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		switch r.URL.Path {
		case "/v1/weapons/skins":
			skinHits++
			fmt.Fprint(w, skinsBody)
		case "/v1/contenttiers":
			tierHits++
			fmt.Fprint(w, tiersBody)
		default:
			t.Errorf("unexpected content path %s", r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	})
	hits := func() [3]int {
		mu.Lock()
		defer mu.Unlock()
		return [3]int{skinHits, tierHits, storeHits}
	}
	return newTestProvider(t, henrik, content), hits
}

func TestShopJoinsTheFeaturedBundleAgainstTheCatalogue(t *testing.T) {
	p, hits := newShopProvider(t)

	reply := providertest.Call[gossiprpc.ValorantShopReply](t, p, "shop", gossiprpc.Request{})

	assert.Empty(t, reply.Error)
	assert.False(t, reply.Empty)
	assert.InDelta(t, time.Now().Unix()+874496, reply.ResetUnix, 60, "Riot's countdown becomes a deadline")

	require.Len(t, reply.Items, 2, "non-skin items and catalogue misses never render")
	first := reply.Items[0]
	assert.Equal(t, "Reaver Vandal", first.Name, "bundle items key on level uuids, resolved to the parent skin")
	assert.Equal(t, int64(2393), first.Price, "discounted price wins over base")
	assert.Equal(t, "ULTRA Edition", first.Tier)
	assert.Equal(t, "#b8903ce6", first.Color)
	assert.Equal(t, int64(1196), reply.Items[1].Price)

	require.Equal(t, [3]int{1, 1, 1}, hits(), "catalogues cache for a day; one store fetch serves the window")

	again := providertest.Call[gossiprpc.ValorantShopReply](t, p, "shop", gossiprpc.Request{})
	assert.Equal(t, reply, again)
	require.Equal(t, [3]int{1, 1, 1}, hits(), "nothing re-fetches inside the six-hour window")
}

func TestShopTellsAnEmptyRotationFromAMissingOne(t *testing.T) {
	content := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprint(w, `{"data":[]}`)
	})
	for _, tc := range []struct {
		name, store, refusal string
		empty                bool
	}{
		{"a rotation without skins", `{"data":{"FeaturedBundle":{"Bundle":{"DurationRemainingInSeconds":60,"Items":[]}}}}`, "", true},
		{"a store answer without a rotation", `{"data":{}}`, "the shop is unavailable right now", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			henrik := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { fmt.Fprint(w, tc.store) })

			reply := providertest.Call[gossiprpc.ValorantShopReply](t, newTestProvider(t, henrik, content), "shop", gossiprpc.Request{})

			assert.Equal(t, tc.refusal, reply.Error)
			assert.Equal(t, tc.empty, reply.Empty)
		})
	}
}

func TestShopUnknownSkinsAreSkippedButCountedHonestly(t *testing.T) {
	p, _ := newShopProvider(t)
	reply := providertest.Call[gossiprpc.ValorantShopReply](t, p, "shop", gossiprpc.Request{})
	assert.Equal(t, 2, reply.Count)
	require.Len(t, reply.Items, reply.Count)
	for _, item := range reply.Items {
		assert.NotEmpty(t, strings.TrimSpace(item.Name))
		assert.Positive(t, item.Price)
	}
}
