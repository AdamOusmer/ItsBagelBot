<script lang="ts">
	// Copyright (c) 2026 Adam Ousmer. All rights reserved.
	// Proprietary. No license granted. See LICENSE.md.
  import { copyText } from '@bagel/ui/lib/clipboard';
  import Bolota from '@bagel/ui/svelte/Bolota.svelte';
  import {
    getI18n,
    toastFailure,
    type ActionOk,
    type Locale
  } from '@bagel/kit';
  import AlertBanner from '@bagel/ui/svelte/AlertBanner.svelte';
  import Button from '@bagel/ui/svelte/Button.svelte';
  import ButtonLink from '@bagel/ui/svelte/ButtonLink.svelte';
  import Card from '@bagel/ui/svelte/Card.svelte';
  import Code from '@bagel/ui/svelte/Code.svelte';
  import Eyebrow from '@bagel/ui/svelte/Eyebrow.svelte';
  import Heading from '@bagel/ui/svelte/Heading.svelte';
  import PageHead from '@bagel/ui/svelte/PageHead.svelte';
  import Text from '@bagel/ui/svelte/Text.svelte';
  import Select from '@bagel/ui/svelte/Select.svelte';
  import SectionNav from '@bagel/ui/svelte/SectionNav.svelte';
  import ConfirmDialog from '@bagel/ui/svelte/ConfirmDialog.svelte';
  import EmptyState from '@bagel/ui/svelte/EmptyState.svelte';
  import StatusDot from '@bagel/ui/svelte/StatusDot.svelte';
  import Tag from '@bagel/ui/svelte/Tag.svelte';
  import Switch from '@bagel/ui/svelte/Switch.svelte';
  import { toast } from '@bagel/ui/svelte/toast';
  import { page } from '$app/state';
  import { enhance, type SubmitFunction } from '$app/forms';
  import { invalidateAll } from '$app/navigation';
  import { postAction, reseedOnChange } from '#lib/client-actions.svelte';
  import FetchKeyManager from '#lib/components/commands/fetches/FetchKeyManager.svelte';
  import LangSwitch from '#lib/components/LangSwitch.svelte';
  import SectionPicker from '#lib/components/settings/SectionPicker.svelte';
  import DeleteAccountDialog from '#lib/components/settings/DeleteAccountDialog.svelte';
  import { busyEnhance } from '#lib/components/settings/busy-enhance';
  import { replayWithdrawn, withdrawReplay } from '#lib/session-replay';
  import { SITE } from '@bagel/kit/site-links';
  import { PAGE_ACTION, PAGE_DELAYED, PAGE_HINT, PAGE_HREF, PAGE_LABEL, PAGE_TOAST_OFF, PAGE_TOAST_ON, PUBLIC_PAGES, pageScope, type PublicPage } from '#lib/public-pages';
  import type { DelegationGrant, DeviceGrantView } from '#lib/wire/settings';
  import type { NotificationWire } from '@bagel/kit/notifications';
  import type { FetchKeyView } from '#lib/wire/commands';

  let data = $props();
  const form = $derived(page.form);

  const { t, locale } = getI18n();
  const failed = toastFailure(toast);
  const NOTICES = $derived<Record<string, string>>({
    access: t('settings.noticeAccess'),
    accessretry: t('settings.noticeAccessRetry'),
    self: t('settings.noticeSelfLink')
  });
  const noticeKey = $derived(page.url.searchParams.get('e') ?? '');
  const notice = $derived(Object.hasOwn(NOTICES, noticeKey) ? NOTICES[noticeKey] : null);

  const notifications = $derived((data.notifications ?? []) as NotificationWire[]);
  const savedLocale = $derived((data.savedLocale ?? 'en') as Locale);
  const marketingStatus = $derived(data.emailPreferences?.status ?? 'unknown');
  const marketingEnabled = $derived(marketingStatus === 'granted');
  const marketingDisabled = $derived(marketingStatus === 'unknown');
  let marketingBusy = $state(false);
  const submitMarketing = busyEnhance(
    (busy) => (marketingBusy = busy),
    (result) => { if (result === 'error') toast('danger', t('marketing.saveError')); }
  );
  const replay = $derived((data.sessionReplay ?? null) as { enabled: boolean | null } | null);
  const replayKnown = $derived(replay?.enabled != null);
  const replayEnabled = $derived(replay?.enabled === true);
  let replayBusy = $state(false);
  const submitReplay = busyEnhance(
    (busy) => (replayBusy = busy),
    (result) => {
      if (result === 'error') toast('danger', t('settings.sessionReplaySaveError'));
      else if (result === 'success' && replayWithdrawn()) location.reload();
    },
    (form) => { if (form.get('session_replay') === 'off') withdrawReplay(); }
  );
  let retrying = $state(false);
  async function retryLoad() {
    retrying = true;
    try {
      await invalidateAll();
    } finally {
      retrying = false;
    }
  }
  const pageRows = $derived(
    PUBLIC_PAGES.map((key) => ({
      key,
      action: PAGE_ACTION[key],
      url: PAGE_HREF[key]((data.login ?? '').toLowerCase()),
      on: !!data.pages?.[key],
      delayed: form?.action === pageScope(key) && !!form?.edgeDelayed
    }))
  );
  const LEVEL_LABEL = {
    info: 'settings.level.info',
    success: 'settings.level.success',
    warning: 'settings.level.warning',
    critical: 'settings.level.critical'
  } as const;
  const levelLabel = (l: string) => t(LEVEL_LABEL[l as keyof typeof LEVEL_LABEL] ?? LEVEL_LABEL.info);
  const stampFormat = $derived(new Intl.DateTimeFormat(locale, { dateStyle: 'medium', timeStyle: 'short' }));
  function deviceStamp(iso: string | null): string {
    if (!iso) return t('settings.deviceNeverUsed');
    const ms = Date.parse(iso);
    return Number.isNaN(ms) ? t('settings.deviceNeverUsed') : stampFormat.format(new Date(ms));
  }
  function devicePlatformLabel(p: string): string {
    if (p === 'macos') return t('settings.devicePlatformMacos');
    if (p === 'windows') return t('settings.devicePlatformWindows');
    if (p === 'linux') return t('settings.devicePlatformLinux');
    return p;
  }
  const NOTIFICATION_PAGE = 20;
  let showAllNotifications = $state(false);
  const shownNotifications = $derived(showAllNotifications ? notifications : notifications.slice(0, NOTIFICATION_PAGE));
  const hiddenNotificationCount = $derived(Math.max(0, notifications.length - NOTIFICATION_PAGE));
  const twitchConnected = $derived((data.twitchConnected ?? null) as boolean | null);
  const boardTwitchKey = $derived(
    twitchConnected === null
      ? 'settings.boardTwitchUnknown'
      : twitchConnected
        ? 'settings.boardTwitch'
        : 'settings.boardTwitchOff'
  );
  const LEVEL_TONE: Record<string, 'quiet' | 'live' | 'pre' | 'danger'> = {
    info: 'quiet',
    success: 'live',
    warning: 'pre',
    critical: 'danger'
  };

  const givenKnown = $derived(data.given != null);
  const receivedKnown = $derived(data.received != null);
  const createdGrant = $derived(form?.createdGrant as DelegationGrant | undefined);
  const given = $derived.by<DelegationGrant[]>(() => {
    const grants = (data.given ?? []) as DelegationGrant[];
    if (!createdGrant || grants.some((g) => g.token === createdGrant.token)) return grants;
    return [createdGrant, ...grants];
  });
  const inUse = $derived(given.filter((g) => g.consumed));
  const pending = $derived(given.filter((g) => !g.consumed));
  const received = $derived(
    (data.received ?? []) as { owner_user_id: string; owner_login: string; sections: string[] }[]
  );
  const origin = $derived(page.url.origin);
  const unreadIds = $derived(notifications.filter((n) => !n.read).map((n) => n.id));

  const grantable = $derived(
    (data.grantableSections ?? ['commands', 'modules', 'channelpoints', 'billing']) as string[]
  );
  function sectionLabel(sec: string): string {
    switch (sec) {
      case 'modules':
        return t('settings.modules');
      case 'channelpoints':
        return t('nav.channelpoints');
      case 'timers':
        return t('nav.timers');
      case 'billing':
        return t('settings.billing');
      default:
        return t('settings.commands');
    }
  }
  const pickerOptions = (checkedFor: (sec: string) => boolean) =>
    grantable.map((sec) => ({ value: sec, label: sectionLabel(sec), checked: checkedFor(sec) }));

  const sections = $derived([
    { href: '#account', label: t('settings.account') },
    { href: '#preferences', label: t('settings.preferences') },
    { href: '#access', label: t('settings.sharedAccess') },
    { href: '#devices', label: t('settings.devices') },
    { href: '#notifications', label: t('settings.notifications') },
    { href: '#public-pages', label: t('settings.publicPages') },
    { href: '#api-keys', label: t('fetches.keysTitle') },
    { href: '#import', label: t('settings.importNav') },
    { href: '#danger-zone', label: t('settings.dangerZone') }
  ]);

  let fragment = $state(typeof location === 'undefined' ? '' : location.hash);
  const active = $derived(sections.find(item => item.href === fragment)?.href ?? (notice ? '#access' : '#account'));
  const navItems = $derived(sections.map(item => ({ ...item, current: item.href === active })));
  const choices = $derived(sections.map(({ href, label }) => ({ value: href, label })));

  function syncSection() {
    fragment = location.hash;
    window.scrollTo({ top: 0, behavior: 'instant' });
  }

  // svelte-ignore state_referenced_locally
  let fetchKeys = $state<FetchKeyView[]>(data.fetchKeys ?? []);
  reseedOnChange(() => data.fetchKeys, (next) => {
    fetchKeys = next ?? [];
  });
  let keyBusy = $state(false);

  async function postKeyAction(action: string, body: FormData) {
    keyBusy = true;
    const d = await postAction<ActionOk & { fetchKeys?: typeof fetchKeys }>(action, body, '/settings');
    keyBusy = false;
    if (d?.ok && d.fetchKeys) {
      fetchKeys = d.fetchKeys;
      return d;
    }
    failed(d, t('fetches.keySaveFailed'));
    return undefined;
  }

  async function handleSetKey(label: string, value: string) {
    const body = new FormData();
    body.set('label', label);
    body.set('value', value);
    const d = await postKeyAction('setfetchkey', body);
    if (d) toast('success', t('fetches.keySavedToast', { label, last4: fetchKeys.find((k) => k.label === label)?.last4 ?? '' }));
  }

  async function handleDeleteKey(label: string) {
    const body = new FormData();
    body.set('label', label);
    const d = await postKeyAction('delfetchkey', body);
    if (d) toast('success', t('fetches.keyDeletedToast', { label }));
  }

  let editingToken = $state<string | null>(null);
  function openEdit(token: string) {
    editError = '';
    editingToken = token;
  }
  function closeEdit() {
    editingToken = null;
  }

  let createError = $state('');
  let editError = $state('');
  let creating = $state(false);
  function hasSelection(formData: FormData): boolean {
    return grantable.some((sec) => formData.get(sec) === 'on');
  }

  function linkFor(token: string): string {
    return `${origin}/delegate/accept?t=${token}`;
  }

  let copied = $state<Record<string, boolean>>({});
  async function copy(token: string) {
    if (await copyText(linkFor(token))) {
      copied = { ...copied, [token]: true };
      toast('success', t('settings.toastInviteCopied'));
      setTimeout(() => (copied = { ...copied, [token]: false }), 4000);
    } else {
      toast('danger', t('settings.toastClipboardBlocked'));
    }
  }

  const actionToast: Record<string, () => string> = {
    created: () => t('settings.toastCreated'),
    updated: () => t('settings.toastAccessUpdated'),
    revoked: () => t('settings.toastRevoked'),
    opted_out: () => t('settings.toastOptedOut'),
    all_read: () => t('settings.toastAllRead'),
    device_revoked: () => t('settings.toastDeviceRevoked'),
    devices_revoked_all: () => t('settings.toastDevicesRevokedAll')
  };
  const DEVICE_ACTIONS: ReadonlySet<string> = new Set(['device_revoked', 'devices_revoked_all']);
  reseedOnChange(() => form, (next) => {
    if (!next) return;
    if (next.error) {
      toast('danger', String(next.error));
      return;
    }
    if (DEVICE_ACTIONS.has(String(next.action))) {
      deviceGrants = (next.deviceGrants as DeviceGrantView[] | undefined) ?? [];
    }
    const message = next.ok ? actionToast[String(next.action)] : undefined;
    if (message) toast('success', message());
  });

  let pageBusy = $state<Partial<Record<PublicPage, boolean>>>({});
  const pageSubmit =
    (key: PublicPage): SubmitFunction =>
    ({ formData }) => {
      pageBusy[key] = true;
      const enabling = formData.get('enabled') === 'on';
      return async ({ result, update }) => {
        await update();
        pageBusy[key] = false;
        if (result.type === 'success') {
          toast('success', enabling ? t(PAGE_TOAST_ON[key]) : t(PAGE_TOAST_OFF[key]));
        } else if (result.type === 'error') {
          toast('danger', t('serverErrors.updateRetry'));
        }
      };
    };

  function refreshGoneGrant(status?: number) {
    if (status === 404) void invalidateAll();
  }
  let revokeTarget = $state<DelegationGrant | null>(null);
  let revokeForm = $state<HTMLFormElement | null>(null);
  let revoking = $state(false);

  let leaveTarget = $state<{ owner_user_id: string; owner_login: string } | null>(null);
  let leaveForm = $state<HTMLFormElement | null>(null);
  let leaving = $state(false);

  // svelte-ignore state_referenced_locally
  let deviceGrants = $state<DeviceGrantView[]>(data.deviceGrants ?? []);
  reseedOnChange(() => data.deviceGrants, (next) => {
    deviceGrants = next ?? [];
  });
  const devicesDegraded = $derived(!!data.devicesDegraded);

  let revokeDeviceTarget = $state<DeviceGrantView | null>(null);
  let revokeDeviceForm = $state<HTMLFormElement | null>(null);
  let revokingDevice = $state(false);

  let revokeAllDevicesOpen = $state(false);
  let revokeAllDevicesForm = $state<HTMLFormElement | null>(null);
  let revokingAllDevices = $state(false);

  let deleteOpen = $state(false);
  let deleting = $state(false);
  let deleteForm = $state<HTMLFormElement | null>(null);

  let signOutOpen = $state(false);
  let signingOut = $state(false);
  let signOutForm = $state<HTMLFormElement | null>(null);
