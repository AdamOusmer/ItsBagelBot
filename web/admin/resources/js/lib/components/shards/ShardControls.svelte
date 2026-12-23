<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import { enhance, type SubmitFunction } from '$app/forms';
  import Button from '@bagel/ui/svelte/Button.svelte';
  import CardHead from '@bagel/ui/svelte/CardHead.svelte';
  import ConfirmDialog from '@bagel/ui/svelte/ConfirmDialog.svelte';
  import Heading from '@bagel/ui/svelte/Heading.svelte';
  import Icon from '@bagel/ui/svelte/Icon.svelte';
  import IconButton from '@bagel/ui/svelte/IconButton.svelte';
  import Input from '@bagel/ui/svelte/Input.svelte';
  import Stack from '@bagel/ui/svelte/Stack.svelte';
  import Switch from '@bagel/ui/svelte/Switch.svelte';
  import Text from '@bagel/ui/svelte/Text.svelte';
  import { toast } from '@bagel/ui/svelte/toast';
  import { actionPayload, adminToastFailure, type ShardSnapshot } from '@bagel/kit';
  import { getI18n } from '@bagel/kit/i18n/context';

  let { snapshot, minShards, maxShards, changing, stale, beginChange, finishChange }: {
    snapshot: ShardSnapshot | null;
    minShards: number;
    maxShards: number;
    changing: boolean;
    stale: boolean;
    beginChange: () => void;
    finishChange: (snapshot?: ShardSnapshot) => void;
  } = $props();

  const { t } = getI18n();
  const failed = adminToastFailure(toast);
  const hintId = $props.id();

  let scaleForm = $state<HTMLFormElement | null>(null);
  let draft = $state<number | '' | undefined>();
  let confirmOpen = $state(false);
  let confirmed = false;
  const autoscale = $derived(snapshot?.autoscale ?? false);
  const base = $derived(snapshot?.desired_count ?? snapshot?.shard_count ?? 1);
  const count = $derived(draft ?? base);
  const numericCount = $derived(count === '' ? Number.NaN : count);
  const inRange = $derived(Number.isInteger(numericCount) && numericCount >= minShards && numericCount <= maxShards);
  const controlsDisabled = $derived(!snapshot || stale || changing);
  const manualDisabled = $derived(controlsDisabled || autoscale);
  const canApply = $derived(!manualDisabled && inRange && count !== base);

  function setDraft(value: string | number | null) {
    draft = typeof value === 'number' ? value : '';
  }

  function step(by: number) {
    const from = count === '' ? base : count;
    draft = Math.min(maxShards, Math.max(minShards, from + by));
  }

  type ShardAction = {
    action?: { ok: boolean; notice: string };
    snapshot?: ShardSnapshot;
    error?: string;
  };

  function submitChange(errorKey: 'admin.shards.scaleFailed' | 'admin.shards.autoscaleFailed'): ReturnType<SubmitFunction> {
    beginChange();
    return async ({ result }) => {
      const response = actionPayload<ShardAction>(result);
      if (result.type !== 'success' || !response?.action?.ok) {
        finishChange();
        failed(response, t(errorKey));
        return;
      }
      finishChange(response.snapshot);
      draft = undefined;
      toast('success', response.action.notice);
    };
  }

  const submitScale: SubmitFunction = ({ cancel, formData }) => {
    if (!canApply) return cancel();
    if (!confirmed && numericCount < base) {
      confirmOpen = true;
      return cancel();
    }
    confirmOpen = false;
    formData.set('count', String(numericCount));
    return submitChange('admin.shards.scaleFailed');
  };

  const submitAutoscale: SubmitFunction = ({ cancel }) => {
    if (controlsDisabled) return cancel();
    return submitChange('admin.shards.autoscaleFailed');
  };

  function confirmScale() {
    confirmOpen = false;
    confirmed = true;
    scaleForm?.requestSubmit();
    confirmed = false;
  }
</script>

