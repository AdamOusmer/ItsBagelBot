<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import { translate, translateList, type Locale } from '@bagel/kit/i18n';
  import type { ImportSourceStrategy } from '@bagel/kit/importer/strategy';
  import ButtonLink from '@bagel/ui/svelte/ButtonLink.svelte';
  import Input from '@bagel/ui/svelte/Input.svelte';
  import Tag from '@bagel/ui/svelte/Tag.svelte';
  import TextLink from '@bagel/ui/svelte/TextLink.svelte';
  import Textarea from '@bagel/ui/svelte/Textarea.svelte';
  import Text from '@bagel/ui/svelte/Text.svelte';

  let { locale, strategy, sourceConnected, credential = $bindable(), welcome = false }: {
    locale: Locale;
    strategy: ImportSourceStrategy;
    sourceConnected: boolean;
    credential: string;
    welcome?: boolean;
  } = $props();

  const spec = $derived(strategy.input);
  const items = $derived(strategy.i18n.instr ? translateList(locale, `import.${strategy.i18n.instr}`) : []);
  const importText = (text: string) => translate(locale, `import.${text}`);
</script>

<div class="hint" class:welcome>
  <Text size="sm" tone="muted">{translate(locale, 'import.instrHint', { source: strategy.label })}</Text>
</div>

{#if items.length}
  <ol class="steps">
    {#each items as s, i (i)}<Text as="li" size="sm">{s}</Text>{/each}
  </ol>
{/if}

{#if spec.kind === 'text'}
  {#if spec.linkHref && spec.linkLabel}
    <div class="instr-link" class:welcome>
      <Text size="sm"><TextLink variant="inline" href={spec.linkHref} external>{importText(spec.linkLabel)}</TextLink></Text>
    </div>
  {/if}
  <div class="cred nr-block">
    {#if spec.secret}
      <Textarea
        rows={3}
        fill
        mono
        placeholder={spec.placeholder}
        bind:value={credential}
        spellcheck="false"
        autocomplete="off"
        autocapitalize="off"
        aria-label={importText(spec.i18n.field)}
      />
    {:else}
      <Input
        fill
        mono
        placeholder={spec.placeholder}
        bind:value={credential}
        maxlength={spec.maxLen}
        spellcheck="false"
        autocomplete="off"
        autocapitalize="off"
        aria-label={importText(spec.i18n.field)}
      />
    {/if}
    {#if spec.i18n.hint}
      <div class="hint" class:welcome><Text size="sm" tone="muted">{@html importText(spec.i18n.hint)}</Text></div>
    {/if}
  </div>
{:else if spec.kind === 'oauth'}
  <div class="cred">
    {#if sourceConnected}
      <Tag tone="live" mark="solid" role="status">{importText(spec.i18n.connected)}</Tag>
    {:else}
      <ButtonLink href={welcome ? `${spec.connectPath}?return=welcome` : spec.connectPath} variant="primary">
        {importText(spec.i18n.cta)}
      </ButtonLink>
    {/if}
    <div class="hint" class:welcome><Text size="sm" tone="muted">{importText(spec.i18n.scopeHint)}</Text></div>
  </div>
{/if}

<style>
  .hint { margin: 0 0 12px; }
  .instr-link { margin: 0 0 14px; }
  .instr-link.welcome { margin-bottom: 16px; }
  .cred {
    display: flex;
    flex-direction: column;
    align-items: flex-start;
    gap: 8px;
    margin-bottom: 6px;
  }

  .steps {
    margin: 6px 0 16px;
    padding-left: 22px;
    display: flex;
    flex-direction: column;
    gap: 9px;
    overflow-wrap: anywhere;
  }

  @media (max-width: 760px), (max-height: 760px) {
    .hint.welcome { margin-bottom: 8px; }
  }
</style>
