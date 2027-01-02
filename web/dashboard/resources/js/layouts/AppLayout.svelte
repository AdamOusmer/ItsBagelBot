<script lang="ts">
	// Copyright (c) 2026 Adam Ousmer. All rights reserved.
	// Proprietary. No license granted. See LICENSE.md.
  import '@bagel/kit/styles/ui-console.css';
  import { SvelteMap, SvelteSet } from 'svelte/reactivity';
  import { overlayDestinations, setOverlayLinks, setOverlayDraft, setStudioActions, studioPaths } from '#lib/routes/overlays/links';
  import { router } from '@inertiajs/svelte';
  import { navigating, page } from '$app/state';
  import { postAction } from '#lib/client-actions.svelte';
  import { toast } from '@bagel/ui/svelte/toast';
  import { onMount } from 'svelte';
  import { invalidateAll, afterNavigate } from '$app/navigation';
  import { reconnectNotice, visibleEventSource } from '@bagel/kit/visible-stream';
  import { consumeEcho } from '#lib/local-write';
  import ConsoleShell from '@bagel/kit/components/ConsoleShell.svelte';
  import { buildConsoleContext, consoleAccountRole } from '@bagel/kit/topbar-context';
  import NotificationBell from '@bagel/kit/components/NotificationBell.svelte';
  import StatusDot from '@bagel/ui/svelte/StatusDot.svelte';
  import TextLink from '@bagel/ui/svelte/TextLink.svelte';
  import VisuallyHidden from '@bagel/ui/svelte/VisuallyHidden.svelte';
  import type { MessageKey } from '@bagel/kit';
  import { getI18n } from '@bagel/kit/i18n/context';
  import { sectionForPath, dashboardNavItems, dashboardNavGroups, dashboardDockItems } from '@bagel/kit/nav-dashboard';
  import { deferred } from '@bagel/kit/inertia';
  import type { AppLayoutData } from '#lib/wire/shell';
  let { children } = $props();
  const data = $derived(page.data as AppLayoutData);

  const i18n = getI18n();
  const { t } = i18n;

  onMount(() => router.on('httpException', (event) => {
    const { status, data } = event.detail.response;
    if (status !== 409 || typeof data === 'string') return;
    if (data.code !== 'board_changed') return;
    event.preventDefault();
    toast('danger', t('common.boardChanged'));
  }));

  onMount(() => {
    if (typeof EventSource === 'undefined' || isDelegate) return;
    let debounce: ReturnType<typeof setTimeout> | undefined;
    let seenReady = false;
    const refresh = () => {
      clearTimeout(debounce);
      debounce = setTimeout(() => void invalidateAll(), 250);
    };
    const notice = reconnectNotice((shown) => (reconnecting = shown));
    const stop = visibleEventSource('/events', (es) => {
      es.addEventListener('invalidate', () => {
        if (!consumeEcho(data.board)) refresh();
      });
      es.onerror = notice.lost;
      es.addEventListener('ready', () => {
        notice.restored();
        if (seenReady) refresh();
        else seenReady = true;
      });
    });
    return () => {
      clearTimeout(debounce);
      notice.restored();
      stop();
    };
  });

  const isDelegate = $derived(!!data.delegateOf);
  let reconnecting = $state(false);

  async function markRead(id: number) {
    const body = new FormData();
    body.set('id', String(id));
    const result = await postAction('markRead', body, '/settings');
    if (!result?.ok) return toast('danger', t('bell.markFailed'));
    await invalidateAll();
  }

  async function peek() {
    const result = await postAction('markPeeked', new FormData(), '/settings');
    if (!result?.ok) toast('danger', t('serverErrors.updateRetry'));
  }

  const path = $derived(page.url.pathname);
  const section = $derived(sectionForPath(path));
  const overlayBoard = $derived(section === 'overlays' ? data.board : null);
  const links = $derived(overlayBoard === null ? null : new SvelteMap<number, string>());
  setOverlayLinks(() => links);
  const studioActions = $state<Parameters<typeof setStudioActions>[0]>({ rotationLocks: new SvelteSet<number>() });
  setStudioActions(studioActions);
  const draft = setOverlayDraft({});
  $effect(() => {
    void overlayBoard;
    draft.current = undefined;
    draft.createdId = undefined;
  });
  const studio = $derived(studioPaths.includes(path));
  const crumb = $derived(t(`nav.${section}`));

  afterNavigate(({ type }) => {
    document.title = `${crumb} · ItsBagelBot`;
    if (type === 'enter') return;
    const id = page.url.hash.slice(1);
    requestAnimationFrame(() => {
      const target = id ? document.getElementById(id) : null;
      if (target) {
        target.focus();
        if (document.activeElement === target) return;
      }
      document.querySelector<HTMLElement>('#main-content h1')?.focus();
    });
  });

  $effect(() => {
    document.documentElement.lang = i18n.locale;
  });

  const sections = $derived((data.sections ?? []) as string[]);

  const navLabel = (key: MessageKey) => data.navLabels[key] ?? t(key);
  const items = $derived(dashboardNavItems({
    isDelegate, sections, section, t: navLabel,
    location: section === 'modules' ? path + page.url.hash : path,
    moduleLinks: [],
    overlayLinks: overlayDestinations(t)
  }).map(item => ({
    ...item,
    pending: item.href === navigating.to?.url.pathname,
    children: item.children?.map(child => ({ ...child, pending: child.href === navigating.to?.url.pathname }))
  })));
  const groups = $derived.by(() => {
    const split = items.findIndex(item => item.href === '/billing' || item.href === '/settings');
    if (split < 1) return dashboardNavGroups(items, t);
    return [...dashboardNavGroups(items.slice(0, split), t), { items: items.slice(split) }];
  });
  const sectionLabels = $derived(sections.map((key) => data.navLabels[`nav.${key}`] ?? key));
  const topbarContext = $derived(buildConsoleContext(t, {
    delegateLogin: data.delegateLogin || data.delegateOf || undefined,
    sectionLabels,
    login: data.login || data.displayName,
    impersonatorLogin: data.impersonatorLogin
  }));
  const accountRole = $derived(consoleAccountRole(t, {
    isDelegate,
    impersonatorLogin: data.impersonatorLogin
  }));
