// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

export const routeIds = {
  Overview: '/(app)',
  Commands: '/(app)/commands',
  Flows: '/(app)/flows',
  FlowEditor: '/(app)/flows/[id]',
  Counters: '/(app)/counters',
  Quotes: '/(app)/quotes',
  Timers: '/(app)/timers',
  Loyalty: '/(app)/loyalty',
  Giveaways: '/(app)/giveaways',
  PlayQueue: '/(app)/playqueue',
  Channelpoints: '/(app)/channelpoints',
  Songqueue: '/(app)/songqueue',
  Voice: '/(app)/voice',
  OverlaysBrowse: ['/(app)/overlays/browse', '/(app)/overlays/browse/spotify', '/(app)/overlays/browse/mcsr', '/(app)/overlays/browse/support'],
  OverlaysHub: '/(app)/overlays/hub',
  OverlaysPowered: '/(app)/overlays/powered',
  OverlaysMcsr: '/(app)/overlays/mcsr',
  OverlaysPet: '/(app)/overlays/pet',
  OverlaysSongqueue: '/(app)/overlays/songqueue',
  Modules: '/(app)/modules',
  ModuleEditor: '/(app)/modules/[id]',
  Govee: '/(app)/govee',
  Billing: '/(app)/billing',
  ...(import.meta.env.DEV ? { BillingDemoCheckout: '/(app)/billing/demo-checkout' } : {}),
  Settings: '/(app)/settings',
  SettingsImport: '/(app)/settings/import',
  Welcome: '/welcome',
  Consent: '/consent',
  OauthDesktopAuthorize: '/oauth/desktop/authorize',
  'Public/Goodbye': '/goodbye',
  'Public/Unsubscribe': '/u/[token]'
};

export const dependencies: Record<string, string[]> = {
  'commands:fetches': ['fetches'],
  'giveaways:live': ['live', 'serverNow'],
  'giveaways:settings': ['enabled', 'revision', 'config', 'disabledTriggers', 'degraded'],
  'giveaways:rounds': ['live', 'serverNow', 'history'],
  'playqueue:settings': ['enabled', 'revision', 'config', 'blocked', 'degraded'],
  'playqueue:reward': ['reward', 'enabled', 'revision', 'config'],
  'flows:govee': ['govee'],
  'flows:choices': ['rewards', 'manageableRewards', 'counters', 'namedCooldowns', 'namedCountdowns', 'recipes']
};
