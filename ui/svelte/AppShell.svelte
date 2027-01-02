<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import type { SvelteHTMLElements } from 'svelte/elements';
  import '../styles/elements/shell.css';
  import SkipLink from './SkipLink.svelte';
  import Topbar from './Topbar.svelte';
  import Dock from './Dock.svelte';
  import Rail from './Rail.svelte';
  import type { Snippet } from 'svelte';
  import type { UiAccount, UiBrand, UiCrumb, UiNavGroup, UiNavLink, UiTopbarContext } from '../lib/nav-types';

  type Own = {
    brand: UiBrand;
    crumbs?: UiCrumb[];
    groups?: UiNavGroup[];
    dockItems?: UiNavLink[];
    dockQuick?: number;
    rail?: boolean;
    splitRail?: boolean;
    offset?: boolean;
    stacked?: boolean;
    skipLabel?: string;
    crumbLabel?: string;
    dockLabel?: string;
    railLabel?: string;
    clock?: boolean;
    topbarContext?: UiTopbarContext;
    banner?: Snippet;
    topActions?: Snippet;
    account?: Snippet;
    railAccount?: UiAccount;
    railAccountOpen?: boolean;
    immersive?: boolean;
    children: Snippet;
    class?: string;
  };

  let {
    brand,
    crumbs = [],
    groups = [],
    dockItems = [],
    dockQuick,
    rail = false,
    splitRail = false,
    offset = false,
    stacked = false,
    skipLabel,
    crumbLabel,
    dockLabel,
    railLabel,
    clock = true,
    topbarContext,
    banner,
    topActions,
    account,
    railAccount,
    railAccountOpen = $bindable(false),
    immersive,
    children,
    class: className = '',
    ...rest
  }: Own & Omit<SvelteHTMLElements['div'], keyof Own> = $props();

  const classes = $derived(
    [
      'bb-shell',
      offset ? 'bb-shell--offset' : null,
      stacked ? 'bb-shell--stacked' : null,
      rail ? 'bb-shell--railed' : null,
      rail && splitRail ? 'bb-shell--split-rail' : null,
      immersive ? 'bb-shell--immersive' : null,
      className || null,
    ]
      .filter(Boolean)
      .join(' '),
  );

  const items = $derived(
    dockItems.length ? dockItems : groups.flatMap((group) => group.items),
  );

  let collapsed = $derived(immersive ?? false);
  let mainEl = $state<HTMLElement | null>(null);
  function skipToMain(event: MouseEvent) {
    event.preventDefault();
    mainEl?.focus();
    mainEl?.scrollIntoView();
  }
</script>

<SkipLink href="#main-content" label={skipLabel} class="bb-shell__skip" onclick={skipToMain} />

{#if banner}{@render banner()}{/if}

<div class={classes} {...rest}>
  {#if rail}
    <Rail {brand} {groups} account={railAccount} bind:accountOpen={railAccountOpen} label={railLabel} collapsible={splitRail || immersive} bind:collapsed />
  {/if}
  <div class="bb-shell__stage">
    <Topbar
      {brand}
      showBrand={!immersive}
      {crumbs}
      {crumbLabel}
      {clock}
      railed={rail}
      context={topbarContext}
      actions={topActions}
      {account}
    />
    <main class="bb-shell__main" id="main-content" tabindex="-1" bind:this={mainEl}>
      <div class="bb-shell__canvas">{@render children()}</div>
    </main>
  </div>
  <div class="bb-shell__dock-slot">
    <Dock {items} {groups} glide={splitRail} quick={dockQuick} label={dockLabel} />
  </div>
</div>
