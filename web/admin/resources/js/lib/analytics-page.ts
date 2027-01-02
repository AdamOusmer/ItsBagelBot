// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

export const ANALYTICS_REFRESH_MS = 60_000;
export const ANALYTICS_DATA = 'admin:analytics';

export type Phrase = { key: string; params?: Record<string, string> };
export type Name = Phrase | { text: string };
export type Trend = 'up' | 'down' | 'flat';

export type Kpi = { key: string; value: string; unit: Phrase | null; delta: Phrase; trend: Trend };
export type Bar = { id: string; name: Name; value: number; valueText: string; secondary: Phrase | null };
export type Fact = { key: string; value: string };
export type Series = { values: number[]; labels: string[]; ticks: number[]; average: string; peak: string };
export type GainLossPoint = { at: number; gained: number; lost: number };
export type GainLoss = { points: GainLossPoint[]; gained: number; lost: number; net: number; lossDays: number };
export type FlowTone = 'accent' | 'warm' | 'danger';
export type FlowLine = { key: string; name: Phrase; tone: FlowTone; dashed?: boolean };
export type FlowPoint = { at: number; [key: string]: number };
export type Flow = { lines: FlowLine[]; points: FlowPoint[]; facts: Fact[] };
export type TableCell = { text: string };
export type TableRow = { id: string; name: Name; cells: TableCell[] };
export type DataTable = { columns: string[]; rows: TableRow[] };
export type CohortCell = { percent: string; count: string; heat: number };
export type CohortLine = { week: string; size: string; cells: (CohortCell | null)[] };

export type AnalyticsView = {
  empty: boolean;
  period: { start: string; end: string };
  kpis: Kpi[];
  growth: { signups: Series; gainLoss: GainLoss; stops: Flow; inactive: Flow; dormant: Flow; funnel: Bar[]; churn: Bar[]; churnFacts: Fact[]; presets: Bar[]; activationAge: Bar[]; onboarding: Bar[]; imports: DataTable; signupSources: DataTable; onboarded: Fact[]; login: Bar[]; trials: Fact[] };
  engagement: { active: Series; live: Series; messages: Series; answered: Series; facts: Fact[] };
  retention: { horizon: number; rows: CohortLine[] };
  revenue: { plans: DataTable; sources: Bar[]; billing: Bar[]; billingFacts: Fact[]; conversion: DataTable; checkout: DataTable; checkoutFacts: Fact[] };
  features: { modules: DataTable; breadth: DataTable; breadthFacts: Fact[]; integrations: Bar[]; pagesHidden: Bar[]; dashboard: Bar[] };
  commands: { builtIn: DataTable; custom: Fact[]; perms: Bar[]; flags: Bar[] };
  audience: { sizes: Bar[]; locales: Bar[]; delegating: Fact[]; runtime: Bar[]; desktop: Bar[] };
  community: { ticks: Bar[]; timers: Bar[]; rounds: DataTable; entrants: DataTable; points: Bar[]; rewards: DataTable };
  recipes: { runs: Bar[]; outcomes: DataTable; channels: Kpi; totals: DataTable };
  reliability: { drops: DataTable; dailyDrops: Series; providers: DataTable; songs: Bar[]; songFacts: Fact[]; blocked: Bar[]; flags: DataTable };
  overlays: { usage: DataTable; sections: Bar[]; kinds: Bar[]; variants: Bar[] };
};

export type DonationsView = { totals: DataTable; totalFacts: Fact[]; months: DataTable; kinds: Bar[] };
