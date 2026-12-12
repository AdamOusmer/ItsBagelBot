<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import { goto } from '$app/navigation';
  import { getI18n } from '@bagel/kit/i18n/context';
  import Bolota from '@bagel/ui/svelte/Bolota.svelte';
  import PhaseProgress from '@bagel/ui/svelte/PhaseProgress.svelte';
  import SetupStage from '@bagel/ui/svelte/SetupStage.svelte';
  import TextLink from '@bagel/ui/svelte/TextLink.svelte';
  import SetupAskAi from '../shared/SetupAskAi.svelte';
  import SpotifySteps from './SpotifySteps.svelte';
  import { SPOTIFY_RAIL_KEYS, SPOTIFY_SCREENS, type SpotifyScreen, type SpotifySetupData } from './spotify-setup';

  let { name, setup, connected, onAppSaved }: {
    name: string;
    setup: SpotifySetupData;
    connected: boolean;
    onAppSaved: (clientId: string) => void;
  } = $props();
  const i18n = getI18n();
  const { t } = i18n;

  const PHASES = Object.freeze({
    app: 'spotifySetup.phaseApp',
    keys: 'spotifySetup.phaseApp',
    signin: 'spotifySetup.phaseConnect',
    done: 'spotifySetup.phaseTest'
  });

  function firstScreen(): SpotifyScreen {
    if (connected) return 'done';
    return setup.app.present ? 'signin' : 'app';
  }

  // svelte-ignore state_referenced_locally
  let screen = $state<SpotifyScreen>(firstScreen());
  let dir = $state(1);
  const index = $derived(SPOTIFY_SCREENS.indexOf(screen));
  const steps = $derived(SPOTIFY_SCREENS.map((s) => ({ label: t(SPOTIFY_RAIL_KEYS[s]), phase: t(PHASES[s]) })));
  const face = $derived(setup.error ? 'attentive' : screen === 'done' ? 'proud' : 'curious');

  function move(to: SpotifyScreen) {
    dir = SPOTIFY_SCREENS.indexOf(to) >= index ? 1 : -1;
    screen = to;
  }
</script>

<SetupStage label={t('spotify.connection.connectTitle')} style="--setup-stage-offset: 76px" orbs={false} class="bb-canvas-fill">
  {#snippet start()}<TextLink variant="quiet" icon="arrowLeft" href="/modules" label={t('spotify.back')} />{/snippet}
  {#snippet progress()}
    <PhaseProgress
      {steps}
      current={index}
      label={t('onboarding.progress')}
      position={(step, n, total) => t('onboarding.phasePosition', { step, n, total })}
    />
  {/snippet}
  {#snippet art()}
    <Bolota {name} size={240} active follow cycle={false} expression={face} sequence="entrance" sequenceKey={index} sequenceFor={1100} sequenceHold={240} />
  {/snippet}
  {#snippet aside()}
    {#if screen !== 'done'}<SetupAskAi feature="spotify" step={steps[index].label} stepIndex={index} error={setup.error} redirectUri={setup.redirectUri} />{/if}
  {/snippet}
  {#key screen}
    <SpotifySteps mode="standalone" {screen} {dir} {setup} locale={i18n.locale} onmove={move} {onAppSaved} onskip={() => goto('/modules')} onfinish={() => goto('/songqueue')} />
  {/key}
</SetupStage>
