<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import SetupActions from '@bagel/ui/svelte/SetupActions.svelte';
  import '@bagel/kit/styles/ui-console.css';
  import { onMount, untrack } from 'svelte';
  import { MediaQuery } from 'svelte/reactivity';
  import { router } from '@inertiajs/svelte';
  import { page } from '$app/state';
  import { goto, onNavigate, pushState, replaceState } from '$app/navigation';
  import { enhance, type SubmitFunction } from '$app/forms';
  import { prefersReducedMotion } from '@bagel/ui/lib/motion-query';
  import AlertBanner from '@bagel/ui/svelte/AlertBanner.svelte';
  import Bolota from '@bagel/ui/svelte/Bolota.svelte';
  import Brand from '@bagel/ui/svelte/Brand.svelte';
  import Button from '@bagel/ui/svelte/Button.svelte';
  import CopySurface from '@bagel/ui/svelte/CopySurface.svelte';
  import Icon from '@bagel/ui/svelte/Icon.svelte';
  import LanguageSwitcher from '@bagel/ui/svelte/LanguageSwitcher.svelte';
  import PhaseProgress from '@bagel/ui/svelte/PhaseProgress.svelte';
  import RadioGroup from '@bagel/ui/svelte/RadioGroup.svelte';
  import SetupStage from '@bagel/ui/svelte/SetupStage.svelte';
  import SetupStep from '@bagel/ui/svelte/SetupStep.svelte';
  import Tag from '@bagel/ui/svelte/Tag.svelte';
  import Text from '@bagel/ui/svelte/Text.svelte';
  import { getI18n } from '@bagel/kit/i18n/context';
  import { LOCALES, ensureCatalog, translate, type Locale } from '@bagel/kit/i18n';
  import { localeFlag, SITE_LOGO } from '@bagel/kit/site-links';
  import { actionPayload, failureText } from '@bagel/kit';
  import ConsentChoice from '#lib/components/ConsentChoice.svelte';
  import TermsStep from '#lib/components/TermsStep.svelte';
  import WelcomeScenery from '#lib/components/welcome/WelcomeScenery.svelte';
  import Completion from '#lib/components/welcome/Completion.svelte';
  import ImportWizard from '#lib/components/welcome/ImportWizard.svelte';
  import LinkAccountStep from '#lib/components/welcome/LinkAccountStep.svelte';
  import SpotifySteps from '#lib/components/spotify/SpotifySteps.svelte';
  import { spotifyFeedback, type SpotifyScreen } from '#lib/components/spotify/spotify-setup';
  import { FEATURE_KEYS, PHASE_LABELS, SETUPS, STEP_LABELS, featureOf, flowSteps, parseTour, type Setup } from '#lib/components/welcome/onboarding-flow';
  import { boardItem } from '#lib/board-storage';
  import { SETUP_FEATURES, isLinkFeature, type SetupFeature } from '#lib/onboarding-features';
  import type { ReplayConfig } from '#lib/session-replay';

  let data = $props();

  let locale = $state<Locale>(getI18n().locale);
  const tr = (key: string, params?: Record<string, string | number>) => translate(locale, key, params);

  const MOD_COMMAND = '/mod ItsBagelBot';
  const tour = untrack(() => boardItem('bb-welcome-tour', data.board));
  const UNANSWERED = new Set(['emails', 'improve']);
  const SETUP_KEYS = Object.freeze({ 'start-new': 'New', integrate: 'Integrate', import: 'Import', quiet: 'Quiet' });

  const importRequested = page.url.searchParams.get('import') === '1';
  const askTerms = untrack(() => !data.accepted);
  const askReplay = untrack(() => data.askReplay);
  const askEmails = untrack(() => data.askEmails);
  let importLink = $state(importRequested);
  let setup = $state<Setup>(importRequested ? 'import' : 'start-new');
  let picked = $state<SetupFeature[]>([]);
  let done = $state<SetupFeature[]>([]);
  let skipped = $state<SetupFeature[]>([]);
  const selectedFeatures = $derived(SETUP_FEATURES.filter((feature) => picked.includes(feature)));
  const isReady = (feature: SetupFeature) => done.includes(feature) || (feature === 'songqueue' && data.spotify.connected);
  const completed = $derived(selectedFeatures.filter(isReady));
  let stepId = $state(importRequested ? 'type' : 'hello');
  let dir = $state(1);
  let instant = $state(false);
  let consentSaved = $state(!askTerms);
  let chosenReplay = $state<ReplayConfig | null>(null);
  let leaving = $state(false);
  let saving = $state(false);
  let setupSaved = $state(false);
  let showCompletion = $state(false);
  let saveError = $state('');
  let destination = $state('/');
  let finishForm = $state<HTMLFormElement | null>(null);
  let sequenceKey = $state(0);

  const steps = $derived(flowSteps({ askTerms, askEmails, askReplay, setup, picked }));
  const index = $derived(Math.max(0, steps.findIndex((s) => s.id === stepId)));
  const current = $derived(steps[index]);
  const isLastStep = $derived(index === steps.length - 1);
  const progressSteps = $derived(steps.map((s) => ({ label: tr(STEP_LABELS[s.id]), phase: tr(PHASE_LABELS[s.phase]) })));
  const skippedSteps = $derived(steps.flatMap((s, i) => (skipped.includes(featureOf(s.id) as SetupFeature) ? [i] : [])));
  const wantsImport = $derived(page.state.importing ?? importLink);
  const importActive = $derived(consentSaved && wantsImport);
  const replay = $derived(data.replay ?? chosenReplay);
  const terse = new MediaQuery('(max-width: 560px), (max-height: 700px)');
  const narrow = new MediaQuery('(max-width: 760px)');

  const FACES: Record<string, string> = { hello: 'happy', features: 'curious', finish: 'proud' };
  const face = $derived(FACES[current.id] ?? (featureOf(current.id) ? 'attentive' : 'curious'));

  const setupOptions = $derived(
    SETUPS.map((id) => ({ value: id, label: tr(`onboarding.choice${SETUP_KEYS[id]}Title`), description: tr(`onboarding.choice${SETUP_KEYS[id]}Body`) }))
  );
  const featureOptions = $derived(
    SETUP_FEATURES.map((id) => ({ value: id, label: tr(FEATURE_KEYS[id].title), description: tr(FEATURE_KEYS[id].body) }))
  );
  const langOptions = $derived(
    LOCALES.map((code) => ({ code, label: code.toUpperCase(), title: page.data.localeNames?.[code] ?? code, flag: localeFlag(code), current: code === locale }))
  );
  const spotifySetup = $derived({
    app: data.spotify.app,
    redirectUri: data.spotify.redirectUri,
    handoffUrl: '',
    ...spotifyFeedback(data.spotify.errorSlug, tr)
  });

  function go(id: string) {
    const to = steps.findIndex((s) => s.id === id);
    if (to < 0 || leaving) return;
    dir = to >= index ? 1 : -1;
    stepId = id;
    sequenceKey += 1;
  }
  const spotifyTarget = (id: string) => (id.startsWith('spotify:') && data.spotify.connected ? 'spotify:done' : id);
  const next = () => go(spotifyTarget(steps[Math.min(index + 1, steps.length - 1)].id));
  const back = () => go(steps[Math.max(index - 1, 0)].id);

  const EXIT_MS = 640;
  function leave(then: () => void) {
    leaving = true;
    setTimeout(then, prefersReducedMotion() ? 0 : EXIT_MS);
  }
  function complete() {
    tour.remove();
    showCompletion = true;
  }

  function afterFeature(feature: SetupFeature) {
    const following = steps[steps.findLastIndex((s) => featureOf(s.id) === feature) + 1];
    if (following) go(following.id);
    else leave(complete);
  }
  function skipFeature(feature: SetupFeature) {
    if (!skipped.includes(feature)) skipped = [...skipped, feature];
    done = done.filter((f) => f !== feature);
    afterFeature(feature);
  }
  function finishFeature(feature: SetupFeature) {
    if (!done.includes(feature)) done = [...done, feature];
    skipped = skipped.filter((f) => f !== feature);
    afterFeature(feature);
  }

  function saveTour() {
    tour.write(JSON.stringify({ step: stepId, setup, picked, done, skipped, setupSaved, locale }));
  }

  function readTour() {
    try {
      return parseTour(tour.read());
    } catch {
      return null;
    }
  }

  function resumeStep(step: string): string {
    if (!consentSaved) return 'hello';
    const pending = steps.findIndex((s) => UNANSWERED.has(s.id));
    if (pending >= 0 && steps.findIndex((s) => s.id === step) > pending) return steps[pending].id;
    if (step.startsWith('spotify:') && !setupSaved) return 'finish';
    if (step === 'spotify:signin' && spotifySetup.invalidClient) return spotifyTarget('spotify:keys');
    return spotifyTarget(step);
  }

  function restoreTour() {
    const saved = readTour();
    if (!saved) return;
    instant = true;
    setup = saved.setup;
    picked = saved.picked;
    done = saved.done;
    skipped = saved.skipped;
    setupSaved = saved.setupSaved;
    stepId = resumeStep(saved.step);
    if (saved.locale !== locale) void applyLocale(saved.locale);
    requestAnimationFrame(() => requestAnimationFrame(() => (instant = false)));
  }

  let tourReady = $state(false);
  $effect(() => {
    if (tourReady && !leaving) saveTour();
  });

  onMount(() => {
    if (importRequested && !consentSaved) {
      importLink = false;
      stepId = 'consent';
    }
    if (!importRequested) restoreTour();
    if (page.url.search && !importLink) router.replace({ url: '/welcome', preserveState: true, preserveScroll: true });
    tourReady = true;
  });

  async function applyLocale(l: Locale) {
    await ensureCatalog(l);
    locale = l;
    document.documentElement.lang = l;
  }

  async function setLang(l: Locale) {
    if (l === locale) return;
    await applyLocale(l);
    const body = new FormData();
    body.set('to', l);
    body.set('next', '/welcome');
    fetch('/lang', { method: 'POST', body }).catch(() => {});
  }

  function onConsentSaved() {
    consentSaved = true;
    next();
  }

  function onReplaySaved(saved: Record<string, unknown> | undefined) {
    chosenReplay = (saved?.replay as ReplayConfig | null | undefined) ?? null;
    next();
  }

  function startImport() {
    setup = 'import';
    pushState('/welcome?import=1', { importing: true });
  }

  function returnFromImport() {
    importLink = false;
    replaceState('/welcome', {});
    setup = 'import';
    dir = -1;
    stepId = 'type';
  }

  function finish() {
    if (saving) return;
    saveError = '';
    saving = true;
    const submit = () => finishForm?.requestSubmit();
    if (isLastStep) leave(submit);
    else submit();
  }

  const bootLocale = getI18n().locale;
  const VEIL_MS = 420;
  let veiled = $state(false);
  function exitTo(to: string) {
    tour.remove();
    if (locale === bootLocale) {
      goto(to);
      return;
    }
    veiled = true;
    setTimeout(() => location.assign(to), prefersReducedMotion() ? 0 : VEIL_MS);
  }
  onNavigate((navigation) => {
    if (!document.startViewTransition || prefersReducedMotion()) return;
    return new Promise((resolve) => {
      document.startViewTransition(async () => {
        resolve();
        await navigation.complete;
      });
    });
  });

  const finishSubmit: SubmitFunction = () => async ({ result }) => {
    if (result.type !== 'redirect') {
      saving = false;
      leaving = false;
      saveError = failureText(result, tr('onboarding.saveError'));
      return;
    }
    destination = result.location;
    if (isLastStep) return complete();
    saving = false;
    setupSaved = true;
    next();
  };

  function summaryKey(feature: SetupFeature): string {
    if (completed.includes(feature)) return 'onboarding.summaryReady';
    return feature === 'songqueue' ? 'onboarding.summaryNext' : 'onboarding.summaryLater';
  }

  let headingEl = $state<HTMLHeadingElement | null>(null);
  let settled = false;
  $effect(() => {
    if (stepId && settled) headingEl?.focus({ preventScroll: true });
    settled = true;
  });

  const spotifyScreen = $derived(current.id.slice('spotify:'.length) as SpotifyScreen);
  const linkFeature = $derived(current.id.slice('link:'.length));
