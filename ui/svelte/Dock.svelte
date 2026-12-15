<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import type { SvelteHTMLElements } from 'svelte/elements';
  import { getUiI18n } from './i18n';
  import '../styles/elements/shell.css';
  import Glide from './Glide.svelte';
  import { mountGlide } from '../lib/glide';
  import Tag from './Tag.svelte';
  import Icon from './Icon.svelte';
  import {
    dockGroups,
    groupActive,
    groupCount,
    groupIcon,
    hoistHome,
    isGrouped,
    overflowStart,
  } from '../lib/dock-groups';
  import { menuKeys, menuTriggerKey } from '../lib/menu-keys';
  import type { IconName } from '../lib/icons';
  import type { UiNavGroup, UiNavLink } from '../lib/nav-types';

  const i18n = getUiI18n();
  type Own = {
    items?: UiNavLink[];
    groups?: UiNavGroup[];
    label?: string;
    homeHref?: string;
    fallbackIcon?: IconName;
    quick?: number;
    glide?: boolean;
    class?: string;
  };

  let {
    items = [],
    groups = [],
    label = i18n.t('nav.main'),
    homeHref = '/',
    fallbackIcon,
    quick,
    glide = false,
    class: className = '',
    ...rest
  }: Own & Omit<SvelteHTMLElements['nav'], keyof Own> = $props();

  const classes = $derived(['bb-dock', className || null].filter(Boolean).join(' '));

  const grouped = $derived(isGrouped(groups));
  const home = $derived(grouped ? hoistHome(groups, homeHref) : null);
  const folded = $derived(grouped ? dockGroups(groups, homeHref) : []);
  const flat = $derived(grouped ? [] : items.length ? items : groups.flatMap(group => group.items));
  const cut = $derived(overflowStart(flat.length, quick));
  const overflow = $derived<UiNavGroup | null>(
    cut < flat.length ? { label: i18n.t('nav.menu'), items: flat.slice(cut) } : null,
  );

  let openGroup = $state<string | null>(null);
  const toggleGroup = (label: string) => (openGroup = openGroup === label ? null : label);
  const closeOnNav = () => (openGroup = null);
  const uid = $props.id();
  const menuId = `${uid}-menu`;
  let navEl = $state<HTMLElement | null>(null);

  let inner = $state<HTMLElement>();
  $effect(() => {
    if (!inner || !glide) return;
    return mountGlide(inner, {
      observe: inner,
      selector: ':scope > .bb-dock-item[aria-current]:not(.bb-dock-item--fold), :scope > .bb-dock__group:has(> .is-active)',
      watch: true,
    });
  });

  function closeToTrigger() {
    const trigger = navEl?.querySelector<HTMLElement>('.bb-dock__group > button[aria-expanded="true"]');
    openGroup = null;
    trigger?.focus();
  }
</script>

<svelte:window
  onkeydown={(e) => {
    if (e.key === 'Escape' && openGroup) closeToTrigger();
  }}
/>

{#if openGroup}
  <!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_static_element_interactions -->
  <div class="bb-dock__scrim" role="presentation" onclick={closeOnNav}></div>
{/if}

{#snippet caption(text: string)}<span class="bb-dock-item__label"
    ><bb-fit mode="block" group="dock">{text}</bb-fit></span
  >{/snippet}

{#snippet link(item: UiNavLink, fold: boolean)}<a
    class={['bb-dock-item', fold && 'bb-dock-item--fold']}
    href={item.href}
    aria-current={item.current ? 'page' : undefined}
    onclick={closeOnNav}
    >{#if item.icon}<Icon name={item.icon} size={18} />{/if}{@render caption(item.label)}{#if item.count}<span
        class="bb-dock-item__count"
        aria-hidden="true">{item.count}</span
      >{/if}</a
  >{/snippet}

{#snippet groupSlot(group: UiNavGroup, icon: IconName | undefined, more: boolean)}<div
    class={more ? 'bb-dock__group bb-dock__more' : 'bb-dock__group'}
    ><button
      type="button"
      class={['bb-dock-item', groupActive(group) && 'is-active']}
      aria-expanded={openGroup === group.label}
      aria-haspopup="menu"
      aria-controls={openGroup === group.label ? menuId : undefined}
      onclick={() => toggleGroup(group.label ?? '')}
      onkeydown={(e) => menuTriggerKey(e, () => (openGroup = group.label ?? ''))}
      >{#if icon}<Icon name={icon} size={18} />{/if}{@render caption(group.label ?? '')}{#if groupCount(group)}<span
          class="bb-dock-item__count"
          aria-hidden="true">{groupCount(group)}</span
        >{/if}</button
    >{#if openGroup === group.label}<div class="bb-dock__popover" id={menuId} role="menu" use:menuKeys={closeToTrigger}
        >{#each group.items as item (item.href)}<a
            class="bb-dock__pop-item"
            href={item.href}
            role="menuitem"
            aria-current={item.current ? 'page' : undefined}
            onclick={closeOnNav}
            >{#if item.icon}<Icon name={item.icon} />{/if}<span>{item.label}</span
            >{#if item.badge}<Tag bare class="bb-tag--beta" logo={item.badge.logo}>{item.badge.label}</Tag>{:else if item.count}<span class="bb-dock__pop-count">{item.count}</span>{/if}</a
          >{/each}</div
      >{/if}</div
  >{/snippet}

<nav bind:this={navEl} class={classes} aria-label={label} {...rest}
  ><div class="bb-dock__inner" bind:this={inner}
    >{#if glide}<Glide />{/if}{#if home}{@render link(home, false)}{/if}{#each folded as group (group.label)}{#if group.items.length === 1}{@render link(
          group.items[0],
          false,
        )}{:else}{@render groupSlot(group, groupIcon(group, fallbackIcon), false)}{/if}{/each}{#each flat as item, index (item.href)}{@render link(
        item,
        index >= cut,
      )}{/each}{#if overflow}{@render groupSlot(overflow, 'list', true)}{/if}</div
  ></nav
>
