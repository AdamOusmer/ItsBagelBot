<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import { tick } from 'svelte';
  import { invalidate } from '$app/navigation';
  import { enhance, type SubmitFunction } from '$app/forms';
  import { actionPayload } from '@bagel/kit';
  import { getI18n } from '@bagel/kit/i18n/context';
  import AlertBanner from '@bagel/ui/svelte/AlertBanner.svelte';
  import Badge from '@bagel/ui/svelte/Badge.svelte';
  import Button from '@bagel/ui/svelte/Button.svelte';
  import CardHead from '@bagel/ui/svelte/CardHead.svelte';
  import Field from '@bagel/ui/svelte/Field.svelte';
  import Grid from '@bagel/ui/svelte/Grid.svelte';
  import Input from '@bagel/ui/svelte/Input.svelte';
  import PageHead from '@bagel/ui/svelte/PageHead.svelte';
  import SegmentedControl from '@bagel/ui/svelte/SegmentedControl.svelte';
  import Divider from '@bagel/ui/svelte/Divider.svelte';
  import Stack from '@bagel/ui/svelte/Stack.svelte';
  import StatRow, { type Stat } from '@bagel/ui/svelte/StatRow.svelte';
  import Textarea from '@bagel/ui/svelte/Textarea.svelte';
  import TextLink from '@bagel/ui/svelte/TextLink.svelte';
  import { prefersReducedMotion } from '@bagel/ui/lib/motion-query';
  import { giveawayNotice } from '#lib/giveaway-workflow';
  import { applyStreamed } from '#lib/streamed-load';
  import {
    CAMPAIGN_BODY_MAX,
    CAMPAIGN_LOCALES,
    CAMPAIGN_NAME_MAX,
    CAMPAIGN_STATUS,
    CAMPAIGN_SUBJECT_MAX,
    contentPayload,
    dispatchedCount,
    draftContent,
    type CampaignLocale
  } from '#lib/campaign-workflow';
  import type { CampaignAudience, CampaignWire } from '#lib/wire/campaigns';
  import CampaignControls from './CampaignControls.svelte';
  import CampaignStats from './CampaignStats.svelte';

  let { campaign, audience, canApprove, result }: {
    campaign: CampaignWire;
    audience: Promise<CampaignAudience | null>;
    canApprove: boolean;
    result?: unknown;
  } = $props();

  const { t, locale: uiLocale } = getI18n();
  const number = new Intl.NumberFormat(uiLocale);
  const localeOptions = CAMPAIGN_LOCALES.map((value) => ({ value, label: value.toUpperCase() }));

  // svelte-ignore state_referenced_locally
  let name = $state(campaign.name);
  // svelte-ignore state_referenced_locally
  let content = $state(draftContent(campaign.content));
  // svelte-ignore state_referenced_locally
  let revision = $state(campaign.revision);
  let locale = $state<CampaignLocale>('en');
  let busy = $state<string>();
  let noticeEl = $state<HTMLElement>();
  let audienceCounts = $state.raw<CampaignAudience | null>();

  const editable = $derived(campaign.status === 'draft');
  const status = $derived(CAMPAIGN_STATUS[campaign.status]);
  const serialized = $derived(JSON.stringify(contentPayload(content)));
  const dirty = $derived(name !== campaign.name || serialized !== JSON.stringify(contentPayload(draftContent(campaign.content))));
  const notice = $derived(giveawayNotice(result));

  const stats = $derived<Stat[]>([
    {
      label: t('admin.campaigns.eligibleTitle'),
      value: audienceCounts === null ? '–' : audienceCounts && number.format(audienceCounts.total)
    },
    { label: t('admin.campaigns.sendSent'), value: number.format(dispatchedCount(campaign.sends ?? {})) },
    { label: t('admin.campaigns.sendDelivered'), value: number.format(campaign.sends?.delivered ?? 0) },
    { label: t('admin.campaigns.sendFailed'), value: number.format(campaign.sends?.failed ?? 0) }
  ]);

  $effect(() => applyStreamed(audience, (value) => { audienceCounts = value; }));

  const submit: SubmitFunction = ({ action, cancel }) => {
    if (busy) return cancel();
    busy = action.search.slice(2);
    return async ({ result, update }) => {
      try {
        await update({ reset: false, refreshAll: false, navigate: false });
        if (!actionPayload<{ action?: { ok?: boolean } }>(result)?.action?.ok) {
          await tick();
          noticeEl?.scrollIntoView({ block: 'nearest', behavior: prefersReducedMotion() ? 'auto' : 'smooth' });
          return;
        }
        if (busy === 'save') revision += 1;
        await invalidate('admin:campaign');
      } finally {
        busy = undefined;
      }
    };
  };
