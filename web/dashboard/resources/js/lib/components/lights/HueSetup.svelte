<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import { tick } from 'svelte';
  import { getI18n } from '@bagel/kit/i18n/context';
  import AlertBanner from '@bagel/ui/svelte/AlertBanner.svelte';
  import Bolota from '@bagel/ui/svelte/Bolota.svelte';
  import Button from '@bagel/ui/svelte/Button.svelte';
  import ButtonLink from '@bagel/ui/svelte/ButtonLink.svelte';
  import CopySurface from '@bagel/ui/svelte/CopySurface.svelte';
  import Icon from '@bagel/ui/svelte/Icon.svelte';
  import SetupActions from '@bagel/ui/svelte/SetupActions.svelte';
  import SetupNote from '@bagel/ui/svelte/SetupNote.svelte';
  import SetupStage from '@bagel/ui/svelte/SetupStage.svelte';
  import SetupStep from '@bagel/ui/svelte/SetupStep.svelte';
  import Text from '@bagel/ui/svelte/Text.svelte';
  import TextLink from '@bagel/ui/svelte/TextLink.svelte';
  import SetupIllustration from '@bagel/ui/drawings/SetupIllustration.svelte';
  import LightArt from '@bagel/ui/drawings/LightArt.svelte';
  import WelcomeScenery from '../welcome/WelcomeScenery.svelte';
  import LightsFound from './LightsFound.svelte';
  import type { LightDevices } from './lights';

  let { name, connected, devices, problem, handoffUrl, onFinish }: {
    name: string;
    connected: boolean;
    devices: LightDevices | Promise<LightDevices>;
    problem: string;
    handoffUrl: string;
    onFinish: () => void;
  } = $props();
  const { t } = getI18n();

  const STEPS = [
    { rail: 'goveeSetup.railNeed', title: 'goveeSetup.needTitle', body: 'hueSetup.needBody', face: 'happy' },
    { rail: 'hueSetup.railConnect', title: 'hueSetup.connectTitle', body: 'hueSetup.connectBody', face: 'curious' },
    { rail: 'goveeSetup.railLights', title: 'goveeSetup.lightsTitle', body: 'hueSetup.lightsBody', face: 'proud' }
  ] as const;

  // svelte-ignore state_referenced_locally
  let chosen = $state(problem ? 1 : 0);
  let dir = $state(1);
  let hover = $state(false);
  let heading = $state<HTMLHeadingElement | null>(null);
  const step = $derived(connected ? 2 : chosen);
  const error = $derived(step === 1 ? problem : '');
  const railSteps = $derived(STEPS.map((entry) => ({ label: t(entry.rail) })));

  async function go(target: number) {
    if (connected || target === step || target > 1) return;
    dir = target > step ? 1 : -1;
    chosen = target;
    await tick();
    heading?.focus({ preventScroll: true });
  }
</script>

<SetupStage
  label={t('hueSetup.regionLabel')}
  steps={railSteps}
  current={step}
  maxStep={connected ? 2 : 1}
  stepLabel={t('onboarding.stepOf', { n: step + 1, total: railSteps.length })}
  onSelect={go}
  hero={step !== 1}
  orbs={false}
  class="bb-canvas-fill"
>
  {#snippet backdrop()}<WelcomeScenery />{/snippet}
  {#snippet start()}<TextLink variant="quiet" icon="arrowLeft" href="/modules" label={t('govee.back')} />{/snippet}
  {#snippet art()}
    {#if step === 0}
      <SetupIllustration active={hover}><LightArt /></SetupIllustration>
    {:else}
      <Bolota {name} size={240} active cycle={false} expression={error ? 'attentive' : STEPS[step].face}
        sequence={connected ? 'burst' : 'entrance'} sequenceKey={step} sequenceFor={1100} sequenceHold={240} />
    {/if}
  {/snippet}
  {#snippet foot()}
    <Text as="span" size="xs" mono tone="muted">{t('goveeSetup.footer')}</Text>
  {/snippet}
  {#snippet end()}<TextLink variant="quiet" href="/modules" label={`${t('goveeSetup.later')} ↗`} />{/snippet}
  {#key step}
    <SetupStep
      compact
      kicker={`${t('hueSetup.eyebrow')} / ${String(step + 1).padStart(2, '0')}`}
      title={t(STEPS[step].title)}
      body={t(STEPS[step].body)}
      {dir}
      hero={connected}
      bind:heading
    >
      {#if step === 0}
        <SetupNote title={t('goveeSetup.needNoteTitle')} body={t('hueSetup.needNoteBody')}>
          {#snippet icon()}<Icon name="bulb" size={18} strokeWidth={1.7} />{/snippet}
        </SetupNote>
        <SetupActions><Button onclick={() => go(1)} onpointerenter={() => hover = true} onpointerleave={() => hover = false}>{t('hueSetup.start')} →</Button></SetupActions>
      {:else if step === 1}
        {#if handoffUrl}
          <div class="handoff">
            <Text size="sm">{t('hue.handoff')}</Text>
            <CopySurface variant="well" wrap text={handoffUrl} hint={t('common.copy')} copiedLabel={t('common.copied')} />
          </div>
          <SetupActions><Button variant="ghost" onclick={() => go(0)}>{t('onboarding.back')}</Button></SetupActions>
        {:else}
          <Text size="xs" tone="muted">{t('hueSetup.connectStored')}</Text>
          <SetupActions>
            <Button variant="ghost" onclick={() => go(0)}>{t('onboarding.back')}</Button>
            <ButtonLink href="/hue/connect" data-sveltekit-reload>{t('hueSetup.connectCta')} →</ButtonLink>
          </SetupActions>
        {/if}
      {:else}
        <LightsFound brand="hue" {devices} rejectedText={t('hue.devicesKeyRejected')} {onFinish}>
          {#snippet rejectedAction()}
            {#if !handoffUrl}<ButtonLink variant="ghost" href="/hue/connect" data-sveltekit-reload>{t('hue.reconnect')}</ButtonLink>{/if}
          {/snippet}
        </LightsFound>
      {/if}
      {#snippet status()}
        {#if error}<AlertBanner tone="danger" flush>{error}</AlertBanner>{/if}
      {/snippet}
    </SetupStep>
  {/key}
</SetupStage>

<style>
  .handoff { display: grid; gap: 8px; min-width: 0; }
</style>