</script>

<svelte:head>
  <title>{tr('onboarding.title')} · ItsBagelBot</title>
  <meta name="robots" content="noindex, nofollow" />
</svelte:head>

<div class="welcome">
{#if importActive}
  <ImportWizard board={data.board} onback={returnFromImport} onexit={exitTo} {locale} />
{:else}
<SetupStage label={tr('onboarding.title')} hero={current.id === 'hello'} {leaving} orbs={false}>
  {#snippet backdrop()}<WelcomeScenery />{/snippet}
  {#snippet start()}<Brand title="ItsBagelBot" sub={tr('common.console')} logoSrc={SITE_LOGO.standard} logoAlt="" size="md" />{/snippet}
  {#snippet progress()}
    <PhaseProgress
      steps={progressSteps}
      current={index}
      skipped={skippedSteps}
      label={tr('onboarding.progress')}
      position={(step, n, total) => tr('onboarding.phasePosition', { step, n, total })}
    />
  {/snippet}
  {#snippet trail()}<LanguageSwitcher label={tr('lang.switchAria')} options={langOptions} onSelect={(code) => setLang(code as Locale)} />{/snippet}
  {#snippet art()}
    <Bolota name={data.name} size={240} active follow={current.id === 'hello'} cycle={false} expression={leaving ? 'proud' : face} sequence={leaving ? 'burst' : 'entrance'} {sequenceKey} sequenceFor={1100} sequenceHold={240} />
  {/snippet}

  {#key current.id}
    {#if current.id === 'hello'}
      <SetupStep class="nr-mask" kicker={tr('onboarding.title')} title={tr('onboarding.heroTitle', { name: data.name })} body={tr('onboarding.heroBody', { login: data.login })} {dir} {instant} bind:heading={headingEl}>
        <SetupActions>
          <Button variant="primary" onclick={next}>{tr('onboarding.heroCta')}</Button>
        </SetupActions>
        <form class="switch" method="POST" action="/auth/logout">
          <Text as="span" size="sm" tone="muted">{tr('onboarding.notYourChannel')}</Text>
          <Button variant="ghost" size="sm" type="submit">{tr('onboarding.switchAccount')}</Button>
        </form>
      </SetupStep>
    {:else if current.id === 'consent' && data.consent}
      <TermsStep {...data.consent} kicker={tr('onboarding.phaseBasics')} {locale} action="?/consent" onback={back} onaccepted={onConsentSaved} {dir} {instant} bind:heading={headingEl} />
    {:else if current.id === 'emails'}
      <ConsentChoice topic="emails" action="?/marketing" {locale} kicker={tr('onboarding.phaseBasics')} {dir} {instant} bind:heading={headingEl} onsaved={next} />
    {:else if current.id === 'improve'}
      <ConsentChoice topic="improve" action="?/replay" {locale} kicker={tr('onboarding.phaseBasics')} {dir} {instant} bind:heading={headingEl} onsaved={onReplaySaved} />
    {:else if current.id === 'type'}
      <SetupStep kicker={tr('onboarding.phaseBasics')} title={tr('onboarding.choiceTitle')} body={tr('onboarding.choiceBody')} {dir} {instant} bind:heading={headingEl}>
        <RadioGroup variant="cards" tone="go" cols={2} terse={terse.current} name="setup" label={tr('onboarding.choiceTitle')} bind:value={setup} options={setupOptions}>
          {#snippet leading(option)}
            {#if option.value === 'start-new'}<Tag tone="success" contain class="bb-fit-box"><bb-fit>{tr('onboarding.recommended')}</bb-fit></Tag>{/if}
          {/snippet}
        </RadioGroup>
        <SetupActions>
          <Button variant="ghost" onclick={back}>{tr('onboarding.back')}</Button>
          {#if setup === 'import'}
            <Button onclick={startImport}>{tr('onboarding.choiceImportCta')}</Button>
          {:else}
            <Button onclick={next}>{tr('spotifySetup.continue')}</Button>
          {/if}
        </SetupActions>
      </SetupStep>
    {:else if current.id === 'features'}
      <SetupStep kicker={tr('onboarding.phaseFeatures')} title={tr('onboarding.featuresTitle')} body={tr('onboarding.featuresBody')} {dir} {instant} bind:heading={headingEl}>
        <RadioGroup variant="cards" tone="go" multiple cols={narrow.current ? 1 : 3} terse={terse.current} name="features" label={tr('onboarding.featuresTitle')} value="" bind:values={picked} options={featureOptions} />
        <div class="more"><Text size="sm" tone="muted">{tr('onboarding.featuresMore')}</Text></div>
        <SetupActions>
          <Button variant="ghost" onclick={back}>{tr('onboarding.back')}</Button>
          <Button onclick={next}>{picked.length ? tr('onboarding.setUpCount', { n: picked.length }) : tr('onboarding.skipForNow')}</Button>
        </SetupActions>
      </SetupStep>
    {:else if isLinkFeature(linkFeature)}
      <LinkAccountStep feature={linkFeature} {dir} {locale} onback={back} onlinked={() => finishFeature(linkFeature)} onskip={() => skipFeature(linkFeature)} />
    {:else if current.id.startsWith('spotify:')}
      <SpotifySteps
        mode="onboarding"
        screen={spotifyScreen}
        {dir}
        setup={spotifySetup}
        {locale}
        onmove={(screen) => go(`spotify:${screen}`)}
        onskip={() => skipFeature('songqueue')}
        onfinish={() => finishFeature('songqueue')}
      />
    {:else}
      <SetupStep kicker={tr('onboarding.phaseDone')} title={tr('onboarding.finishTitle')} body={tr('onboarding.finishBody')} {dir} {instant} bind:heading={headingEl}>
        <ul class="summary">
          <li class="item"><Icon name="check" size={14} /><Text as="span" size="sm">{tr(`onboarding.choice${SETUP_KEYS[setup]}Title`)}</Text><span></span></li>
          {#each selectedFeatures as feature (feature)}
            <li class="item" class:later={!completed.includes(feature)}>
              <Icon name={completed.includes(feature) ? 'check' : 'clock'} size={14} />
              <Text as="span" size="sm">{tr(FEATURE_KEYS[feature].title)}</Text>
              <Text as="span" size="xs" tone="muted">{tr(summaryKey(feature))}</Text>
            </li>
          {/each}
        </ul>
        <div class="modrow">
          <Text as="span" size="xs" tone="muted">{tr('onboarding.modHint')}</Text>
          <CopySurface variant="well" text={MOD_COMMAND} hint={tr('common.copy')} copiedLabel={tr('common.copied')} legacyFallback />
        </div>
        <SetupActions>
          <Button variant="ghost" onclick={back} disabled={saving}>{tr('onboarding.back')}</Button>
          <Button tone="success" onclick={finish} busy={saving}>{tr('onboarding.finishCta')}</Button>
        </SetupActions>
        {#snippet status()}{#if saveError}<AlertBanner tone="danger" flush>{saveError}</AlertBanner>{/if}{/snippet}
      </SetupStep>
    {/if}
  {/key}
</SetupStage>

{#if showCompletion}
  <Completion label={tr('onboarding.done')} oncomplete={() => exitTo(destination)} />
{/if}

<form method="POST" action="?/done" use:enhance={finishSubmit} bind:this={finishForm} hidden>
  <input type="hidden" name="preset" value={setup} />
  {#each completed as feature (feature)}<input type="hidden" name="feature" value={feature} />{/each}
</form>
{/if}
</div>

{#if replay}
  {#await import('#lib/components/SessionReplay.svelte') then { default: SessionReplay }}
    <SessionReplay config={replay} />
  {/await}
{/if}

{#if veiled}<div class="veil" aria-hidden="true"></div>{/if}

<style>
  .welcome {
    --bb-muted: var(--bb-muted-light);
    --bb-row-tint-rgb: var(--bb-white-rgb);
  }
  .switch { display: flex; flex-wrap: wrap; align-items: center; justify-content: center; gap: 4px 8px; }
  .more { display: flex; justify-content: center; text-align: center; }
  .summary { display: grid; gap: 8px; margin: 0 auto; padding: 0; list-style: none; width: min(100%, 360px); }
  .item { display: grid; grid-template-columns: auto minmax(0, 1fr) auto; align-items: center; gap: 10px; color: var(--bb-green-glow); }
  .item > :last-child { justify-self: end; }
  .item.later { color: var(--bb-muted); }
  .modrow { display: grid; justify-items: center; gap: 6px; }
  .veil {
    position: fixed;
    inset: 0;
    z-index: var(--bb-z-overlay);
    background: var(--bb-bg-0);
    animation: veil-in var(--bb-dur-base) var(--bb-ease-out-expo) both;
  }
  @keyframes veil-in { from { opacity: 0; } }
  :global(::view-transition-old(root)),
  :global(::view-transition-new(root)) {
    animation-duration: var(--bb-dur-slow);
    animation-timing-function: var(--bb-ease-out-expo);
  }
  @media (prefers-reduced-motion: reduce) {
    .veil { animation: none; }
  }
</style>
