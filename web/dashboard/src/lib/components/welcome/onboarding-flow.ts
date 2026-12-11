// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { LOCALES, type Locale } from '@bagel/kit/i18n';
import { SETUP_FEATURES, isSetupFeature, type SetupFeature } from '#lib/onboarding-features';
import { SPOTIFY_SCREENS } from '#lib/components/spotify/spotify-setup';

export type Setup = 'start-new' | 'integrate' | 'import' | 'quiet';
export const SETUPS: readonly Setup[] = ['start-new', 'integrate', 'import', 'quiet'];

export const STEP_LABELS = Object.freeze({
  hello: 'onboarding.railWelcome',
  consent: 'onboarding.railTerms',
  emails: 'onboarding.railEmails',
  improve: 'onboarding.railAnalytics',
  type: 'onboarding.railType',
  features: 'onboarding.railFeatures',
  'link:mcsr': 'onboarding.featureMcsr',
  'link:valorant': 'onboarding.featureValorant',
  'spotify:app': 'spotifySetup.railApp',
  'spotify:keys': 'spotifySetup.railKeys',
  'spotify:signin': 'spotifySetup.railSignIn',
  'spotify:done': 'spotifySetup.railTest',
  finish: 'onboarding.railSummary'
});

export const PHASE_LABELS = Object.freeze({
  basics: 'onboarding.phaseBasics',
  features: 'onboarding.phaseFeatures',
  setup: 'onboarding.phaseSetup',
  done: 'onboarding.phaseDone'
});

export type StepId = keyof typeof STEP_LABELS;
export type FlowStep = { id: StepId; phase: keyof typeof PHASE_LABELS };

export type FlowState = { askTerms: boolean; askEmails: boolean; askReplay: boolean; setup: Setup; picked: readonly SetupFeature[] };

export const FEATURE_KEYS = Object.freeze({
  songqueue: Object.freeze({ title: 'onboarding.featureSpotify', body: 'onboarding.featureSpotifyBody' }),
  mcsr: Object.freeze({ title: 'onboarding.featureMcsr', body: 'onboarding.featureMcsrBody' }),
  valorant: Object.freeze({ title: 'onboarding.featureValorant', body: 'onboarding.featureValorantBody' })
});

const basics = (id: StepId): FlowStep => ({ id, phase: 'basics' });

function featureSteps(feature: SetupFeature): FlowStep[] {
  if (feature !== 'songqueue') return [{ id: `link:${feature}`, phase: 'setup' }];
  return SPOTIFY_SCREENS.map((screen) => ({ id: `spotify:${screen}`, phase: 'setup' }));
}

export function flowSteps(state: FlowState): FlowStep[] {
  const asked = [state.askTerms && basics('consent'), state.askEmails && basics('emails'), state.askReplay && basics('improve')];
  const head = [basics('hello'), ...asked.filter((step): step is FlowStep => !!step), basics('type')];
  if (state.setup === 'import') return head;
  const picked = SETUP_FEATURES.filter((f) => state.picked.includes(f));
  return [...head, { id: 'features', phase: 'features' }, ...picked.flatMap(featureSteps), { id: 'finish', phase: 'done' }];
}

export const featureOf = (stepId: string): SetupFeature | null => {
  const id = stepId.startsWith('spotify:') ? 'songqueue' : stepId.replace(/^link:/, '');
  return isSetupFeature(id) ? id : null;
};

export type SavedTour = {
  step: string;
  setup: Setup;
  picked: SetupFeature[];
  done: SetupFeature[];
  skipped: SetupFeature[];
  locale: Locale;
};

const features = (value: unknown): SetupFeature[] => (Array.isArray(value) ? value.filter(isSetupFeature) : []);

export function parseTour(raw: string | null): SavedTour | null {
  const v = JSON.parse(raw ?? 'null') as Partial<SavedTour> | null;
  if (!v || typeof v.step !== 'string') return null;
  if (!SETUPS.includes(v.setup as Setup) || !LOCALES.includes(v.locale as Locale)) return null;
  return { step: v.step, setup: v.setup as Setup, picked: features(v.picked), done: features(v.done), skipped: features(v.skipped), locale: v.locale as Locale };
}
