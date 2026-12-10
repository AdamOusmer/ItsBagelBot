<script lang="ts">
	// Copyright (c) 2026 Adam Ousmer. All rights reserved.
	// Proprietary. No license granted. See LICENSE.md.
  import { onMount } from 'svelte';
  import { beforeNavigate } from '$app/navigation';
  import Button from '@bagel/ui/svelte/Button.svelte';
  import Cluster from '@bagel/ui/svelte/Cluster.svelte';
  import Popover from '@bagel/ui/svelte/Popover.svelte';
  import Stack from '@bagel/ui/svelte/Stack.svelte';
  import Text from '@bagel/ui/svelte/Text.svelte';
  import { getI18n } from '@bagel/kit/i18n/context';
  import {
    isReplayRoute,
    replayStarted,
    startReplay,
    storeConsent,
    storedConsent,
    type ReplayConfig,
    type ReplayConsent
  } from '#lib/session-replay';

  let { config }: { config: ReplayConfig | null | undefined } = $props();
  const { t } = getI18n();

  let consent = $state<ReplayConsent | null>(null);
  let mounted = $state(false);
  let open = $state(false);
  function records(choice: ReplayConsent | null): boolean {
    if (choice) return choice === 'granted';
    return config?.consentRequired === false;
  }
  const recording = $derived(records(consent));
  const shown = $derived(mounted && consent !== 'denied');

  function decide(value: ReplayConsent): void {
    storeConsent(value);
    consent = value;
    open = false;
    if (value === 'denied' && replayStarted()) location.reload();
    else if (value === 'granted' && config) startReplay(config);
  }

  const leavesReplay = (routeId: string | null): boolean => replayStarted() && !isReplayRoute(routeId);

  beforeNavigate(({ to, cancel, willUnload }) => {
    if (willUnload || !to) return;
    if (!leavesReplay(to.route.id)) return;
    cancel();
    location.assign(to.url);
  });

  onMount(() => {
    if (!config) return;
    consent = storedConsent();
    mounted = true;
    if (recording) startReplay(config);
  });
</script>

{#if shown}
  <Popover
    bind:open
    label={t('replay.ariaLabel')}
    title={t('replay.title')}
    dismissLabel={t('replay.decline')}
    onDismiss={recording ? undefined : () => decide('denied')}
  >
    {#snippet pill()}
      <span>{recording ? t('replay.on') : t('replay.ask')}</span>
    {/snippet}

    <Stack gap={3}>
      <Text size="sm">{t('replay.body')}</Text>
      <Cluster justify="end">
        {#if recording}
          <Button variant="secondary" onclick={() => decide('denied')}>{t('replay.stop')}</Button>
        {:else}
          <Button variant="ghost" onclick={() => decide('denied')}>{t('replay.decline')}</Button>
          <Button onclick={() => decide('granted')}>{t('replay.allow')}</Button>
        {/if}
      </Cluster>
    </Stack>
  </Popover>
{/if}