</script>

<TextLink class="back-link" variant="quiet" href="/campaigns" icon="arrowLeft" touch>{t('admin.campaigns.back')}</TextLink>

<PageHead compact>
  <em>{campaign.name}</em>
  <span class="campaign-status">
    <Badge tone={status.tone}>{t(status.label)}</Badge>
  </span>
</PageHead>

<StatRow even {stats} />

<Stack gap={5}>
  <div class="operation-notice" aria-live="polite" bind:this={noticeEl}>
    {#if notice}
      <AlertBanner tone={notice.failed ? 'danger' : 'success'} role="note" flush>{notice.text}</AlertBanner>
    {/if}
  </div>

  <CampaignControls {campaign} {dirty} {canApprove} {busy} {submit} />

  <Grid min="25rem" gap={6}>
    <section>
      <CardHead variant="list" title={t('admin.campaigns.contentTitle')} headingLevel={2} />
      <form method="POST" action="?/save" use:enhance={submit} aria-busy={busy === 'save'} style="--field-mb: 0">
        <input type="hidden" name="revision" value={revision} />
        <input type="hidden" name="content" value={serialized} />
        <Stack gap={3}>
          <Field label={t('admin.campaigns.fieldName')} fit>
            <Input fill name="name" bind:value={name} required maxlength={CAMPAIGN_NAME_MAX} readonly={!editable} />
          </Field>
          <SegmentedControl plain options={localeOptions} bind:value={locale} label={t('admin.campaigns.language')} />
          <Field label={t('admin.campaigns.fieldSubject')} fit>
            <Input fill bind:value={content[locale].subject} maxlength={CAMPAIGN_SUBJECT_MAX} readonly={!editable} />
          </Field>
          <Field label={t('admin.campaigns.fieldHtml')} fit>
            <Textarea fill bind:value={content[locale].html} rows={12} maxlength={CAMPAIGN_BODY_MAX} mono readonly={!editable} />
          </Field>
          <Field label={t('admin.campaigns.fieldText')} fit>
            <Textarea fill bind:value={content[locale].text} rows={6} maxlength={CAMPAIGN_BODY_MAX} mono readonly={!editable} />
          </Field>
          <div class="save-action">
            <Button type="submit" block busy={busy === 'save'} disabled={!editable || !dirty || Boolean(busy)}>
              <bb-fit><span data-fit>{t('admin.campaigns.save')}</span></bb-fit>
            </Button>
          </div>
        </Stack>
      </form>
    </section>

    <section class="preview-pane">
      <CardHead variant="list" title={t('admin.campaigns.previewTitle')} headingLevel={2} />
      <iframe class="preview" title={t('admin.campaigns.previewFrame')} sandbox="" referrerpolicy="no-referrer" srcdoc={content[locale].html}></iframe>
    </section>
  </Grid>

  <Divider flush />
  <CampaignStats {campaign} {audience} />
</Stack>

<style>
  :global(.back-link) {
    margin-block-end: var(--bb-space-3);
  }

  .campaign-status {
    display: inline-flex;
    vertical-align: middle;
    margin-inline-start: var(--bb-space-3);
  }

  .operation-notice { scroll-margin-top: calc(var(--bb-topbar-height) + var(--bb-space-4)); }
  .operation-notice:empty { position: absolute; }

  .save-action {
    margin-inline-start: auto;
    inline-size: min(100%, 15rem);
  }

  .preview-pane {
    display: grid;
    grid-template-rows: auto minmax(0, 1fr);
  }

  .preview {
    inline-size: 100%;
    display: block;
    block-size: 100%;
    min-block-size: 26rem;
    border: 1px solid var(--bb-border);
    border-radius: var(--bb-radius-sm);
    background: Canvas;
    color-scheme: light;
  }
</style>
