// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

export const routeIds: Record<string, string> = {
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
  OverlaysHub: '/(app)/overlays/hub',
  OverlaysPowered: '/(app)/overlays/powered',
  OverlaysSongqueue: '/(app)/overlays/songqueue',
  OverlaysCustom: '/(app)/overlays/custom',
  Modules: '/(app)/modules',
  ModuleEditor: '/(app)/modules/[id]',
  Govee: '/(app)/govee',
  Billing: '/(app)/billing',
  ...(import.meta.env.DEV ? { BillingDemoCheckout: '/(app)/billing/demo-checkout' } : {}),
  Settings: '/(app)/settings',
  SettingsImport: '/(app)/settings/import',
  Login: '/(public)/login',
  'Public/Commands': '/(public)/user/[channel]',
  'Public/Leaderboard': '/(public)/[user]',
  'Public/Stats': '/(public)/stats',
  PublicQueue: '/(public)/queue/[user]',
  PublicSongQueue: '/(public)/sr/[user]',
  Welcome: '/welcome',
  Consent: '/consent',
  OauthDesktopAuthorize: '/oauth/desktop/authorize',
  'Public/Goodbye': '/goodbye',
  'Public/Unsubscribe': '/u/[token]'
};

export const dependencies: Record<string, string[]> = {
  'giveaways:live': ['live', 'serverNow'],
  'flows:govee': ['govee'],
  'flows:choices': ['rewards', 'manageableRewards', 'counters', 'namedCooldowns', 'namedCountdowns', 'recipes']
};
