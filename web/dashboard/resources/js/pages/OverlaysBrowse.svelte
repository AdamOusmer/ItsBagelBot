<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.

  import { goto } from '$app/navigation';
  import { page } from '$app/state';
  import { getI18n } from '@bagel/kit/i18n/context';
  import { songsPreviewUrl, defaultSongsConfig, defaultPoweredConfig, poweredPreviewUrl, type SongStyle } from '@bagel/kit/overlays';
  import Button from '@bagel/ui/svelte/Button.svelte';
  import ButtonLink from '@bagel/ui/svelte/ButtonLink.svelte';
  import Card from '@bagel/ui/svelte/Card.svelte';
  import Grid from '@bagel/ui/svelte/Grid.svelte';
  import Heading from '@bagel/ui/svelte/Heading.svelte';
  import Icon from '@bagel/ui/svelte/Icon.svelte';
  import SpotifySetup from '#lib/components/spotify/SpotifySetup.svelte';
  import { spotifyFeedback } from '#lib/components/spotify/spotify-setup';
  import PageHero from '@bagel/ui/svelte/PageHero.svelte';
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
  const connected = $derived(!!spotify?.connected && !spotify.needsReconnect);
  const categories = $derived([
    { id: 'widgets', label: t('overlays.libraryWidgets'), href: '/overlays/browse', url: '' },
    { id: 'spotify', label: 'Spotify', href: '/overlays/browse/spotify',
      url: songsPreviewUrl({ ...defaultSongsConfig(), style: 'pulse', up_next: false }, previewOrigin) + '&studio=1&catalog=1' },
    { id: 'support', label: t('overlays.librarySupport'), href: '/overlays/browse/support',
      url: poweredPreviewUrl(defaultPoweredConfig(), isPremium, previewOrigin) }
  ]);
  const title = $derived(target ? t('overlays.changeStyle') : categories.find(c => c.id === category)!.label);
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
<section data-lenis-prevent-wheel class="screen active">
  <div class="intro">
    <PageHero class="library-hero" eyebrow={t('overlays.songBrowse')} {title} />
    <div class="back">
      {#if target}
        <Button variant="ghost" size="sm" disabled={busy} onclick={() => goto(editor, { state: linkState(), replace: true })}>{t('common.cancel')}</Button>
      {:else}
        <ButtonLink variant="ghost" size="sm" href="/overlays/hub">{t('overlays.yours')}</ButtonLink>
      {/if}
    </div>
  </div>
  {#if !target}
    <nav class="sub" aria-label={t('overlays.songBrowse')}>
      {#each categories as c}
        <ButtonLink href={c.href} variant={category === c.id ? 'secondary' : 'ghost'} size="sm"
          aria-current={category === c.id ? 'page' : undefined}><bb-fit>{c.label}</bb-fit></ButtonLink>
      {/each}
    </nav>
  {/if}
  {#if category === 'widgets'}
    <Grid min="22rem" gap={5}>
      {#each categories.slice(1) as c}
        <Card as="a" href={c.href} hover flush style="--bb-cursor: quiet">
          <div class="art" class:warm={c.id === 'support'}>
            <iframe class="sample" title={c.label} aria-hidden="true" tabindex="-1" src={c.id === 'support' ? c.url + '&catalog=1' : c.url}
              sandbox="allow-scripts allow-same-origin" referrerpolicy="no-referrer"></iframe>
          </div>
          <div class="caption"><Heading as="h2" level={4}><bb-fit>{c.label}</bb-fit></Heading><span class="forward"><Icon name="chevron" /></span></div>
        </Card>
      {/each}
    </Grid>
  {:else}
  <SongCatalog config={target?.songs ?? defaultSongsConfig()} {previewOrigin} adding={!target} {busy}
    powered={category === 'support' ? categories[2].url : undefined}
    onAddPowered={() => run(() => add('powered'))} onPick={(style) => run(() => choose(style))} />
  {/if}
</section>
{/if}

<style>
  .sub, .caption { display: flex; align-items: center; gap: var(--bb-space-2); }
  .sub { margin-bottom: var(--bb-space-5); flex-wrap: wrap; }
  .caption { justify-content: space-between; padding: var(--bb-space-5); }
  .forward { display: flex; transform: rotate(-90deg); }
  .art {
    display: grid;
    place-items: center;
    height: clamp(12rem, 20vw, 20rem);
    background: radial-gradient(ellipse at 50% 120%, var(--bb-glow-green), transparent 85%), var(--bb-bg-0);
  }
  .warm { background: radial-gradient(ellipse at 50% 120%, var(--bb-glow-tan), transparent 85%), var(--bb-bg-0); }
  .sample { width: 84%; height: 88%; border: 0; pointer-events: none; color-scheme: light; }
  .intro { position: relative; margin-block-end: var(--bb-space-5); }
  .intro :global(.library-hero) {
    --page-hero-title-lines: 1;
    --page-hero-title-lines-phone: 1;
    --page-hero-title-size: clamp(2.25rem, 5vw, 4rem);
    min-height: 0;
    padding: 2.25rem 1rem;
    border-radius: var(--bb-radius-lg);
  }
  .back { position: absolute; inset-inline-end: var(--bb-space-3); inset-block-start: var(--bb-space-3); }
  @media (max-width: 760px) {
    .intro :global(.library-hero) { padding-block: 3.5rem 1.5rem; }
    .back { inset-block-start: var(--bb-space-1); }
  }
</style>