</script>

{#snippet unavailable(message: string)}
  <AlertBanner tone="warning" role="status">
    {message}
    {#snippet actions()}
      <Button variant="secondary" size="sm" busy={retrying} onclick={retryLoad}>{t('common.retry')}</Button>
    {/snippet}
  </AlertBanner>
{/snippet}

{#snippet sectionChips(sections: string[])}
  {#each sections as s (s)}<Tag tone="quiet">{sectionLabel(s)}</Tag>{/each}
{/snippet}

{#snippet editSections(g: DelegationGrant)}
  <form
    method="POST"
    action="?/updateSections"
    class="grant-edit"
    use:enhance={({ formData, cancel }) => {
      if (!hasSelection(formData)) {
        editError = t('settings.pickSectionError');
        cancel();
        return;
      }
      editError = '';
      return async ({ result, update }) => {
        await update();
        if (result.type === 'success') closeEdit();
        else if (result.type === 'failure') refreshGoneGrant(result.status);
      };
    }}
  >
    <input type="hidden" name="token" value={g.token} />
    <SectionPicker
      legend={t('settings.sectionsLegend')}
      options={pickerOptions((sec) => g.sections.includes(sec))}
      error={editError}
      errorId={`edit-error-${g.token}`}
      compact
    />
    <div class="hint"><Text size="sm" tone="muted">{t('settings.sectionsHint')}</Text></div>
    <div class="grant-edit-actions">
      <Button variant="ghost" size="sm" onclick={closeEdit}>{t('common.cancel')}</Button>
      <Button type="submit" variant="primary" size="sm">{t('common.save')}</Button>
    </div>
  </form>
{/snippet}

<svelte:window onhashchange={syncSection} />
<section class="screen active settings" aria-label={t('settings.eyebrow')}>
  <PageHead compact description={t('settings.description')}>{t('settings.titlePre')}<em>{t('settings.titleEm')}</em></PageHead>
  {#if notice}<AlertBanner tone="warning" role="status">{notice}</AlertBanner>{/if}

  <div class="layout">
    <aside class="rail" data-lenis-prevent>
      <div class="wide-nav">
        <SectionNav orientation="vertical" plain label={t('settings.navSections')} items={navItems} />
      </div>
      <div class="compact-nav">
        <Select label={t('settings.navSections')} options={choices} value={active} fill
          onchange={event => location.hash = event.currentTarget.value} />
      </div>
    </aside>

    <div class="stack">
  <section id="account" hidden={active !== '#account'} class="settings-section" tabindex="-1" aria-labelledby="h-account">
    <div class="sec-title"><Heading level={5} as="h2" id="h-account">{t('settings.account')}</Heading></div>
    <div class="hint"><Text size="sm" tone="muted">{t('settings.accountHint')}</Text></div>
    <div class="identity">
      <span class="identity-face"><Bolota name={data.login ?? ''} size={44} active /></span>
      <div class="identity-main">
        <div class="identity-line">
          <Text as="span"><b class="nr-mask">{data.displayName || data.login}</b></Text>
          {#if twitchConnected === true}
            <Tag tone="live" mark="solid">{t('settings.connectedPill')}</Tag>
          {:else if twitchConnected === false}
            <Tag tone="alpha" mark="dash">{t('settings.notConnectedPill')}</Tag>
          {/if}
        </div>
        <Text as="span" size="xs" tone="muted">{t('settings.reconnectTwitchHint')}</Text>
      </div>
      <ButtonLink href="/auth/login?reauth=1" variant="ghost">{t('common.reconnect')}</ButtonLink>
    </div>
      <div class="board">
        <Eyebrow>{t('settings.boardState')}</Eyebrow>
        <span class="board-row"><StatusDot tone={twitchConnected === true ? 'success' : 'neutral'} /><Text as="span" size="xs" tone="muted">{t(boardTwitchKey)}</Text></span>
        <span class="board-row" class:is-unknown={!givenKnown} aria-hidden={!givenKnown}><StatusDot tone="warning" /><Text as="span" size="xs" tone="muted">{t('settings.boardAccess', { n: inUse.length })}</Text></span>
        <span class="board-row" class:is-unknown={!receivedKnown} aria-hidden={!receivedKnown}><StatusDot tone="neutral" /><Text as="span" size="xs" tone="muted">{t('settings.boardShared', { n: received.length })}</Text></span>
      </div>
  </section>

  <section id="access" hidden={active !== '#access'} class="settings-section" tabindex="-1" aria-labelledby="h-access">
    <div class="sec-head">
      <div class="sec-intro">
        <Heading level={5} as="h2" id="h-access">{t('settings.sharedAccess')}</Heading>
        <Text size="sm" tone="muted">{t('settings.sharedAccessHint')}</Text>
      </div>
      <Button variant="primary" aria-expanded={creating} onclick={() => (creating = !creating)}>
        {t('settings.newShareLink')}
      </Button>
    </div>

    {#if creating}
      <Card dashed style="--card-pad: 20px">
      <form
        method="POST"
        action="?/create"
        use:enhance={({ formData, cancel }) => {
          if (!hasSelection(formData)) {
            createError = t('settings.pickSectionError');
            cancel();
            return;
          }
          createError = '';
          return async ({ result, update }) => {
            await update();
            if (result.type === 'success') creating = false;
          };
        }}
      >
        <div class="hint"><Text size="sm" tone="muted">{t('settings.newShareLinkHint')}</Text></div>
        <SectionPicker
          legend={t('settings.sectionsLegend')}
          options={pickerOptions((sec) => sec === 'commands')}
          error={createError}
          errorId="create-error"
        />
        <div class="hint"><Text size="sm" tone="muted">{t('settings.sectionsHint')}</Text></div>
        <div class="create-actions">
          <Button variant="ghost" onclick={() => (creating = false)}>{t('common.cancel')}</Button>
          <Button type="submit" variant="primary">{t('common.generate')}</Button>
        </div>
      </form>
      </Card>
    {/if}

    {#if !givenKnown}
      {@render unavailable(t('settings.givenUnavailable'))}
    {:else if given.length === 0}
      <EmptyState title={t('settings.noShareLinks')} body={t('settings.noShareLinksBody')} />
    {/if}

    {#if inUse.length > 0}
      <div class="group-label"><Eyebrow>{t('settings.inUseCount', { n: inUse.length })}</Eyebrow></div>
      <ul class="grants">
        {#each inUse as g (g.token)}
          <li class="grant">
            <span class="face"><Bolota name={g.delegate_login} size={30} /></span>
            <div class="grant-main">
              <Text as="span" size="sm"><b>{g.delegate_login}</b></Text>
              <div class="grant-sections">{@render sectionChips(g.sections)}</div>
            </div>
            <div class="actions">
              <Button variant="ghost" size="sm" onclick={() => openEdit(g.token)}>{t('settings.editAccess')}</Button>
              <Button size="sm" onclick={() => (revokeTarget = g)} tone="danger">{t('common.revoke')}</Button>
            </div>
            {#if editingToken === g.token}{@render editSections(g)}{/if}
          </li>
        {/each}
      </ul>
    {/if}

    {#if pending.length > 0}
      <div class="group-label"><Eyebrow>{t('settings.inviteLinks')}</Eyebrow></div>
      <div class="hint"><Text size="sm" tone="muted">{t('settings.inviteLinksHint')}</Text></div>
      <ul class="grants">
        {#each pending as g (g.token)}
          <li class="grant pending">
            <Tag tone="alpha" mark="dash">{t('settings.stageWaiting')}</Tag>
            <div class="grant-link"><Code>{linkFor(g.token)}</Code></div>
            <div class="actions">
              <Button
                variant="ghost"
                size="sm"
                onclick={() => copy(g.token)}
                aria-label={t('settings.copyLinkAria')}
              >
                {copied[g.token] ? t('common.copied') : t('common.copy')}
              </Button>
              <Button variant="ghost" size="sm" onclick={() => openEdit(g.token)}>{t('settings.editAccess')}</Button>
              <Button size="sm" onclick={() => (revokeTarget = g)} tone="danger">{t('common.revoke')}</Button>
            </div>
            <div class="grant-sections">{@render sectionChips(g.sections)}</div>
            {#if editingToken === g.token}{@render editSections(g)}{/if}
          </li>
        {/each}
      </ul>
    {/if}

    <div class="sub-block">
      <div class="group-label"><Eyebrow>{t('settings.sharedWithYou')}</Eyebrow></div>
      {#if !receivedKnown}
        {@render unavailable(t('settings.receivedUnavailable'))}
      {:else if received.length === 0}
        <EmptyState title={t('settings.nothingShared')} body={t('settings.nothingSharedBody')} />
      {:else}
        <ul class="grants">
          {#each received as r (r.owner_user_id)}
            <li class="grant">
              <span class="face"><Bolota name={r.owner_login} size={30} /></span>
              <div class="grant-main">
                <Text as="span" size="sm"><b>{r.owner_login}</b></Text>
                <div class="grant-sections">{@render sectionChips(r.sections)}</div>
              </div>
              <div class="actions">
                <ButtonLink href={`/delegate/enter?owner=${r.owner_user_id}`} variant="ghost" size="sm">{t('common.open')}</ButtonLink>
                <Button
                  type="button"
                  size="sm"
                  aria-label={t('settings.leaveDashboardAria', { login: r.owner_login })}
                  onclick={() => (leaveTarget = r)}
                  tone="danger"
                >{t('common.leave')}</Button>
              </div>
            </li>
          {/each}
        </ul>
      {/if}
    </div>
  </section>

  <section id="devices" hidden={active !== '#devices'} class="settings-section" tabindex="-1" aria-labelledby="h-devices">
    <div class="sec-title"><Heading level={5} as="h2" id="h-devices">{t('settings.devices')}</Heading></div>
    <div class="hint"><Text size="sm" tone="muted">{t('settings.devicesHint')}</Text></div>

    {#if devicesDegraded}
      {@render unavailable(t('settings.devicesDegraded'))}
    {:else if deviceGrants.length === 0}
      <EmptyState title={t('settings.devicesEmpty')} body={t('settings.devicesEmptyBody')} />
    {:else}
      <ul class="grants">
        {#each deviceGrants as g (g.grantId)}
          <li class="grant device-grant">
            <div class="grant-main">
              <Text as="span" size="sm"><b>{g.deviceName || t('settings.deviceUnnamed')}</b></Text>
              <div class="grant-sections">
                <Tag tone="quiet">{devicePlatformLabel(g.platform)}</Tag>
              </div>
              <Text as="span" size="xs" tone="muted">
                {t('settings.deviceCreated', { date: deviceStamp(g.createdAt) })}
              </Text>
              <Text as="span" size="xs" tone="muted">
                {t('settings.deviceLastUsed', { date: deviceStamp(g.lastUsedAt) })}
              </Text>
            </div>
            <div class="actions">
              <Button size="sm" onclick={() => (revokeDeviceTarget = g)} tone="danger">{t('common.revoke')}</Button>
            </div>
          </li>
        {/each}
      </ul>

      <div class="row">
        <div class="row-text">
          <Text as="span" size="sm"><b>{t('settings.revokeAllDevices')}</b></Text>
          <Text size="sm" tone="muted">{t('settings.revokeAllDevicesHint')}</Text>
        </div>
        <Button onclick={() => (revokeAllDevicesOpen = true)} tone="danger">{t('settings.revokeAllDevices')}</Button>
      </div>
    {/if}
  </section>

  <section id="notifications" hidden={active !== '#notifications'} class="settings-section" tabindex="-1" aria-labelledby="h-notifications">
    <div class="sec-head">
      <Heading level={5} as="h2" id="h-notifications">{t('settings.notifications')}</Heading>
      {#if unreadIds.length > 0}
        <form method="POST" action="?/markAllRead" use:enhance>
          <input type="hidden" name="ids" value={unreadIds.join(',')} />
          <Button type="submit" variant="ghost" size="sm">{t('settings.markAllRead')}</Button>
        </form>
      {/if}
    </div>
    {#if notifications.length === 0}
      <div class="hint"><Text size="sm" tone="muted">{t('settings.notificationsEmpty')}</Text></div>
    {:else}
      <ul class="notif-list">
        {#each shownNotifications as n (n.id)}
          <li class="notif-item">
            <Tag tone={LEVEL_TONE[n.level] ?? 'quiet'}>{levelLabel(n.level)}</Tag>
            <div class="notif-text">
              <Text as="span" size="sm">
                {#if n.read}{n.title}{:else}<strong>{n.title}</strong>{/if}
              </Text>
              <Text size="sm" tone="muted">{n.body}</Text>
              <Text as="span" size="xs" tone="muted">{stampFormat.format(new Date(n.created_at))}</Text>
            </div>
            {#if !n.read}
              <form method="POST" action="?/markRead" use:enhance>
                <input type="hidden" name="id" value={n.id} />
                <Button type="submit" variant="ghost" size="sm">{t('common.read')}</Button>
              </form>
            {/if}
          </li>
        {/each}
      </ul>
      {#if hiddenNotificationCount > 0}
        <div class="notif-more">
          <Button variant="ghost" size="sm" aria-expanded={showAllNotifications} onclick={() => (showAllNotifications = !showAllNotifications)}>
            {showAllNotifications ? t('settings.showFewer') : t('settings.showOlder', { n: hiddenNotificationCount })}
          </Button>
        </div>
      {/if}
    {/if}
  </section>

  <section id="preferences" hidden={active !== '#preferences'} class="settings-section" tabindex="-1" aria-labelledby="h-preferences">
    <div class="sec-title"><Heading level={5} as="h2" id="h-preferences">{t('settings.preferences')}</Heading></div>
    <div class="row">
      <div class="row-text">
        <Text as="span" size="sm" id="lang-label"><b>{t('settings.language')}</b></Text>
        <Text size="sm" tone="muted">{t('settings.languageHint')}</Text>
      </div>
      <LangSwitch selected={savedLocale} />
    </div>
    {#if data.emailPreferences}
      <div class="row row-toggle">
        <div class="row-text">
          <Text as="span" size="sm"><b>{t('marketing.email')}</b></Text>
          <Text size="sm" tone="muted" id="marketing-status">{t(`marketing.${marketingStatus}`)}</Text>
          <Text size="sm" tone="muted" id="marketing-disclosure">
            {t('marketing.optIn', { contact: SITE.supportEmail })}
          </Text>
        </div>
        <form method="POST" action="?/marketing" use:enhance={submitMarketing}>
          <input type="hidden" name="status" value={marketingEnabled ? 'withdrawn' : 'granted'} />
          <Switch type="submit" checked={marketingEnabled} busy={marketingBusy} disabled={marketingDisabled} label={t('marketing.switchLabel')} describedby="marketing-status marketing-disclosure" />
        </form>
      </div>
    {/if}
    {#if replay}
      <div class="row">
        <div class="row-text">
          <Text as="span" size="sm">{t('settings.sessionReplay')}</Text>
          <Text size="sm" tone="muted" id="replay-hint">{replayKnown ? t('settings.sessionReplayHint') : t('settings.sessionReplayUnavailable')}</Text>
        </div>
        <div class="replay-control">
          {#if !replayKnown}
            <Button variant="ghost" size="sm" busy={retrying} onclick={retryLoad}>{t('common.retry')}</Button>
          {/if}
          <form method="POST" action="?/sessionReplay" use:enhance={submitReplay}>
            <input type="hidden" name="session_replay" value={replayEnabled ? 'off' : 'on'} />
            <Switch type="submit" checked={replayEnabled} busy={replayBusy} disabled={!replayKnown} label={t('settings.sessionReplay')} describedby="replay-hint" />
          </form>
        </div>
      </div>
    {/if}
  </section>

  <section id="public-pages" hidden={active !== '#public-pages'} class="settings-section" tabindex="-1" aria-labelledby="h-public-pages">
    <div class="sec-title"><Heading level={5} as="h2" id="h-public-pages">{t('settings.publicPages')}</Heading></div>
    {#each pageRows as row (row.key)}
      <div class="row row-toggle">
        <div class="row-text">
          <Text as="span" size="sm" id="{row.key}-page-label"><b>{t(PAGE_LABEL[row.key])}</b></Text>
          <Text size="sm" tone="muted" id="{row.key}-page-hint">{t(PAGE_HINT[row.key], { url: row.url })}</Text>
          {#if row.delayed}
            <Text size="sm" tone="muted">{t(PAGE_DELAYED[row.key])}</Text>
          {/if}
        </div>
        <form method="POST" action="?/{row.action}" use:enhance={pageSubmit(row.key)}>
          <input type="hidden" name="enabled" value={row.on ? '' : 'on'} />
          <Switch type="submit" checked={row.on} busy={!!pageBusy[row.key]} label={t(PAGE_LABEL[row.key])} describedby="{row.key}-page-hint" />
        </form>
      </div>
    {/each}
  </section>

  <section id="api-keys" hidden={active !== '#api-keys'} class="settings-section" tabindex="-1" aria-labelledby="h-api-keys">
    <div class="sec-title"><Heading level={5} as="h2" id="h-api-keys">{t('fetches.keysTitle')}</Heading></div>
    <div class="hint"><Text size="sm" tone="muted">{t('settings.keysHint')}</Text></div>
    <FetchKeyManager
      keys={fetchKeys}
      references={data.fetchKeyRefs ?? {}}
      busy={keyBusy}
      onSetKey={handleSetKey}
      onDeleteKey={handleDeleteKey}
    />
  </section>

  <section id="import" hidden={active !== '#import'} class="settings-section" tabindex="-1" aria-labelledby="h-import">
    <div class="sec-head">
      <div class="sec-intro">
        <Heading level={5} as="h2" id="h-import">{t('settings.importSetup')}</Heading>
        <Text size="sm" tone="muted">{t('settings.importSetupHint')}</Text>
      </div>
      <ButtonLink href="/settings/import" variant="secondary">{t('settings.importSetupCta')}</ButtonLink>
    </div>
  </section>

  <section id="danger-zone" hidden={active !== '#danger-zone'} class="settings-section danger-section" tabindex="-1" aria-labelledby="h-danger">
    <div class="sec-title"><Heading level={5} as="h2" id="h-danger">{t('settings.dangerZone')}</Heading></div>
    <div class="hint"><Text size="sm" tone="muted">{t('settings.dangerZoneHint')}</Text></div>
    <div class="row">
      <div class="row-text">
        <Text as="span" size="sm"><b>{t('settings.signOutEverywhere')}</b></Text>
        <Text size="sm" tone="muted">{t('settings.signOutEverywhereHint')}</Text>
      </div>
      <Button onclick={() => (signOutOpen = true)} tone="danger">{t('settings.signOutEverywhere')}</Button>
    </div>
    <div class="row">
      <div class="row-text">
        <Text as="span" size="sm"><b>{t('settings.deleteAccount')}</b></Text>
        <Text size="sm" tone="muted">{t('settings.deleteAccountHint')}</Text>
      </div>
      <Button onclick={() => (deleteOpen = true)} tone="danger">{t('settings.deleteAccount')}</Button>
    </div>
  </section>
    </div>
  </div>
</section>

<ConfirmDialog
  open={revokeTarget !== null}
  title={t('settings.revokeTitle')}
  body={revokeTarget?.consumed
    ? t('settings.revokeBodyConsumed', { login: revokeTarget.delegate_login || t('settings.revokeBodyDelegate') })
    : t('settings.revokeBodyPending')}
  confirmLabel={t('common.revoke')}
  cancelLabel={t('common.cancel')}
  busyLabel={t('settings.working')}
  busy={revoking}
  onCancel={() => (revokeTarget = null)}
  onConfirm={() => revokeForm?.requestSubmit()}
  tone="danger"
/>
{#if revokeTarget}
  <form
    method="POST"
    action="?/revoke"
    use:enhance={busyEnhance((b) => (revoking = b), (type, status) => {
      if (type !== 'error') revokeTarget = null;
      refreshGoneGrant(status);
    })}
    bind:this={revokeForm}
    hidden
  >
    <input type="hidden" name="token" value={revokeTarget.token} />
  </form>
{/if}

<ConfirmDialog
  open={leaveTarget !== null}
  title={t('settings.leaveTitle', { login: leaveTarget?.owner_login ?? '' })}
  body={t('settings.leaveBody')}
  confirmLabel={t('common.leave')}
  cancelLabel={t('common.cancel')}
  busyLabel={t('settings.working')}
  busy={leaving}
  onCancel={() => (leaveTarget = null)}
  onConfirm={() => leaveForm?.requestSubmit()}
  tone="danger"
/>
{#if leaveTarget}
  <form
    method="POST"
    action="?/optOut"
    use:enhance={busyEnhance((b) => (leaving = b), (type) => type === 'success' && (leaveTarget = null))}
    bind:this={leaveForm}
    hidden
  >
    <input type="hidden" name="owner_user_id" value={leaveTarget.owner_user_id} />
  </form>
{/if}

<ConfirmDialog
  open={revokeDeviceTarget !== null}
  title={t('settings.revokeDeviceTitle')}
  body={t('settings.revokeDeviceBody', { device: revokeDeviceTarget?.deviceName || t('settings.deviceUnnamed') })}
  confirmLabel={t('common.revoke')}
  cancelLabel={t('common.cancel')}
  busyLabel={t('settings.working')}
  busy={revokingDevice}
  onCancel={() => (revokeDeviceTarget = null)}
  onConfirm={() => revokeDeviceForm?.requestSubmit()}
  tone="danger"
/>
{#if revokeDeviceTarget}
  <form
    method="POST"
    action="?/revokeDevice"
    use:enhance={busyEnhance((b) => (revokingDevice = b), (type) => type === 'success' && (revokeDeviceTarget = null))}
    bind:this={revokeDeviceForm}
    hidden
  >
    <input type="hidden" name="grant_id" value={revokeDeviceTarget.grantId} />
  </form>
{/if}

<ConfirmDialog
  open={revokeAllDevicesOpen}
  title={t('settings.revokeAllDevicesTitle')}
  body={t('settings.revokeAllDevicesBody')}
  confirmLabel={t('settings.revokeAllDevices')}
  cancelLabel={t('common.cancel')}
  busyLabel={t('settings.working')}
  busy={revokingAllDevices}
  onCancel={() => (revokeAllDevicesOpen = false)}
  onConfirm={() => revokeAllDevicesForm?.requestSubmit()}
  tone="danger"
/>
{#if revokeAllDevicesOpen}
  <form
    method="POST"
    action="?/revokeAllDevices"
    use:enhance={busyEnhance((b) => (revokingAllDevices = b), (type) => type === 'success' && (revokeAllDevicesOpen = false))}
    bind:this={revokeAllDevicesForm}
    hidden
  ></form>
{/if}

<ConfirmDialog
  open={signOutOpen}
  title={t('settings.signOutEverywhereTitle')}
  body={t('settings.signOutEverywhereBody')}
  confirmLabel={t('settings.signOutEverywhere')}
  cancelLabel={t('common.cancel')}
  busyLabel={t('settings.working')}
  busy={signingOut}
  onCancel={() => (signOutOpen = false)}
  onConfirm={() => signOutForm?.requestSubmit()}
  tone="danger"
/>
{#if signOutOpen}
  <form
    method="POST"
    action="?/signOutEverywhere"
    use:enhance={busyEnhance((b) => (signingOut = b), (type) => {
      if (type === 'failure') signOutOpen = false;
    })}
    bind:this={signOutForm}
    hidden
  ></form>
{/if}

<DeleteAccountDialog
  open={deleteOpen}
  login={data.login ?? ''}
  subscriptionRunning={data.subscriptionRunning}
  busy={deleting}
  onCancel={() => (deleteOpen = false)}
  onConfirm={() => deleteForm?.requestSubmit()}
/>
{#if deleteOpen}
  <form
    method="POST"
    action="?/delete"
    use:enhance={busyEnhance((b) => (deleting = b), () => {})}
    bind:this={deleteForm}
    hidden
  ></form>
{/if}

<style>
  .settings { container: settings / inline-size; }
  .settings-section {
    min-width: 0;
    --btn-min-h: 44px;
    scroll-margin-top: calc(80px + env(safe-area-inset-top, 0px));
  }
  .settings-section[hidden], .compact-nav { display: none; }
  @media (prefers-reduced-motion: no-preference) {
    .settings-section:not([hidden]) { animation: show-section var(--bb-dur-base) var(--bb-ease-out-expo); }
  }
  @keyframes show-section { from { opacity: 0; transform: translateY(4px); } }
  .settings-section:focus { outline: none; }

  .layout {
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    gap: 28px clamp(32px, 5cqw, 56px);
    --settings-line: color-mix(in srgb, currentColor 10%, transparent);
    --bb-tabs-sticky-top: calc(var(--bb-topbar-height) + 68px);
  }
  @container settings (min-width: 50rem) {
    .layout { grid-template-columns: 12rem minmax(0, 1fr); align-items: start; }
    .rail {
      position: sticky;
      top: var(--bb-tabs-sticky-top);
      max-height: calc(100dvh - var(--bb-tabs-sticky-top) - 64px);
      overflow-y: auto;
      overscroll-behavior-y: contain;
      --bb-tabs-position: static;
      --bb-tabs-max-height: none;
    }
  }
  .rail { display: grid; align-content: start; gap: 24px; min-width: 0; }
  .board {
    display: flex;
    flex-flow: row wrap;
    gap: 12px 20px;
    align-items: center;
    padding-block: 20px;
    border-top: 1px solid var(--settings-line);
  }
  @container settings (width < 50rem) {
    .wide-nav { display: none; }
    .compact-nav { display: block; min-width: 0; }
  }
  .board-row { display: flex; align-items: center; gap: 8px; transition: opacity var(--bb-dur-fast) ease; }
  .board-row.is-unknown { opacity: 0; }

  .stack { container: settings-list / inline-size; display: flex; flex-direction: column; gap: 56px; min-width: 0; max-width: 60rem; }

  .sec-title { margin-bottom: 4px; }
  .sec-title + .row { margin-top: 12px; }
  .hint { margin: 0 0 16px; max-width: 65ch; }

  .sec-head {
    display: flex;
    align-items: flex-start;
    justify-content: space-between;
    gap: 16px;
    flex-wrap: wrap;
  }
  .sec-head:not(:last-child) { margin-bottom: 16px; }
  .sec-intro { display: grid; gap: 4px; flex: 1 1 18rem; min-width: 0; max-width: 65ch; }

  .group-label { margin: 24px 0 8px; }
  .sub-block { margin-top: 40px; }
  .sub-block .group-label { margin-top: 0; }

  .identity {
    display: flex;
    align-items: center;
    gap: 16px;
    padding: 16px 0;
    border-top: 1px solid var(--settings-line);
  }
  .identity-face { flex: none; display: flex; }
  .identity-main { overflow-wrap: anywhere; flex: 1; min-width: 0; display: flex; flex-direction: column; gap: 8px; }
  .identity-line { display: flex; align-items: center; gap: 8px; flex-wrap: wrap; }
  .row {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 16px;
    padding: 16px 0;
    border-top: 1px solid var(--settings-line);
  }
  .replay-control { display: flex; align-items: center; gap: 8px; }
  .row-text { display: grid; gap: 4px; flex: 1; min-width: 0; max-width: 65ch; overflow-wrap: anywhere; }
  .create-actions { display: flex; align-items: center; gap: 8px; justify-content: flex-end; margin-top: 16px; }

  .grants, .notif-list { list-style: none; margin: 0; padding: 0; }
  .grant {
    display: grid;
    grid-template-columns: auto minmax(0, 1fr) auto;
    align-items: center;
    gap: 16px;
    padding: 16px 0;
    border-top: 1px solid var(--settings-line);
  }
  .grant.device-grant { grid-template-columns: minmax(0, 1fr) auto; }

  .face { flex: none; display: flex; }
  .grant-main { overflow-wrap: anywhere; min-width: 0; display: flex; flex-direction: column; gap: 8px; }
  .grant-link {
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    font-size: var(--bb-text-xs);
  }

  .grant-sections { display: flex; gap: 8px; flex-wrap: wrap; align-items: center; }
  .grant.pending .grant-sections { grid-column: 1 / -1; }
  .grant-edit { grid-column: 1 / -1; margin-top: 4px; display: flex; flex-direction: column; gap: 12px; }
  .grant-edit-actions { display: flex; align-items: center; gap: 8px; justify-content: flex-end; }

  .actions { display: flex; gap: 8px; align-items: center; flex-wrap: wrap; }

  .notif-item {
    display: flex; align-items: flex-start; gap: 16px;
    padding: 16px 0;
    border-top: 1px solid var(--settings-line);
  }

  .notif-text { overflow-wrap: anywhere; flex: 1; min-width: 0; display: grid; gap: 4px; }
  .notif-more { margin-top: 12px; }

  .danger-section { margin-top: 16px; }

  @container settings (max-width: 47rem) {
    .stack { gap: 40px; }
  }
  @container settings-list (max-width: 40rem) {
    .row, .identity { flex-direction: column; align-items: stretch; }
    .row.row-toggle { flex-direction: row; align-items: flex-start; }
    .sec-head { --btn-w: 100%; --btn-justify: center; }
    .grant, .grant.device-grant { grid-template-columns: minmax(0, 1fr); }
    .grant .actions { --btn-w: 100%; --btn-justify: center; }
    .grant-link { white-space: normal; word-break: break-all; }
    .notif-item { flex-wrap: wrap; }
    .notif-text { flex-basis: 100%; }
  }
</style>
