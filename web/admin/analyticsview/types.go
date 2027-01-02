// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package analyticsview

import "encoding/json"

type Phrase struct {
	Key    string            `json:"key"`
	Params map[string]string `json:"params,omitempty"`
}

type Name struct {
	Phrase
	Text *string
}

func textName(text string) Name { return Name{Text: &text} }

func keyName(key string) Name { return Name{Phrase: Phrase{Key: key}} }

func (n Name) MarshalJSON() ([]byte, error) {
	if n.Text != nil {
		return json.Marshal(struct {
			Text string `json:"text"`
		}{*n.Text})
	}
	return json.Marshal(n.Phrase)
}

type Kpi struct {
	Key   string    `json:"key"`
	Value string    `json:"value"`
	Unit  *Phrase   `json:"unit"`
	Delta Phrase    `json:"delta"`
	Trend direction `json:"trend"`
}

type Bar struct {
	ID        string  `json:"id"`
	Name      Name    `json:"name"`
	Value     int64   `json:"value"`
	ValueText string  `json:"valueText"`
	Secondary *Phrase `json:"secondary"`
}

type Fact struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

type GainLossPoint struct {
	At     int64 `json:"at"`
	Gained int64 `json:"gained"`
	Lost   int64 `json:"lost"`
}

type GainLoss struct {
	Points   []GainLossPoint `json:"points"`
	Gained   int64           `json:"gained"`
	Lost     int64           `json:"lost"`
	Net      int64           `json:"net"`
	LossDays int             `json:"lossDays"`
}

type FlowLine struct {
	Key    string `json:"key"`
	Name   Phrase `json:"name"`
	Tone   string `json:"tone"`
	Dashed bool   `json:"dashed,omitempty"`
}

type Flow struct {
	Lines  []FlowLine         `json:"lines"`
	Points []map[string]int64 `json:"points"`
	Facts  []Fact             `json:"facts"`
}

type TableCell struct {
	Text string `json:"text"`
}

type TableRow struct {
	ID    string      `json:"id"`
	Name  Name        `json:"name"`
	Cells []TableCell `json:"cells"`
}

type DataTable struct {
	Columns []string   `json:"columns"`
	Rows    []TableRow `json:"rows"`
}

type CohortCell struct {
	Percent string  `json:"percent"`
	Count   string  `json:"count"`
	Heat    float64 `json:"heat"`
}

type CohortLine struct {
	Week  string        `json:"week"`
	Size  string        `json:"size"`
	Cells []*CohortCell `json:"cells"`
}

type Period struct {
	Start string `json:"start"`
	End   string `json:"end"`
}

type Growth struct {
	Signups       Series    `json:"signups"`
	GainLoss      GainLoss  `json:"gainLoss"`
	Stops         Flow      `json:"stops"`
	Inactive      Flow      `json:"inactive"`
	Dormant       Flow      `json:"dormant"`
	Funnel        []Bar     `json:"funnel"`
	Churn         []Bar     `json:"churn"`
	ChurnFacts    []Fact    `json:"churnFacts"`
	Presets       []Bar     `json:"presets"`
	ActivationAge []Bar     `json:"activationAge"`
	Onboarding    []Bar     `json:"onboarding"`
	Imports       DataTable `json:"imports"`
	SignupSources DataTable `json:"signupSources"`
	Onboarded     []Fact    `json:"onboarded"`
	Login         []Bar     `json:"login"`
	Trials        []Fact    `json:"trials"`
}

type Engagement struct {
	Active   Series `json:"active"`
	Live     Series `json:"live"`
	Messages Series `json:"messages"`
	Answered Series `json:"answered"`
	Facts    []Fact `json:"facts"`
}

type Retention struct {
	Horizon int          `json:"horizon"`
	Rows    []CohortLine `json:"rows"`
}

type Revenue struct {
	Plans         DataTable `json:"plans"`
	Sources       []Bar     `json:"sources"`
	Billing       []Bar     `json:"billing"`
	BillingFacts  []Fact    `json:"billingFacts"`
	Conversion    DataTable `json:"conversion"`
	Checkout      DataTable `json:"checkout"`
	CheckoutFacts []Fact    `json:"checkoutFacts"`
}

type Features struct {
	Modules      DataTable `json:"modules"`
	Breadth      DataTable `json:"breadth"`
	BreadthFacts []Fact    `json:"breadthFacts"`
	Integrations []Bar     `json:"integrations"`
	PagesHidden  []Bar     `json:"pagesHidden"`
	Dashboard    []Bar     `json:"dashboard"`
}

type Commands struct {
	BuiltIn DataTable `json:"builtIn"`
	Custom  []Fact    `json:"custom"`
	Perms   []Bar     `json:"perms"`
	Flags   []Bar     `json:"flags"`
}

type Audience struct {
	Sizes      []Bar  `json:"sizes"`
	Locales    []Bar  `json:"locales"`
	Delegating []Fact `json:"delegating"`
	Runtime    []Bar  `json:"runtime"`
	Desktop    []Bar  `json:"desktop"`
}

type Community struct {
	Ticks    []Bar     `json:"ticks"`
	Timers   []Bar     `json:"timers"`
	Rounds   DataTable `json:"rounds"`
	Entrants DataTable `json:"entrants"`
	Points   []Bar     `json:"points"`
	Rewards  DataTable `json:"rewards"`
}

type Recipes struct {
	Runs     []Bar     `json:"runs"`
	Outcomes DataTable `json:"outcomes"`
	Channels Kpi       `json:"channels"`
	Totals   DataTable `json:"totals"`
}

type Reliability struct {
	Drops      DataTable `json:"drops"`
	DailyDrops Series    `json:"dailyDrops"`
	Providers  DataTable `json:"providers"`
	Songs      []Bar     `json:"songs"`
	SongFacts  []Fact    `json:"songFacts"`
	Blocked    []Bar     `json:"blocked"`
	Flags      DataTable `json:"flags"`
}

type Overlays struct {
	Usage    DataTable `json:"usage"`
	Sections []Bar     `json:"sections"`
	Kinds    []Bar     `json:"kinds"`
	Variants []Bar     `json:"variants"`
}

type View struct {
	Empty       bool        `json:"empty"`
	Period      Period      `json:"period"`
	Kpis        []Kpi       `json:"kpis"`
	Growth      Growth      `json:"growth"`
	Engagement  Engagement  `json:"engagement"`
	Retention   Retention   `json:"retention"`
	Revenue     Revenue     `json:"revenue"`
	Features    Features    `json:"features"`
	Commands    Commands    `json:"commands"`
	Audience    Audience    `json:"audience"`
	Community   Community   `json:"community"`
	Recipes     Recipes     `json:"recipes"`
	Reliability Reliability `json:"reliability"`
	Overlays    Overlays    `json:"overlays"`
}
