<script lang="ts">
	// Copyright (c) 2026 Adam Ousmer. All rights reserved.
	// Proprietary. No license granted. See LICENSE.md.
  import { enhance } from '$app/forms';
  import { copyText } from '@bagel/ui/lib/clipboard';
  import Input from '@bagel/ui/svelte/Input.svelte';
  import AlertBanner from '@bagel/ui/svelte/AlertBanner.svelte';
  import Button from '@bagel/ui/svelte/Button.svelte';
  import ButtonLink from '@bagel/ui/svelte/ButtonLink.svelte';
  import Card from '@bagel/ui/svelte/Card.svelte';
  import Code from '@bagel/ui/svelte/Code.svelte';
  import Field from '@bagel/ui/svelte/Field.svelte';
  import Heading from '@bagel/ui/svelte/Heading.svelte';
  import Tag from '@bagel/ui/svelte/Tag.svelte';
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
  let replacing = $derived(invalidClient);
  let clientId = $derived(app.clientId);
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

<Card>
  <div class="head"><Heading level={6} as="h2">{t('spotify.connection.title')}</Heading></div>

  <div class="line">
    <span class="line-label"><Text as="span" size="sm" tone="muted">{t('spotify.connection.accountLabel')}</Text></span>
    <Tag tone={needsReconnect ? 'danger' : 'live'} mark={needsReconnect ? 'hollow' : 'solid'}>
      {needsReconnect ? t('spotify.connection.needsReconnectPill') : t('spotify.connection.connectedPill')}
    </Tag>
    <span class="line-actions">
      {#if !handoffUrl && !needsReconnect}
        <ButtonLink variant="secondary" href="/spotify/connect" disabled={connect.busy} data-sveltekit-reload>{t('spotify.connection.reconnectSpotify')}</ButtonLink>
      {/if}
      <Button type="button" onclick={onDisconnect} disabled={connect.busy} tone="danger">{t('spotify.connection.disconnect')}</Button>
    </span>
  </div>

  {#if handoffUrl}
    <Text size="sm">{t('spotifySetup.handoffTitle')}</Text>
    <CopySurface variant="well" wrap text={handoffUrl} hint={t('common.copy')} copiedLabel={t('common.copied')} />
  {:else if needsReconnect}
    <div class="alert-slot"><AlertBanner tone="warning">
      {t(grantRevoked ? 'spotify.connection.grantRevoked' : 'spotify.connection.scopeGap')}
      {#snippet actions()}
        <ButtonLink variant="primary" href="/spotify/connect" disabled={connect.busy} data-sveltekit-reload>{t('spotify.connection.reconnectSpotify')}</ButtonLink>
      {/snippet}
    </AlertBanner></div>
  {/if}

  <div class="premium-note"><Text size="xs" tone="muted">{t('spotifySetup.premiumBody')}</Text></div>

  <div class="line">
    <span class="line-label"><Text as="span" size="sm" tone="muted">{t('spotify.app.label')}</Text></span>
    <Code class="nr-block">{app.clientId}</Code>
    <span class="line-actions">
      <Button variant="secondary" type="button" onclick={startReplace} disabled={replacing}>{t('spotify.app.replace')}</Button>
      <Button type="button" onclick={onRemoveApp} disabled={connect.busy} tone="danger">{t('spotify.app.remove')}</Button>
    </span>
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
</Card>

<style>
  .head { margin-bottom: 10px; }
  .line { display: flex; align-items: center; gap: 12px; flex-wrap: wrap; min-height: 44px; }
  .alert-slot, .premium-note, .premium-note + .line { margin-top: 8px; }
  .line-label { min-width: 110px; }
  .line-actions { display: flex; align-items: center; gap: 10px; flex-wrap: wrap; margin-left: auto; }
  .replace { display: grid; gap: 12px; margin-top: 14px; }
</style>
