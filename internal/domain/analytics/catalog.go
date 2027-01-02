// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

// Values outside this catalog are dropped: it is the only guard keeping
// identifiers and free text out of the aggregate store.
package analytics

import (
	"regexp"
	"slices"

	"ItsBagelBot/internal/domain/account"
	"ItsBagelBot/internal/domain/consent"
	"ItsBagelBot/internal/domain/perm"
	overlaysrpc "ItsBagelBot/internal/domain/rpc/overlays"
)

type Metric string

type Kind string

type Type uint8

const (
	Counter Type = iota + 1
	Distinct
	Level
)

type Window uint8

const (
	Day Window = 1 << iota
	Week
	Month
)

type Spec struct {
	Type    Type
	Dims    []Kind
	Windows Window
}

const (
	ChatMessages     Metric = "chat.messages"
	ChatAnswered     Metric = "chat.answered"
	CommandUses      Metric = "command.uses"
	CommandChannels  Metric = "command.channels"
	ModuleEvents     Metric = "module.events"
	TimerFires       Metric = "timer.fires"
	Lifecycle        Metric = "lifecycle"
	OnboardingPreset Metric = "onboarding.preset"
	ModuleToggles    Metric = "module.toggles"
	CustomCommands   Metric = "custom.commands"
	LiveStarts       Metric = "live.starts"
	ChannelsLive     Metric = "channels.live"
	ChannelsSize     Metric = "channels.size"
	ChannelsActive   Metric = "channels.active"
	ModuleActive     Metric = "module.active"
	CohortActive     Metric = "cohort.active"
	BillingEvents    Metric = "billing.events"

	AccountsTotal         Metric = "accounts.total"
	AccountsBotEnabled    Metric = "accounts.bot_enabled"
	AccountsOnboarded     Metric = "accounts.onboarded"
	AccountsPaidSource    Metric = "accounts.paid_source"
	AccountsCancelPending Metric = "accounts.cancel_pending"
	AccountsPaymentFailed Metric = "accounts.payment_failed"
	AccountsLocale        Metric = "accounts.locale"
	AccountsMarketing     Metric = "accounts.marketing"
	AccountsPagesHidden   Metric = "accounts.pages_hidden"
	AccountsBySignupWeek  Metric = "accounts.by_signup_week"
	PaidBySignupWeek      Metric = "accounts.paid_by_signup_week"

	ModulesRows           Metric = "modules.rows"
	ModulesDefaults       Metric = "modules.defaults"
	ModulesBreadth        Metric = "modules.breadth"
	IntegrationsConnected Metric = "integrations.connected"
	CustomTotal           Metric = "custom.total"
	CustomPerm            Metric = "custom.perm"
	CustomFlags           Metric = "custom.flags"
	CustomChannels        Metric = "custom.channels"

	RecipeRuns         Metric = "recipe.runs"
	RecipeChannels     Metric = "recipe.channels"
	RecipesTotal       Metric = "recipes.total"
	ActivationAge      Metric = "activation.age"
	CommandBlocked     Metric = "command.blocked"
	SongRequests       Metric = "songs.requests"
	ProviderCalls      Metric = "provider.calls"
	OutgressDropped    Metric = "outgress.dropped"
	DashboardViews     Metric = "dashboard.views"
	BillingCheckout    Metric = "billing.checkout"
	ImportRuns         Metric = "import.runs"
	OnboardingSteps    Metric = "onboarding.steps"
	AccountsDelegating Metric = "accounts.delegating"
	TimersTicks        Metric = "timers.ticks"
	TimersTotal        Metric = "timers.total"
	AutomodFlags       Metric = "automod.flags"
	AccountsRuntime    Metric = "accounts.runtime"
	AccountsInactive   Metric = "accounts.inactive"
	GamesRounds        Metric = "games.rounds"
	GamesEntrants      Metric = "games.entrants"
	PointsFlows        Metric = "points.flows"
	RewardsRedeems     Metric = "rewards.redeems"
	AuthLogin          Metric = "auth.login"
	DesktopGrants      Metric = "desktop.grants"
	SignupVia          Metric = "signup.via"
	UpsellClicks       Metric = "upsell.clicks"

	MarketingConsents     Metric = "marketing.consents"
	MarketingSuppressions Metric = "marketing.suppressions"

	OverlayOpens    Metric = "overlay.opens"
	OverlaySeconds  Metric = "overlay.seconds"
	OverlayShows    Metric = "overlay.shows"
	OverlayCloses   Metric = "overlay.closes"
	OverlayChannels Metric = "overlay.channels"
	OverlayAdds     Metric = "overlay.adds"
	OverlayRemoves  Metric = "overlay.removes"
	OverlayRestyles Metric = "overlay.restyles"
)

