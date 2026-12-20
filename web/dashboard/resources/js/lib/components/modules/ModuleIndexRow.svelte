<script lang="ts">
	// Copyright (c) 2026 Adam Ousmer. All rights reserved.
	// Proprietary. No license granted. See LICENSE.md.
  import { enhance, type SubmitFunction } from '$app/forms';
  import Icon from '@bagel/ui/svelte/Icon.svelte';
  import ModuleIcon from './ModuleIcon.svelte';
  import ManagementRow from '@bagel/ui/svelte/ManagementRow.svelte';
  import Text from '@bagel/ui/svelte/Text.svelte';
  import SaveStatus from '@bagel/ui/svelte/SaveStatus.svelte';
  import Switch from '@bagel/ui/svelte/Switch.svelte';
  import BetaLabel from '#lib/components/shared/BetaLabel.svelte';
  import TextLink from '@bagel/ui/svelte/TextLink.svelte';
  import Tag from '@bagel/ui/svelte/Tag.svelte';
  import { getI18n, moduleHref, tModuleLabel, tModuleTagline, type ModuleState } from '@bagel/kit';
  import type { SaveState } from '@bagel/ui/svelte/SaveStatus.svelte';

  const { t } = getI18n();

  let {
    module,
    status = 'idle' as SaveState,
    toggleSubmit
  }: {
    module: ModuleState;
    status?: SaveState;
    toggleSubmit: SubmitFunction;
  } = $props();

  const def = $derived(module.def);
  const name = $derived(tModuleLabel(t, def));
  const tagline = $derived(tModuleTagline(t, def));
  const href = $derived(moduleHref(def));
  const toggleable = $derived(def.toggleable !== false);
  const beta = $derived(def.beta === true);
  const locked = $derived(module.locked === true);
</script>

<ManagementRow as="article" {href} label="{t('modules.openSettings')}: {name}">
  {#snippet primary()}
    <span class="mrow__content">
      <span class="mrow__icon" class:inactive={!module.enabled}><ModuleIcon id={def.id} /></span>
      <span class="mrow__main">
        <span class="mrow__label">
          <span class="mrow__name">{name}<span class="mrow__arrow" aria-hidden="true"><Icon name="chevron" size={14} /></span></span>
          {#if beta}<BetaLabel premium />{/if}
        </span>
        {#if tagline}
          <Text as="span" size="sm" tone="muted">{tagline}</Text>
        {/if}
      </span>
    </span>
  {/snippet}
  {#snippet actions()}
    {#if locked}
      <TextLink variant="quiet" href="/billing" label={t('modules.betaUpgrade')} aria-label={t('modules.betaPremium')} />
    {:else if toggleable}
      <span class="mrow__status"><SaveStatus state={status} compact /></span>
      <form method="POST" action="?/toggle" use:enhance={toggleSubmit}>
        <input type="hidden" name="name" value={def.id} />
        <input type="hidden" name="is_enabled" value={module.enabled ? '' : 'on'} />
        <Switch
          type="submit"
          checked={module.enabled}
          label={module.enabled ? t('modules.disableAria', { label: name }) : t('modules.enableAria', { label: name })}
          busy={status === 'saving'}
        />
      </form>
    {:else}
      <Tag tone="pre" class="bb-fit-box"><bb-fit>{t('modules.alwaysOn')}</bb-fit></Tag>
    {/if}
  {/snippet}
</ManagementRow>

<style>
  .mrow__content {
    display: grid;
    grid-template-columns: 24px minmax(0, 1fr);
    align-items: center;
    gap: var(--bb-space-3);
  }
  .mrow__icon { display: flex; color: var(--bb-tan-light); justify-content: center; }
  .mrow__icon.inactive { color: var(--bb-muted); }
  .mrow__main {
    display: grid;
    align-content: center;
    min-height: 48px;
    gap: 2px;
    overflow-wrap: anywhere;
  }

  .mrow__label {
    display: flex;
    align-items: center;
    flex-wrap: wrap;
    gap: 8px;
  }

  .mrow__name {
    position: relative;
    padding-inline-end: 18px;
    font: 600 15px/1.4 var(--bb-font-body);
  }

  .mrow__arrow {
    position: absolute;
    right: 0;
    top: 50%;
    display: flex;
    color: var(--bb-tan-light);
    opacity: var(--row-link-reveal, 0);
    transform: translateY(-50%) rotate(-90deg);
    transition: opacity var(--bb-dur-fast) ease;
  }
  @media (hover: none) {
    .mrow__arrow { opacity: .65; }
  }
  .mrow__status { display: grid; place-items: center; width: 12px; }

  @media (max-width: 600px) {
    .mrow__content { gap: 8px; }
    .mrow__label { gap: 5px; }
    .mrow__name { flex-shrink: 0; max-width: 100%; }
    .mrow__status { width: 0; }
    .mrow__main { min-height: 44px; }
  }
</style>
