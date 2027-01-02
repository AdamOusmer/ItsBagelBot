<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import type { SvelteHTMLElements } from 'svelte/elements';
  import { getUiI18n } from './i18n';
  import '../styles/elements/shell.css';
  import Brand from './Brand.svelte';
  import RailItem from './RailItem.svelte';
  import Glide from './Glide.svelte';
  import Icon from './Icon.svelte';
  import IconButton from './IconButton.svelte';
  import ProfileMenu from './ProfileMenu.svelte';
  import Bolota from './Bolota.svelte';
  import { mountGlide } from '../lib/glide';
  import type { Snippet } from 'svelte';
  import type { UiAccount, UiBrand, UiNavGroup, UiNavLink } from '../lib/nav-types';

  const i18n = getUiI18n();
  type Own = {
    brand: UiBrand;
    groups: UiNavGroup[];
    account?: UiAccount;
    accountOpen?: boolean;
    onnavigate?: (href: string) => void;
    footer?: Snippet;
    label?: string;
    collapsible?: boolean;
    collapsed?: boolean;
    alwaysVisible?: boolean;
    topInset?: number;
    collapsedWidth?: number;
    class?: string;
  };

  let {
    brand,
    groups,
    account,
    accountOpen = $bindable(false),
    onnavigate,
    footer,
    label = i18n.t('nav.main'),
    collapsible = false,
    collapsed = $bindable(false),
    alwaysVisible = false,
    topInset,
    collapsedWidth,
    class: className = '',
    ...rest
  }: Own & Omit<SvelteHTMLElements['aside'], keyof Own> = $props();

  const folded = $derived(collapsible && collapsed);
  const classes = $derived(
    [
      'bb-rail',
      collapsible ? 'bb-rail--collapsible' : null,
      folded ? 'bb-rail--collapsed' : null,
      alwaysVisible ? 'bb-rail--always-visible' : null,
      className || null,
    ]
      .filter(Boolean)
      .join(' '),
  );
  const toggleLabel = $derived(i18n.t(folded ? 'nav.railExpand' : 'nav.railCollapse'));
  const insetStyle = $derived(
    [
      topInset !== undefined ? `--rail-top-inset:${topInset}px` : null,
      collapsedWidth !== undefined ? `--rail-collapsed-width:${collapsedWidth}px` : null,
    ]
      .filter(Boolean)
      .join(';') || undefined,
  );

  function handleNav(event: MouseEvent) {
    const link = (event.target as Element).closest<HTMLAnchorElement>('a[href]');
    if (!link) return;
    accountOpen = false;
    const href = link.getAttribute('href');
    if (!href) return;
    if (link.matches('.bb-rail-item[aria-current]')) expanded = href;
    if (!onnavigate) return;
    event.preventDefault();
    onnavigate(href);
  }

  let expanded = $derived(groups.flatMap(group => group.items).find(item => item.current)?.href);
  const isOpen = (item: UiNavLink) => expanded !== undefined && expanded === item.href;
  const toggle = (item: UiNavLink) => {
    expanded = isOpen(item) ? undefined : item.href;
  };

  let railEl = $state<HTMLElement | null>(null);
  let navEl = $state<HTMLElement | null>(null);

  $effect(() => {
    if (!railEl) return;
    const selector = '.bb-rail__nav .is-pending, .bb-rail__nav:not(:has(.is-pending)) [aria-current]';
    const glide = mountGlide(railEl, { selector, watch: true });
    const resize = new ResizeObserver(glide.measure);
    if (navEl) resize.observe(navEl);
    navEl?.querySelectorAll('.bb-rail__group').forEach(group => resize.observe(group));
    return () => {
      resize.disconnect();
      glide();
    };
  });
</script>