const (
	KindModule    Kind = "module"
	KindCommand   Kind = "command"
	KindLifecycle Kind = "lifecycle"
	KindPreset    Kind = "preset"
	KindToggle    Kind = "toggle"
	KindChange    Kind = "change"
	KindWeek      Kind = "week"
	KindTier      Kind = "tier"
	KindSource    Kind = "source"
	KindLocale    Kind = "locale"
	KindBilling   Kind = "billing"
	KindPage      Kind = "page"
	KindState     Kind = "state"
	KindBreadth   Kind = "breadth"
	KindLink      Kind = "link"
	KindActive    Kind = "active"
	KindPerm      Kind = "perm"
	KindFlag      Kind = "flag"
	KindTrigger   Kind = "trigger"
	KindOutcome   Kind = "outcome"
	KindAge       Kind = "age"
	KindBlock     Kind = "block"
	KindSong      Kind = "song"
	KindProvider  Kind = "provider"
	KindFetch     Kind = "fetch"
	KindSend      Kind = "send"
	KindDrop      Kind = "drop"
	KindSection   Kind = "section"
	KindRole      Kind = "role"
	KindPlan      Kind = "plan"
	KindCheckout  Kind = "checkout"
	KindImport    Kind = "import"
	KindStep      Kind = "step"
	KindOnboard   Kind = "onboard"
	KindTick      Kind = "tick"
	KindOpt       Kind = "opt"
	KindRule      Kind = "rule"
	KindMode      Kind = "mode"
	KindRuntime   Kind = "runtime"
	KindInactive  Kind = "inactive"
	KindStatus    Kind = "status"
	KindGame      Kind = "game"
	KindEnd       Kind = "end"
	KindBucket    Kind = "bucket"
	KindFlow      Kind = "flow"
	KindFeature   Kind = "feature"
	KindRedeem    Kind = "redeem"
	KindLogin     Kind = "login"
	KindPlatform  Kind = "platform"
	KindSize      Kind = "size"
	KindVia       Kind = "via"
	KindStage     Kind = "stage"
	KindPlacement Kind = "placement"

	KindConsentSource Kind = "consent_source"
	KindSuppression   Kind = "suppression"

	KindOverlaySection Kind = "overlay_section"
	KindOverlayKind    Kind = "overlay_kind"
	KindOverlayVariant Kind = "overlay_variant"
)

var overlayDims = []Kind{KindOverlaySection, KindOverlayKind, KindOverlayVariant}

// CustomCommand stands in for every custom command name, which is streamer-written text.
const CustomCommand = "custom"

