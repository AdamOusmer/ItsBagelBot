// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

export const routeIds: Record<string, string> = {
  'Admin/Overview': '/(admin)',
  'Admin/Analytics': '/(admin)/analytics',
  'Admin/Shards': '/(admin)/shards',
  'Admin/Trials': '/(admin)/trials',
  'Admin/Lanes': '/(admin)/lanes',
  'Admin/Events': '/(admin)/events',
  'Admin/Users': '/(admin)/users',
  'Admin/Staff': '/(admin)/staff',
  'Admin/Audit': '/(admin)/audit',
  'Admin/Giveaways/Index': '/(admin)/giveaways',
  'Admin/Giveaways/Show': '/(admin)/giveaways/[id]',
  'Admin/Campaigns/Index': '/(admin)/campaigns',
  'Admin/Campaigns/Show': '/(admin)/campaigns/[id]',
  'Admin/Counters': '/(admin)/counters',
  'Admin/Deploys/Index': '/(admin)/deploys',
  'Admin/Deploys/Show': '/(admin)/deploys/[id]',
  'Admin/Deploys/RunError': '/(admin)/deploys/[id]',
  'Admin/Deploys/New': '/(admin)/deploys/new',
  'Admin/Secrets': '/(admin)/secrets',
  'Admin/Settings': '/(admin)/settings',
  'Admin/Notifications': '/(admin)/notifications',
  'Auth/Login': '/login',
  'Auth/BotDone': '/auth/bot/done'
};

export const dependencies: Record<string, string[]> = {
  '/trials/snapshot': ['snapshot'],
  'admin:analytics': ['analytics', 'donations'],
  'admin:campaign': ['campaign', 'audience'],
  'admin:campaigns': ['history'],
  'admin:counters': ['bundle'],
  'admin:giveaway': ['giveaway', 'alerts'],
  'admin:giveaways': ['history'],
  'admin:lanes': ['lanes'],
  'admin:secrets': ['statuses'],
  'admin:staff-roster': ['roster']
};
