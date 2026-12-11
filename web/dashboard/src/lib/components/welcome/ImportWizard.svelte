<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import { onMount, tick, untrack } from 'svelte';
  import { MediaQuery } from 'svelte/reactivity';
  import { page } from '$app/state';
  import { translate, translateList, type Locale } from '@bagel/kit/i18n';
  import { lateralFly, TRAVEL_IN, TRAVEL_OUT } from '#lib/scene-motion';
  import Brand from '@bagel/ui/svelte/Brand.svelte';
  import SetupStage from '@bagel/ui/svelte/SetupStage.svelte';
  import VisuallyHidden from '@bagel/ui/svelte/VisuallyHidden.svelte';
  import Completion from '#lib/components/welcome/Completion.svelte';
  import ImportAlert from '#lib/import/ImportAlert.svelte';
  import ImportFailed from '#lib/import/ImportFailed.svelte';
  import ImportGroup from '#lib/import/ImportGroup.svelte';
  import ImportRow from '#lib/import/ImportRow.svelte';
  import ImportTimerChips from '#lib/import/ImportTimerChips.svelte';
  import ImportSkipped from '#lib/import/ImportSkipped.svelte';
  import ImportApplied from '#lib/import/ImportApplied.svelte';
  import ImportAudit from '#lib/import/ImportAudit.svelte';
  import ImportCommitBar from '#lib/import/ImportCommitBar.svelte';
  import ImportSourcePicker from '#lib/import/ImportSourcePicker.svelte';
  import ImportSteps from '#lib/import/ImportSteps.svelte';
  import { ImportSession } from '#lib/import/session.svelte';
  import {
    clearSnapshot,
    loadSnapshot,
    retainedSnapshot,
    retainSnapshot,
    saveSelection,
    saveSnapshot
  } from '#lib/import/persist';
  import { deserialize } from '$app/forms';
  import AlertBanner from '@bagel/ui/svelte/AlertBanner.svelte';
  import Button from '@bagel/ui/svelte/Button.svelte';
  import ButtonLink from '@bagel/ui/svelte/ButtonLink.svelte';
  import Card from '@bagel/ui/svelte/Card.svelte';
  import Checkbox from '@bagel/ui/svelte/Checkbox.svelte';
  import ConfirmDialog from '@bagel/ui/svelte/ConfirmDialog.svelte';
  import Eyebrow from '@bagel/ui/svelte/Eyebrow.svelte';
  import FileDrop from '@bagel/ui/svelte/FileDrop.svelte';
  import Heading from '@bagel/ui/svelte/Heading.svelte';
  import Icon from '@bagel/ui/svelte/Icon.svelte';
  import Input from '@bagel/ui/svelte/Input.svelte';
  import IconTile from '@bagel/ui/svelte/IconTile.svelte';
  import MarkBadge from '@bagel/ui/svelte/MarkBadge.svelte';
  import Tag from '@bagel/ui/svelte/Tag.svelte';
  import Text from '@bagel/ui/svelte/Text.svelte';
  import TextLink from '@bagel/ui/svelte/TextLink.svelte';
  import Textarea from '@bagel/ui/svelte/Textarea.svelte';
  import { PermBadge, actionPayload } from '@bagel/kit';
  import Bolota from '@bagel/ui/svelte/Bolota.svelte';
  import {
    IMPORT_STRATEGIES,
    isImportSource,
    type ImportSourceStrategy,
    type InputSpec
  } from '@bagel/kit/importer/strategy';
  import type { ImportSource } from '@bagel/kit';

  let { onback, onexit, locale }: { onback: (welcomeStep: number) => void; onexit: (to: string) => void; locale: Locale } = $props();
  const t = (key: string, params?: Record<string, string | number>) => translate(locale, key, params);
  const importText = (text: string, params?: Record<string, string | number>) => translate(locale, `import.${text}`, params);
  const rowText = { cannotImport: (m: string) => t('import.cannotImport', { m }), alreadyExists: () => t('import.alreadyExists') };

  const BEFORE_IMPORT = $derived([
    t('onboarding.consentTitle'),
    t('onboarding.step1Title'),
    t('onboarding.langTitle'),
    t('onboarding.choiceTitle')
  ]);
  const STAGES = $derived([
    t('onboardingImport.stagePick'),
    t('onboardingImport.stageConnect'),
    t('onboardingImport.stageCommands'),
    t('onboardingImport.stageExtras'),
    t('onboardingImport.stageReview'),
    t('onboardingImport.stageDone')
  ]);

  type Step = 'pick' | 'instructions' | 'commands' | 'extras' | 'review' | 'done';
  const ORDER: Step[] = ['pick', 'instructions', 'commands', 'extras', 'review', 'done'];
  const PREVIEW_STEPS = ORDER.slice(ORDER.indexOf('commands'));

  const session = new ImportSession();
  session.configure({ t: importText, isConnected: () => sourceConnected, onPosting: () => play('entrance') });
  const resumed = retainedSnapshot();
  if (resumed) session.restore(resumed);
  applyDeepLink();

  const step = $derived(session.stage as Step);

  function deepLinkSource(): ImportSource | '' {
    const q = page.url.searchParams.get('source') ?? '';
    if (!isImportSource(q)) return '';
    return IMPORT_STRATEGIES[q].available ? q : '';
  }

  function applyDeepLink() {
    const linked = deepLinkSource();
    if (!linked) return;
    if (session.source !== linked) {
      session.reset();
      session.choose(linked);
      session.stage = 'instructions';
    }
    session.previewError = deepLinkError();
  }

  function deepLinkError(): string {
    const e = page.url.searchParams.get('e');
    const spec = session.source ? IMPORT_STRATEGIES[session.source].input : null;
    if (!e || spec?.kind !== 'oauth') return '';
    const key = spec.errorParams[e];
    return key ? importText(key) : '';
  }

  const source = $derived(session.source);
  const strategy = $derived<ImportSourceStrategy | null>(source ? IMPORT_STRATEGIES[source] : null);
  const inputSpec = $derived<InputSpec | null>(strategy?.input ?? null);

  const connected = $derived((page.data.connected ?? {}) as Partial<Record<ImportSource, boolean>>);
  const sourceConnected = $derived(source ? connected[source] === true : false);
  let finishError = $state('');
  let finishing = $state(false);

  const previewResult = $derived(session.previewResult);
  const commitResult = $derived(session.commitResult);
  const submitting = $derived(session.submitting);
  const previewError = $derived(session.previewError);
  const commitError = $derived(session.commitError);
  const uploadFile = $derived(session.uploadFile);

  const unnumbered = (s: string) => s.replace(/^\s*\d+\s*·\s*/, '');
  const stepIndex = $derived(ORDER.indexOf(step));
  const journeyStep = $derived(BEFORE_IMPORT.length + stepIndex);
  const journeySteps = $derived([...BEFORE_IMPORT, ...STAGES].map((label) => ({ label })));
  const maxRailStep = $derived(stepIndex);
  const stepAnnouncement = $derived(
    t('onboarding.stepAnnounce', {
      n: journeyStep + 1,
      total: journeySteps.length,
      label: journeySteps[journeyStep]?.label ?? ''
    })
  );

  let leaveTarget = $state<number | null>(null);
  const hasInput = $derived(!!session.credential || !!session.uploadFile);
  const hasDraft = $derived(session.hasProgress || hasInput);
  const showsPreview = $derived(PREVIEW_STEPS.includes(step) && step !== 'done');

  function selectRail(i: number) {
    if (i < BEFORE_IMPORT.length) {
      if (hasDraft) leaveTarget = i;
      else onback(i + 1);
      return;
    }
    const target = ORDER[i - BEFORE_IMPORT.length];
    if (railReachable(target)) goStep(target);
  }

  function railReachable(target: Step): boolean {
    const index = ORDER.indexOf(target);
    if (index > maxRailStep) return false;
    if (!PREVIEW_STEPS.includes(target)) return true;
    const canReturnToDone = target === 'done' && !!commitResult;
    return !!previewResult || canReturnToDone;
  }

  function confirmLeave() {
    const target = leaveTarget;
    leaveTarget = null;
    if (target !== null) onback(target + 1);
  }

  const compact = new MediaQuery('(max-width: 760px), (max-height: 760px)');
  const phone = new MediaQuery('max-width: 560px');
  const cardPad = $derived(compact.current ? '--card-pad: 16px' : undefined);

  let dir = $state(1);
  const sceneIn = (node: Element) => lateralFly(node, { x: dir * TRAVEL_IN, duration: 720, delay: 140 });
  const sceneOut = (node: Element) => lateralFly(node, { x: -dir * TRAVEL_OUT, duration: 360 });

  type Sequence = 'entrance' | 'burst' | 'orbit' | 'comet';
  const STAGE_FACE: Record<Step, string> = {
    pick: 'curious',
    instructions: 'attentive',
    commands: 'excited',
    extras: 'happy',
    review: 'attentive',
    done: 'proud'
  };
  let sequence = $state<Sequence>('entrance');
  let sequenceKey = $state(0);
  let reaction = $state<string | null>(null);
  let hover = $state<string | null>(null);
  let reactionTimer: ReturnType<typeof setTimeout> | null = null;
  const idleExpression = $derived(hover ?? STAGE_FACE[step]);
  const expression = $derived(reaction ?? idleExpression);
  function play(seq: Sequence) {
    sequence = seq;
    sequenceKey += 1;
  }
  function react(face: string, ms: number) {
    reaction = face;
    if (reactionTimer) clearTimeout(reactionTimer);
    reactionTimer = setTimeout(() => (reaction = null), ms);
  }

  function goStep(target: Step) {
    if (target === step) return;
    dir = ORDER.indexOf(target) > stepIndex ? 1 : -1;
    hover = null;
    session.stage = target;
    play('entrance');
  }

  let sceneEl = $state<HTMLElement | null>(null);
  let focusedStep: Step | null = null;
  let hydrated = false;
  let finished = false;

  function focusHeading() {
    const heading = sceneEl?.querySelector<HTMLElement>('h2');
    if (!heading) return;
    heading.tabIndex = -1;
    heading.focus({ preventScroll: true });
  }

  $effect(() => {
    const current = step;
    if (focusedStep === null || current === focusedStep) {
      focusedStep = current;
      return;
    }
    focusedStep = current;
    tick().then(focusHeading);
  });

  $effect(() => {
    session.stage;
    session.source;
    session.previewResult;
    session.commitResult;
    if (hydrated) untrack(() => saveSnapshot(session.snapshot()));
  });

  $effect(() => {
    const snap = { selected: session.selected, overwrite: session.overwrite };
    if (hydrated) saveSelection(snap);
  });

  onMount(() => {
    if (!resumed) {
      const saved = loadSnapshot(ORDER);
      if (saved) session.restore(saved);
      applyDeepLink();
    }
    focusedStep = session.stage as Step;
    hydrated = true;
    return () => {
      if (reactionTimer) clearTimeout(reactionTimer);
      if (!finished) retainSnapshot(session.snapshot());
    };
  });

  const TILES_STAGGER = '--stagger-duration: 640ms; --stagger-step: 70ms; --stagger-max: 1s; --bb-reveal-side: 1; --bb-reveal-shift: 22px; --stagger-delay: 320ms; --choice-min-h: 176px';
  const APPLIED_STAGGER = '--stagger-duration: 640ms; --stagger-step: 70ms; --stagger-max: 1s; --bb-reveal-side: 1; --bb-reveal-shift: 22px; --stagger-delay: 520ms';

  function hoverTile(target: EventTarget | null) {
    const tile = target instanceof Element ? target.closest('label') : null;
    hover = tile && !tile.querySelector('input:disabled') ? 'excited' : null;
  }

  function choose(value: string) {
    if (!isImportSource(value)) return;
    session.choose(value);
    react('excited', 1400);
    goStep('instructions');
  }

  function reset() {
    goStep('pick');
    session.reset();
  }

  const reviewHint = $derived.by(() => {
    if (!strategy) return '';
    let s = t('import.reviewHint', { source: strategy.label, stats: session.statsLine });
    if (session.fatalCount > 0) s += ' ' + t('import.fatalSuffix', { n: session.fatalCount });
    return s;
  });

  function normalizeName(n: string): string {
    return n.trim().replace(/^!/, '').trim().toLowerCase();
  }

  const instrSteps = $derived.by(() => {
    const key = strategy?.i18n.instr;
    return key ? translateList(locale, `import.${key}`) : [];
  });

  async function runPreview() {
    const result = await session.runPreview();
    if (result === 'failed') react('attentive', 2400);
    if (result !== 'ok') return;
    react('proud', 1800);
    goStep(hasCommands ? 'commands' : 'extras');
  }

  const hasCommands = $derived(!!previewResult?.manifest?.commands?.length);
  const nextStep = $derived(ORDER[stepIndex + 1]);
  const prevStep = $derived.by(() => {
    const prev = ORDER[stepIndex - 1];
    return prev === 'commands' && !hasCommands ? ORDER[stepIndex - 2] : prev;
  });

  function backFromInstructions() {
    if (submitting) session.cancel();
    else goStep(prevStep);
  }

  function backFromReview() {
    if (submitting) session.cancel();
    else reset();
  }

  async function runCommit() {
    const result = await session.runCommit();
    if (result === 'failed') react('attentive', 2400);
    if (result !== 'ok') return;
    react('love', 2200);
    goStep('done');
    play('burst');
  }

  let showCompletion = $state(false);
  let finishSaved: Promise<boolean> = Promise.resolve(false);
  let finishDestination = '/';

  function finishOnboarding(to: string) {
    if (finishing) return;
    finishing = true;
    finishDestination = to;
    finishError = '';
    react('proud', 4000);
    play('burst');
    finishSaved = saveFinish();
    showCompletion = true;
  }

  async function saveFinish(): Promise<boolean> {
    try {
      const res = await fetch('/welcome?/finishImport', { method: 'POST', body: new URLSearchParams() });
      const result = deserialize(await res.text());
      if (result.type === 'success' && actionPayload(result)?.ok) return true;
    } catch {
    }
    finishFailed(t('onboardingImport.saveFailed'));
    return false;
  }

  function finishFailed(message: string) {
    finishError = message;
    showCompletion = false;
    finishing = false;
    react('attentive', 2400);
  }

  async function afterCompletion() {
    if (!(await finishSaved)) return;
    finished = true;
    clearSnapshot();
    onexit(finishDestination);
  }

  function pickFile(f: File | null | undefined) {
    const result = session.pickFile(f, inputSpec);
    if (result === 'rejected') react('attentive', 2400);
    if (result === 'picked') react('happy', 1600);
  }