var catalog = map[Metric]Spec{
	ChatMessages:     {Type: Counter},
	ChatAnswered:     {Type: Counter},
	CommandUses:      {Type: Counter, Dims: []Kind{KindCommand}},
	CommandChannels:  {Type: Distinct, Dims: []Kind{KindCommand}, Windows: Week},
	ModuleEvents:     {Type: Counter, Dims: []Kind{KindModule}},
	TimerFires:       {Type: Counter},
	Lifecycle:        {Type: Counter, Dims: []Kind{KindLifecycle}},
	OnboardingPreset: {Type: Counter, Dims: []Kind{KindPreset}},
	ModuleToggles:    {Type: Counter, Dims: []Kind{KindModule, KindToggle}},
	CustomCommands:   {Type: Counter, Dims: []Kind{KindChange}},
	LiveStarts:       {Type: Counter},
	ChannelsLive:     {Type: Distinct, Windows: Day | Week | Month},
	ChannelsSize:     {Type: Distinct, Dims: []Kind{KindSize}, Windows: Week | Month},
	ChannelsActive:   {Type: Distinct, Windows: Day | Week | Month},
	ModuleActive:     {Type: Distinct, Dims: []Kind{KindModule}, Windows: Day | Week},
	CohortActive:     {Type: Distinct, Dims: []Kind{KindWeek}, Windows: Week},
	BillingEvents:    {Type: Counter, Dims: []Kind{KindBilling}},

	AccountsTotal:         {Type: Level, Dims: []Kind{KindTier}},
	AccountsBotEnabled:    {Type: Level, Dims: []Kind{KindTier}},
	AccountsOnboarded:     {Type: Level},
	AccountsPaidSource:    {Type: Level, Dims: []Kind{KindSource}},
	AccountsCancelPending: {Type: Level},
	AccountsPaymentFailed: {Type: Level},
	AccountsLocale:        {Type: Level, Dims: []Kind{KindLocale}},
	AccountsMarketing:     {Type: Level, Dims: []Kind{KindStatus}},
	AccountsPagesHidden:   {Type: Level, Dims: []Kind{KindPage}},
	AccountsBySignupWeek:  {Type: Level, Dims: []Kind{KindWeek}},
	PaidBySignupWeek:      {Type: Level, Dims: []Kind{KindWeek}},

	ModulesRows:           {Type: Level, Dims: []Kind{KindModule, KindState}},
	ModulesDefaults:       {Type: Level, Dims: []Kind{KindModule}},
	ModulesBreadth:        {Type: Level, Dims: []Kind{KindBreadth}},
	IntegrationsConnected: {Type: Level, Dims: []Kind{KindLink}},
	CustomTotal:           {Type: Level, Dims: []Kind{KindActive}},
	CustomPerm:            {Type: Level, Dims: []Kind{KindPerm}},
	CustomFlags:           {Type: Level, Dims: []Kind{KindFlag}},
	CustomChannels:        {Type: Level},

	RecipeRuns:         {Type: Counter, Dims: []Kind{KindTrigger, KindOutcome}},
	RecipeChannels:     {Type: Distinct, Windows: Day | Week | Month},
	RecipesTotal:       {Type: Level, Dims: []Kind{KindTrigger, KindState}},
	ActivationAge:      {Type: Distinct, Dims: []Kind{KindAge}, Windows: Day | Week},
	CommandBlocked:     {Type: Counter, Dims: []Kind{KindBlock}},
	SongRequests:       {Type: Counter, Dims: []Kind{KindSong}},
	ProviderCalls:      {Type: Counter, Dims: []Kind{KindProvider, KindFetch}},
	OutgressDropped:    {Type: Counter, Dims: []Kind{KindSend, KindDrop}},
	DashboardViews:     {Type: Counter, Dims: []Kind{KindSection, KindRole}},
	BillingCheckout:    {Type: Counter, Dims: []Kind{KindPlan, KindCheckout}},
	ImportRuns:         {Type: Counter, Dims: []Kind{KindImport, KindStep}},
	OnboardingSteps:    {Type: Counter, Dims: []Kind{KindOnboard}},
	AccountsDelegating: {Type: Level},
	TimersTicks:        {Type: Counter, Dims: []Kind{KindTick}},
	TimersTotal:        {Type: Level, Dims: []Kind{KindOpt}},
	AutomodFlags:       {Type: Counter, Dims: []Kind{KindRule, KindMode}},
	AccountsRuntime:    {Type: Level, Dims: []Kind{KindRuntime}},
	AccountsInactive:   {Type: Level, Dims: []Kind{KindInactive}},
	GamesRounds:        {Type: Counter, Dims: []Kind{KindGame, KindEnd}},
	GamesEntrants:      {Type: Counter, Dims: []Kind{KindGame, KindBucket}},
	PointsFlows:        {Type: Counter, Dims: []Kind{KindFlow}},
	RewardsRedeems:     {Type: Counter, Dims: []Kind{KindFeature, KindRedeem}},
	AuthLogin:          {Type: Counter, Dims: []Kind{KindLogin}},
	DesktopGrants:      {Type: Level, Dims: []Kind{KindPlatform}},
	SignupVia:          {Type: Counter, Dims: []Kind{KindVia, KindStage}},
	UpsellClicks:       {Type: Counter, Dims: []Kind{KindPlacement}},

	MarketingConsents:     {Type: Counter, Dims: []Kind{KindStatus, KindConsentSource}},
	MarketingSuppressions: {Type: Counter, Dims: []Kind{KindSuppression}},

	OverlayOpens:    {Type: Counter, Dims: overlayDims},
	OverlaySeconds:  {Type: Counter, Dims: overlayDims},
	OverlayShows:    {Type: Counter, Dims: overlayDims},
	OverlayCloses:   {Type: Counter, Dims: overlayDims},
	OverlayChannels: {Type: Distinct, Dims: overlayDims, Windows: Day | Week | Month},
	OverlayAdds:     {Type: Counter, Dims: overlayDims},
	OverlayRemoves:  {Type: Counter, Dims: overlayDims},
	OverlayRestyles: {Type: Counter, Dims: overlayDims},
}

