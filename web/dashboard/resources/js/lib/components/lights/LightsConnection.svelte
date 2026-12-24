<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import type { Snippet } from 'svelte';
  import { enhance, type SubmitFunction } from '$app/forms';
  import { invalidateAll } from '$app/navigation';
  import { actionPayload, getI18n, type ActionOk } from '@bagel/kit';
  import Button from '@bagel/ui/svelte/Button.svelte';
  import ConfirmDialog from '@bagel/ui/svelte/ConfirmDialog.svelte';
  import Heading from '@bagel/ui/svelte/Heading.svelte';
  import Tag from '@bagel/ui/svelte/Tag.svelte';
  import Text from '@bagel/ui/svelte/Text.svelte';
  import { toast } from '@bagel/ui/svelte/toast';
  import { LIGHT_COPY, type LightBrand } from './lights';

  let { brand, present, unknown, needsReconnect, refreshing, onRefresh, connect }: {
    brand: LightBrand;
    present: boolean;
    unknown: boolean;
    needsReconnect: boolean;
    refreshing: boolean;
    onRefresh: () => void;
    connect?: Snippet;
  } = $props();
  const { t } = getI18n();

  const REMOVE_ACTIONS: Readonly<Record<LightBrand, string>> = { govee: '?/clearKey', hue: '?/disconnect' };

  let confirming = $state(false);
  let removing = $state(false);
  let form = $state<HTMLFormElement | null>(null);

  const removeSubmit: SubmitFunction = () => {
    removing = true;
    return async ({ result }) => {
      removing = false;
      confirming = false;
      const payload = actionPayload<ActionOk>(result);
      if (result.type !== 'success' || payload?.ok === false) {
        toast('danger', payload?.error ?? t(LIGHT_COPY[brand].removeFailed));
        return;
      }
      toast('success', t(LIGHT_COPY[brand].removed));
      await invalidateAll();
    };
  };
</script>

{#if present || unknown || connect}
<section class="connection" aria-labelledby="lights-connection">
  {#if present}
    <div class="row">
      <Heading level={6} as="h2" id="lights-connection">{t(LIGHT_COPY[brand].connection)}</Heading>
      {#if needsReconnect}
        <Tag bare tone="warning" mark="hollow">{t('hue.reconnectTag')}</Tag>
      {:else}
        <Tag bare tone="live" mark="solid">{t(LIGHT_COPY[brand].connected)}</Tag>
      {/if}
      <div class="remove">
        <Button variant="ghost" type="button" onclick={() => (confirming = true)} tone="danger">{t(LIGHT_COPY[brand].remove)}</Button>
      </div>
    </div>
  {:else if unknown}
    <div class="row" role="status">
      <Text id="lights-connection" size="sm" tone="muted">{t(LIGHT_COPY[brand].statusUnknown)}</Text>
      <Button variant="secondary" type="button" busy={refreshing} onclick={onRefresh}>{t('govee.devicesRetry')}</Button>
    </div>
  {:else}
    {@render connect?.()}
  {/if}
</section>
{/if}

<ConfirmDialog
  open={confirming}
  title={t(LIGHT_COPY[brand].removeTitle)}
  body={t(LIGHT_COPY[brand].removeBody)}
  confirmLabel={t(LIGHT_COPY[brand].remove)}
  cancelLabel={t('govee.deleteCancel')}
  busy={removing}
  onCancel={() => (confirming = false)}
  onConfirm={() => form?.requestSubmit()}
  tone="danger"
/>
<form method="POST" action={REMOVE_ACTIONS[brand]} use:enhance={removeSubmit} bind:this={form} hidden></form>

<style>
  .connection {
    display: grid;
    gap: 8px;
    margin-top: var(--section-gap);
    padding-top: var(--section-gap);
    border-top: 1px solid rgba(var(--bb-white-rgb), .12);
  }
  .row { display: flex; gap: 10px; align-items: center; flex-wrap: wrap; }
  .remove { margin-inline-start: auto; }
</style>
