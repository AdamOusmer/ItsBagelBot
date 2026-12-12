<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.

  import { untrack } from 'svelte';
  import { invalidateAll } from '$app/navigation';
  import { getI18n } from '@bagel/kit/i18n/context';
  import CopySurface from '@bagel/ui/svelte/CopySurface.svelte';
  import Text from '@bagel/ui/svelte/Text.svelte';
  import ReplaceLink from './hub/ReplaceLink.svelte';
  import { takeLink } from './link-handoff';

  let { id }: { id: number } = $props();

  const { t } = getI18n();

  let url = $state(untrack(() => takeLink(id)));
  let error = $state('');

  function linked(next: string) {
    error = '';
    url = next;
    void invalidateAll();
  }
</script>

<div class="link">
  <div class="layer" class:visible={!url} aria-hidden={!!url}>
    <Text as="div" size="xs" tone={error ? 'danger' : 'muted'}><bb-fit mode="block">{error || t('overlays.linkHidden')}</bb-fit></Text>
  </div>
  <div class="layer nr-block" class:visible={!!url} inert={!url}>
    {#if url}
      <CopySurface variant="well" text={url} aria-label={t('overlays.link')} legacyFallback
        onCopy={(copied) => (error = copied ? '' : t('overlays.copyFailed'))} />
    {/if}
  </div>
  <ReplaceLink {id} onLink={linked} onError={(message) => (error = message)} />
</div>

<style>
  .link {
    display: grid;
    grid-template-columns: minmax(0, 1fr) auto;
    align-items: center;
    gap: var(--bb-space-3);
    min-inline-size: 0;
  }
  .layer { grid-area: 1 / 1; display: grid; grid-template-columns: minmax(0, 1fr); align-items: center; min-inline-size: 0; opacity: 0; }
  .layer.visible { opacity: 1; }
  @media (prefers-reduced-motion: no-preference) {
    .layer { transition: opacity var(--bb-dur-fast) var(--bb-ease-out-expo); }
  }
</style>
