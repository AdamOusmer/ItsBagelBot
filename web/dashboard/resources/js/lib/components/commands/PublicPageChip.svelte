<script lang="ts">
	// Copyright (c) 2026 Adam Ousmer. All rights reserved.
	// Proprietary. No license granted. See LICENSE.md.
  import CopySurface from '@bagel/ui/svelte/CopySurface.svelte';
  import TextLink from '@bagel/ui/svelte/TextLink.svelte';
  import { getI18n } from '@bagel/kit';

  const { t } = getI18n();
  let { on, url }: { on: boolean; url: string } = $props();
  let failed = $state(false);
</script>

{#if on && url}
  <div class="pp">
    <TextLink variant="quiet" touch href={url} external title={t('commands.publicPageOpen')}>
      {t('commands.publicPageOn')}
    </TextLink>
    <CopySurface variant="chip" text={url} legacyFallback
      aria-label={t('commands.publicPageCopy')}
      announce={t('commands.publicPageCopied')}
      onCopy={(ok) => failed = !ok}
    >
      {#snippet children(copied)}
        {t(copied ? 'common.copied' : 'commands.publicPageCopy')}
      {/snippet}
    </CopySurface>
    {#if failed}<span role="alert">{t('commands.publicPageCopyFailed')}</span>{/if}
  </div>
{:else if !on}
  <div class="pp">
    <TextLink variant="quiet" icon="link" touch href="/settings#public-pages" title={t('commands.publicPageOffTitle')}>
      {t('commands.publicPageOff')}
    </TextLink>
  </div>
{/if}

<style>
  .pp {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 6px 14px;
    min-height: 28px;
    font-family: var(--bb-font-body);
    font-size: var(--bb-text-xs);
    color: var(--bb-muted);
  }
</style>
