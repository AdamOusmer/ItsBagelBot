<script lang="ts">
	// Copyright (c) 2026 Adam Ousmer. All rights reserved.
	// Proprietary. No license granted. See LICENSE.md.
  import { enhance } from '$app/forms';
  import { copyText } from '@bagel/ui/lib/clipboard';
  import Input from '@bagel/ui/svelte/Input.svelte';
  import AlertBanner from '@bagel/ui/svelte/AlertBanner.svelte';
  import Button from '@bagel/ui/svelte/Button.svelte';
  import ButtonLink from '@bagel/ui/svelte/ButtonLink.svelte';
  import Code from '@bagel/ui/svelte/Code.svelte';
  import Field from '@bagel/ui/svelte/Field.svelte';
  import Heading from '@bagel/ui/svelte/Heading.svelte';
  import StatusDot from '@bagel/ui/svelte/StatusDot.svelte';
  import Text from '@bagel/ui/svelte/Text.svelte';
  import { toast } from '@bagel/ui/svelte/toast';
  import { getI18n } from '@bagel/kit/i18n/context';
  import CopySurface from '@bagel/ui/svelte/CopySurface.svelte';
  import { spotifyConnect } from './spotify-connect.svelte';

  let {
    app,
    scopeGap,
    grantRevoked = false,
    invalidClient,
    redirectUri,
    handoffUrl,
    onRemoveApp,
    onDisconnect
  }: {
    app: { present: boolean; clientId: string };
    scopeGap: string[];
    grantRevoked?: boolean;
    invalidClient: boolean;
    redirectUri: string;
    handoffUrl: string;
    onRemoveApp: () => void;
    onDisconnect: () => void;
  } = $props();

  const { t } = getI18n();

  const errorId = $props.id();
  const rejected = $derived(invalidClient);
  let replacing = $derived(rejected);
  const storedClientId = $derived(app.clientId);
  let clientId = $derived(storedClientId);
  let clientSecret = $state('');
  const needsReconnect = $derived(scopeGap.length > 0 || grantRevoked);

  function startReplace() {
    connect.clearError();
    clientId = app.clientId;
    clientSecret = '';
    replacing = true;
  }
  function cancelReplace() {
    clientSecret = '';
    replacing = false;
  }

  export const connect = spotifyConnect(() => {
    cancelReplace();
    if (!handoffUrl) return '/spotify/connect';
    toast('success', t('spotify.app.saved'));
    return null;
  }, t, errorId);

  const showRejected = $derived(invalidClient && !connect.edited);

  async function copyRedirect() {
    const copied = await copyText(redirectUri);
    toast(copied ? 'success' : 'danger', t(copied ? 'spotify.app.redirectCopied' : 'spotify.app.redirectCopyFailed'));
  }
</script>