<div class="scaling">
  <CardHead variant="list" headingLevel={2} title={t('admin.shards.scalingTitle')} />

  <section class="setting">
    <Stack gap={1} style="min-inline-size: 0">
      <Heading level={5} as="h3"><bb-fit><span data-fit>{t('admin.shards.autoscaleLabel')}</span></bb-fit></Heading>
      <Text size="sm" tone="muted" style="block-size: 100%">
        <bb-fit mode="block"><span data-fit>{t('admin.shards.autoscaleHint')}</span></bb-fit>
      </Text>
    </Stack>
    <form method="POST" action="?/autoscale" use:enhance={submitAutoscale} class="control autoscale-form">
      <input type="hidden" name="enabled" value={String(!autoscale)} />
      <Switch type="submit" checked={autoscale} label={t('admin.shards.autoscaleLabel')}
        describedby={hintId} disabled={!snapshot || stale} busy={changing} />
    </form>
  </section>

  <section class="setting">
    <Stack gap={1} style="min-inline-size: 0">
      <Heading level={5} as="h3"><bb-fit><span data-fit>{t('admin.shards.countLabel')}</span></bb-fit></Heading>
      <Text size="sm" tone="muted" id={hintId} style="block-size: 100%">
        <bb-fit mode="block"><span data-fit>{t(autoscale ? 'admin.shards.autoscaleOnHint' : 'admin.shards.autoscaleOffHint')}</span></bb-fit>
      </Text>
    </Stack>
    <form method="POST" action="?/scale" use:enhance={submitScale} bind:this={scaleForm}
      class="control scale-form" class:dim={autoscale} aria-label={t('admin.shards.countLabel')}>
      <div class="stepper">
        <IconButton label={t('admin.shards.decrease')} disabled={manualDisabled || numericCount <= minShards}
          onclick={() => step(-1)}><Icon name="minus" /></IconButton>
        <Input mono type="number" name="count" min={minShards} max={maxShards} step={1} required
          bind:value={() => snapshot ? count : '', setDraft} disabled={manualDisabled}
          aria-label={t('admin.shards.countLabel')} />
        <IconButton label={t('admin.shards.increase')} disabled={manualDisabled || numericCount >= maxShards}
          onclick={() => step(1)}><Icon name="plus" /></IconButton>
      </div>
      <Button variant="secondary" type="submit" disabled={!canApply}>
        <span class="apply-label"><bb-fit><span data-fit>{t('admin.shards.apply')}</span></bb-fit></span>
      </Button>
    </form>
  </section>
</div>

<ConfirmDialog open={confirmOpen} title={t('admin.shards.confirmScaleDownTitle')}
  body={t('admin.shards.confirmScaleDownBody', { from: String(base), to: String(count) })}
  confirmLabel={t('admin.shards.apply')} cancelLabel={t('common.cancel')}
  busy={changing} onCancel={() => (confirmOpen = false)} onConfirm={confirmScale} tone="danger" />

<style>
  .scaling {
    min-inline-size: 0;
  }

  .setting {
    display: grid;
    grid-template-columns: minmax(0, 1fr) auto;
    align-items: center;
    gap: var(--bb-space-5);
    padding-block: var(--bb-space-4);
    border-block-end: 1px solid rgba(var(--bb-white-rgb), .1);
  }

  .control {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--bb-space-2);
  }

  .scale-form {
    transition: opacity var(--bb-dur-fast) ease;
  }

  .scale-form.dim {
    opacity: 0.55;
  }

  .stepper {
    display: flex;
    align-items: center;
    gap: var(--bb-space-2);
    --input-w: 3.7rem;
  }

  .apply-label {
    display: block;
    inline-size: 4.25rem;
  }

  @media (max-width: 760px) {
    .setting {
      grid-template-columns: minmax(0, 1fr);
      gap: var(--bb-space-3);
    }
  }

  @media (prefers-reduced-motion: reduce) {
    .scale-form {
      transition: none;
    }
  }
</style>
