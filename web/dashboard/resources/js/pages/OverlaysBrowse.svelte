<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.

  import { goto } from '$app/navigation';
  import { page } from '$app/state';
  import { getI18n } from '@bagel/kit/i18n/context';
  import { SONG_STYLES, songsPreviewUrl, defaultSongsConfig, defaultPoweredConfig, poweredPreviewUrl, type SongStyle } from '@bagel/kit/overlays';
  import Button from '@bagel/ui/svelte/Button.svelte';
  import ButtonLink from '@bagel/ui/svelte/ButtonLink.svelte';
  import Card from '@bagel/ui/svelte/Card.svelte';
  import Grid from '@bagel/ui/svelte/Grid.svelte';
  import Heading from '@bagel/ui/svelte/Heading.svelte';
  import Icon from '@bagel/ui/svelte/Icon.svelte';
  import SpotifySetup from '#lib/components/spotify/SpotifySetup.svelte';
  import { spotifyFeedback } from '#lib/components/spotify/spotify-setup';
  import PageHero from '@bagel/ui/svelte/PageHero.svelte';
  import SearchInput from '@bagel/ui/svelte/SearchInput.svelte';
  import Select from '@bagel/ui/svelte/Select.svelte';
  import SectionNav from '@bagel/ui/svelte/SectionNav.svelte';
  import Text from '@bagel/ui/svelte/Text.svelte';
  import { toast } from '@bagel/ui/svelte/toast';
  import { postAction } from '#lib/client-actions.svelte';
  import { songsFields } from '#lib/routes/overlays/songs-form';
  import SongCatalog from '#lib/routes/overlays/SongCatalog.svelte';
  import type { SystemSettings } from '#lib/wire/overlays';

  let { target, previewOrigin, isPremium, category, spotify, selectedStyle, displayName = '' }: {
    category: 'widgets' | 'spotify' | 'support';
    selectedStyle?: SongStyle;
    displayName?: string;
    spotify?: { connected: boolean; needsReconnect: boolean; app: { present: boolean; clientId: string };
      redirectUri: string; errorSlug: string; connectWarning: string };
    target: SystemSettings | null;
    previewOrigin: string;
    isPremium: boolean;
  } = $props();
  const { t } = getI18n();
  let busy = $state(false);
  let search = $state('');
  const connected = $derived(!!spotify?.connected && !spotify.needsReconnect);
  const categories = $derived([
    { id: 'widgets', label: t('overlays.libraryWidgets'), href: '/overlays/browse', url: '', line: t('overlays.subtitle') },
    { id: 'spotify', label: 'Spotify', href: '/overlays/browse/spotify', line: t('overlays.songsBanner.line'), count: SONG_STYLES.length,
      url: songsPreviewUrl({ ...defaultSongsConfig(), style: 'pulse', up_next: false }, previewOrigin) + '&studio=1&catalog=1' },
    { id: 'support', label: t('overlays.librarySupport'), href: '/overlays/browse/support', line: t('overlays.banner.line'), count: 1,
      url: poweredPreviewUrl(defaultPoweredConfig(), isPremium, previewOrigin) }
  ]);
  const active = $derived(categories.find(c => c.id === category)!);
  const title = $derived(target ? t('overlays.changeStyle') : active.label);
  const tabs = $derived(categories.map(c => ({ href: c.href, label: c.label, count: c.count, current: c.id === category })));
  const choices = $derived(tabs.map(({ href, label }) => ({ value: href, label })));
  const searchable = $derived(category === 'spotify');
  const editor = $derived('/overlays/songqueue?id=' + target?.id);
  const linkState = () => ({ songsLink: page.state?.songsLink });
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

  async function added(item: Added | null) {
    if (!item?.id) return toast('danger', t('overlays.listFailed'));
    await goto('/overlays/hub', { state: { createdOverlay: item } });
  }

  async function add(template: string, style?: SongStyle) {
    const body = new FormData();
    body.set('template', template);
    if (style) body.set('style', style);
    await added(await postAction<Added>('add', body, '/overlays/browse'));
  }

  async function choose(style: SongStyle) {
    if (!target && !connected) return goto('/overlays/browse/spotify?style=' + style);
    if (!target) return add('songqueue', style);
    if (style !== target.songs.style) {
      const body = new FormData();
      for (const [key, value] of Object.entries(songsFields({ ...target.songs, style }))) body.set(key, value);
      body.set('id', String(target.id));
      body.set('expected_rev', String(target.revision));
      const reply = await postAction<{ ok?: boolean; conflict?: boolean }>('savesongs', body, '/overlays/songqueue');
      if (!reply?.ok) return toast('danger', t(reply?.conflict ? 'overlays.conflict' : 'overlays.saveFailed'));
    }
    await goto(editor, { state: linkState(), replace: true });
  }

</script>