<aside
  bind:this={railEl}
  class={classes}
  aria-label={label}
  style={insetStyle}
  {...rest}
  ><Brand
    title={brand.title}
    sub={brand.sub}
    href={brand.href}
    logoSrc={brand.logoSrc}
    logoAlt={brand.logoAlt}
    logoShape={brand.logoShape}
  /><Glide /><!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_static_element_interactions -->
  <div bind:this={navEl} class="bb-rail__nav" onclick={handleNav}
    >{#each groups as group, groupAt (group.label ?? '')}{#if collapsible && groupAt === 0}
        <div class="bb-rail__heading">
          <div class="bb-rail__label">{group.label ?? ''}</div>
          <IconButton size="sm" class="bb-rail__toggle" label={toggleLabel} title={toggleLabel}
            aria-expanded={!folded} onclick={() => (collapsed = !collapsed)}>
            <Icon name="sidebar" size={16} />
          </IconButton>
        </div>
      {:else if group.label}<div class="bb-rail__label">{group.label}</div>{/if}<div class="bb-rail__group"
        >{#each group.items as item, itemAt (item.href)}{#if item.children && item.children.length}
          {@const open = !folded && isOpen(item)}
          {@const selected = open && item.current ? item.children.find(child => child.current) : undefined}
          <div
            class="bb-rail__branch"
            ><div
              class="bb-rail__row"
              ><RailItem
                href={item.href}
                icon={item.icon}
                label={item.label}
                class={item.pending && !open ? 'is-pending' : undefined}
                current={item.current && !selected}
                locked={item.locked}
                lockedHint={item.lockedHint}
                count={item.count} badge={item.badge}
                title={folded ? item.label : undefined}
              /><button
                class="bb-rail__chev"
                type="button"
                disabled={folded}
                aria-expanded={open}
                aria-label={item.label}
                aria-controls="bb-rail-subs-{groupAt}-{itemAt}"
                onclick={() => toggle(item)}
                ><svg viewBox="0 0 24 24" width="14" height="14"
                  ><polyline points="9 6 15 12 9 18"></polyline></svg
                ></button
              ></div
            ><div
              class={['bb-rail__subs', open ? 'is-open' : null].filter(Boolean).join(' ')}
              id="bb-rail-subs-{groupAt}-{itemAt}"
              inert={!open}
              ><div class="bb-rail__subs-clip"
                ><div class="bb-rail__subs-inner"
                  >{#each item.children as child (child.href)}<a
                      class="bb-rail__sub"
                      class:is-pending={open && child.pending}
                      href={child.href}
                      aria-current={selected === child ? 'page' : undefined}
                      ><span class="bb-rail__sub-label">{child.label}</span>{#if child.count !== undefined}<span
                          class="bb-rail__sub-count">{child.count}</span
                        >{/if}</a
                    >{/each}</div
                ></div
              ></div
            ></div
          >{:else}<RailItem
              href={item.href}
              icon={item.icon}
              label={item.label}
              class={item.pending ? 'is-pending' : undefined}
              current={item.current}
              locked={item.locked}
              lockedHint={item.lockedHint}
              count={item.count} badge={item.badge}
              title={folded ? item.label : undefined}
            />{/if}{/each}</div
      >{/each}</div
  ><div class="bb-rail__spacer"></div>{#if account}<ProfileMenu
      variant="rail"
      bind:open={accountOpen}
      name={account.name}
      caption={account.caption}
      links={account.links ?? []}
      linksLabel={account.linksLabel}
      exit={account.exit}
      help={account.help ?? []}
      helpLabel={account.helpLabel}
      helpTitle={account.helpTitle}
      feedback={account.feedback}
      logoutLabel={account.logoutLabel}
      logoutAction={account.logoutAction}
      onLogout={account.onLogout}
      menuLabel={account.menuLabel}
      compactHelp={folded}
      >{#snippet avatar(a)}<Bolota name={a.name} size={a.size} active={a.active} gate={a.item} plate={false} />{/snippet}</ProfileMenu
    >{:else if footer}{@render footer()}{/if}</aside
>
