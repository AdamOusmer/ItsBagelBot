// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package services_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"ItsBagelBot/internal/domain/rpc/giveaways"
	"ItsBagelBot/pkg/bus/bustest"

	"ItsBagelBot/web/console/platform/rpc"

	"ItsBagelBot/web/admin/services"
)

func engagementServices(t *testing.T, replies map[string]string) *services.Services {
	nc := bustest.NATS(t)
	for subject, reply := range replies {
		bustest.Respond(t, nc, subject, reply)
	}
	return &services.Services{RPC: rpc.NewClient(nc), Config: services.Config{Subjects: services.Subjects{Loyalty: "rpc.loyalty", Marketing: "rpc.admin.marketing"}}}
}

func TestBotCounterList(t *testing.T) {
	cases := []struct {
		name    string
		reply   string
		want    []services.BotCounter
		wantErr string
	}{
		{"maps values to decimal strings", `{"counters":[{"name":"deaths","scope":"bot","value":"12"}]}`, []services.BotCounter{{Name: "deaths", Scope: "bot", Value: "12"}}, ""},
		{"negative value is refused", `{"counters":[{"name":"deaths","scope":"bot","value":"-1"}]}`, nil, "invalid counter value from loyalty"},
		{"service refusal surfaces", `{"error":"boom"}`, nil, "boom"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			svc := engagementServices(t, map[string]string{"rpc.loyalty.counter.list": c.reply})
			got, err := svc.BotCounterList(context.Background())
			if c.wantErr != "" {
				require.EqualError(t, err, c.wantErr)
				return
			}
			require.NoError(t, err)
			require.Equal(t, c.want, got)
		})
	}
}

func TestBotCounterSetUnknown(t *testing.T) {
	svc := engagementServices(t, map[string]string{"rpc.loyalty.counter.set": `{}`})
	err := svc.BotCounterSet(context.Background(), services.BotCounterWrite{Name: "deaths", Value: "3"})
	require.Equal(t, rpc.CodeNotFound, rpc.CodeOf(err))
}

func TestGiveawayGetMapsCandidatesAndDraw(t *testing.T) {
	reply := `{"campaign":{"id":"c1","title":"T","status":"drawn","winner_count":1,"prize_months":2,"version":4,"created_at":"2026-01-02T03:04:05Z"},
		"awards":[{"id":"a1","user_id":7,"state":"selected","billing_state":"pending","email_state":"queued","selected_at":"2026-01-03T00:00:00Z"}],
		"candidates":[{"user_id":7,"username":"seven","eligible":true},{"user_id":8,"eligible":false,"exclusion_reason":"banned"}],
		"draw":{"pool_digest":"abc","algorithm_version":"crypto-rand-partial-fisher-yates-v1"},
		"capabilities":{"new_awards_enabled":true}}`
	svc := engagementServices(t, map[string]string{giveaways.AdminPrefix + ".get": reply})
	got, err := svc.GiveawayGet(context.Background(), services.GiveawayRef{ActorID: "1", CampaignID: "c1"})
	require.NoError(t, err)
	require.Equal(t, "seven", got.Winners[0].Login)
	require.Equal(t, "random_draw", got.SelectionMethod)
	require.Equal(t, 1, *got.EligibleCount)
	require.False(t, got.Excluded[0].Includable)
}

func TestCampaignOperateRequiresCampaign(t *testing.T) {
	svc := engagementServices(t, map[string]string{"rpc.admin.marketing.campaign_approve": `{}`, "rpc.admin.marketing.campaign_test": `{}`})
	ref := services.CampaignRef{ActorID: "1", ID: 5, Revision: 2}
	require.EqualError(t, svc.CampaignOperate(context.Background(), services.CampaignApprove, ref), "Campaign service returned no campaign.")
	require.NoError(t, svc.CampaignOperate(context.Background(), services.CampaignTest, ref))
}
