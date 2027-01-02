<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import SetupActions from '@bagel/ui/svelte/SetupActions.svelte';
  import { enhance } from '$app/forms';
  import { translate, type Locale } from '@bagel/kit/i18n';
  import { SPOTIFY_SCREENS, type SpotifyScreen, type SpotifySetupData } from './spotify-setup';
  import { invalidateAll } from '$app/navigation';
  import { spotifyConnect } from './spotify-connect.svelte';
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
  import CrossfadeLine from '../shared/CrossfadeLine.svelte';

  let {
    screen,
    mode,
    overlayStyle,
    busy = false,
    dir = 1,
    setup,
    locale,
    onmove,
    onskip,
    onfinish
  }: {
    screen: SpotifyScreen;
    overlayStyle?: string;
    busy?: boolean;
    mode: 'onboarding' | 'standalone';
    dir?: number;
    setup: SpotifySetupData;
    locale: Locale;
    onmove: (to: SpotifyScreen) => void;
    onskip: () => void;
    onfinish: () => void;
  } = $props();

  const SPOTIFY_DASHBOARD = 'https://developer.spotify.com/dashboard';
  const SAMPLE = '!sr Daft Punk One More Time';

  const handoff = $derived(setup.handoffUrl !== '');
  const onboarding = $derived(mode === 'onboarding');
  const index = $derived(SPOTIFY_SCREENS.indexOf(screen));
  const back = () => onmove(SPOTIFY_SCREENS[index - 1]);
  const next = () => onmove(SPOTIFY_SCREENS[index + 1]);

  const storedClientId = $derived(setup.app.clientId);
  let clientId = $derived(storedClientId);
  let clientSecret = $state('');
  const formId = $props.id();
  const errorId = `${formId}-error`;

  const t = (key: string, params?: Record<string, string | number>) => translate(locale, key, params);
  const titles = Object.freeze({
    app: 'spotifySetup.appTitle',
    keys: 'spotifySetup.keysTitle',
    signin: 'spotifySetup.signInTitle',
    done: 'spotifySetup.doneTitle'
  });
  const bodies = Object.freeze({
    app: 'spotifySetup.appBody',
    signin: 'spotifySetup.signInBody',
    done: 'spotifySetup.doneBody'
  });
  const title = $derived(t(screen === 'signin' && handoff ? 'spotifySetup.handoffTitle' : titles[screen]));
  const bodyFor = (s: SpotifyScreen) => (s === 'keys' ? '' : t(overlayStyle && s === 'done' ? 'overlays.songsBanner.line' : bodies[s]));
  const body = $derived(handoff && screen === 'signin' ? '' : bodyFor(screen));
  const connectHref = $derived(overlayStyle ? '/spotify/connect?return=overlay&style=' + overlayStyle : onboarding ? '/spotify/connect?return=welcome' : '/spotify/connect');
  const connect = spotifyConnect(() => {
    clientSecret = '';
    onmove('signin');
    return handoff ? null : connectHref;
  }, t, errorId);
  const saved = $derived(setup.app.present && !setup.invalidClient && !connect.edited);
  const callbackScreen = $derived(setup.invalidClient ? 'keys' : setup.app.present ? 'signin' : 'app');
  const statusText = $derived(connect.error || (screen === callbackScreen && !connect.edited ? setup.error : ''));
</script>

