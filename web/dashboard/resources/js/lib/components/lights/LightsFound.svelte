<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import type { Snippet } from 'svelte';
  import { invalidateAll } from '$app/navigation';
  import { getI18n } from '@bagel/kit/i18n/context';
  import Button from '@bagel/ui/svelte/Button.svelte';
  import SetupActions from '@bagel/ui/svelte/SetupActions.svelte';
  import Spinner from '@bagel/ui/svelte/Spinner.svelte';
  import Text from '@bagel/ui/svelte/Text.svelte';
  import { LIGHT_COPY, lightDetail, type LightBrand, type LightDevices } from './lights';

  let { brand, devices, rejectedText, rejectedAction, onFinish }: {
    brand: LightBrand;
    devices: LightDevices | Promise<LightDevices>;
    rejectedText: string;
    rejectedAction: Snippet;
    onFinish: () => void;
  } = $props();
  const { t } = getI18n();

  let refreshing = $state(false);
  async function refreshLights() {
    refreshing = true;
    try {
      await invalidateAll();
    } finally {
      refreshing = false;
    }
  }
</script>

<div class="lights-found">
  {#await devices}
    <div class="state" role="status"><Spinner /><Text as="span" size="sm" tone="muted">{t(LIGHT_COPY[brand].loading)}</Text></div>
  {:then dr}
    {@const lights = (dr.devices ?? []).filter((d) => d.color)}
    {#if dr.error}
      <Text size="sm" tone="muted">{dr.code === 'key_rejected' ? rejectedText : t(LIGHT_COPY[brand].unreachable)}</Text>
    {:else if (dr.devices ?? []).length === 0}
      <Text size="sm" tone="muted">{t(LIGHT_COPY[brand].noDevicesBody)}</Text>
    {:else if lights.length === 0}
      <Text size="sm" tone="muted">{t(LIGHT_COPY[brand].noLightsBody)}</Text>
    {:else}
      <Text size="sm" tone="muted">{t('goveeSetup.lightsFound', { n: lights.length })}</Text>
      <ul class="devices">{#each lights.slice(0, 3) as d (d.device)}<li><Text size="sm" truncate>{d.name || lightDetail(t, d.sku)}</Text></li>{/each}</ul>
      {#if lights.length > 3}<Text size="sm" tone="muted">{t('goveeSetup.lightsMore', { n: lights.length - 3 })}</Text>{/if}
    {/if}
  {:catch}
    <Text size="sm" tone="muted">{t(LIGHT_COPY[brand].unreachable)}</Text>
  {/await}
</div>
<SetupActions>
  {#await devices then dr}
    {#if dr.error && dr.code === 'key_rejected'}{@render rejectedAction()}{/if}
    {#if dr.error || !(dr.devices ?? []).some((d) => d.color)}<Button variant="secondary" busy={refreshing} onclick={refreshLights}>{t('govee.noLightsCta')}</Button>{/if}
  {:catch}
    <Button variant="secondary" busy={refreshing} onclick={refreshLights}>{t('govee.noLightsCta')}</Button>
  {/await}
  <Button onclick={onFinish}>{t('goveeSetup.readyCta')} →</Button>
</SetupActions>

<style>
  .lights-found { display: grid; gap: 8px; min-height: 96px; padding-block: 12px; border-block: 1px solid var(--bb-border); }
  .state { display: flex; align-items: center; gap: 10px; }
  .devices { margin: 0; padding-left: 18px; display: grid; gap: 4px; }
</style>
