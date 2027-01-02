<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import type { SvelteHTMLElements } from 'svelte/elements';
  import '../styles/elements/shell.css';
  import { getUiI18n } from './i18n';
  import Icon from './Icon.svelte';
  import Popover from './Popover.svelte';
  import Brand from './Brand.svelte';
  import Bolota from './Bolota.svelte';
  import Button from './Button.svelte';
  import ButtonLink from './ButtonLink.svelte';
  import { mountClock } from '../lib/clock';
  import { topbarClasses } from '../lib/topbar-context';
  import type { Snippet } from 'svelte';
  import type { UiBrand, UiContextAction, UiCrumb, UiTopbarContext } from '../lib/nav-types';

  const i18n = getUiI18n();
  type Own = {
    brand: UiBrand;
    showBrand?: boolean;
    crumbs?: UiCrumb[];
    crumbLabel?: string;
    clock?: boolean;
    clockText?: string;
    railed?: boolean;
    context?: UiTopbarContext;
    actions?: Snippet;
    account?: Snippet;
    class?: string;
  };

  let {
    brand,
    showBrand = true,
    crumbs = [],
    crumbLabel = i18n.t('nav.breadcrumb'),
    clock = true,
    clockText = '',
    railed = false,
    context,
    actions,
    account,
    class: className = '',
    ...rest
  }: Own & Omit<SvelteHTMLElements['header'], keyof Own> = $props();

  const classes = $derived(topbarClasses({ showBrand, context, className }));

  const session = $derived(context?.sharedLabel || context?.actingLabel ? context : undefined);

  function syncSessionHeight(node: HTMLElement) {
    const stage = node.closest<HTMLElement>('.bb-shell__stage');
    if (!stage) return;
    const resize = new ResizeObserver(() => {
      const inset = parseFloat(getComputedStyle(node).top) || 0;
      stage.style.setProperty('--bb-topbar-height', (node.offsetHeight + inset) + 'px');
    });
    resize.observe(node);
    return () => {
      resize.disconnect();
      stage.style.removeProperty('--bb-topbar-height');
    };
  }

  let clockEl = $state<HTMLElement | null>(null);
  $effect(() => {
    if (!clockEl || !clock) return;
    return mountClock(clockEl);
  });
</script>

{#snippet actionLabel(item: UiContextAction)}<span class="bb-topbar-ctx__label">{#if session}<bb-fit><span data-fit="">{item.label}</span></bb-fit>{:else}{item.label}{/if}</span
  >{#if item.compactLabel && !session}<span class="bb-topbar-ctx__compact">{item.compactLabel}</span>{/if}{/snippet}

{#snippet identity(view: UiTopbarContext)}
  {@const title = (view.subjectPre ?? '') + (view.subject ?? '') + (view.subjectPost ?? '')}
  <div class="bb-topbar-ctx" role="status" aria-label={view.statusText}>
    <Popover label={title + ' · ' + view.statusText} {title}>
      {#snippet pill()}
        <span class="bb-topbar-ctx__avatar" aria-hidden="true">
          <Bolota name={view.subject ?? ''} size={34} cycle={false} />
        </span>
        <span class="bb-topbar-ctx__text">
          <strong><bb-fit><span data-fit="">{title}</span></bb-fit></strong>
          <span class="bb-topbar-ctx__roles">
            {#if view.sharedLabel}
              <span class="bb-topbar-ctx__shared"><Icon name="users" size={15} />{view.sharedLabel}</span>
            {/if}
            {#if view.actingLabel}
              <span class="bb-topbar-ctx__acting"><Icon name="moderation" size={15} /><span><bb-fit><span data-fit="">{view.actingLabel}</span></bb-fit></span></span>
            {/if}
          </span>
        </span>
        <span class="bb-topbar-ctx__caret"><Icon name="chevron" size={14} /></span>
      {/snippet}
      {#if view.signedInLabel}<div class="bb-topbar-ctx__actor">{view.signedInLabel}</div>{/if}
      <div class="bb-topbar-ctx__detail">{view.statusText}</div>
    </Popover>
  </div>
{/snippet}

<header class={classes} {...rest} {@attach session ? syncSessionHeight : undefined}
  >{#if session}
    {#key session.statusText}{@render identity(session)}{/key}
  {:else if showBrand}<Brand
    title={brand.title}
    sub={brand.sub}
    href={brand.href}
    logoSrc={brand.logoSrc}
    logoAlt={brand.logoAlt}
    size="sm"
    logoShape={brand.logoShape}
  />{/if}{#if crumbs.length}<nav
      class="bb-topbar__crumb"
      aria-label={crumbLabel}
      ><ol
        >{#each crumbs as crumb, i (crumb.label)}<li
            class={i === crumbs.length - 1 ? 'is-current' : undefined}
            >{#if crumb.href}<a href={crumb.href}>{#if crumbs.length === 1}<Icon name="arrowLeft" size={16} />{/if}{crumb.label}</a>{:else}<span
                aria-current="page">{crumb.label}</span
              >{/if}</li
          >{/each}</ol
      ></nav
    >{/if}<div class="bb-topbar__grow"></div>{#if context}{#if !session}<div class="bb-topbar-ctx" role="status" aria-label={context.statusText} title={context.scopesTitle}
      >{#if context.subject}<span class="bb-topbar-ctx__avatar" aria-hidden="true"
          ><Bolota name={context.subject} size={28} plate={false} /></span
        ><span class="bb-topbar-ctx__text"
          >{#if context.subjectPre}<span class="bb-topbar-ctx__affix">{context.subjectPre}</span
            >{/if}<strong>{context.subject}</strong
          >{#if context.subjectPost}<span class="bb-topbar-ctx__affix">{context.subjectPost}</span
            >{/if}</span
        >{/if}</div
    >{/if}{#if context.actions.length}<div
      class="bb-topbar-ctx__actions"
      >{#each context.actions as item (item.label)}{#if item.formAction}<form
            method="POST"
            action={item.formAction}
            class={item.subtle ? 'bb-topbar-ctx__subtle' : undefined}
            ><Button type="submit" variant="secondary" size="sm">{@render actionLabel(item)}</Button></form
          >{:else}<ButtonLink
            href={item.href ?? '/'}
            variant="secondary"
            size="sm"
            class={item.subtle ? 'bb-topbar-ctx__subtle' : undefined}>{@render actionLabel(item)}</ButtonLink
          >{/if}{/each}</div
    >{/if}{/if}{#if clock}<span
      bind:this={clockEl}
      class="bb-topbar__clock"
      aria-hidden="true">{clockText}</span
    >{/if}{#if account}<div
      class={['bb-topbar__account', railed && 'bb-topbar__account--railed']}>{@render account()}</div
    >{/if}{#if actions}{@render actions()}{/if}</header
>
