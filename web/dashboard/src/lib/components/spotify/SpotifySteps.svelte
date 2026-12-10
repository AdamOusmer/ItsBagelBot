<script lang="ts" module>
  export const SPOTIFY_SCREENS = ['app', 'keys', 'signin', 'done'] as const;
  export type SpotifyScreen = (typeof SPOTIFY_SCREENS)[number];
  export const SPOTIFY_RAIL_KEYS: Record<SpotifyScreen, string> = {
    app: 'spotifySetup.railApp',
    keys: 'spotifySetup.railKeys',
    signin: 'spotifySetup.railSignIn',
    done: 'spotifySetup.railTest'
  };
  export type SpotifySetupData = {
    app: { present: boolean; clientId: string };
    redirectUri: string;
    handoffUrl: string;
    error: string;
    warning: string;
  };
  export type Translate = (key: string, params?: Record<string, string | number>) => string;
</script>

<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import { enhance, type SubmitFunction } from '$app/forms';
  import { invalidateAll } from '$app/navigation';
  import { actionPayload, type ActionOk } from '@bagel/kit';
  import AlertBanner from '@bagel/ui/svelte/AlertBanner.svelte';
  import Button from '@bagel/ui/svelte/Button.svelte';
  import ButtonLink from '@bagel/ui/svelte/ButtonLink.svelte';
  import Card from '@bagel/ui/svelte/Card.svelte';
  import CopySurface from '@bagel/ui/svelte/CopySurface.svelte';
  import Field from '@bagel/ui/svelte/Field.svelte';
  import Icon from '@bagel/ui/svelte/Icon.svelte';
  import Input from '@bagel/ui/svelte/Input.svelte';
  import SetupStep from '@bagel/ui/svelte/SetupStep.svelte';
  import Text from '@bagel/ui/svelte/Text.svelte';
  import TextLink from '@bagel/ui/svelte/TextLink.svelte';

  let {
    screen,
    mode,
    dir = 1,
    setup,
    t,
    onmove,
    onskip,
    onfinish
  }: {
    screen: SpotifyScreen;
    mode: 'onboarding' | 'standalone';
    dir?: number;
    setup: SpotifySetupData;
    t: Translate;
    onmove: (to: SpotifyScreen) => void;
    onskip: () => void;
    onfinish: () => void;
  } = $props();

  const SPOTIFY_DASHBOARD = 'https://developer.spotify.com/dashboard';
  const KEY_FORMAT = /^[A-Za-z0-9]{32}$/;
  const SAMPLE = '!sr Daft Punk One More Time';

  const handoff = $derived(setup.handoffUrl !== '');
  const onboarding = $derived(mode === 'onboarding');
  const index = $derived(SPOTIFY_SCREENS.indexOf(screen));
  const back = () => onmove(SPOTIFY_SCREENS[index - 1]);
  const next = () => onmove(SPOTIFY_SCREENS[index + 1]);

  // svelte-ignore state_referenced_locally
  let clientId = $state(setup.app.clientId);
  let clientSecret = $state('');
  let edited = $state(false);
  let checking = $state(false);
  let checked = $state(false);
  let saveError = $state('');
  let keysForm = $state<HTMLFormElement | null>(null);
  const saved = $derived(setup.app.present && !edited);
  const idBad = $derived(checked && !KEY_FORMAT.test(clientId));
  const secretBad = $derived(checked && !KEY_FORMAT.test(clientSecret));

  const titles: Record<SpotifyScreen, string> = {
    app: 'spotifySetup.appTitle',
    keys: 'spotifySetup.keysTitle',
    signin: 'spotifySetup.signInTitle',
    done: 'spotifySetup.doneTitle'
  };
  const bodies: Record<SpotifyScreen, string> = {
    app: 'spotifySetup.appBody',
    keys: '',
    signin: 'spotifySetup.signInBody',
    done: 'spotifySetup.doneBody'
  };
  const title = $derived(t(screen === 'signin' && handoff ? 'spotifySetup.handoffTitle' : titles[screen]));
  const body = $derived(bodies[screen] && !(screen === 'signin' && handoff) ? t(bodies[screen]) : '');
  const connectHref = $derived(onboarding ? '/spotify/connect?return=welcome' : '/spotify/connect');
  const status = $derived(saveError || setup.error);
  const openParts = $derived(t('spotifySetup.stepOpen', { link: '\u0001' }).split('\u0001'));

  function edit() {
    edited = true;
    saveError = '';
  }

  const submit: SubmitFunction = ({ cancel }) => {
    checked = true;
    if (idBad || secretBad) return cancel();
    checking = true;
    saveError = '';
    return async ({ result }) => {
      const payload = actionPayload<ActionOk>(result);
      if (result.type === 'success' && payload?.ok === true) {
        await invalidateAll();
        clientSecret = '';
        edited = false;
      } else {
        saveError = payload?.error ?? t('spotify.app.saveFailed');
      }
      checking = false;
    };
  };
</script>

