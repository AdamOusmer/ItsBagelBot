<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import { goto } from '$app/navigation';
  import { deferred } from '@bagel/kit/inertia';
  import { getI18n } from '@bagel/kit';
  import AlertBanner from '@bagel/ui/svelte/AlertBanner.svelte';
  import ButtonLink from '@bagel/ui/svelte/ButtonLink.svelte';
  import CopySurface from '@bagel/ui/svelte/CopySurface.svelte';
  import Stack from '@bagel/ui/svelte/Stack.svelte';
  import Text from '@bagel/ui/svelte/Text.svelte';
  import HueSetup from '#lib/components/lights/HueSetup.svelte';
  import LightsPage from '#lib/components/lights/LightsPage.svelte';
  import { hueProblem } from '#lib/components/lights/lights';

  let data = $props();
  const { t } = getI18n();

  const problem = $derived(hueProblem(t, data.problem ?? ''));
  const showSetup = $derived(!data.degraded && !data.keyUnknown && (!data.keyPresent || data.justConnected));
</script>

{#snippet reconnect()}
  <ButtonLink variant="primary" href="/hue/connect" data-sveltekit-reload>{t('hue.reconnect')}</ButtonLink>
{/snippet}

{#if showSetup}
  <HueSetup
    name={data.displayName}
    connected={data.keyPresent}
    devices={deferred(data.devices)}
    {problem}
    handoffUrl={data.handoffUrl}
    onFinish={() => goto('/hue', { replaceState: true })}
  />
{:else}
  <LightsPage brand="hue" {data}>
    {#snippet notice()}
      {#if problem}
        <AlertBanner tone="danger">{problem}</AlertBanner>
      {/if}
      {#if data.needsReconnect}
        <AlertBanner tone="warning" actions={data.handoffUrl ? undefined : reconnect}>{t('hue.reconnectBody')}</AlertBanner>
        {#if data.handoffUrl}
          <Stack gap={2}>
            <Text size="sm">{t('hue.handoff')}</Text>
            <CopySurface variant="well" wrap text={data.handoffUrl} hint={t('common.copy')} copiedLabel={t('common.copied')} />
          </Stack>
        {/if}
      {/if}
    {/snippet}
  </LightsPage>
{/if}
