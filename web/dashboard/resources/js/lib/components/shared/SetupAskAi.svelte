<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import VisuallyHidden from '@bagel/ui/svelte/VisuallyHidden.svelte';
  import { getI18n } from '@bagel/kit/i18n/context';
  import { copyFlash } from '@bagel/ui/lib/clipboard';
  import Button from '@bagel/ui/svelte/Button.svelte';
  import TextLink from '@bagel/ui/svelte/TextLink.svelte';

  let { feature, step, stepIndex, error = '', redirectUri = '' }: {
    feature: 'spotify' | 'govee'; step: string; stepIndex: number; error?: string; redirectUri?: string;
  } = $props();
  const uid = $props.id();
  const { t } = getI18n();
  const ORIGIN = 'https://ai.itsbagelbot.com';
  const FEATURES = { spotify: 'setupAi.featureSpotify', govee: 'setupAi.featureGovee' };
  const AIS = [
    { label: 'ChatGPT', href: 'https://chatgpt.com/' },
    { label: 'Claude', href: 'https://claude.ai/new' },
    { label: 'Gemini', href: 'https://gemini.google.com/app' }
  ];
  const url = $derived(`${ORIGIN}/${feature}/setup.md#step-${stepIndex + 1}`);
  let copied = $state(false);
  let failed = $state(false);
  const status = $derived(copied ? 'setupAi.copied' : failed ? 'setupAi.copyFailed' : 'setupAi.copy');
  function prompt() {
    const lines = [
      t('setupAi.promptIntro', { feature: t(FEATURES[feature]) }),
      t('setupAi.promptStep', { step })
    ];
    if (error) lines.push(t('setupAi.promptError', { error, url: `${ORIGIN}/${feature}/errors.md` }));
    if (redirectUri) lines.push(t('setupAi.promptRedirect', { uri: redirectUri }));
    lines.push(t('setupAi.promptGuide', { url }), t('setupAi.promptRules'), t('setupAi.promptPrivate'));
    return lines.join('\n');
  }
  async function copyPrompt() {
    failed = !(await copyFlash(prompt(), (on) => (copied = on), 2200));
  }
</script>

<div class="ask-ai">
  <VisuallyHidden id={`${uid}-description`}>{t('setupAi.description')}</VisuallyHidden>
  <Button block variant="secondary" size="sm" title={t('setupAi.description')} aria-describedby={`${uid}-description`} onclick={copyPrompt}>
    <bb-fit>{t(status)}</bb-fit>
  </Button>
  <div class="ask-ai-links">
    {#each AIS as ai (ai.href)}<TextLink variant="quiet" external href={ai.href} label={`${ai.label} ↗`} />{/each}
  </div>
</div>

<style>
  .ask-ai {
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    justify-items: center;
    align-content: start;
    gap: 6px;
    width: min(100%, 244px);
    height: 64px;
    min-width: 0;
    text-align: center;
  }
  .ask-ai-links { display: flex; align-items: center; justify-content: center; gap: 16px; }
  @media (max-width: 760px), (max-height: 700px) {
    .ask-ai { height: auto; }
    .ask-ai-links { display: none; }
  }
</style>