var enums = map[Kind][]string{
	KindLifecycle: {"signup", "onboarded", "bot_enabled", "bot_disabled", "revoked", "chat_banned", "dormant", "account_deleted", "trial_promoted", "access_restored", "unbanned", "woke"},
	KindPreset:    {"start-new", "integrate", "quiet", "import", "songs"},
	KindToggle:    {"on", "off"},
	KindChange:    {"created", "deleted"},
	KindTier:      {string(account.Free), string(account.Paid), string(account.VIP)},
	KindSource:    {string(account.SourceTebex), string(account.SourceAdmin), string(account.SourceGiveaway), "vip"},
	KindBilling:   {"activate", "cancel_requested", "cancel_aborted", "revoke", "payment_failed", "expired"},
	KindPage:      {"commands", "leaderboard", "songqueue"},
	KindState:     {"on", "off"},
	KindLink:      {"spotify", "govee", "fetch_key"},
	KindActive:    {"active", "inactive"},
	KindPerm:      perm.Names(),
	KindFlag:      {"online_only", "aliased", "cooldown", "counter"},
	KindTrigger:   {"command", "event", "timer", "reward", "manual", "countdown"},
	KindOutcome:   {"ok", "skipped", "partial", "failed", "limited"},
	KindAge:       {"d0", "d1", "d2_6", "d7_13", "d14_29", "d30p"},
	KindBlock:     {"perm", "offline", "cooldown"},
	KindSong:      {"queued", "off", "perm", "offline", "not_found", "queue_full", "player_refused", "blocked", "banned"},
	KindFetch:     {"ok", "denied", "limited", "upstream_error", "timeout", "bad_def", "error"},
	KindSend:      {"chat", "helix"},
	KindDrop:      {"auth", "rejected", "exhausted", "chat_dropped"},
	KindSection: {
		"overview", "commands", "flows", "automations", "modules", "timers", "loyalty", "counters",
		"quotes", "songqueue", "channelpoints", "govee", "voice", "overlays", "billing", "settings", "access",
	},
	KindRole:     {"owner", "delegate"},
	KindPlan:     {"monthly", "single", "gift"},
	KindCheckout: {"redirected", "blocked", "unavailable", "rejected"},
	KindImport:   {"streamelements", "fossabot", "moobot", "nightbot", "streamlabs_desktop", "wizebot"},
	KindStep:     {"preview_ok", "preview_failed", "committed", "commit_failed"},
	KindOnboard:  {"viewed", "consent_missing", "save_failed"},
	KindTick:     {"fired", "gated", "stopped", "floor", "blank", "refused"},
	KindOpt:      {"plain", "gated", "capped", "ends", "offline"},
	KindRule:     {"ip_logger", "scam", "phish", "heuristic", "block_term", "lex_hate", "lex_harassment", "lex_sexual", "lex_profanity", "council_campaign", "repeat", "campaign", "shield_mode", "other"},
	KindMode:     {"shadow", "enforced"},
	KindRuntime:  {"active", "dormant", "blocked", "disabled", "recovering", "degraded"},
	KindInactive: {"banned", "revoked", "disabled", "other"},
	KindStatus:   {string(consent.None), string(consent.Granted), string(consent.Withdrawn)},
	KindGame:     {"raffle", "mraffle", "duel", "gamble"},
	KindEnd:      {"drawn", "empty", "cancelled", "declined", "no_show", "won", "lost"},
	KindBucket:   {"1", "2_4", "5_19", "20_99", "100p"},
	KindFlow:     {"gamble", "duel_stake", "transfer", "adjust", "reward_grant", "raffle_payout"},
	KindFeature:  {"channelpoints", "govee"},
	KindRedeem:   {"ok", "offline", "bad_input", "setup", "busy", "unreachable"},
	KindLogin:    {"started", "ok", "declined", "oauth", "state", "bot", "scope", "link", "retry", "banned"},
	KindPlatform: {"macos", "windows", "linux"},
	KindSize:     {"v0_9", "v10_49", "v50_199", "v200_999", "v1kp"},
	KindVia: {
		"chatgpt", "gemini", "claude", "perplexity", "copilot", "google", "bing", "duckduckgo", "yahoo",
		"twitch", "youtube", "reddit", "x", "discord", "github", "docs", "other", "direct", "none",
	},
	KindStage:     {"started", "signup"},
	KindPlacement: {"overview"},
	KindConsentSource: {
		string(consent.Welcome), string(consent.Settings), string(consent.Prompt), string(consent.Consent),
		string(consent.PreferencePage), string(consent.OneClick), string(consent.Complaint), string(consent.Admin),
		string(consent.AddressChanged),
	},
	KindSuppression:    {string(consent.SuppressUnsubscribe), string(consent.SuppressComplaint), string(consent.SuppressHardBounce)},
	KindOverlaySection: names(overlaysrpc.UsageSections()),
	KindOverlayKind:    names(overlaysrpc.UsageKinds()),
}

