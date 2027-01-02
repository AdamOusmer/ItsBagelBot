<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.

  import { navigating } from '$app/state';
  import { goto } from '$app/navigation';
  import { getI18n } from '@bagel/kit/i18n/context';
  import { POWERED_STYLES, SONG_STYLES, defaultSongsConfig, defaultPoweredConfig, type SongStyle } from '@bagel/kit/overlays';
  import Button from '@bagel/ui/svelte/Button.svelte';
  import Card from '@bagel/ui/svelte/Card.svelte';
  import Grid from '@bagel/ui/svelte/Grid.svelte';
  import Heading from '@bagel/ui/svelte/Heading.svelte';
  import Icon from '@bagel/ui/svelte/Icon.svelte';
  import PageNotice from '#lib/components/shared/PageNotice.svelte';
  import SpotifySetup from '#lib/components/spotify/SpotifySetup.svelte';
  import { spotifyFeedback } from '#lib/components/spotify/spotify-setup';
  import PageHead from '@bagel/ui/svelte/PageHead.svelte';
  import SearchInput from '@bagel/ui/svelte/SearchInput.svelte';
  import Select from '@bagel/ui/svelte/Select.svelte';
  import SectionNav from '@bagel/ui/svelte/SectionNav.svelte';
  import Text from '@bagel/ui/svelte/Text.svelte';
  import { toast } from '@bagel/ui/svelte/toast';
  import { postAction } from '#lib/client-actions.svelte';
  import type { OverlayView } from '#lib/wire/overlays';
  import { editorUrl, getOverlayLinks, getOverlayDraft, matchingDraft, type StudioConfig } from '#lib/routes/overlays/links';
  import { layouts, mcsrConfig } from '#lib/routes/overlays/mcsr';
  import StyleCatalog from '#lib/routes/overlays/StyleCatalog.svelte';
  import { SITE_LOGO } from '@bagel/kit/site-links';
  import WidgetArt from '@bagel/ui/drawings/WidgetArt.svelte';
  import DashboardAurora from '@bagel/ui/drawings/DashboardAurora.svelte';
  import type { SystemSettings } from '#lib/wire/overlays';

  let { target, previewOrigin, isPremium, alpha, unavailable, category, spotify, selectedStyle, displayName = '' }: {
    category: 'widgets' | 'spotify' | 'mcsr' | 'support';
    selectedStyle?: SongStyle;
    displayName?: string;
    spotify?: { connected: boolean; needsReconnect: boolean; app: { present: boolean; clientId: string };
      redirectUri: string; errorSlug: string };
    target: SystemSettings | null;
    previewOrigin: string;
    isPremium: boolean;
    alpha: boolean;
    unavailable: boolean;
  } = $props();
  const { t } = getI18n();
  let busy = $state(false);
  let search = $state('');
  const connected = $derived(!!spotify?.connected && !spotify.needsReconnect);
  const categories = $derived([
    { id: 'widgets', label: t('overlays.libraryWidgets'), href: '/overlays/browse', line: t('overlays.subtitle') },
    { id: 'spotify', label: 'Spotify', href: '/overlays/browse/spotify', line: t('overlays.songsBanner.line'), count: SONG_STYLES.length },
    { id: 'mcsr', label: 'MCSR Ranked', href: '/overlays/browse/mcsr', line: t('overlays.mcsr.description'), count: layouts.length },
    { id: 'support', label: t('overlays.librarySupport'), href: '/overlays/browse/support', line: t('overlays.banner.line'), count: POWERED_STYLES.length }
  ].filter(item => item.id !== 'mcsr' || alpha));
  const active = $derived(categories.find(c => c.id === category)!);
  const title = $derived(t(target ? 'overlays.changeStyle' : 'overlays.songBrowse'));
  const tabs = $derived(categories.map(({ href, label, count, id }) => ({
    href, label, count, current: id === category, pending: href === navigating.to?.url.pathname
  })));
  const choices = $derived(tabs.map(({ href, label }) => ({ value: href, label })));
  const searchable = $derived(category !== 'widgets');
  const editor = $derived(target ? editorUrl(category === 'mcsr' ? 'mcsr' : category === 'support' ? 'powered' : 'songqueue', target.id) : '/overlays/hub');
  const links = getOverlayLinks();
  const draft = getOverlayDraft();
  const current = $derived.by(() => {
    if (category === 'mcsr') {
      const pending = target && matchingDraft(draft.current, target);
      return pending ?? mcsrConfig(target?.widget?.settings);
    }
    const support = category === 'support';
    if (!target) return support ? defaultPoweredConfig() : defaultSongsConfig();
    return matchingDraft(draft.current, target) ?? (support ? target.config : target.songs);
  });
  type Added = { id: number; url?: string };

  async function run(action: () => Promise<unknown>) {
    if (busy) return;
    busy = true;
    try {
      await action();
    } catch {
      toast('danger', t('overlays.listFailed'));
    } finally {
      busy = false;
    }
  }

  async function added(item: Added | null, template: OverlayView['template']) {
    if (!item?.id) return toast('danger', t('overlays.listFailed'));
    draft.createdId = item.id;
    if (item.url) links()?.set(item.id, item.url);
    await goto(editorUrl(template, item.id));
  }

  async function add(template: OverlayView['template'], style?: StudioConfig['style']) {
    const body = new FormData();
    body.set('template', template);
    if (style) body.set('style', style);
    await added(await postAction<Added>('add', body, '/overlays/browse'), template);
  }

  async function choose(next: StudioConfig) {
    if (!target) {
      if ('kind' in next) return add(next.kind, next.style);
      if ('directions' in next) return add('powered', next.style);
      if (!connected) return goto('/overlays/browse/spotify?style=' + next.style);
      return add('songqueue', next.style);
    }
    draft.current = { id: target.id, revision: target.revision, config: next };
    await goto(editor, { replace: true });
  }

  const entryStyle = '--card-bg: transparent; --card-shadow: none; --card-shadow-raised: none; --card-radius: 0';
