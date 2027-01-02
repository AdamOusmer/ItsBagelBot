<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import { goto } from '$app/navigation';
  import { getI18n } from '@bagel/kit/i18n/context';
  import Bolota from '@bagel/ui/svelte/Bolota.svelte';
  import WelcomeScenery from '../welcome/WelcomeScenery.svelte';
  import SetupIllustration from '@bagel/ui/drawings/SetupIllustration.svelte';
  import RecordArt from '@bagel/ui/drawings/RecordArt.svelte';
  import PhaseProgress from '@bagel/ui/svelte/PhaseProgress.svelte';
  import SetupStage from '@bagel/ui/svelte/SetupStage.svelte';
  import TextLink from '@bagel/ui/svelte/TextLink.svelte';
  import SetupAskAi from '../shared/SetupAskAi.svelte';
  import SpotifySteps from './SpotifySteps.svelte';
  import { SPOTIFY_RAIL_KEYS, SPOTIFY_SCREENS, type SpotifyScreen, type SpotifySetupData } from './spotify-setup';

  let { name, setup, connected, overlay }: { overlay?: { style: string; busy: boolean; finish: () => void }; name: string; setup: SpotifySetupData; connected: boolean } = $props();
  const i18n = getI18n();
  const { t } = i18n;

  const back = $derived(overlay ? '/overlays/browse/spotify' : '/modules');
  const PHASES = Object.freeze({
    app: 'spotifySetup.phaseApp',
    keys: 'spotifySetup.phaseApp',
    signin: 'spotifySetup.phaseConnect',
    done: 'spotifySetup.phaseTest'
  });

  function firstScreen(): SpotifyScreen {
    if (connected) return 'done';
    if (setup.invalidClient) return 'keys';
    return setup.app.present ? 'signin' : 'app';
  }

  // svelte-ignore state_referenced_locally
  let screen = $state<SpotifyScreen>(firstScreen());
  let dir = $state(1);
  const index = $derived(SPOTIFY_SCREENS.indexOf(screen));
  const steps = $derived(SPOTIFY_SCREENS.map((s) => overlay && s === 'done' ? { label: t('common.done'), phase: t('common.done') } : ({ label: t(SPOTIFY_RAIL_KEYS[s]), phase: t(PHASES[s]) })));
  const face = $derived(setup.error ? 'attentive' : screen === 'done' ? 'proud' : 'curious');

  function move(to: SpotifyScreen) {
    dir = SPOTIFY_SCREENS.indexOf(to) >= index ? 1 : -1;
    screen = to;
  }
</script>

<SetupStage label={t('spotify.connection.connectTitle')} orbs={false} class="bb-canvas-fill">
  {#snippet backdrop()}<WelcomeScenery />{/snippet}
  {#snippet start()}<TextLink variant="quiet" icon="arrowLeft" href={back} label={overlay ? 'Spotify' : t('spotify.back')} />{/snippet}
  {#snippet progress()}
    <PhaseProgress
      {steps}
      current={index}
      label={t('onboarding.progress')}
      position={(step, n, total) => t('onboarding.phasePosition', { step, n, total })}
    />
  {/snippet}
  {#snippet art()}
    {#if screen === 'app' && !setup.error}
      <SetupIllustration><RecordArt /></SetupIllustration>
    {:else}
      <Bolota {name} size={240} active cycle={false} expression={face} sequence="entrance" sequenceKey={index} sequenceFor={1100} sequenceHold={240} />
    {/if}
  {/snippet}
  {#snippet aside()}
    {#if screen !== 'done'}<SetupAskAi feature="spotify" step={steps[index].label} stepIndex={index} error={setup.error} redirectUri={setup.redirectUri} />{/if}
  {/snippet}
  {#key screen}
    <SpotifySteps mode="standalone" overlayStyle={overlay?.style} busy={overlay?.busy} {screen} {dir} {setup} locale={i18n.locale} onmove={move} onskip={() => goto(back)} onfinish={overlay?.finish ?? (() => goto('/songqueue'))} />
  {/key}
</SetupStage>
