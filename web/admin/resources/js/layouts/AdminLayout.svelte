<script lang="ts">
	// Copyright (c) 2026 Adam Ousmer. All rights reserved.
	// Proprietary. No license granted. See LICENSE.md.
  import { navigating, page } from '$app/state';
  import { page as inertia, router } from '@inertiajs/svelte';
  import { livePoll, type PollReason } from '@bagel/kit/live-poll';
  import { onMount } from 'svelte';
  import { UserUpdates } from '#lib/user-updates';
  import { adminRefresh, userRefresh } from '#lib/admin-refresh';
  import { afterNavigate } from '$app/navigation';
  import ConsoleShell from '@bagel/kit/components/ConsoleShell.svelte';
  import NotificationBell from '@bagel/kit/components/NotificationBell.svelte';
  import ToastHost from '@bagel/ui/svelte/ToastHost.svelte';
  import { getI18n } from '@bagel/kit/i18n/context';
  import { deferred } from '@bagel/kit/inertia';
  import { provideLiveCount } from '#lib/live-count-context';
  import type { NotificationWire } from '@bagel/kit/notifications';
  import {
    adminNavGroups,
    adminNavItems,
    adminSectionForPath,
    adminSectionLabelKey
  } from '@bagel/kit/nav-admin';
  import type { StaffRole } from '@bagel/kit/staff-role';
  type AdminLayoutData = {
    displayName: string;
    role?: StaffRole;
    liveCount?: number | null;
    recentNotifications?: NotificationWire[];
  };
  let { children } = $props();
  const data = $derived(page.data as AdminLayoutData);

  const i18n = getI18n();
  const { t } = i18n;

  const path = $derived(page.url.pathname);
  const section = $derived(adminSectionForPath(path));
  const crumb = $derived(t(adminSectionLabelKey(section)));

  const role = $derived((data.role ?? 'moderator') as StaffRole);

  const ROLE_LABEL: Record<StaffRole, Parameters<typeof t>[0]> = {
    moderator: 'admin.roleModerator',
    admin: 'admin.roleAdmin',
    owner: 'admin.roleOwner'
  };
  const roleLabel = $derived(t(ROLE_LABEL[role]));

  const liveRequest = $derived(deferred<number | null>(data.liveCount));
  let liveSnapshot = $state<{ request: Promise<number | null>; count: number | null }>();
  const liveCount = $derived(liveSnapshot?.request === liveRequest ? liveSnapshot.count : null);

  function updateLiveCount(request: Promise<number | null>, count: number | null) {
    if (request === liveRequest) liveSnapshot = { request, count };
  }

  const updates = new UserUpdates();
  onMount(() => updates.listen());

  provideLiveCount({
    updates,
    get value() {
      return liveCount;
    },
    update: updateLiveCount
  });

  $effect(() => {
    const request = liveRequest;
    void request.then((count) => {
      if (liveSnapshot?.request !== request) updateLiveCount(request, count);
    });
  });

  const groups = $derived(adminNavGroups({ role, section, t, liveCount }));
  const mobileItems = $derived(adminNavItems({ role, section, t, liveCount }));

  const component = $derived(inertia.component);
  const route = $derived(path + page.url.search);

  $effect(() => {
    const current = component;
    const url = route;
    const interval = current === 'Admin/Overview' || current === 'Admin/Deploys/Index' ? 10_000 : 15_000;
    let nextPage = Date.now() + interval;
    let nextSlow = Date.now() + 60_000;
    let cancel: (() => void) | undefined;

    function refresh(_elapsed: number, reason: PollReason) {
      if (document.hidden || navigating.to || route !== url) {
        nextPage = Date.now() + interval;
        return Promise.resolve(false);
      }
      const pageDue = reason !== 'signal' || Date.now() >= nextPage;
      const slow = pageDue && Date.now() >= nextSlow;
      const only = pageDue ? adminRefresh(current, slow, updates.connected && reason === 'timer') : userRefresh(current);
      if (pageDue) nextPage = Date.now() + interval;
      return new Promise<boolean>((resolve) => {
        router.reload({
          only,
          preserveErrors: true,
          showProgress: false,
          onCancelToken: (token) => { cancel = () => token.cancel(); },
          onNetworkError: () => false,
          onHttpException: () => false,
          onSuccess: () => { if (slow) nextSlow = Date.now() + 60_000; },
          onFinish: () => { cancel = undefined; resolve(false); }
        });
      });
    }

    const stop = livePoll(refresh, {
      refreshOn: current === 'Admin/Users' ? undefined : updates,
      firstDelayMs: interval, delayMs: () => Math.max(1000, nextPage - Date.now()), timeoutMs: Infinity,
      hiddenDelayMs: 60_000, refreshOnVisible: true
    });
    return () => { stop(); cancel?.(); };
  });

  let lastPath: string | undefined;
  afterNavigate(({ type, to }) => {
    const previous = lastPath;
    lastPath = to?.url.pathname;
    document.title = `${crumb} · ItsBagelBot Admin`;
    if (type === 'enter') return;
    const id = to?.url.hash.slice(1);
    // Filtering and paging must leave the active input and scroll position alone.
    if (!id && previous === lastPath) return;
    requestAnimationFrame(() => {
      const target = id ? document.getElementById(id) : null;
      target?.focus();
      if (target && document.activeElement === target) return;
      const main = document.getElementById('main-content');
      (main?.querySelector<HTMLElement>('h1') ?? main)?.focus({ preventScroll: true });
    });
  });

  $effect(() => {
    document.documentElement.lang = i18n.locale;
  });
</script>

<svelte:head>
  <meta name="robots" content="noindex, nofollow" />
</svelte:head>

<ConsoleShell
  brandSub={t('admin.title')}
  crumbRoot={t('admin.title')}
  {crumb}
  accountName={data.displayName}
  accountRole={roleLabel}
  {groups}
  {mobileItems}
  rail
  splitRail
>
  {#snippet topActions()}
    <NotificationBell
      notifications={data.recentNotifications ?? []}
      viewAllHref="/notifications"
      title={t('bell.title')}
      viewAllLabel={t('bell.viewAll')}
      emptyLabel={data.recentNotifications ? t('bell.empty') : t('common.loading')}
      unreadLabel={(count) => t('bell.unread', { count })}
      levelLabels={{
        info: t('bell.levelInfo'),
        success: t('bell.levelSuccess'),
        warning: t('bell.levelWarning'),
        critical: t('bell.levelCritical')
      }}
    />
  {/snippet}
  {@render children()}
</ConsoleShell>

<ToastHost />

<style>
  :global(#main-content) {
    container-type: inline-size;
  }
</style>
