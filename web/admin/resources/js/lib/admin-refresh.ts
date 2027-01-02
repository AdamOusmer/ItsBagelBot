// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

const pageReads: Record<string, string[]> = {
  'Admin/Overview': ['accountStats', 'days', 'enrollment', 'health', 'fleet', 'trials', 'feed', 'audit', 'giveawayAlerts'],
  'Admin/Staff': ['roster'],
  'Admin/Counters': ['bundle'],
  'Admin/Notifications': ['history'],
  'Admin/Giveaways/Index': ['history'],
  'Admin/Giveaways/Show': ['giveaway', 'alerts'],
  'Admin/Campaigns/Index': ['history'],
  'Admin/Deploys/Index': ['runs']
};

export function userRefresh(component: string) {
  if (component === 'Admin/Users') return [];
  return component === 'Admin/Overview' ? ['liveCount', 'accountStats'] : ['liveCount'];
}

export function adminRefresh(component: string, slow: boolean, connected = false) {
  const only = ['recentNotifications'];
  if (component !== 'Admin/Users') only.push('liveCount');
  only.push(...(pageReads[component] ?? []));
  if (slow && component === 'Admin/Overview') only.push('bot');
  if (slow && component === 'Admin/Deploys/Index') only.push('planned', 'flux');
  if (slow && component === 'Admin/Secrets') only.push('statuses');
  return connected && !slow ? only.filter((key) => key !== 'liveCount' && key !== 'accountStats') : only;
}
