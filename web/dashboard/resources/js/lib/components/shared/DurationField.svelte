<script lang="ts">
	// Copyright (c) 2026 Adam Ousmer. All rights reserved.
	// Proprietary. No license granted. See LICENSE.md.
  import { untrack, type Snippet } from 'svelte';
  import Input from '@bagel/ui/svelte/Input.svelte';
  import Select from '@bagel/ui/svelte/Select.svelte';
  import Text from '@bagel/ui/svelte/Text.svelte';
  import { getI18n } from '@bagel/kit';

  type Unit = 'seconds' | 'minutes' | 'hours' | 'days';
  const DAY = 86_400;
  const UNIT_SECONDS: Record<Unit, number> = { seconds: 1, minutes: 60, hours: 3600, days: DAY };
  const UNITS = Object.keys(UNIT_SECONDS) as Unit[];
  const HOURS_AT_MOST = UNITS.filter((u) => u !== 'days');

  let {
    value = $bindable(0),
    min = 0,
    max = 86_400,
    id,
    name,
    label,
    invalid = false,
    describedby,
    disabled = false,
    compact = false,
    hint,
    onblur
  }: {
    value?: number;
    min?: number;
    max?: number;
    id?: string;
    name?: string;
    label: string;
    invalid?: boolean;
    describedby?: string;
    disabled?: boolean;
    compact?: boolean;
    hint?: Snippet;
    onblur?: () => void;
  } = $props();

  const { t } = getI18n();
  const uid = $props.id();

  const unitsUpTo = (limit: number) => (limit > DAY ? UNITS : HOURS_AT_MOST).filter((u) => UNIT_SECONDS[u] <= Math.max(limit, 1));

  function fitUnit(seconds: number): Unit {
    return unitsUpTo(max).findLast((u) => seconds > 0 && seconds % UNIT_SECONDS[u] === 0) ?? 'seconds';
  }

  // svelte-ignore state_referenced_locally
  let unit = $state<Unit>(fitUnit(value));
  // svelte-ignore state_referenced_locally
  let amount = $state<number | null>(Number.isFinite(value) ? value / UNIT_SECONDS[unit] : null);

  const unitOptions = $derived(
    unitsUpTo(max).map((u) => ({
      value: u,
      label: t(`common.unit.${u}`)
    }))
  );

  const seconds = () => (amount === null || !Number.isFinite(amount) ? Number.NaN : Math.round(amount * UNIT_SECONDS[unit]));

  $effect(() => {
    const next = value;
    untrack(() => {
      if (Object.is(next, seconds())) return;
      unit = fitUnit(next);
      amount = Number.isFinite(next) ? next / UNIT_SECONDS[unit] : null;
    });
  });

  function commit() {
    value = seconds();
  }
  function onUnit() {
    commit();
  }
</script>

<div class="duration">
  <div class="duration-row" class:compact>
    <span class="num">
      <Input
        id={id ?? uid}
        {name}
        type="number"
        inputmode="numeric"
        min={min / UNIT_SECONDS[unit]}
        max={max / UNIT_SECONDS[unit]}
        step={1}
        {disabled}
        {invalid}
        fill={compact}
        aria-label={label}
        aria-invalid={invalid ? 'true' : undefined}
        aria-describedby={describedby}
        bind:value={amount}
        oninput={commit}
        {onblur}
      />
    </span>
    <span class="unit">
      <Select
        bind:value={unit}
        options={unitOptions}
        {disabled}
        fill={compact}
        label={t('common.unit.label')}
        onchange={onUnit}
      />
    </span>
  </div>
  {#if hint}<span class="help"><Text as="small" size="xs" tone="muted">{@render hint()}</Text></span>{/if}
</div>

<style>
  .duration-row { display: flex; align-items: center; gap: 8px; }
  .num { display: block; width: 100px; flex: none; }
  .unit { flex: 1; min-width: 130px; }
  .help { display: block; margin-top: 2px; opacity: 0.7; }
  .compact { display: grid; grid-template-columns: minmax(var(--bb-space-7), 2fr) minmax(0, 3fr); gap: var(--bb-space-2); }
  .compact .num, .compact .unit { width: auto; min-width: 0; }
</style>
