<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import type { SvelteHTMLElements } from 'svelte/elements';
  import type { Snippet } from 'svelte';
  import { getUiI18n } from './i18n';
  import '../styles/elements/tabs.css';
  import '../styles/elements/radio-group.css';
  import Icon from './Icon.svelte';
  import Glide from './Glide.svelte';
  import { mountGlide } from '../lib/glide';

  type RadioOption = { value: string; label: string; description?: string; meta?: string; disabled?: boolean };

  const i18n = getUiI18n();
  type Own = {
    name: string;
    options: readonly { value: string; label: string; description?: string; meta?: string; disabled?: boolean }[];
    value: string;
    multiple?: boolean;
    values?: string[];
    label?: string;
    variant?: 'tabs' | 'cards' | 'rows';
    min?: string;
    cols?: number;
    rail?: 'sm' | 'md';
    maxHeight?: string;
    terse?: boolean;
    tone?: 'go';
    tiles?: boolean;
    onValueChange?: (value: string) => void;
    onSelect?: (value: string) => void;
    leading?: Snippet<[RadioOption, boolean]>;
    detail?: Snippet<[RadioOption, boolean]>;
    class?: string;
  };

  let {
    name,
    options,
    value = $bindable(''),
    multiple = false,
    values = $bindable([]),
    label = i18n.t('choice.options'),
    variant = 'tabs',
    min,
    cols,
    rail,
    maxHeight,
    terse = false,
    tone,
    tiles = false,
    onValueChange,
    onSelect,
    leading,
    detail,
    class: className = '',
    ...rest
  }: Own & Omit<SvelteHTMLElements['div'], keyof Own> = $props();

  const tabsClass = $derived(['bb-tabs bb-tabs--wrap', className || null].filter(Boolean).join(' '));
  const choicesClass = $derived(
    [
      'bb-choices',
      `bb-choices--${variant}`,
      cols ? 'bb-choices--cols' : null,
      rail ? `bb-choices--rail-${rail}` : null,
      maxHeight ? 'bb-choices--scroll bb-scroll' : null,
      terse ? 'bb-choices--terse' : null,
      tone ? `bb-choices--${tone}` : null,
      tiles ? 'bb-choices--tiles' : null,
      className || null,
    ]
      .filter(Boolean)
      .join(' '),
  );
  const choicesStyle = $derived(
    [min && `--choices-min: ${min};`, cols && `--choices-cols: ${cols};`, maxHeight && `--choices-max-h: ${maxHeight};`]
      .filter(Boolean)
      .join(' ') || undefined,
  );

  let tabsEl = $state<HTMLElement | null>(null);
  $effect(() => {
    if (!tabsEl) return;
    return mountGlide(tabsEl, { observe: tabsEl, selector: ':scope > .bb-tab.is-active', watch: true });
  });

  function pick(next: string) {
    value = next;
    onValueChange?.(next);
    onSelect?.(next);
  }

  function repick(next: string) {
    if (next === value) onSelect?.(next);
  }

  const isOn = (option: string) => (multiple ? values.includes(option) : value === option);

  function toggle(option: string) {
    values = values.includes(option) ? values.filter((v) => v !== option) : [...values, option];
  }

  function change(option: string) {
    if (multiple) toggle(option);
    else pick(option);
  }
</script>

{#if variant === 'tabs'}
  <div bind:this={tabsEl} class={tabsClass} role="radiogroup" aria-label={label} {...rest}>
    <Glide />
    {#each options as opt (opt.value)}
      <label class="bb-tab {value === opt.value ? 'is-active' : ''}">
        <input
          class="bb-tab__input"
          type="radio"
          {name}
          value={opt.value}
          checked={value === opt.value}
          disabled={opt.disabled}
          onclick={() => repick(opt.value)}
          onchange={() => pick(opt.value)}
        />
        {opt.label}
      </label>
    {/each}
  </div>
{:else}
  <div class={choicesClass} role={multiple ? 'group' : 'radiogroup'} aria-label={label} style={choicesStyle} {...rest}>
    {#each options as opt (opt.value)}
      <label class="bb-choice"
        ><input
          class="bb-choice__input"
          type={multiple ? 'checkbox' : 'radio'}
          {name}
          value={opt.value}
          checked={isOn(opt.value)}
          disabled={opt.disabled}
          onclick={() => repick(opt.value)}
          onchange={() => change(opt.value)}
        />{#if variant === 'cards' && (leading || !tiles)}<span class="bb-choice__top"
            >{#if leading}<span class="bb-choice__lead">{@render leading(opt, isOn(opt.value))}</span>{/if}{#if !tiles}<span
              class="bb-choice__tick"
              aria-hidden="true"><Icon name="check" size={14} /></span
            >{/if}</span
          >{/if}<span class="bb-choice__label">{#if tiles}<bb-fit>{opt.label}</bb-fit>{:else}{opt.label}{/if}</span>{#if detail}<span class="bb-choice__swap"
            >{#if opt.description}<span class="bb-choice__desc">{opt.description}</span>{/if}<span class="bb-choice__desc bb-choice__detail"
              >{@render detail(opt, isOn(opt.value))}</span
            ></span
          >{:else if opt.description}<span class="bb-choice__desc">{opt.description}</span>{/if}{#if opt.meta}<span class="bb-choice__meta">{opt.meta}</span>{/if}</label
      >
    {/each}
  </div>
{/if}