{#snippet copyRow(label: string, text: string)}
  <Text as="span" size="sm" tone="muted">{label}</Text>
  <CopySurface variant="well" wrap {text} hint={t('common.copy')} copiedLabel={t('common.copied')} />
{/snippet}

<SetupStep kicker="Spotify" {title} {body} {dir}>
  {#if screen === 'app' || screen === 'keys'}
    <Card flush>
      <ol class="sec steps">
        {#if screen === 'app'}
          <li><span class="n">1</span><Text as="span" size="sm">{openParts[0]}<TextLink variant="inline" href={SPOTIFY_DASHBOARD} external label={t('spotifySetup.dashboardLink')} />{openParts[1]}</Text></li>
          <li><span class="n">2</span><Text as="span" size="sm">{t('spotifySetup.stepCreate')}</Text></li>
          {#if handoff}<li><span class="n">3</span><Text as="span" size="sm">{t('spotifySetup.stepUsers')}</Text></li>{/if}
        {:else}
          <li><span class="n">1</span><Text as="span" size="sm">{t('spotifySetup.stepSettings')}</Text></li>
        {/if}
      </ol>
      {#if screen === 'keys'}
        <form class="sec keys" method="POST" action="/songqueue?/saveApp" use:enhance={submit} bind:this={keysForm}>
          <Field label={t('spotify.app.clientIdLabel')} error={idBad ? t('spotifySetup.keysFormat') : undefined}>
            <Input fill mono name="client_id" bind:value={clientId} oninput={edit} autocomplete="off" spellcheck="false" />
          </Field>
          <Field label={t('spotify.app.clientSecretLabel')} error={secretBad ? t('spotifySetup.keysFormat') : undefined}>
            <Input fill mono name="client_secret" type="password" bind:value={clientSecret} oninput={edit} autocomplete="off" spellcheck="false" />
          </Field>
        </form>
      {/if}
    </Card>
  {/if}

  {#if screen === 'app'}
    <div class="copies">
      {@render copyRow(t('spotifySetup.appNameLabel'), t('spotifySetup.appNameValue'))}
      {@render copyRow(t('spotifySetup.descriptionLabel'), t('spotifySetup.descriptionValue'))}
      {#if setup.redirectUri}
        {@render copyRow(t('spotifySetup.redirectLabel'), setup.redirectUri)}
      {:else}
        <Text as="span" size="sm" tone="muted">{t('spotifySetup.redirectLabel')}</Text><Text as="span" size="sm" tone="muted">{t('spotifySetup.redirectMissing')}</Text>
      {/if}
    </div>
  {:else if screen === 'keys'}
    <span class="keystate" aria-live="polite">
      <span class="fade" class:on={saved}><Icon name="check" size={14} /><Text as="span" size="sm">{t('spotifySetup.keysSaved')}</Text></span>
      <span class="fade" class:on={checking}><Text as="span" size="sm" tone="muted">{t('spotifySetup.checking')}</Text></span>
    </span>
  {:else if screen === 'signin' && handoff}
    <div class="copies">{@render copyRow(t('spotifySetup.handoffLabel'), setup.handoffUrl)}</div>
  {:else if screen === 'done'}
    <div class="solo"><CopySurface variant="well" text={SAMPLE} hint={t('common.copy')} copiedLabel={t('common.copied')} /></div>
  {/if}

  <div class="bb-setup-actions">
    {#if index === 0}
      <Button variant="ghost" onclick={onskip}>{t(onboarding ? 'spotifySetup.later' : 'spotifySetup.notNow')}</Button>
    {:else if screen !== 'done'}
      <Button variant="ghost" onclick={back} disabled={checking}>{t('onboarding.back')}</Button>
    {/if}
    {#if screen === 'app'}
      <Button onclick={next} disabled={!setup.redirectUri}>{t('spotifySetup.continue')}</Button>
    {:else if screen === 'keys' && !saved}
      <Button busy={checking} onclick={() => keysForm?.requestSubmit()}>{t('spotifySetup.checkKeys')}</Button>
    {:else if screen === 'keys'}
      <Button onclick={next}>{t('spotifySetup.continue')}</Button>
    {:else if screen === 'signin' && handoff}
      <Button onclick={() => invalidateAll()}>{t('spotifySetup.handoffDone')}</Button>
    {:else if screen === 'signin'}
      <ButtonLink href={connectHref} data-sveltekit-reload>{t('spotifySetup.signInCta')}</ButtonLink>
    {:else if onboarding}
      <Button onclick={onfinish}>{t('spotifySetup.continue')}</Button>
    {:else}
      <ButtonLink href="/songqueue" data-sveltekit-reload>{t('spotifySetup.settingsCta')}</ButtonLink>
    {/if}
  </div>

  {#snippet status()}
    {#if status}
      <AlertBanner tone="danger" flush>{status}</AlertBanner>
    {:else if screen === 'done' && setup.warning}
      <AlertBanner tone="warning" flush>{setup.warning}</AlertBanner>
    {/if}
  {/snippet}
</SetupStep>

<style>
  .sec { margin: 0; }
  .sec + .sec { border-top: 1px solid rgba(var(--bb-tan-rgb), 0.08); }
  .steps { display: grid; gap: 10px; padding: 18px 24px; list-style: none; }
  .steps li { display: grid; grid-template-columns: 20px minmax(0, 1fr); align-items: baseline; gap: 12px; }
  .n { display: inline-grid; place-items: center; width: 20px; height: 20px; border-radius: var(--bb-radius-pill); background: var(--bb-elev-2); font-size: 11px; color: var(--bb-muted); }
  .keys { --field-mb: 0; display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 16px; padding: 18px 24px; }
  .copies { display: grid; grid-template-columns: 110px minmax(0, 1fr); align-items: center; gap: 8px 12px; }
  .solo { display: grid; justify-items: center; }
  .keystate { display: grid; min-height: 24px; }
  .fade { grid-area: 1 / 1; display: flex; align-items: center; justify-content: center; gap: 8px; opacity: 0; visibility: hidden; transition: opacity var(--bb-dur-fast) ease, visibility var(--bb-dur-fast); }
  .fade.on { opacity: 1; visibility: visible; }
  @media (max-width: 760px) {
    .steps, .keys { padding: 16px 18px; }
    .keys { grid-template-columns: minmax(0, 1fr); }
    .copies { grid-template-columns: minmax(0, 1fr); gap: 2px; }
  }
  @media (prefers-reduced-motion: reduce) {
    .fade { transition: none; }
  }
</style>
