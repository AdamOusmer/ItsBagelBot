<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.

  import { onDestroy } from 'svelte';
  import { invalidateAll } from '$app/navigation';
  import { getI18n } from '@bagel/kit/i18n/context';
  import { copyText } from '@bagel/ui/lib/clipboard';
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
  import { getOverlayLinks } from './links';

  let { id, disabled = false, sourceHeight, lockRotation = false }: {
    id: number;
    disabled?: boolean;
    sourceHeight?: number;
    lockRotation?: boolean;
  } = $props();

  const { t } = getI18n();
  const links = getOverlayLinks();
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
    } finally {
      busy = false;
    }
  }
</script>

{#snippet controls()}
  <div class="link">
    <Button block disabled={disabled || (!url && lockRotation)} {busy} done={copied} onclick={copy} aria-live="polite" aria-haspopup={url ? undefined : 'dialog'}>
      <Icon name={copied ? 'check' : url ? 'copy' : 'link'} size={16} />
      <bb-fit>{t(copied ? 'common.copied' : url ? 'overlays.copyObs' : 'overlays.getObs')}</bb-fit>
    </Button>
    {#if url}
      <IconButton label={t('overlays.replace')} tooltip disabled={rotationDisabled} aria-haspopup="dialog" onclick={requestLink}>
        <Icon name="link" size={16} />
      </IconButton>
    {/if}
  </div>
{/snippet}

{#if sourceHeight}
  <span bind:this={anchor}>
    <Button size="sm" variant="secondary" aria-label={t('overlays.getObs')} aria-expanded={open} aria-haspopup="dialog" onclick={() => open = !open}>
      <Icon name="link" size={14} /> <span class="source-label">OBS</span><span class="dimensions">1920 × {sourceHeight}</span>
    </Button>
  </span>
  <PickerPanel bind:open={open} {anchor} label={t('overlays.getObs')} placement="below" width={340}>
    <div class="source">
      <Text size="xs" tone="muted">{t('overlays.obsHint', { height: String(sourceHeight) })}</Text>
      {@render controls()}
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
  @media (max-width: 375px) { .source-label { display: none; } }
  @media (max-width: 980px) { .dimensions { display: none; } }
  .source { display: grid; gap: var(--bb-space-3); padding: var(--bb-space-4); }
  .link { display: grid; grid-template-columns: minmax(0, 1fr) auto; align-items: center; gap: var(--bb-space-2); min-inline-size: 0; }
  .link > :only-child { grid-column: 1 / -1; }
</style>
