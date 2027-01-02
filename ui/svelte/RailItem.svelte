<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import type { HTMLAttributes } from 'svelte/elements';
  import '../styles/elements/shell.css';
  import VisuallyHidden from './VisuallyHidden.svelte';
  import type { UiNavBadge } from '../lib/nav-types';
  import Icon from './Icon.svelte';
  import type { IconName } from '../lib/icons';

  type Own = {
    href?: string;
    icon?: IconName;
    label: string;
    current?: boolean;
    locked?: boolean;
    lockedHint?: string;
    count?: string | number;
    badge?: UiNavBadge;
    class?: string;
  };

  let {
    href,
    icon,
    label,
    current = false,
    locked = false,
    lockedHint,
    count,
    badge,
    class: className = '',
    ...rest
  }: Own & Omit<HTMLAttributes<HTMLElement>, keyof Own> = $props();

  const classes = $derived(
    [
      'bb-rail-item',
      locked ? 'is-locked' : null,
      current ? 'is-active' : null,
      className || null,
    ]
      .filter(Boolean)
      .join(' '),
  );
</script>

{#if locked}
  <span class={classes} {...rest}
    >{#if icon}<Icon name={icon} />{/if}<span class="bb-rail-item__label">{label}</span><Icon
      name="lock"
      size={13}
    />{#if lockedHint}<span class="bb-rail-item__hint">{lockedHint}</span>{/if}</span
  >
{:else}
  <a
    class={classes}
    {href}
    aria-current={current ? 'page' : undefined}
    {...rest}
    >{#if icon}<Icon name={icon} />{/if}<span class="bb-rail-item__label">{label}</span>{#if badge}
      <VisuallyHidden>{badge.label}</VisuallyHidden>
      {#if badge.logo}
        <img class="bb-rail-item__badge" src={badge.logo.src} alt={badge.logo.alt} title={badge.logo.alt} width="16" height="16" />
      {/if}
    {:else if count !== undefined}<span
        class="bb-rail-item__count">{count}</span
      >{/if}</a
  >
{/if}
