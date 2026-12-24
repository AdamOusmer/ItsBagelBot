<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import SetupActions from '@bagel/ui/svelte/SetupActions.svelte';
  import { tick } from 'svelte';
  import { enhance, type SubmitFunction } from '$app/forms';
  import { invalidateAll } from '$app/navigation';
  import { getI18n } from '@bagel/kit/i18n/context';
  import { actionPayload, type ActionOk } from '@bagel/kit';
  import Button from '@bagel/ui/svelte/Button.svelte';
  import Field from '@bagel/ui/svelte/Field.svelte';
  import Input from '@bagel/ui/svelte/Input.svelte';
  import Text from '@bagel/ui/svelte/Text.svelte';
  import TextLink from '@bagel/ui/svelte/TextLink.svelte';
  import AlertBanner from '@bagel/ui/svelte/AlertBanner.svelte';
  import Icon from '@bagel/ui/svelte/Icon.svelte';
  import Label from '@bagel/ui/svelte/Label.svelte';
  import SetupStage from '@bagel/ui/svelte/SetupStage.svelte';
  import SetupStep from '@bagel/ui/svelte/SetupStep.svelte';
  import SetupNote from '@bagel/ui/svelte/SetupNote.svelte';
  import Bolota from '@bagel/ui/svelte/Bolota.svelte';
  import WelcomeScenery from '../welcome/WelcomeScenery.svelte';
  import SetupIllustration from '@bagel/ui/drawings/SetupIllustration.svelte';
  import LightArt from '@bagel/ui/drawings/LightArt.svelte';
  import SetupAskAi from '#lib/components/shared/SetupAskAi.svelte';
  import LightsFound from '../lights/LightsFound.svelte';
  import type { LightDevices } from '../lights/lights';

  let { name, devices, onFinish }: {
    name: string; devices: LightDevices | Promise<LightDevices>; onFinish: () => void;
  } = $props();
  const { t } = getI18n();
  let step = $state(0);
  let furthest = $state(0);
  let saved = $state(false);
  const railSteps = $derived(['railNeed', 'railKey', 'railPaste', 'railLights'].map(key => ({ label: t(`goveeSetup.${key}`) })));
  const keyPath = $derived(t('govee.keyPath').split('→').map(part => part.trim().replace(/^["«»„“”]+|["«»„“”]+$/g, '').trim()));
  const titles = ['needTitle', 'keyTitle', 'pasteTitle', 'lightsTitle'];
  const bodies = ['needBody', 'keyBody', 'pasteBody', 'lightsBody'];
  const faces = ['happy', 'curious', 'attentive', 'excited'];
  let dir = $state(1);
  let sequenceKey = $state(0);
  let done = $state(false);
  let saving = $state(false);
  let saveError = $state('');
  let notice = $state('');
  const message = $derived(saveError || notice);
  const aiError = $derived(message && !['govee.keyInvalid', 'govee.keySaveFailed', 'govee.keyUnchecked'].some(key => message === t(key)) ? t('setupAi.genericError') : message);
  let hover = $state(false);
  let heading = $state<HTMLHeadingElement | null>(null);
  const maxStep = $derived(saved ? 3 : Math.min(furthest + 1, 2));
  const hero = $derived(step === 0 || done);
  async function go(target: number) {
    if (saving || done) return;
    target = Math.max(0, Math.min(target, maxStep));
    if (target === step) return;
    dir = target > step ? 1 : -1;
    step = target;
    furthest = Math.max(furthest, step);
    sequenceKey += 1;
    await tick();
    heading?.focus({ preventScroll: true });
  }
  async function finish() {
    saved = true;
    dir = 1;
    step = 3;
    furthest = 3;
    done = true;
    sequenceKey += 1;
    await tick();
    heading?.focus({ preventScroll: true });
  }
  const submit: SubmitFunction = () => {
    saving = true;
    saveError = '';
    notice = '';
    return async ({ result }) => {
      saving = false;
      const payload = actionPayload<ActionOk & { code?: string }>(result);
      if (result.type !== 'success' || payload?.ok === false) {
        saveError = payload?.code === 'key_invalid' ? t('govee.keyInvalid') : payload?.error ?? t('govee.keySaveFailed');
        return;
      }
      if (payload?.code === 'key_unchecked') notice = t('govee.keyUnchecked');
      await invalidateAll();
      await finish();
    };
  };
</script>