</script>

<svelte:head>
  <meta name="robots" content="noindex, nofollow" />
</svelte:head>

<ConsoleShell
  brandSub={t('common.console')}
  crumbRoot="ItsBagelBot"
  {crumb}
  accountName={data.displayName}
  {accountRole}
  dashboards={data.authorizedDashboards ?? []}
  {groups}
  mobileItems={dashboardDockItems(items)}
  rail
  splitRail
  immersive={studio}
  backHref={studio ? '/overlays/hub' : undefined}
  {topbarContext}
  isPremium={data.isPremium}
  {isDelegate}
  delegateExitHref="/delegate/exit"
  delegateExitLabel={t('banner.leaveShared')}
>
  {#snippet topActions()}
    {#if studio}
      <span class="studio-actions bb-no-orbs" class:in-session={!!topbarContext}>{@render studioActions.current?.()}</span>
    {:else}
      <span class="live-chip" class:live-chip--on={reconnecting} role="status" aria-live="polite">
        <StatusDot tone="warning" flat />
        <VisuallyHidden>{reconnecting ? t('topbar.reconnecting') : ''}</VisuallyHidden>
      </span>
      <span class="status-link bb-no-orbs" class:in-session={!!topbarContext}>
        <TextLink variant="quiet" href="https://status.itsbagelbot.com" external>
          {t('nav.status')}<VisuallyHidden> {t('common.opensInNewTab')}</VisuallyHidden>
        </TextLink>
      </span>
      {#if !isDelegate}
        {#await deferred(data.bell)}
          <span class="bell-slot" aria-hidden="true"></span>
        {:then bell}
          <NotificationBell
            countOnly
            notifications={bell.notifications}
            unreadCount={bell.unreadCount}
            viewAllHref="/settings#notifications"
            onMarkRead={markRead}
            onOpen={peek}
            title={t('bell.title')}
            viewAllLabel={t('bell.viewAll')}
            emptyLabel={t('bell.empty')}
            readLabel={t('bell.read')}
            unreadLabel={(count) => t('bell.unread', { count })}
            levelLabels={{
              info: t('bell.levelInfo'),
              success: t('bell.levelSuccess'),
              warning: t('bell.levelWarning'),
              critical: t('bell.levelCritical')
            }}
          />
        {/await}
      {/if}
    {/if}
  {/snippet}
  {@render children()}
</ConsoleShell>
{#if data.replay}
  {#await import('#lib/components/SessionReplay.svelte') then { default: SessionReplay }}
    <SessionReplay config={data.replay} />
  {/await}
{/if}

<style>
  .studio-actions { display: contents; }
  .studio-actions.in-session {
    display: flex;
    align-items: center;
    min-width: 0;
    justify-content: flex-end;
  }
  @media (max-width: 1279px) {
    .studio-actions.in-session { flex: 1 0 100%; order: 3; }
  }
  .bell-slot {
    width: 36px;
    height: 36px;
    flex: none;
    visibility: hidden;
  }
  .live-chip {
    display: inline-flex;
    align-items: center;
    flex: none;
    visibility: hidden;
    opacity: 0;
    transition: opacity var(--bb-dur-fast) var(--bb-ease-out-expo);
  }
  .live-chip--on {
    visibility: visible;
    opacity: 1;
  }
  .status-link {
    flex: none;
    display: none;
    white-space: nowrap;
  }
  @media (min-width: 761px) {
    .status-link:not(.in-session) { display: inline; }
  }
  @media (min-width: 1280px) {
    .status-link.in-session { display: inline; }
  }
</style>
