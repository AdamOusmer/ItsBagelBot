// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import type { PetSettings } from '#lib/wire/overlays';
import type { PreviewConfig } from './links';

export const petAnimals = [
  'rex', 'triceratops', 'stegosaurus', 'longneck', 'dragon', 'clownfish', 'shark', 'pufferfish', 'octopus',
  'axolotl', 'frog', 'cat', 'corgi', 'bunny', 'capybara', 'redpanda', 'duckling', 'penguin'
] as const;
export const petColors = ['own', 'pink', 'mint', 'blue', 'purple'] as const;
export const petSwitches = ['clicks', 'bits', 'chat'] as const;
export const petNameLimit = 16;
export const petDefaults: PetSettings = {
  animal: 'corgi', color: 'own', name: 'Bagel', clicks: true, bits: true, chat: true
};

const bitsSnack = { act: 'snack', by: 'Moonbeam', bits: 100 };
export const petActs = {
  play: { pat: { act: 'pat' }, ball: { act: 'ball' }, trick: { act: 'trick' }, bagel: { act: 'snack', snack: 'bagel' } },
  bits: {
    cookie: { ...bitsSnack, snack: 'cookie' },
    cupcake: { ...bitsSnack, snack: 'cupcake' },
    pizza: { ...bitsSnack, snack: 'pizza' },
    feast: { ...bitsSnack, snack: 'feast' }
  }
};

export function petConfig(settings: Partial<PetSettings> = {}) {
  return { kind: 'pet' as const, settings: { ...petDefaults, ...settings } };
}

export function petIn(config: PreviewConfig) {
  return 'kind' in config && config.kind === 'pet' ? petConfig(config.settings).settings : null;
}

export function petFields({ settings }: ReturnType<typeof petConfig>) {
  return { settings: JSON.stringify({ ...settings, name: settings.name.trim() || undefined }) };
}

export function petPicture(origin: string, animal: PetSettings['animal'], color: PetSettings['color']) {
  return `${origin}/powered/assets/pets/${animal}-${color}.webp`;
}

export function actPicture(origin: string, act: string) {
  return `${origin}/powered/assets/pets/act-${act}.webp`;
}
