<script lang="ts">
	// Copyright (c) 2026 Adam Ousmer. All rights reserved.
	// Proprietary. No license granted. See LICENSE.md.
  import Button from '@bagel/ui/svelte/Button.svelte';
  import Icon from '@bagel/ui/svelte/Icon.svelte';
  import Text from '@bagel/ui/svelte/Text.svelte';
  import TextLink from '@bagel/ui/svelte/TextLink.svelte';
  import { toast } from '@bagel/ui/svelte/toast';
  import { getI18n } from '@bagel/kit';
  import { copyText } from '@bagel/ui/lib/clipboard';

  const { t } = getI18n();

  let { on, url }: { on: boolean; url: string } = $props();

  async function copy() {
    const ok = await copyText(url, { legacyFallback: true });
    toast(ok ? 'success' : 'danger', t(ok ? 'commands.publicPageCopied' : 'commands.publicPageCopyFailed'));
  }
</script>

{#if on && url}
  <div class="pp">
    <span class="pp-label"><Icon name="link" size={12} /><Text as="span" size="xs" tone="success">{t('commands.publicPageOn')}</Text></span>
    <Button variant="ghost" size="sm" onclick={copy}>{t('commands.publicPageCopy')}</Button>
    <TextLink variant="quiet" touch href={url} external>{t('commands.publicPageOpen')}</TextLink>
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
  .pp-label { display: inline-flex; align-items: center; gap: 6px; color: var(--bb-green-glow); }
</style>
