<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.

  import { onDestroy } from 'svelte';
  import { invalidateAll } from '$app/navigation';
  import { getI18n } from '@bagel/kit/i18n/context';
  import { copyText } from '@bagel/ui/lib/clipboard';
  import Badge from '@bagel/ui/svelte/Badge.svelte';
  import Cluster from '@bagel/ui/svelte/Cluster.svelte';
  import Heading from '@bagel/ui/svelte/Heading.svelte';
  import CopySurface from '@bagel/ui/svelte/CopySurface.svelte';
  import Well from '@bagel/ui/svelte/Well.svelte';
  import Button from '@bagel/ui/svelte/Button.svelte';
  import ConfirmDialog from '@bagel/ui/svelte/ConfirmDialog.svelte';
  import Icon from '@bagel/ui/svelte/Icon.svelte';
  import IconButton from '@bagel/ui/svelte/IconButton.svelte';
  import Input from '@bagel/ui/svelte/Input.svelte';
  import Modal from '@bagel/ui/svelte/Modal.svelte';
  import PickerPanel from '@bagel/ui/svelte/PickerPanel.svelte';
  import Stack from '@bagel/ui/svelte/Stack.svelte';
  import Text from '@bagel/ui/svelte/Text.svelte';
  import { toast } from '@bagel/ui/svelte/toast';
  import { postAction } from '#lib/client-actions.svelte';
  import { getOverlayLinks, getStudioActions } from './links';

  let { id, compact = false, disabled = false, sourceWidth = 1920, sourceHeight }: {
    id: number;
    compact?: boolean;
    disabled?: boolean;
    sourceWidth?: number;
    sourceHeight?: number;
  } = $props();

  const { t } = getI18n();
  const links = getOverlayLinks();
  const { rotationLocks } = getStudioActions();
  const lockRotation = $derived(rotationLocks.has(id));
  const url = $derived(links()?.get(id));
  let anchor = $state<HTMLElement>();
  let open = $state(false);
  let manual = $state(false);
  let confirm = $state(false);
  let busy = $state(false);
  let copied = $state(false);
  let timer: ReturnType<typeof setTimeout>;
  onDestroy(() => clearTimeout(timer));

  const rotationDisabled = $derived(disabled || busy || lockRotation);

  function requestLink() {
    open = false;
    confirm = true;
  }

  async function copy() {
    if (!url) return requestLink();
    if (!(await copyText(url, { legacyFallback: true }))) {
      open = false;
      manual = true;
      return;
    }
    copied = true;
    clearTimeout(timer);
    timer = setTimeout(() => copied = false, 1800);
  }

  async function replace() {
    if (rotationDisabled) return;
    const target = links();
    const body = new FormData();
    body.set('id', String(id));
    busy = true;
    try {
      const result = await postAction<{ id: number; url: string }>('rotate', body);
      if (!result?.url) return toast('danger', t('overlays.replaceFailed'));
      target?.set(result.id, result.url);
      copied = false;
      confirm = false;
      await invalidateAll();
      if (sourceHeight) open = true;
    } finally {
      busy = false;
    }
  }
</script>

{#snippet controls()}
  <div class="link">
    <Button block={!compact} variant={compact ? 'secondary' : 'primary'} size={compact ? 'sm' : 'md'} disabled={disabled || (!url && lockRotation)} {busy} done={copied} onclick={copy} aria-live="polite" aria-haspopup={url ? undefined : 'dialog'}>
      <Icon name={copied ? 'check' : url ? 'copy' : 'link'} size={16} />
      <span>{t(copied ? 'common.copied' : url ? 'overlays.copyObs' : 'overlays.getObs')}</span>
    </Button>
    {#if url && !sourceHeight}
      <IconButton size={compact ? 'sm' : 'md'} label={t('overlays.replace')} tooltip disabled={rotationDisabled} aria-haspopup="dialog" onclick={requestLink}>
        <Icon name="link" size={16} />
      </IconButton>
    {/if}
  </div>
{/snippet}

{#if sourceHeight}
  <span class="anchor" bind:this={anchor}>
    <Button size="sm" variant="secondary" aria-label={t('overlays.obsSource')} aria-expanded={open} aria-haspopup="dialog" onclick={() => open = !open}>
      <Icon name="link" size={14} />
      <span class="source-label">{t('overlays.obsSource')}</span>
      <span class="dimensions"><Badge>{sourceWidth} × {sourceHeight}</Badge></span>
    </Button>
  </span>
  <PickerPanel bind:open {anchor} label={t('overlays.obsBrowser')} placement="below" width={360} maxHeight={360}>
    <div class="source nr-block">
      <Stack gap={3}>
        <Heading level={6} as="h3">{t('overlays.obsBrowser')}</Heading>
        <Stack gap={2}>
          <Text size="sm" tone="muted">{t('overlays.obsSize')}</Text>
          <Cluster nowrap align="stretch" as="dl" style="margin: 0">
            {#each [[t('overlays.obsWidth'), sourceWidth], [t('overlays.obsHeight'), sourceHeight]] as [label, value] (label)}
              <Well style="flex: 1; padding: 10px 12px">
                <Text as="dt" size="sm" tone="muted">{label}</Text>
                <Text as="dd" mono style="margin: 0">{value} px</Text>
              </Well>
            {/each}
          </Cluster>
        </Stack>
        {#if url}
          <CopySurface variant="well" text={url} aria-label={t('overlays.copyObs')} hint={t('overlays.copyObs')}
            legacyFallback onCopy={ok => { if (!ok) { open = false; manual = true; } }}>
            {new URL(url).origin}/…
          </CopySurface>
        {:else}
          {@render controls()}
        {/if}
        <Cluster justify="between">
          <Text size="sm" tone="muted">{t(lockRotation ? 'overlays.obsLocked' : 'overlays.obsPrivate')}</Text>
          {#if url}
            <Button variant="ghost" size="sm" disabled={rotationDisabled} onclick={requestLink}>{t('overlays.replace')}</Button>
          {/if}
        </Cluster>
      </Stack>
    </div>
  </PickerPanel>
{:else}
  {@render controls()}
{/if}

{#if manual && url}
  <Modal bind:open={manual} title={t('overlays.copyObs')}>
    <Stack gap={4}>
      <Text size="sm">{t('overlays.copyFailed')}</Text>
      <div class="nr-block">
        <Input fill readonly value={url} aria-label={t('overlays.copyObs')} onclick={(event) => event.currentTarget.select()} />
      </div>
      <Button onclick={() => manual = false}>{t('common.done')}</Button>
    </Stack>
  </Modal>
{/if}

<ConfirmDialog bind:open={confirm} title={t('overlays.newLink')} body={t('overlays.replaceHint')}
  confirmLabel={t('overlays.replace')} cancelLabel={t('common.cancel')} tone="danger" {busy} onConfirm={replace} />

<style>
  .anchor { display: inline-flex; }
  @media (max-width: 620px) { .source-label { display: none; } }
  @media (max-width: 980px) { .dimensions { display: none; } }
  .source { padding: 6px; }
  .link { display: grid; grid-template-columns: minmax(0, 1fr) auto; align-items: center; gap: var(--bb-space-2); min-inline-size: 0; }
  .link > :only-child { grid-column: 1 / -1; }
</style>