func names[T ~string](values []T) []string {
	out := make([]string, len(values))
	for i, v := range values {
		out[i] = string(v)
	}
	return out
}

var registeredKinds = []Kind{KindModule, KindCommand, KindOverlayVariant}

var shapes = map[Kind]*regexp.Regexp{
	KindModule:   regexp.MustCompile(`^[a-z0-9][a-z0-9_.-]{0,63}$`),
	KindCommand:  regexp.MustCompile(`^[a-z0-9][a-z0-9_.-]{0,63}$`),
	KindWeek:     regexp.MustCompile(`^[0-9]{4}-W[0-9]{2}$`),
	KindLocale:   regexp.MustCompile(`^[a-z]{2}(-[A-Za-z]{2,4})?$`),
	KindBreadth:  regexp.MustCompile(`^[0-9]{1,3}$`),
	KindProvider: regexp.MustCompile(`^[a-z0-9][a-z0-9_.-]{0,63}$`),

	KindOverlayVariant: regexp.MustCompile(`^(-|[a-z0-9][a-z0-9_.-]{0,63})$`),
}

func Lookup(m Metric) (Spec, bool) {
	spec, ok := catalog[m]
	return spec, ok
}

func Metrics() []Metric {
	out := make([]Metric, 0, len(catalog))
	for m := range catalog {
		out = append(out, m)
	}
	slices.Sort(out)
	return out
}

func ParseWindow(code string) (Window, bool) {
	switch code {
	case "d":
		return Day, true
	case "w":
		return Week, true
	case "m":
		return Month, true
	}
	return 0, false
}

func Enum(k Kind) []string { return slices.Clone(enums[k]) }

type Registry map[Kind]map[string]struct{}

func NewRegistry(names map[Kind][]string) Registry {
	reg := Registry{}
	for kind, values := range names {
		set := map[string]struct{}{}
		for _, v := range values {
			if ShapeOK(kind, v) {
				set[v] = struct{}{}
			}
		}
		reg[kind] = set
	}
	return reg
}

// A nil registry accepts any well-shaped registered value; only stores that
// never see raw input may pass nil.
func Valid(m Metric, t Type, dims []string, reg Registry) bool {
	spec, ok := catalog[m]
	if !ok || !spec.fits(t, dims) {
		return false
	}
	for i, kind := range spec.Dims {
		if !valueOK(kind, dims[i], reg) {
			return false
		}
	}
	return true
}

func (s Spec) fits(t Type, dims []string) bool {
	return s.Type == t && len(dims) == len(s.Dims)
}

func valueOK(kind Kind, v string, reg Registry) bool {
	if values, ok := enums[kind]; ok {
		return slices.Contains(values, v)
	}
	if kind == KindCommand && v == CustomCommand {
		return true
	}
	if reg != nil && registered(kind) {
		_, ok := reg[kind][v]
		return ok
	}
	return ShapeOK(kind, v)
}

func registered(kind Kind) bool {
	return slices.Contains(registeredKinds, kind)
}

func ShapeOK(kind Kind, v string) bool {
	re, ok := shapes[kind]
	return ok && re.MatchString(v)
}