{#snippet keysSaved()}<Icon name="check" size={14} /><Text as="span" size="sm">{t('spotifySetup.keysSaved')}</Text>{/snippet}
{#snippet keysChecking()}<Text as="span" size="sm" tone="muted">{t('spotifySetup.checking')}</Text>{/snippet}

{#snippet copyRow(label: string, text: string)}
  <Text as="span" size="sm" tone="muted" class="copy-label">{label}</Text>
  <CopySurface variant="well" wrap {text} hint={t('common.copy')} copiedLabel={t('common.copied')}>
    <bb-fit mode="block">{text}</bb-fit>
  </CopySurface>
{/snippet}

<SetupStep compact kicker="Spotify" {title} {body} {dir} deferControls={screen === 'signin'}>
  {#if screen === 'app' || screen === 'keys'}
    {#snippet directions()}
      <ol class="sec steps">
        {#if screen === 'app'}
          <li class="step open">
            <span class="n">1</span><Text as="span" size="sm" class="instruction"><bb-fit mode="block">{t('spotifySetup.stepOpen', { link: t('spotifySetup.dashboardLink') })}</bb-fit></Text>
            <ButtonLink variant="secondary" size="sm" href={SPOTIFY_DASHBOARD} target="_blank" rel="noopener noreferrer">{t('spotifySetup.openDashboard')}<Icon name="arrowUpRight" size={12} /></ButtonLink>
          </li>
          <li class="step"><span class="n">2</span><Text as="span" size="sm"><bb-fit>{t('spotifySetup.stepCreate')}</bb-fit></Text></li>
          {#if handoff}<li class="step"><span class="n">3</span><Text as="span" size="sm"><bb-fit>{t('spotifySetup.stepUsers')}</bb-fit></Text></li>{/if}
        {:else}
          <li class="step"><span class="n">1</span><Text as="span" size="sm"><bb-fit>{t('spotifySetup.stepSettings')}</bb-fit></Text></li>
        {/if}
      </ol>
      {#if screen === 'keys'}
        <form id={formId} class="sec keys" method="POST" action="/songqueue?/saveApp" novalidate use:enhance={connect.submit}>
          <Field label={t('spotify.app.clientIdLabel')}>
            <Input fill mono {...connect.input('client_id')} bind:value={clientId} />
          </Field>
          <Field label={t('spotify.app.clientSecretLabel')}>
            <Input fill mono {...connect.input('client_secret')} type="password" bind:value={clientSecret} />
          </Field>
        </form>
      {/if}
    {/snippet}
    {#if onboarding}
      <Card flush>{@render directions()}</Card>
    {:else}
      <div class="instructions">{@render directions()}</div>
    {/if}
  {/if}

  {#if screen === 'app'}
    <div class="copies">
      {@render copyRow(t('spotifySetup.appNameLabel'), overlayStyle ? 'ItsBagelBot' : t('spotifySetup.appNameValue'))}
      {@render copyRow(t('spotifySetup.descriptionLabel'), t(overlayStyle ? 'overlays.songsBanner.line' : 'spotifySetup.descriptionValue'))}
      {#if setup.redirectUri}
        {@render copyRow(t('spotifySetup.redirectLabel'), setup.redirectUri)}
      {:else}
        <Text as="span" size="sm" tone="muted">{t('spotifySetup.redirectLabel')}</Text><Text as="span" size="sm" tone="muted">{t('spotifySetup.redirectMissing')}</Text>
      {/if}
    </div>
  {:else if screen === 'signin' && handoff}
    <div class="copies">{@render copyRow(t('spotifySetup.handoffLabel'), setup.handoffUrl)}</div>
  {:else if screen === 'signin' && setup.redirectUri}
    <div class="copies">
      <div class="help"><Text size="sm" tone="muted">{t('spotifySetup.signInHelp')}</Text></div>
      {@render copyRow(t('spotifySetup.redirectLabel'), setup.redirectUri)}
    </div>
  {:else if screen === 'done' && !overlayStyle}
    <div class="solo"><CopySurface variant="well" text={SAMPLE} hint={t('common.copy')} copiedLabel={t('common.copied')} /></div>
  {/if}

  <SetupActions>
    {#if index === 0}
      <Button variant="ghost" onclick={onskip}>{t(onboarding ? 'spotifySetup.later' : 'spotifySetup.notNow')}</Button>
    {:else if screen !== 'done'}
      <Button variant="ghost" onclick={back} disabled={connect.busy}>{t('onboarding.back')}</Button>
    {/if}
    {#if screen === 'app'}
      <Button onclick={next} disabled={!setup.redirectUri}>{t('spotifySetup.continue')}</Button>
    {:else if screen === 'keys' && !saved}
      <Button type="submit" form={formId} busy={connect.busy}>{t('spotifySetup.connect')}</Button>
    {:else if screen === 'keys' && handoff}
      <Button onclick={next}>{t('spotifySetup.continue')}</Button>
    {:else if screen === 'keys'}
      <ButtonLink href={connectHref} disabled={connect.busy} data-sveltekit-reload>{t('spotifySetup.connect')}</ButtonLink>
    {:else if screen === 'signin' && handoff}
      <Button onclick={() => invalidateAll()}>{t('spotifySetup.handoffDone')}</Button>
    {:else if screen === 'signin'}
      <ButtonLink href={connectHref} data-sveltekit-reload>{t('spotifySetup.signInCta')}</ButtonLink>
    {:else if overlayStyle}
      <Button {busy} onclick={onfinish}>{t('overlays.addToLibrary')}</Button>
    {:else if onboarding}
      <Button onclick={onfinish}>{t('spotifySetup.continue')}</Button>
    {:else}
      <ButtonLink href="/songqueue" data-sveltekit-reload>{t('spotifySetup.settingsCta')}</ButtonLink>
    {/if}
  </SetupActions>

  {#snippet status()}
    {#if statusText || screen === 'keys'}
      <div class:key-status={screen === 'keys'}>
        {#if statusText}
          <AlertBanner id={errorId} tone="danger" flush>{statusText}</AlertBanner>
        {:else}
          <CrossfadeLine states={[{ on: saved, content: keysSaved }, { on: connect.busy, content: keysChecking }]} />
        {/if}
      </div>
    {/if}
  {/snippet}
</SetupStep>

<style>
  .instructions { min-width: 0; text-align: start; }
  .instructions .sec { padding-inline: 0; padding-block: 6px; border: 0; }
  .instructions .n { background: transparent; color: var(--bb-tan-light); font-family: var(--bb-font-mono); }
  .sec { margin: 0; }
  .sec + .sec { border-top: 1px solid rgba(var(--bb-tan-rgb), 0.08); }
  .steps { display: grid; gap: 10px; padding: 18px 24px; list-style: none; }
  .step { display: grid; grid-template-columns: 20px minmax(0, 1fr); align-items: baseline; gap: 12px; }
  .step.open { grid-template-columns: 20px minmax(0, 1fr) auto; align-items: center; }
  .n { display: inline-grid; place-items: center; width: 20px; height: 20px; border-radius: var(--bb-radius-pill); corner-shape: round; background: var(--bb-elev-2); font-size: 11px; color: var(--bb-muted); }
  .keys { --field-mb: 0; display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 16px; padding: 18px 24px; }
  .copies { display: grid; grid-template-columns: 110px minmax(0, 1fr); align-items: center; gap: 8px 12px; }
  .help { grid-column: 1 / -1; }
  .solo { display: grid; justify-items: center; }
  .key-status { min-height: 78px; }
  @container setup-stage (max-width: 580px) {
    .steps, .keys { padding: 10px 12px; gap: 7px; }
    .step { gap: 8px; }
    .keys { grid-template-columns: minmax(0, 1fr); }
    .copies { grid-template-columns: minmax(0, 1fr); gap: 2px; }
  }
  @container setup-stage (max-height: 625px) {
    .steps, .keys { padding: 6px 8px; gap: 5px; }
    .steps :global(.instruction) { display: grid; align-items: center; height: 32px; line-height: 1.2; }
    .copies { grid-template-columns: 29% minmax(0, 1fr); gap: 4px 6px; }
    .copies :global(.copy-label) { font-size: 11px; line-height: 1.2; }
  }
  @container setup-stage (max-height: 480px) {
    .keys { grid-template-columns: repeat(2, minmax(0, 1fr)); }
  }
</style>