<section class="connection" aria-label={t('spotify.connection.title')}>
  <div class="connection-row" role="group" aria-label={t('spotify.connection.accountLabel')}>
    <div class="identity">
      <Heading level={6} as="h2">{t('spotify.connection.title')}</Heading>
      <span class="status" role="status" title={t('spotifySetup.premiumBody')} aria-describedby="spotify-premium-info">
        <StatusDot tone={needsReconnect ? 'danger' : 'success'} flat />
        <Text as="span" size="sm">{needsReconnect ? t('spotify.connection.needsReconnectPill') : t('spotify.connection.connectedPill')}</Text>
      </span>
    </div>
    <div class="manage">
      {#if !handoffUrl && !needsReconnect}
        <ButtonLink variant="secondary" size="sm" href="/spotify/connect" disabled={connect.busy} data-sveltekit-reload>
          <bb-fit>{t('spotify.connection.reconnectSpotify')}</bb-fit>
        </ButtonLink>
      {:else}
        <span aria-hidden="true"></span>
      {/if}
      <Button variant="ghost" size="sm" type="button" onclick={onDisconnect} disabled={connect.busy} tone="danger">
        <bb-fit>{t('spotify.connection.disconnect')}</bb-fit>
      </Button>
    </div>
  </div>

  {#if handoffUrl}
    <div class="handoff">
      <Text size="sm">{t('spotifySetup.handoffTitle')}</Text>
      <CopySurface variant="well" wrap text={handoffUrl} hint={t('common.copy')} copiedLabel={t('common.copied')} />
    </div>
  {:else if needsReconnect}
    <AlertBanner tone="warning">
      {t(grantRevoked ? 'spotify.connection.grantRevoked' : 'spotify.connection.scopeGap')}
      {#snippet actions()}
        <ButtonLink variant="primary" href="/spotify/connect" disabled={connect.busy} data-sveltekit-reload>{t('spotify.connection.reconnectSpotify')}</ButtonLink>
      {/snippet}
    </AlertBanner>
  {/if}

  <div class="connection-row" role="group" aria-label={t('spotify.app.label')}>
    <div class="identity">
      <Text as="span" size="sm" tone="muted">{t('spotify.app.label')}</Text>
      <Text as="span" size="xs" tone="muted" mono class="nr-block">{app.clientId}</Text>
    </div>
    <div class="manage">
      <Button variant="secondary" size="sm" type="button" onclick={startReplace} disabled={replacing}>
        <bb-fit>{t('spotify.app.replace')}</bb-fit>
      </Button>
      <Button variant="ghost" size="sm" type="button" onclick={onRemoveApp} disabled={connect.busy} tone="danger">
        <bb-fit>{t('spotify.app.remove')}</bb-fit>
      </Button>
    </div>
  </div>

  <div id="spotify-premium-info" class:bb-sr-only={!replacing && !needsReconnect && !handoffUrl}>
    <Text size="xs" tone="muted">{t('spotifySetup.premiumBody')}</Text>
  </div>

  {#if replacing}
    <form method="POST" action="?/saveApp" novalidate use:enhance={connect.submit} class="replace">
      <Text size="sm" tone="muted">
        {t('spotify.app.stepRedirect')}
        <Code>{redirectUri}</Code>
        <Button variant="ghost" type="button" onclick={copyRedirect}>{t('spotify.app.redirectCopy')}</Button>
      </Text>
      {#if !handoffUrl}<Text size="xs" tone="muted">{t('spotify.app.replaceReconnect')}</Text>{/if}
      <Field label={t('spotify.app.clientIdLabel')} hint={t('spotify.app.clientIdHint')}>
        <Input fill {...connect.input('client_id')} bind:value={clientId} />
      </Field>
      <Field label={t('spotify.app.clientSecretLabel')} hint={t('spotify.app.clientSecretHint')}>
        <Input fill {...connect.input('client_secret')} type="password" bind:value={clientSecret} />
      </Field>
      {#if connect.error || showRejected}
        <AlertBanner id={errorId} tone="danger">{connect.error || t('spotify.app.invalidKeys')}</AlertBanner>
      {/if}
      <div class="line-actions">
        <Button variant="primary" type="submit" busy={connect.busy}>{t('spotifySetup.connect')}</Button>
        <Button variant="ghost" type="button" onclick={cancelReplace} disabled={connect.busy}>{t('spotify.app.cancel')}</Button>
      </div>
    </form>
  {:else if invalidClient}
    <AlertBanner tone="danger">{t('spotify.app.invalidKeys')}</AlertBanner>
  {/if}
</section>

<style>
  .connection {
    container-type: inline-size;
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    gap: 12px;
    padding-block: 20px;
    border-block: 1px solid rgba(var(--bb-white-rgb), .1);
  }
  .connection-row {
    display: grid;
    grid-template-columns: minmax(0, 1fr) 300px;
    gap: 12px;
    align-items: center;
  }
  .identity {
    display: grid;
    grid-template-columns: 140px minmax(0, 1fr);
    align-items: center;
    gap: 8px;
    overflow-wrap: anywhere;
  }
  .status { display: inline-flex; gap: 8px; align-items: center; justify-self: start; }
  .manage {
    display: grid;
    grid-template-columns: minmax(0, 3fr) minmax(0, 2fr);
    gap: 8px;
    --btn-justify: center;
  }
  .handoff { display: grid; gap: 8px; min-width: 0; }
  .line-actions { display: flex; align-items: center; gap: 10px; flex-wrap: wrap; justify-content: flex-end; }
  .replace { display: grid; grid-template-columns: minmax(0, 1fr); gap: 14px; --field-mb: 0; }
  @container (max-width: 760px) {
    .connection-row { grid-template-columns: minmax(0, 1fr); gap: 10px; }
    .connection-row + .connection-row { margin-top: 10px; }
    .identity { display: flex; flex-wrap: wrap; gap: 6px 16px; }
    .manage { max-width: 360px; }
  }
</style>
