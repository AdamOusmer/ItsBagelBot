<script module lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import type { StatusDotTone } from '../lib/tone';

  export type Stat = {
    label: string;
    value: string | undefined;
    unit?: string;
    note?: string;
    href?: string;
    tone?: Exclude<StatusDotTone, 'neutral'>;
    code?: boolean;
  };
</script>

<script lang="ts">
  import type { Snippet } from 'svelte';
  import type { SvelteHTMLElements } from 'svelte/elements';
  import '../styles/elements/stat-row.css';
  import '../styles/elements/fit.css';
  import Label from './Label.svelte';
  import Skeleton from './Skeleton.svelte';
  import Text from './Text.svelte';

  type Own = {
    stats: readonly Stat[];
    even?: boolean;
    bare?: boolean;
    columns?: number;
    class?: string;
    trailing?: Snippet;
  };

  let {
    stats,
    even = false,
    bare = false,
    columns,
    class: className = '',
    trailing,
    ...rest
  }: Own & Omit<SvelteHTMLElements['div'], keyof Own> = $props();

  const classes = $derived(
    ['bb-stat-row', even ? 'bb-stat-row--even' : null, bare ? 'bb-stat-row--bare' : null, className || null]
      .filter(Boolean)
      .join(' '),
  );
</script>

{#snippet copy(text: string)}
  {#if even}<bb-fit><span data-fit="">{text}</span></bb-fit>{:else}{text}{/if}
{/snippet}

<div class={classes} style:--stat-columns={columns ?? (even ? stats.length : undefined)} {...rest}>
  <dl class="bb-stat-row__list">
    {#each stats as stat (stat.label)}
      <div class={['bb-stat-row__cell', stat.tone && `bb-stat-row__cell--${stat.tone}`]}>
        <dt><Label as="span">{@render copy(stat.label)}</Label></dt>
        <dd class={['bb-stat-row__value', stat.code && 'bb-stat-row__value--code']} title={stat.code ? stat.value : undefined}>
          {#if stat.value === undefined}
            <Skeleton width="3ch" />
          {:else if stat.href}
            <a href={stat.href}>{stat.value}</a>
          {:else}{stat.value}{/if}{#if stat.unit}<Text as="span" size="sm" tone="muted">{stat.unit}</Text>{/if}
        </dd>
        {#if stat.note !== undefined}<dd class="bb-stat-row__note">{@render copy(stat.note)}</dd>{/if}
      </div>
    {/each}
  </dl>
  {#if trailing}{@render trailing()}{/if}
</div>
