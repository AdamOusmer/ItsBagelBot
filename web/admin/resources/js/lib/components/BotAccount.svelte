<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import Button from '@bagel/ui/svelte/Button.svelte';
  import ButtonLink from '@bagel/ui/svelte/ButtonLink.svelte';
  import StatusDot from '@bagel/ui/svelte/StatusDot.svelte';
  import Skeleton from '@bagel/ui/svelte/Skeleton.svelte';
  import Text from '@bagel/ui/svelte/Text.svelte';
  import { copyFlash } from '@bagel/ui/lib/clipboard';
  import { getI18n } from '@bagel/kit/i18n/context';

  let { connected, link }: { connected: Promise<boolean | null>; link: string } = $props();

  const { t } = getI18n();

  let copied = $state(false);

  function stateOf(present: boolean | null) {
    if (present === null) return { tone: 'neutral', label: t('admin.overview.kpi.unavailable') } as const;
    if (present) return { tone: 'success', label: t('admin.overview.system.botOn') } as const;
    return { tone: 'danger', label: t('admin.overview.system.botOff') } as const;
  }
</script>

{#await connected}
  <Skeleton width="10ch" />
{:then present}
  {@const state = stateOf(present)}
  <span class="state"><StatusDot flat tone={state.tone} /><Text as="span" size="sm">{state.label}</Text></span>
{/await}
<Button variant="ghost" onclick={() => copyFlash(link, (on) => (copied = on))} aria-live="polite">
  <bb-fit>{copied ? t('common.copied') : t('admin.settings.botCopy')}</bb-fit>
</Button>
<ButtonLink variant="secondary" href="/auth/bot/login" data-sveltekit-reload>
  <bb-fit>{t('admin.settings.botConnect')}</bb-fit>
</ButtonLink>

<style>
  .state {
    display: inline-flex;
    align-items: center;
    gap: var(--bb-space-2);
    white-space: nowrap;
  }
</style>