</script>

<svelte:head><title>{t('onboardingImport.pageTitle')} · ItsBagelBot</title><meta name="robots" content="noindex, nofollow" /></svelte:head>
<SetupStage
  label={t('onboardingImport.pageTitle')}
  steps={journeySteps}
  current={journeyStep}
  maxStep={journeyStep}
  stepLabel={t('onboarding.stepOf', { n: journeyStep + 1, total: journeySteps.length })}
  onSelect={selectRail}
  wide
  fill
  leaving={showCompletion}
  class="welcome-import"
  orbs={false}
>
  {#snippet start()}<Brand title="ItsBagelBot" sub={t('common.console')} logoSrc="/logo.png" logoAlt="" size="md" />{/snippet}
  {#snippet art()}
    <Bolota name={page.data.name ?? 'ItsBagelBot'} size={240} active follow cycle={false} {expression} {sequence} {sequenceKey} sequenceFor={1000} sequenceHold={200} />
  {/snippet}
    <div class="flow">
  {#key step}
  <div class="scene" bind:this={sceneEl} in:sceneIn out:sceneOut>

  {#if step === 'pick'}
    <Card style={cardPad}>
      <div class="step-title"><Heading level={6} as="h2">{unnumbered(t('import.stepPick'))}</Heading></div>
      <div class="hint"><Text size="sm" tone="muted">{t('import.pickHint')}</Text></div>

      <ImportSourcePicker
        {locale}
        {source}
        label={unnumbered(t('import.stepPick'))}
        onchoose={choose}
        min="220px"
        cols={phone.current ? 2 : undefined}
        terse={compact.current}
        staggered
        style={TILES_STAGGER}
        onpointerover={(e: PointerEvent) => hoverTile(e.target)}
        onpointerleave={() => (hover = null)}
      />
      <div class="actions">
        <Button variant="ghost" type="button" onclick={() => onback(4)}>{t('onboarding.back')}</Button>
      </div>
    </Card>
  {:else if step === 'instructions' && source}
    {@const st = IMPORT_STRATEGIES[source]}
    {@const spec = st.input}
    <Card style={cardPad}>
      <div class="instr-head">
        <IconTile>{st.initials}</IconTile>
        <Heading level={6} as="h2">{unnumbered(t('import.stepInstructions', { source: st.label }))}</Heading>
      </div>
      <div class="hint"><Text size="sm" tone="muted">{t('import.instrHint', { source: st.label })}</Text></div>

      <ImportSteps items={instrSteps} />

      {#if spec.kind === 'text'}
        {#if spec.linkHref && spec.linkLabel}
          <div class="instr-link">
            <Text size="sm"><TextLink variant="inline" href={spec.linkHref} external>{importText(spec.linkLabel)}</TextLink></Text>
          </div>
        {/if}
        <div class="cred">
          {#if spec.secret}
            <Textarea
              rows={3}
              fill
              mono
              placeholder={spec.placeholder}
              bind:value={session.credential}
              spellcheck="false"
              autocomplete="off"
              autocapitalize="off"
              aria-label={importText(spec.i18n.field)}
            />
          {:else}
            <Input
              fill
              mono
              placeholder={spec.placeholder}
              bind:value={session.credential}
              maxlength={spec.maxLen}
              spellcheck="false"
              autocomplete="off"
              autocapitalize="off"
              aria-label={importText(spec.i18n.field)}
            />
          {/if}
          {#if spec.i18n.hint}
            <div class="hint"><Text size="sm" tone="muted">{@html importText(spec.i18n.hint)}</Text></div>
          {/if}
        </div>
      {:else if spec.kind === 'oauth'}
        <div class="cred">
          {#if sourceConnected}
            <Tag tone="live" mark="solid" role="status">{importText(spec.i18n.connected)}</Tag>
          {:else}
            <ButtonLink href={`${spec.connectPath}?return=welcome`} variant="primary">
              {importText(spec.i18n.cta)}
            </ButtonLink>
          {/if}
          <div class="hint"><Text size="sm" tone="muted">{importText(spec.i18n.scopeHint)}</Text></div>
        </div>
      {:else}
        <FileDrop
          label={t('import.dropHint')}
          accept={spec.accept}
          file={uploadFile}
          onFileChange={pickFile}
          onDragChange={(over) => (hover = over ? 'surprised' : null)}
        />
      {/if}

      {#if previewError}<AlertBanner>{previewError}</AlertBanner>{/if}

      <form
        class="actions"
        onsubmit={(e) => {
          e.preventDefault();
          runPreview();
        }}
      >
        <div class="actions-row">
          <Button variant="ghost" type="button" onclick={backFromInstructions}
            >{submitting ? t('common.cancel') : t('import.back')}</Button
          >
          <Button type="submit" variant="primary" busy={submitting}>
            {t('import.continueCta')}
          </Button>
        </div>
      </form>
    </Card>
  {:else if showsPreview && previewResult?.manifest}
    {#if step === 'review'}
    <Card style={cardPad}>
      <div class="step-title"><Heading level={6} as="h2">{unnumbered(t('import.reviewTitle'))}</Heading></div>
      <div class="hint"><Text size="sm" tone="muted">{reviewHint}</Text></div>

      <div class="review-bar">
        {#each session.statChips as c (c)}<Tag tone="quiet">{c}</Tag>{/each}
        <span class="review-spacer"></span>
        <span class="review-select">
          <Button type="button" variant="ghost" size="sm" onclick={() => session.setAll(true)}>{t('import.selectAll')}</Button>
          <Button type="button" variant="ghost" size="sm" onclick={() => session.setAll(false)}>{t('import.selectNone')}</Button>
        </span>
      </div>
    </Card>
    {:else}
      <div class="category-head">
        <Eyebrow>{step === 'commands' ? t('onboardingImport.commandsEyebrow') : t('onboardingImport.extrasEyebrow')}</Eyebrow>
        <div class="category-title"><Heading level={compact.current ? 4 : 2} as="h2">{step === 'commands' ? t('onboardingImport.commandsTitle') : t('onboardingImport.extrasTitle')}</Heading></div>
        <Text tone="muted">{step === 'commands' ? t('onboardingImport.commandsBody') : t('onboardingImport.extrasBody')}</Text>
      </div>
      {#if step === 'extras'}
        <AlertBanner tone="warning" role="note" variant="callout"><b>{t('onboardingImport.modulesTitle')}</b>{t('onboardingImport.modulesBody')}</AlertBanner>
      {/if}
    {/if}

      {#each session.manifestLevelDiags as d (d.code + d.message)}
        <AlertBanner tone="warning" role="status">{d.message}</AlertBanner>
      {/each}

      {#if session.anyCollisions}
        <AlertBanner tone="danger" role="note" stack>
          <span class="conflict-lines">{@html t('import.conflictsNote', { n: previewResult.collisions?.length ?? 0 })}</span>
          {#snippet actions()}
            <span class="overwrite-toggle">
              <Checkbox bind:checked={session.overwrite} name="overwrite" value="on">{t('import.overwriteToggle')}</Checkbox>
            </span>
          {/snippet}
        </AlertBanner>
      {/if}

      {#if step === 'commands' && previewResult.manifest.commands?.length}
        <ImportGroup title={t('import.hCommands')} count={previewResult.manifest.commands.length}>
          <ul class="rows">
            {#each previewResult.manifest.commands as c, i (c.name)}
              <ImportRow {session} text={rowText} kind="commands" index={i} label={`!${c.name}`} collided={session.collidedCommands.has(normalizeName(c.name))}>
                {#snippet body()}
                  <Text as="span" size="sm" tone="muted">{c.responses?.join(' / ')}</Text>
                {/snippet}
                {#snippet chips()}
                  {#if c.permission && c.permission !== 'everyone'}<PermBadge perm={c.permission} />{/if}
                  {#if c.cooldown_seconds}<Tag tone="bare">{t('import.cooldownChip', { n: c.cooldown_seconds })}</Tag>{/if}
                  {#if c.user_cooldown_seconds}<Tag tone="bare">{t('import.userCooldownChip', { n: c.user_cooldown_seconds })}</Tag>{/if}
                  {#each c.aliases ?? [] as a (a)}<Tag bare literal>!{a}</Tag>{/each}
                {/snippet}
              </ImportRow>
            {/each}
          </ul>
        </ImportGroup>
      {/if}

      {#if step === 'extras' && previewResult.manifest.timers?.length}
        <ImportGroup title={t('import.hTimers')} count={previewResult.manifest.timers.length}>
          <ul class="rows">
            {#each previewResult.manifest.timers as tm, i (tm.message)}
              <ImportRow {session} text={rowText} kind="timers" index={i} ariaLabel={tm.message}>
                {#snippet body()}
                  <Text as="span" size="sm" tone="muted">{tm.message}</Text>
                {/snippet}
                {#snippet chips()}
                  <ImportTimerChips timer={tm} {locale} />
                {/snippet}
              </ImportRow>
            {/each}
          </ul>
        </ImportGroup>
      {/if}

      {#if step === 'extras' && previewResult.manifest.triggers?.length}
        <ImportGroup title={t('import.hTriggers')} count={previewResult.manifest.triggers.length}>
          <ul class="rows">
            {#each previewResult.manifest.triggers as tg, i (tg.phrase)}
              <ImportRow {session} text={rowText} kind="triggers" index={i} label={tg.phrase}>
                {#snippet body()}
                  <Text as="span" size="sm" tone="muted">{tg.response}</Text>
                {/snippet}
              </ImportRow>
            {/each}
          </ul>
        </ImportGroup>
      {/if}

      {#if step === 'extras' && previewResult.manifest.quotes?.length}
        <ImportGroup title={t('import.hQuotes')} count={previewResult.manifest.quotes.length}>
          <div class="group-note"><Text size="sm" tone="muted">{t('import.quotesAll', { n: previewResult.manifest.quotes.length })}</Text></div>
        </ImportGroup>
      {/if}

      {#if commitError}<ImportAlert message={commitError} />{/if}

      {#if step === 'review'}
      <ImportCommitBar
        line={session.selectionLine}
        {submitting}
        cancelLabel={submitting ? t('common.cancel') : t('import.startOver')}
        submitLabel={t('import.importNow')}
        oncancel={backFromReview}
        oncommit={runCommit}
      />
      {:else}
        <div class="category-actions">
          <Button variant="ghost" type="button" onclick={() => goStep(prevStep)}>{t('import.back')}</Button>
          <Button variant="primary" type="button" onclick={() => goStep(nextStep)}>{t('onboardingImport.continue')}</Button>
        </div>
      {/if}
  {:else if step === 'done'}
    <Card style={cardPad}>
      <span class="done-seal" aria-hidden="true"><MarkBadge tone="success" size="sm"><Icon name="check" size={22} /></MarkBadge></span>
      <div class="step-title"><Heading level={6} as="h2">{unnumbered(t('import.doneTitle'))}</Heading></div>
      {#if commitResult}
        <div class="hint">
          <Text size="sm" tone="muted">
            {t('import.doneLine', {
              c: commitResult.applied.commands,
              tm: commitResult.applied.timers,
              tg: commitResult.applied.triggers,
              q: commitResult.applied.quotes
            })}
          </Text>
        </div>
        <ImportSkipped skipped={commitResult.skipped} {locale} />
        <ImportFailed
          failed={commitResult.failed}
          retryCount={session.retryCount}
          submitting={session.submitting}
          onRetry={() => session.runRetry()}
          {locale}
        />
        {#if commitError}<ImportAlert message={commitError} />{/if}
        <ImportApplied tiles={session.appliedTiles} inline={compact.current} staggered style={APPLIED_STAGGER} />
        {#each commitResult.diagnostics ?? [] as d (d.code + d.message)}
          <AlertBanner tone={d.severity === 'error' ? 'danger' : 'warning'} role="status">{d.message}</AlertBanner>
        {/each}
      {:else}
        <div class="hint"><Text size="sm" tone="muted">{t('import.nothingApplied')}</Text></div>
      {/if}
      <div class="actions actions-row done-actions">
        <Button onclick={() => finishOnboarding('/')} busy={finishing} tone="success">{t('onboardingImport.dashboard')}</Button>
        <Button variant="ghost" onclick={() => finishOnboarding('/commands')} disabled={finishing}>{t('import.reviewCommands')}</Button>
        <Button variant="ghost" onclick={reset} disabled={finishing}>{t('import.importAnother')}</Button>
      </div>
      {#if finishError}<ImportAlert message={finishError} />{/if}
      {#if commitResult?.audit_id}
        <ImportAudit text={t('import.auditFoot', { n: commitResult.audit_id })} />
      {/if}
    </Card>
  {/if}
  </div>
  {/key}
    </div>
</SetupStage>
<VisuallyHidden as="p" role="status">{stepAnnouncement}</VisuallyHidden>
<ConfirmDialog
  open={leaveTarget !== null}
  title={t('import.leaveTitle')}
  body={t('import.leaveBody')}
  confirmLabel={t('common.leave')}
  cancelLabel={t('import.leaveStay')}
  onCancel={() => (leaveTarget = null)}
  onConfirm={confirmLeave}
/>
{#if showCompletion}<Completion label={t('onboardingImport.stageDone')} oncomplete={afterCompletion} />{/if}

<style>
  .category-head {
    padding: 26px 30px;
    border-radius: var(--bb-radius-md);
    background: var(--bb-elev-1);
    box-shadow: var(--bb-depth-1);
  }
  .category-title { margin-bottom: 12px; }
  .category-actions {
    display: flex;
    align-items: center;
    justify-content: flex-end;
    gap: 8px;
    padding-top: 8px;
  }

  .step-title { margin-bottom: 6px; }
  .hint { margin: 0 0 12px; }

  .flow {
    min-width: 0;
    min-height: 0;
    display: grid;
    align-content: start;
    overflow-y: auto;
    overscroll-behavior: contain;
    scrollbar-gutter: stable;
  }
  .scene {
    grid-area: 1 / 1;
    min-width: 0;
    display: flex;
    flex-direction: column;
    gap: 20px;
  }
  .instr-link { margin: 0 0 16px; }
  .cred {
    display: flex;
    flex-direction: column;
    align-items: flex-start;
    gap: 8px;
    margin-bottom: 6px;
  }

  .done-actions { flex-wrap: wrap; min-height: 44px; }
  .actions {
    margin-top: 20px;
  }
  .actions-row {
    display: flex;
    align-items: center;
    gap: 8px;
    justify-content: flex-end;
  }

  .rows {
    list-style: none;
    margin: 0;
    padding: 0;
    display: flex;
    flex-direction: column;
    gap: 8px;
  }

  .conflict-lines { display: grid; gap: 8px; }
  .overwrite-toggle {
    display: inline-flex;
    align-items: center;
    gap: 8px;
    --bb-check-align: center;
    white-space: nowrap;
  }

  .instr-head {
    display: flex;
    align-items: center;
    gap: 12px;
    margin-bottom: 16px;
  }

  .review-bar {
    display: flex;
    flex-wrap: wrap;
    gap: 8px;
    align-items: center;
  }
  .review-spacer {
    flex: 1;
  }
  .review-select {
    display: flex;
    align-items: center;
    gap: 8px;
    margin-left: auto;
  }

  .group-note {
    padding: 16px 22px;
  }

  .done-seal {
    display: inline-flex;
    margin-bottom: 16px;
    animation: seal-in var(--bb-dur-slow) var(--bb-ease-out-expo) 360ms both;
  }

  @media (max-width: 760px), (max-height: 760px) {
    .scene { gap: 12px; }
    .actions { margin-top: 12px; }
    .hint { margin-bottom: 8px; }
    .done-seal { margin-bottom: 6px; }
    .category-head { padding: 16px 18px; }
    .category-title { margin-bottom: 6px; }
    .category-actions {
      position: sticky;
      bottom: 0;
      z-index: 1;
      padding: 10px 0;
      background: var(--bb-bg-0);
    }
  }

  @keyframes seal-in {
    from { opacity: 0; transform: scale(.4); }
    to { opacity: 1; transform: none; }
  }

  @media (prefers-reduced-motion: reduce) {
    .done-seal { animation: none; }
  }
</style>