<svelte:head><title>{title}</title></svelte:head>
{#if selectedStyle && spotify}
  {@const style = selectedStyle}
  <SpotifySetup name={displayName} {connected} overlay={{ style, busy, finish: () => run(() => add('songqueue', style)) }}
    setup={{ app: spotify.app, redirectUri: spotify.redirectUri, handoffUrl: '',
      ...spotifyFeedback(spotify.errorSlug, spotify.connectWarning, t) }} />
{:else}
{#key category}
<section class="screen active">
  <div class="intro">
    <PageHero class={searchable ? 'library-hero roomy' : 'library-hero'} eyebrow={t('overlays.songBrowse')} {title} description={active.line} />
  </div>
  <div class="dock">
    <div class="bar">
      <div class="lead">
        {#if target}
          <div class="current">
            <Heading variant="label" level={6} as="span">{t('overlays.songStyle')}</Heading>
            <Heading level={6} as="span"><bb-fit>{t(`overlays.songStyleOption.${target.songs.style}`)}</bb-fit></Heading>
          </div>
        {:else}
          <div class="tabs">
            <SectionNav data-lenis-prevent={undefined} label={t('overlays.songBrowse')} items={tabs} orientation="horizontal" />
          </div>
          <div class="picker">
            <Select fill label={t('overlays.songBrowse')} options={choices} value={active.href}
              onchange={(event) => goto(event.currentTarget.value)} />
          </div>
        {/if}
      </div>
      <div class="tools">
        <div class="find" class:off={!searchable} inert={!searchable}>
          <SearchInput fill bind:value={search} placeholder={t('overlays.librarySearch')} aria-label={t('overlays.librarySearch')} />
        </div>
        {#if target}
          <Button variant="secondary" disabled={busy} onclick={() => goto(editor, { state: linkState(), replace: true })}>{t('common.cancel')}</Button>
        {:else}
          <ButtonLink variant="secondary" href="/overlays/hub"><Icon name="arrowLeft" size={14} /><bb-fit>{t('overlays.yours')}</bb-fit></ButtonLink>
        {/if}
      </div>
    </div>
  </div>
  {#if category === 'widgets'}
    <Grid min="24rem" gap={5}>
      {#each categories.slice(1) as c}
        <Card as="a" href={c.href} hover flush style="--bb-cursor: quiet">
          <div class="art" class:warm={c.id === 'support'}>
            <iframe class="sample" title={c.label} aria-hidden="true" tabindex="-1" src={c.id === 'support' ? c.url + '&catalog=1' : c.url}
              sandbox="allow-scripts allow-same-origin" referrerpolicy="no-referrer"></iframe>
          </div>
          <div class="caption">
            <div class="copy">
              <Heading as="h2" level={4}><bb-fit>{c.label}</bb-fit></Heading>
              <div class="line bb-fit-box"><Text as="span" size="sm" tone="muted"><bb-fit mode="block">{c.line}</bb-fit></Text></div>
            </div>
            <Button as="span" variant="secondary" aria-hidden="true"><span class="forward"><Icon name="chevron" /></span></Button>
          </div>
        </Card>
      {/each}
    </Grid>
  {:else}
  <SongCatalog config={target?.songs ?? defaultSongsConfig()} {previewOrigin} adding={!target} {busy} query={search}
    powered={category === 'support' ? categories[2].url : undefined}
    onAddPowered={() => run(() => add('powered'))} onPick={(style) => run(() => choose(style))} />
  {/if}
</section>
{/key}
{/if}

<style>
  .intro { margin-block-end: var(--bb-space-4); }
  .intro :global(.library-hero) {
    --page-hero-title-lines: 1;
    --page-hero-title-lines-phone: 1;
    --page-hero-title-size: clamp(2rem, 4.2vw, 3.25rem);
    --page-hero-desc-lines: 1;
    --page-hero-desc-lines-phone: 2;
    min-height: 0;
    padding: 1.75rem 1rem 1.5rem;
    border-radius: var(--bb-radius-lg);
  }
  .intro :global(.library-hero.roomy) {
    --page-hero-desc-lines: 2;
    --page-hero-desc-lines-phone: 3;
  }
  .dock { container-type: inline-size; margin-block-end: var(--bb-space-5); }
  .bar {
    display: grid;
    grid-template-columns: minmax(0, 1fr) auto;
    align-items: center;
    gap: var(--bb-space-3) var(--bb-space-5);
  }
  .picker { display: none; }
  .lead, .tools, .copy, .find { min-inline-size: 0; }
  .current, .tools, .caption { display: flex; align-items: center; }
  .current, .tools { gap: var(--bb-space-3); }
  .current { align-items: baseline; }
  .find { inline-size: 15rem; }
  .find.off { opacity: 0; visibility: hidden; }
  .caption { justify-content: space-between; gap: var(--bb-space-4); padding: var(--bb-space-5); }
  .copy { display: grid; gap: var(--bb-space-1); flex: 1 1 0; }
  .line { block-size: 3em; font-size: var(--bb-text-sm); line-height: 1.5; }
  .forward { display: flex; rotate: -90deg; }
  .art {
    position: relative;
    block-size: clamp(14rem, 24vw, 22rem);
    overflow: hidden;
    background: radial-gradient(ellipse at 50% 120%, var(--bb-glow-green), transparent 85%), var(--bb-bg-0);
  }
  .warm { background: radial-gradient(ellipse at 50% 120%, var(--bb-glow-tan), transparent 85%), var(--bb-bg-0); }
  .sample { position: absolute; inset: 0; inline-size: 100%; block-size: 100%; border: 0; pointer-events: none; color-scheme: light; }
  @container (max-width: 60rem) {
    .bar { grid-template-columns: minmax(0, 1fr); }
    .tools { justify-content: flex-end; }
    .find { flex: 1 1 0; inline-size: auto; }
    .find.off { display: none; }
  }
  @container (max-width: 34rem) {
    .tabs { display: none; }
    .picker { display: block; }
    .bar:has(.picker) { grid-template-columns: minmax(0, 1fr) auto; column-gap: var(--bb-space-2); }
    .bar:has(.picker) .tools { display: contents; }
    .bar:has(.picker) .find { grid-row: 2; grid-column: 1 / -1; }
  }
  @media (prefers-reduced-motion: no-preference) {
    .find { transition: opacity var(--bb-dur-fast) var(--bb-ease-out-expo); }
  }
</style>
