<script lang="ts">
	// Copyright (c) 2026 Adam Ousmer. All rights reserved.
	// Proprietary. No license granted. See LICENSE.md.
  import { enhance, type SubmitFunction } from '$app/forms';
  import { toast } from '@bagel/ui/svelte/toast';
  import AlertBanner from '@bagel/ui/svelte/AlertBanner.svelte';
  import Button from '@bagel/ui/svelte/Button.svelte';
  import SwapStack from '@bagel/ui/svelte/SwapStack.svelte';
  import SwitchRow from '@bagel/ui/svelte/SwitchRow.svelte';
  import { getI18n } from '../lib/i18n/context';

  const { t } = getI18n();

  let {
    action = '',
    onToggle,
    busy = false,
    enabled = $bindable(),
    label,
    hint,
    name = 'is_enabled',
    ariaLabel,
    failMessage = t('serverErrors.updateRetry'),
    wrapSubmit = (save) => save
  }: {
    action?: string;
    onToggle?: (enabled: boolean) => void;
    busy?: boolean;
    enabled: boolean;
    label: string;
    hint?: string;
    name?: string;
    ariaLabel?: string;
    failMessage?: string;
    wrapSubmit?: (save: SubmitFunction) => SubmitFunction;
  } = $props();

  const uid = $props.id();
  const hintId = `master-hint-${uid}`;

  const submit: SubmitFunction = ({ cancel }) => {
    const was = enabled;
    if (onToggle) {
      cancel();
      onToggle(!was);
      return;
    }
    enabled = !was;
    return async ({ result }) => {
      if (result.type !== 'success') {
        enabled = was;
        toast('danger', failMessage);
      }
    };
  };
</script>

<form method="POST" {action} use:enhance={wrapSubmit(submit)}>
  <input type="hidden" {name} value={enabled ? '' : 'on'} />
  <SwapStack alternate={enabled}>
    {#snippet primary()}
      <AlertBanner tone="warning" role="status" flush strong>
        {t('modules.offBanner')}
        {#snippet actions()}<Button type="submit" {busy}>{t('modules.turnOn')}</Button>{/snippet}
      </AlertBanner>
    {/snippet}
    {#snippet secondary()}
      <SwitchRow control="end" type="submit" {busy} checked={enabled} {label} {hint} {hintId} switchLabel={ariaLabel ?? label} />
    {/snippet}
  </SwapStack>
</form>
