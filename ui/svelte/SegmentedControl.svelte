<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import type { SvelteHTMLElements } from 'svelte/elements';
  import { getUiI18n } from './i18n';
  import '../styles/elements/tabs.css';
  import { rovingTarget } from '../lib/roving-focus';
  import { mountGlide } from '../lib/glide';
  import Glide from './Glide.svelte';

  const i18n = getUiI18n();
  type Own = {
    options: readonly (string | { value: string; label: string; count?: number | string; attrs?: Record<string, string> })[];
    value: string;
    label?: string;
    even?: boolean;
    wrap?: boolean;
    onValueChange?: (value: string) => void;
    plain?: boolean;
    class?: string;
  };

  let {
    options,
    value = $bindable(''),
    label = i18n.t('choice.filter'),
    even = false, wrap = false, plain = false,
    onValueChange,
    onkeydown: callerKeydown,
    class: className = '',
    ...rest
  }: Own & Omit<SvelteHTMLElements['div'], keyof Own> = $props();

  const RADIOS = { selector: 'button[role="radio"]', orientation: 'both', wrap: true } as const;

  const items = $derived(options.map((opt) => (typeof opt === 'string' ? { value: opt, label: opt } : opt)));
  const tabStop = $derived(items.some((opt) => opt.value === value) ? value : items[0]?.value);
  const classes = $derived(['bb-tabs', (!even || wrap) && 'bb-tabs--wrap', even && 'bb-tabs--even', plain && 'bb-tabs--plain', className].filter(Boolean).join(' '));

  let tabsEl = $state<HTMLElement | null>(null);
  $effect(() => {
    if (!tabsEl) return;
    return mountGlide(tabsEl, { observe: tabsEl, selector: ':scope > .bb-tab.is-active', watch: true });
  });

  function pick(next: string) {
    value = next;
    onValueChange?.(next);
  }

  function onkeydown(event: KeyboardEvent & { currentTarget: HTMLDivElement }) {
    const next = rovingTarget(event.currentTarget, event, RADIOS);
    if (next) {
      event.preventDefault();
      next.focus();
      next.click();
    }
    callerKeydown?.(event);
  }
</script>

<div bind:this={tabsEl} class={classes} role="radiogroup" aria-label={label} {...rest} {onkeydown}>
  <Glide />
  {#each items as opt (opt.value)}
    <button
      type="button"
      class="bb-tab {value === opt.value ? 'is-active' : ''}"
      role="radio"
      aria-checked={value === opt.value}
      tabindex={tabStop === opt.value ? 0 : -1}
      value={opt.value}
      onclick={() => pick(opt.value)}
      {...opt.attrs}
    >
      <bb-fit>{opt.label}</bb-fit>{#if opt.count !== undefined}<span class="bb-tab__count">{opt.count}</span>{/if}
    </button>
  {/each}
</div>