</script>

{#snippet entry(id: string, label: string, line: string)}
  <div class="caption">
    <WidgetArt logo={SITE_LOGO.standard} music={id === 'spotify'} ranked={id === 'mcsr'} pet={id === 'pet'} />
    <div class="copy">
      <Heading as="h2" level={5}><bb-fit>{label}</bb-fit></Heading>
      <Text size="sm" tone="muted">{line}</Text>
    </div>
    <span class="forward"><Icon name="chevron" size={18} /></span>
  </div>
{/snippet}

<svelte:head><title>{title}</title></svelte:head>
{#if selectedStyle && spotify}
  {@const style = selectedStyle}
  <SpotifySetup name={displayName} {connected} overlay={{ style, busy, finish: () => run(() => add('songqueue', style)) }}
    setup={{ app: spotify.app, redirectUri: spotify.redirectUri, handoffUrl: '',
      ...spotifyFeedback(spotify.errorSlug, t) }} />
{:else}
<div class="library" class:change-style={!!target}>
  {#if target}
    <DashboardAurora />
    <PageHead compact {title} description={active.line}>
      {#snippet trailing()}
        <Button variant="secondary" disabled={busy} onclick={() => goto(editor, { replace: true })}>{t('common.cancel')}</Button>
      {/snippet}
    </PageHead>
  {/if}
  <div class="dock">
    <div class="bar">
      <div class="lead">
        {#if target}
          <div class="current">
            <Heading variant="label" level={6} as="span">{t('overlays.songStyle')}</Heading>
            <Heading level={6} as="span"><bb-fit>{'kind' in current ? t('overlays.mcsr.' + current.style) : t(`overlays.songStyleOption.${current.style ?? 'classic'}`)}</bb-fit></Heading>
          </div>
        {:else}
          <div class="tabs">
            <SectionNav plain label={t('overlays.songBrowse')} items={tabs} orientation="horizontal" />
          </div>
          <div class="picker">
            <Select fill label={t('overlays.songBrowse')} options={choices} value={active.href}
              onchange={(event) => goto(event.currentTarget.value)} />
          </div>
        {/if}
      </div>
      {#if searchable}
        <div class="find">
          <SearchInput fill bind:value={search} placeholder={t('overlays.librarySearch')} aria-label={t('overlays.librarySearch')} />
        </div>
      {/if}
    </div>
  </div>
  {#if unavailable}
    <PageNotice tone="warning" gap="24px">{t('overlays.unavailable')}</PageNotice>
  {/if}
  {#if category === 'widgets'}
    <Grid min="24.25rem" gap={6}>
      {#each categories.slice(1) as c}
        <Card as="a" href={c.href} flush style={entryStyle}>
          {@render entry(c.id, c.label, c.line)}
        </Card>
      {/each}
      {#if alpha}
        <Card as="button" type="button" flush disabled={busy} onclick={() => run(() => add('pet'))}
          style={entryStyle + '; border: 0; padding: 0; color: inherit; font: inherit; text-align: start; cursor: pointer'}>
          {@render entry('pet', t('overlays.pet.title'), t('overlays.pet.description'))}
        </Card>
      {/if}
    </Grid>
  {:else}
    {#key category}
      <StyleCatalog config={current} {previewOrigin} adding={!target} {busy} query={search}
        premium={isPremium} onPick={(next) => run(() => choose(next))} />
    {/key}
  {/if}
</div>
{/if}

<style>
  :global(#main-content:has(.change-style)) { container-type: inline-size; }
  .change-style { --bb-muted: #cbd3d7; isolation: isolate; position: relative; padding-top: clamp(24px, 4cqw, 62px); }
  .dock { container-type: inline-size; margin-bottom: 24px; }
  .change-style .dock { margin-top: clamp(36px, 5cqw, 80px); }
  .bar { display: flex; align-items: center; justify-content: space-between; gap: 16px; }
  .lead { flex: 1; }
  .picker { display: none; }
  .lead, .copy, .find { min-inline-size: 0; }
  .current { display: flex; align-items: baseline; gap: 12px; }
  .find { inline-size: 16rem; }
  .caption {
    display: grid;
    grid-template-columns: 1fr auto;
    gap: 16px;
    align-items: center;
    padding: 16px 8px 24px;
    border-top: 1px solid rgba(var(--bb-white-rgb), .12);
  }

  .copy { display: grid; gap: 8px; flex: 1; }
  .forward { display: flex; rotate: -90deg; padding: 5px; color: var(--bb-muted); }
  @container (max-width: 50rem) {
    .caption { display: flex; gap: clamp(10px, 3cqw, 24px); padding-inline: 0; }
  }
  @container (max-width: 48rem) {
    .bar { display: grid; grid-template-columns: minmax(0, 1fr); }
    .find { inline-size: 100%; }
  }
  @container (max-width: 34rem) {
    .tabs { display: none; }
    .picker { display: block; }
  }
</style>
