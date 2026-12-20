<script lang="ts">
	// Copyright (c) 2026 Adam Ousmer. All rights reserved.
	// Proprietary. No license granted. See LICENSE.md.
  import type { Snippet } from 'svelte';
  import { afterNavigate } from '$app/navigation';
  import AppShell from '@bagel/ui/svelte/AppShell.svelte';
  import type { UiTopbarContext } from '@bagel/ui/lib/nav-types';
  import OperatorMenu from './OperatorMenu.svelte';
  import { getI18n } from '../lib/i18n/context';
  import { groupsWithLockedHints } from '../lib/nav-core';
  import { railAccountValues } from '../lib/account-menu';
  import { SITE_LOGO } from '../lib/site-links';
  import { clearOnboarding } from '../lib/onboarding';
  import type { NavGroupDef, NavLink, DashboardLink } from '../lib/types';

  const { t } = getI18n();
  let {
    class: className = '', brandTitle = 'ItsBagelBot', brandSub, crumbRoot, crumb, backHref,
    accountName, accountRole, dashboards = [], groups, mobileItems, rail = false, splitRail = false,
    offset = false, stacked = false, isPremium = false, topbarContext, immersive, banner, topActions, children,
    isDelegate = false, delegateExitHref = '', delegateExitLabel = ''
  }: {
    class?: string; brandTitle?: string; brandSub: string; crumbRoot: string; crumb: string; backHref?: string;
    accountName: string; accountRole: string; dashboards?: DashboardLink[];
    groups: NavGroupDef[]; mobileItems: NavLink[]; rail?: boolean; splitRail?: boolean;
    offset?: boolean; stacked?: boolean; isPremium?: boolean; topbarContext?: UiTopbarContext; immersive?: boolean; banner?: Snippet; topActions?: Snippet; children: Snippet;
    isDelegate?: boolean; delegateExitHref?: string; delegateExitLabel?: string;
  } = $props();

  const withHints = $derived(groupsWithLockedHints(groups, t));

  const accountValues = $derived(
    railAccountValues(t, { dashboards, isDelegate, delegateExitHref, delegateExitLabel })
  );
  const railAccount = $derived(
    accountName
      ? {
          name: accountName,
          caption: accountRole,
          ...accountValues,
          logoutLabel: t('topbar.logout'),
          onLogout: clearOnboarding
        }
      : undefined
  );

  let railAccountOpen = $state(false);
  afterNavigate(() => (railAccountOpen = false));
</script>

<AppShell
  class={className}
  brand={{ title: brandTitle, sub: brandSub, href: '/', logoSrc: isPremium ? SITE_LOGO.premium : SITE_LOGO.standard, logoAlt: '', logoShape: isPremium ? 'circle' : 'square' }}
  crumbs={backHref ? [{ label: crumb, href: backHref }] : [{ label: crumbRoot, href: '/' }, { label: crumb }]}
  groups={withHints}
  dockItems={mobileItems}
  dockQuick={4}
  {rail}
  {splitRail}
  {offset}
  {stacked}
  skipLabel={t('common.skipToContent')}
  crumbLabel={t('common.breadcrumb')}
  dockLabel={t('nav.ariaMain')}
  railLabel={t('nav.ariaMain')}
  {topbarContext}
  {banner}
  {topActions}
  {railAccount}
  bind:railAccountOpen
  {immersive}
>
  {#snippet account()}
    {#if accountName}
      <OperatorMenu
        {accountName}
        {accountRole}
        {dashboards}
        {isDelegate}
        {delegateExitHref}
        {delegateExitLabel}
      />
    {/if}
  {/snippet}
  {@render children()}
</AppShell>