<SetupStage
  label={t('goveeSetup.regionLabel')}
  steps={railSteps}
  current={step}
  {maxStep}
  stepLabel={t('onboarding.stepOf', { n: step + 1, total: railSteps.length })}
  onSelect={go}
  {hero}
  orbs={false}
  class="bb-canvas-fill"
>
  {#snippet backdrop()}<WelcomeScenery />{/snippet}
  {#snippet start()}<TextLink variant="quiet" icon="arrowLeft" href="/modules" label={t('govee.back')} />{/snippet}
  {#snippet art()}
    {#if step === 0}
      <SetupIllustration active={hover}><LightArt /></SetupIllustration>
    {:else}
      <Bolota {name} size={240} active cycle={false} expression={done ? 'proud' : faces[step]}
        sequence={done ? 'burst' : 'entrance'} {sequenceKey} sequenceFor={1100} sequenceHold={240} />
    {/if}
  {/snippet}
  {#snippet aside()}
    {#if !done}<SetupAskAi feature="govee" step={railSteps[step].label} stepIndex={step} error={aiError} />{/if}
  {/snippet}
  {#snippet foot()}
    <Text as="span" size="xs" mono tone="muted">{t('goveeSetup.footer')}</Text>
  {/snippet}
  {#snippet end()}<TextLink variant="quiet" href="/modules" label={`${t('goveeSetup.later')} ↗`} />{/snippet}
  {#key `${step}-${done}`}
    <SetupStep
      compact
      kicker={`${t('goveeSetup.eyebrow')} / ${String(step + 1).padStart(2, '0')}`}
      title={t(`goveeSetup.${titles[step]}`)}
      body={t(`goveeSetup.${bodies[step]}`)}
      {dir}
      hero={done}
      bind:heading
    >
      {#if step === 0}
        <SetupNote title={t('goveeSetup.needNoteTitle')} body={t('goveeSetup.needNoteBody')}>
          {#snippet icon()}<Icon name="bulb" size={18} strokeWidth={1.7} />{/snippet}
        </SetupNote>
        <SetupActions><Button onclick={() => go(1)} onpointerenter={() => hover = true} onpointerleave={() => hover = false}>{t('goveeSetup.start')} →</Button></SetupActions>
      {:else if step === 1}
        <div class="block">
          <Label mono as="span">{t('goveeSetup.pathLabel')}</Label>
          <div class="bb-setup-row"><Text as="span" size="sm" tone="pale">{#each keyPath as part, i}{#if i > 0}<span class="path-arrow" aria-hidden="true">→</span>{/if}<strong>{part}</strong>{/each}</Text></div>
          <Text size="xs" tone="muted">{t('goveeSetup.keyEmailHint')}</Text>
          <Text size="xs" tone="muted">{t('goveeSetup.keyOlderHint')}</Text>
        </div>
        <SetupActions><Button variant="ghost" onclick={() => go(0)}>{t('onboarding.back')}</Button><Button onclick={() => go(2)}>{t('goveeSetup.haveKey')} →</Button></SetupActions>
      {:else if step === 2}
        <form method="POST" action="?/saveKey" use:enhance={submit}>
          <Field label={t('govee.keyFieldLabel')}><Input fill mono name="key" type="password" placeholder={t('govee.keyPlaceholder')} autocomplete="off" spellcheck="false" required /></Field>
          <Text size="xs" tone="muted">{t('goveeSetup.keyStored')}</Text>
          <SetupActions><Button variant="ghost" onclick={() => go(1)} disabled={saving}>{t('onboarding.back')}</Button><Button type="submit" busy={saving}>{t('goveeSetup.saveContinue')} →</Button></SetupActions>
        </form>
      {:else}
        <LightsFound brand="govee" {devices} rejectedText={t('goveeSetup.devicesKeyRejected')} {onFinish}>
          {#snippet rejectedAction()}
            <Button variant="ghost" onclick={() => { done = false; void go(2); }}>{t('goveeSetup.railPaste')}</Button>
          {/snippet}
        </LightsFound>
      {/if}
      {#snippet status()}
        {#if message}<AlertBanner tone={saveError ? 'danger' : 'warning'} flush>{message}</AlertBanner>{/if}
      {/snippet}
    </SetupStep>
  {/key}
</SetupStage>

<style>
  .block { display: grid; gap: 8px; }
  .path-arrow { color: var(--bb-muted); margin-inline: 10px; }
  form { --field-mb: 0; display: grid; gap: 14px; }
</style>
