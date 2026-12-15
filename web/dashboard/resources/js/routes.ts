// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

export const routeIds = {
  Overview: '/(app)',
  Commands: '/(app)/commands',
  Automations: '/(app)/automations',
  AutomationEditor: '/(app)/automations/[id]',
  Flows: '/(app)/flows',
  FlowEditor: '/(app)/flows/[id]',
  Counters: '/(app)/counters',
  Quotes: '/(app)/quotes',
  Timers: '/(app)/timers',
  Loyalty: '/(app)/loyalty',
  Giveaways: '/(app)/giveaways',
  Channelpoints: '/(app)/channelpoints',
  Songqueue: '/(app)/songqueue',
  Voice: '/(app)/voice',
  Overlays: '/(app)/overlays',
  OverlaysBrowse: ['/(app)/overlays/browse', '/(app)/overlays/browse/spotify', '/(app)/overlays/browse/support'],
  OverlaysHub: '/(app)/overlays/hub',
  OverlaysPowered: '/(app)/overlays/powered',
  OverlaysWidget: '/(app)/overlays/widget',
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
  'flows:govee': ['govee'],
  'flows:choices': ['rewards', 'manageableRewards', 'counters', 'namedCooldowns', 'namedCountdowns', 'recipes']
};
