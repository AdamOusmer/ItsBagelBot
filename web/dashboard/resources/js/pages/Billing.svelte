<script lang="ts">
	// Copyright (c) 2026 Adam Ousmer. All rights reserved.
	// Proprietary. No license granted. See LICENSE.md.
  import Stack from '@bagel/ui/svelte/Stack.svelte';
  import VisuallyHidden from '@bagel/ui/svelte/VisuallyHidden.svelte';
  import AuroraLake from '#lib/components/billing/AuroraLake.svelte';
  import PlanArt from '@bagel/ui/drawings/PlanArt.svelte';
  import PageHead from '@bagel/ui/svelte/PageHead.svelte';
  import '@bagel/ui/styles/elements/collapse.css';
  import Table from '@bagel/ui/svelte/Table.svelte';
  import AlertBanner from '@bagel/ui/svelte/AlertBanner.svelte';
  import Button from '@bagel/ui/svelte/Button.svelte';
  import ConfirmDialog from '@bagel/ui/svelte/ConfirmDialog.svelte';
  import Eyebrow from '@bagel/ui/svelte/Eyebrow.svelte';
  import Field from '@bagel/ui/svelte/Field.svelte';
  import FieldError from '@bagel/ui/svelte/FieldError.svelte';
  import Icon from '@bagel/ui/svelte/Icon.svelte';
  import Input from '@bagel/ui/svelte/Input.svelte';
  import Tag from '@bagel/ui/svelte/Tag.svelte';
  import Heading from '@bagel/ui/svelte/Heading.svelte';
  import Text from '@bagel/ui/svelte/Text.svelte';
  import Textarea from '@bagel/ui/svelte/Textarea.svelte';
  import { toast } from '@bagel/ui/svelte/toast';
  import { getI18n, containsLink } from '@bagel/kit';
  import CelebrationModal from '#lib/components/billing/CelebrationModal.svelte';
  import { reseedOnChange } from '#lib/client-actions.svelte';
  import { fmtDateTime } from '@bagel/kit/format';
  import { page } from '$app/state';
  import { invalidateAll } from '$app/navigation';
  import { router } from '@inertiajs/svelte';
  import { onMount, tick } from 'svelte';
  import type { BillingState, PrizeAward } from '#lib/wire/billing';
  import { boardItem } from '#lib/board-storage';
  import { PREMIUM_MONTHLY_CAD } from '#lib/premium-price';

  let data = $props();
  const form = $derived(page.form);
  const planError = $derived(form?.gift ? undefined : form?.error);

  const i18n = getI18n();
  const { t } = i18n;

  const account = $derived(data.account as BillingState | null);
  const statusKnown = $derived(account != null);
  const prizes = $derived(
    ((data.prizes ?? []) as PrizeAward[]).filter((prize) => account?.status !== 'free' || prize.state !== 'active')
  );

  const ACTIVATION_POLL_MS = 3000;
  const ACTIVATION_WINDOW_MS = 30000;

  let awaitingActivation = $state(false);
  let refreshing = $state(false);

  async function refreshStatus() {
    refreshing = true;
    try {
      await invalidateAll();
    } finally {
      refreshing = false;
    }
  }

  const isVip = $derived(account?.status === 'vip');
  const isPaid = $derived(account?.status === 'paid' || isVip);
  const hasAgreement = $derived(!!account?.subscriptionRef);
  const staffGrant = $derived(account?.status === 'paid' && account?.source === 'admin' && !hasAgreement);
  const tebexPaid = $derived(account?.status === 'paid' && account?.source === 'tebex');
  const cancelPending = $derived(tebexPaid && account?.cancelPending === true);
  const cad = $derived(new Intl.NumberFormat(i18n.locale, { style: 'currency', currency: 'CAD', maximumFractionDigits: 0 }));
  const money = $derived(cad.format(PREMIUM_MONTHLY_CAD));
  const freeMoney = $derived(cad.format(0));
  const paidUntil = $derived(account?.expiresAt ?? null);
  const canSubscribe = $derived(statusKnown && !isPaid);
  const trialDays = $derived(Number(data.trialDays ?? 0));
  const canManage = $derived(tebexPaid || hasAgreement);
  const paymentFailed = $derived(tebexPaid && account?.paymentFailed === true);
  const statusLabel = $derived(isVip ? 'VIP' : t('billing.premium'));

  const freeFeatures = $derived([
    t('billing.freeFeat1'),
    t('billing.freeFeat2'),
    t('billing.freeFeat3')
  ]);
  const premiumFeatures = $derived([
    { icon: 'check', label: t('billing.premiumFeat1') },
    { icon: 'lanes', label: t('billing.premiumFeat2') },
    { icon: 'bolt', label: t('billing.premiumFeat3') },
    { icon: 'users', label: t('billing.premiumFeat4') },
    { icon: 'start', label: t('billing.premiumFeat5') },
    { icon: 'waveform', label: t('billing.premiumFeat6') }
  ] as const);

  let launching = $state<'monthly' | 'once' | null>(null);
  let subscribeForm = $state<HTMLFormElement | null>(null);

  let managing = $state(false);
  let resuming = $state(false);
  let cancelDialogOpen = $state(false);
  let cancelling = $state(false);
  let cancelForm = $state<HTMLFormElement | null>(null);

  let giftOpen = $state(false);
  const returnLabel = $derived(isPaid ? t('nav.billing') : t('billing.comparePlans'));
  let giftLaunching = $state(false);
  let giftRecipient = $state('');
  let giftMessage = $state('');

  const giftMessageHasLink = $derived(giftMessage.trim().length > 0 && containsLink(giftMessage));
  const giftNeedsRecipient = $derived(giftRecipient.trim().length === 0);

  let celebrateOpen = $state(false);
  let celebrateKind = $state<'premium' | 'gift'>('premium');
  let celebrateRecipient = $state('');
  let activationSlow = $state(false);
  const activationStalled = $derived(activationSlow && !isPaid);
  const subscribeLocked = $derived(!statusKnown || data.prizeDegraded || awaitingActivation || activationStalled);
  let pendingAutostart = $state(false);

  const INTENT_KEY = 'bagel_checkout_intent';

  function stashIntent(kind: 'premium' | 'gift', recipient = '') {
    boardItem(INTENT_KEY, page.data.board).write(JSON.stringify({ kind, recipient }));
  }

  function readIntent(): { kind: 'premium' | 'gift'; recipient: string } | null {
    const intent = boardItem(INTENT_KEY, page.data.board);
    const raw = intent.read();
    intent.remove();
    if (!raw) return null;
    try {
      const parsed = JSON.parse(raw);
      return { kind: parsed.kind === 'gift' ? 'gift' : 'premium', recipient: String(parsed.recipient ?? '') };
    } catch {
      return null;
    }
  }

  const address = new URL(page.url);
  function dropParam(name: string, onFinish?: () => void) {
    address.searchParams.delete(name);
    router.replace({ url: address.pathname + address.search + address.hash, preserveState: true, preserveScroll: true, onFinish });
  }

  async function openGift() {
    giftOpen = true;
    await tick();
    document.getElementById('gift-recipient')?.focus();
  }
  function closeGift() {
    if (giftLaunching) return;
    giftOpen = false;
    document.getElementById('gift-button')?.focus();
  }
  function onSubscribeSubmit(plan: 'monthly' | 'once') {
    launching = plan;
    stashIntent('premium');
  }
  function onGiftSubmit(e: SubmitEvent) {
    if (giftMessageHasLink) {
      e.preventDefault();
      return;
    }
    giftLaunching = true;
    stashIntent('gift', giftRecipient.trim());
  }
  function openCancel() {
    cancelDialogOpen = true;
  }
  function closeCancel() {
    if (cancelling) return;
    cancelDialogOpen = false;
  }

  function prizeDate(value?: string | null): string {
    return fmtDateTime(value, '');
  }

  const PRIZE_COPY: Record<string, string> = {
    completed: 'billing.prizeCompleted',
    active: 'billing.prizeActive',
    scheduled: 'billing.prizeScheduled'
  };
  function prizeCopy(prize: PrizeAward): string {
    return t(PRIZE_COPY[prize.state] ?? 'billing.prizePending');
  }
  function confirmCancel() {
    cancelling = true;
    cancelForm?.requestSubmit();
  }

  onMount(() => {
    if (page.url.searchParams.has('from')) dropParam('from');
  });

  onMount(() => {
    pendingAutostart = Boolean(data.autostart) && page.url.searchParams.has('subscribe');
  });

  $effect(() => {
    if (!pendingAutostart || subscribeLocked) return;
    pendingAutostart = false;
    // A submit before the address is clean sends the visitor back to ?subscribe, which submits again.
    dropParam('subscribe', () => {
      if (canSubscribe && !launching) subscribeForm?.requestSubmit();
    });
  });

  function watchActivation(): () => void {
    awaitingActivation = true;
    const startedAt = Date.now();
    const timer = setInterval(async () => {
      await invalidateAll();
      if (isPaid) {
        clearInterval(timer);
        return;
      }
      if (Date.now() - startedAt < ACTIVATION_WINDOW_MS) return;
      clearInterval(timer);
      awaitingActivation = false;
      activationSlow = true;
    }, ACTIVATION_POLL_MS);
    return () => clearInterval(timer);
  }

  $effect(() => {
    if (isPaid) awaitingActivation = false;
  });

  onMount(() => {
    if (page.url.searchParams.get('checkout') !== 'complete') return;

    const intent = readIntent();
    celebrateKind = intent?.kind ?? 'premium';
    celebrateRecipient = intent?.recipient ?? '';
    celebrateOpen = true;
    dropParam('checkout');

    if (celebrateKind === 'gift' || isPaid) return;
    return watchActivation();
  });

  const fmtDate = (iso?: string | null) =>
    iso
      ? new Date(iso).toLocaleDateString(i18n.locale, { year: 'numeric', month: 'long', day: 'numeric' })
      : '';

  let checkoutToasted = false;
  $effect(() => {
    if (checkoutToasted) return;
    if (page.url.searchParams.get('checkout') !== 'cancelled') return;
    checkoutToasted = true;
    dropParam('checkout');
    toast('danger', t('billing.toastCheckoutCancelled'));
  });

  reseedOnChange(() => form, (next) => {
    if (!next) return;
    launching = null;
    giftLaunching = false;
    managing = false;
    resuming = false;
    cancelling = false;
    cancelDialogOpen = false;
    if (next.error) toast('danger', String(next.error));
    if (next.gift) {
      void openGift();
      if ('recipient' in next) giftRecipient = String(next.recipient);
      if ('message' in next) giftMessage = String(next.message);
    }
  });
</script>

<section class="screen active billing bb-canvas-fill" class:vip={isVip} aria-label={t('billing.eyebrow')}>
  <AuroraLake />
  <div class="billing-horizon">
    <div class="billing-copy">
      <PageHead compact>
        <bb-fit class="plan-heading">{isPaid ? t('billing.managePre') : t('billing.choosePre')}{t('billing.planEm')}</bb-fit>
      </PageHead>
      <p class="intro">{isPaid ? t('billing.descManage') : t('billing.descChoose')}</p>
    </div>
    <Button
      id="gift-button"
      variant="secondary"
      aria-expanded={giftOpen}
      aria-controls="gift-details"
      title={giftOpen ? returnLabel : t('billing.giftCtaHint')}
      disabled={giftLaunching}
      onclick={giftOpen ? closeGift : openGift}
    >
      {#if giftOpen}<Icon name="arrowLeft" size={16} />{/if}
      <span class="gift-long"><bb-fit>{giftOpen ? returnLabel : t('billing.giftLink')}</bb-fit></span>
      <span class="gift-short"><bb-fit>{giftOpen ? t('error.goBack') : t('billing.giftPremium')}</bb-fit></span>
    </Button>
  </div>

  <div class="billing-body">
    <div class="bb-collapse" class:is-open={giftOpen} id="gift-details" inert={!giftOpen}>
      <div>
        <section class="gift" aria-labelledby="gift-heading">
          <div class="gift-copy">
            <div class="gift-art"><PlanArt scene="gift" /></div>
            <Heading level={5} as="h2" id="gift-heading">{t('billing.giftPremium')}</Heading>
            <div class="gift-intro">{t('billing.giftModalBody')}</div>
          </div>
          <form method="POST" action="?/gift&board={page.data.board}" onsubmit={onGiftSubmit} class="gift-form">
            <Field label={t('billing.twitchUsername')}>
              <Input
                fill
                id="gift-recipient"
                name="recipient"

                placeholder={t('billing.usernamePlaceholder')}
                autocomplete="off"
                spellcheck="false"
                maxlength={26}
                bind:value={giftRecipient}
                readonly={giftLaunching}
              />
            </Field>
            <Field
              label={t('billing.messageLabel')}
              tag={t('billing.optional')}
              error={giftMessageHasLink ? t('billing.giftNoteLink') : undefined}
              errorId="gift-msg-error"
            >
              <Textarea
                fill
                name="message"

                placeholder={t('billing.messagePlaceholder')}
                maxlength={280}
                rows={3}
                invalid={giftMessageHasLink}
                bind:value={giftMessage}
                aria-describedby="gift-msg-counter{giftMessageHasLink ? ' gift-msg-error' : ''}"
                readonly={giftLaunching}
              />
              <span class="counter">
                <Text as="span" size="xs" tone={giftMessage.length >= 280 ? 'accent' : 'muted'} mono id="gift-msg-counter">{giftMessage.length}/280</Text>
              </span>
            </Field>
            {#if form?.gift && form?.error}
              <FieldError message={String(form.error)} />
            {/if}
            {#if giftNeedsRecipient && !giftLaunching}
              <Text size="xs" tone="muted" id="gift-need-recipient">{t('billing.giftNeedRecipient')}</Text>
            {/if}
            <div class="gift-actions">
              <Button variant="ghost" onclick={closeGift} disabled={giftLaunching}>{t('common.cancel')}</Button>
              <Button
                type="submit"
                variant="primary"
                busy={giftLaunching}
                disabled={giftNeedsRecipient || giftMessageHasLink}
                aria-describedby={giftNeedsRecipient ? 'gift-need-recipient' : undefined}
              >
                {t('billing.giftPremium')}
              </Button>
            </div>
          </form>
        </section>
      </div>
    </div>

    <div hidden={giftOpen}>
      {#if !statusKnown}
        <AlertBanner>
          {t('billing.degraded')}
          {#snippet actions()}
            <Button variant="secondary" busy={refreshing} onclick={refreshStatus}>{t('billing.refreshStatus')}</Button>
          {/snippet}
        </AlertBanner>
      {:else if activationStalled}
        <AlertBanner tone="warning">
          {t('billing.paymentSlowBody')}
          {#snippet actions()}
            <Button variant="secondary" busy={refreshing} onclick={refreshStatus}>{t('billing.refreshStatus')}</Button>
          {/snippet}
        </AlertBanner>
      {/if}
      {#if data.prizeDegraded}
        <AlertBanner>
          {t('billing.prizeUnavailable')}
          {#snippet actions()}
            <Button variant="secondary" busy={refreshing} onclick={refreshStatus}>{t('billing.refreshStatus')}</Button>
          {/snippet}
        </AlertBanner>
      {/if}

      {#if prizes.length}
        <section class="prize" aria-labelledby="prize-title">
          <div class="prize-card-head">
            <Stack gap={1}><Eyebrow>{t('billing.prizeTitle')}</Eyebrow><Heading level={5} as="h2" id="prize-title">{t('billing.prizeTimeline')}</Heading></Stack>
            <span class="prize-mark" aria-hidden="true"><Icon name="start" size={22} /></span>
          </div>
          <Table label={t('billing.prizeTimeline')} compact minWidth="520px">
            <tbody>
              {#each prizes as prize (prize.id)}
                <tr>
                  <th scope="row">
                    <Stack gap={1}><strong>{t('billing.prizeMonths', { n: prize.prizeMonths })}</strong><Text as="span" size="xs" tone="muted">{prizeCopy(prize)}</Text></Stack>
                  </th>
                  <td>
                    <Stack gap={1}>
                      {#if prize.confirmedStart || prize.plannedStart}<Text as="span" size="xs" tone="pale">{prizeDate(prize.confirmedStart ?? prize.plannedStart)}</Text>{/if}
                      {#if prize.confirmedEnd || prize.plannedEnd}<Text as="span" size="xs" tone="pale">{prizeDate(prize.confirmedEnd ?? prize.plannedEnd)}</Text>{/if}
                      {#if prize.billingState === 'pending' || prize.billingState === 'uncertain'}<Text as="small" size="xs" tone="warning">{t('billing.prizeBillingPending')}</Text>{/if}
                    </Stack>
                  </td>
                  <td>{#if prize.emailState === 'missing_contact'}<Text as="small" size="xs" tone="warning">{t('billing.prizeEmailMissing')}</Text>{/if}</td>
                </tr>
              {/each}
            </tbody>
          </Table>
        </section>
      {/if}

      {#if !isPaid}
        {#if canManage}
          <AlertBanner tone="warning" stack>
            {t('serverErrors.subscriptionStillRunning')}
            {#snippet actions()}
              <form method="POST" action="?/cancel&board={page.data.board}" onsubmit={() => (managing = true)}>
                <Button type="submit" variant="primary" busy={managing}>
                  <bb-fit>{t('billing.manageSubscription')}</bb-fit>
                </Button>
              </form>
            {/snippet}
          </AlertBanner>
        {/if}

        <VisuallyHidden as="h2">{t('billing.comparePlans')}</VisuallyHidden>
        <div class="plans">
          <section class="plan plan--free">
            <div class="plan-head">
              <div class="plan-summary">
                <h3 class="plan-name">{t('billing.free')}</h3>
                <p class="plan-price">
                  <span class="plan-amt">{freeMoney}</span>
                  <span class="plan-suffix">{t('billing.priceForever')}</span>
                </p>
                <span class="plan-current" role="status" aria-hidden={!statusKnown}>{awaitingActivation || activationStalled ? t('billing.activating') : t('billing.onThisPlan')}</span>
              </div>
              <PlanArt scene="free" />
            </div>
            <div class="plan-desc"><Text size="sm" tone="muted">{t('billing.freeDesc')}</Text></div>
            <ul class="benefits">
              {#each freeFeatures as feature}
                <li class="benefit"><Icon name="check" size={16} style="color:var(--bb-tier-free)" />{feature}</li>
              {/each}
            </ul>
          </section>

          <section class="plan plan--premium">
            <div class="plan-head">
              <div class="plan-summary">
                <h3 class="plan-name">{t('billing.premium')}</h3>
                <p class="plan-price">
                  <span class="plan-amt">{money}</span>
                  <span class="plan-suffix">{t('billing.perMonth')}</span>
                </p>
                {#if trialDays}
                  <span class="plan-current"><bb-fit>{t('billing.trialBadge', { days: trialDays })}</bb-fit></span>
                {:else}
                  <Text as="span" size="sm" tone="muted">{t('billing.priorityLane')}</Text>
                {/if}
              </div>
              <PlanArt scene="premium" />
            </div>
            <div class="plan-desc"><Text size="sm" tone="muted">{t('billing.premiumDesc')}</Text></div>
            {@render perks()}
            <div class="plan-actions">
              <div class="plan-buttons">
                <form method="POST" action="?/subscribe&board={page.data.board}" bind:this={subscribeForm} onsubmit={() => onSubscribeSubmit('monthly')}>
                  <input type="hidden" name="plan" value="monthly" />
                  <Button
                    type="submit"
                    variant="primary"
                    block
                    busy={launching === 'monthly'}
                    disabled={launching === 'once' || subscribeLocked}
                    aria-describedby="premium-fine"
                  >
                    <bb-fit>{trialDays ? t('billing.startTrial', { days: trialDays }) : t('billing.subscribeMonthly')}</bb-fit>
                  </Button>
                </form>
                <form method="POST" action="?/subscribe&board={page.data.board}" onsubmit={() => onSubscribeSubmit('once')}>
                  <input type="hidden" name="plan" value="once" />
                  <Button
                    type="submit"
                    variant="secondary"
                    block
                    busy={launching === 'once'}
                    disabled={launching === 'monthly' || subscribeLocked}
                    aria-describedby="premium-fine"
                  >
                    <bb-fit>{t('billing.buyOneMonth')}</bb-fit>
                  </Button>
                </form>
              </div>
              <div class="launch-note bb-collapse" role="status" class:is-open={launching !== null}>
                <div><Text size="sm" tone="accent">{launching ? t('billing.takingToCheckout') : ''}</Text></div>
              </div>
              <p class="plan-fine" id="premium-fine">{trialDays ? t('billing.trialFine', { days: trialDays }) : t('billing.premiumFine')} &middot; {t('billing.tebexNote')}</p>
            </div>
          </section>
        </div>

        <p class="oath"><Icon name="lock" size={16} />{t('billing.oath')}</p>

        {#if planError}
          <div class="form-error"><FieldError message={String(planError)} /></div>
        {/if}
      {:else}
        {#if paymentFailed}
          <AlertBanner tone="warning">
            {t('billing.paymentFailed')}
            {#snippet actions()}
              <form method="POST" action="?/cancel&board={page.data.board}" onsubmit={() => (managing = true)}>
                <Button type="submit" variant="primary" busy={managing}>{t('billing.updatePayment')}</Button>
              </form>
            {/snippet}
          </AlertBanner>
        {/if}
        <section class="membership" aria-label={statusLabel}>
          <div class="member-art">
            <PlanArt scene={isVip ? 'vip' : 'premium'} />
          </div>
          <div class="premium-hero-text" role="status">
            <Eyebrow style="color:var(--bb-muted)">{t('billing.currentPlan')}</Eyebrow>
            <h2 class="premium-title">{statusLabel}</h2>

            {#if tebexPaid}
              <p class="plan-price premium-price">
                <span class="plan-amt">{money}</span>
                <Text as="span" size="sm" tone="muted">{t('billing.perMonth')}</Text>
                {#if cancelPending && paidUntil}
                  <Tag tone="alpha">{t('billing.endsOn', { date: fmtDate(paidUntil) })}</Tag>
                {/if}
              </p>
            {/if}

            {#if isVip}
              <p class="premium-hint">{hasAgreement ? t('serverErrors.subscriptionStillRunning') : t('billing.vipHint')}</p>
            {:else if staffGrant}
              <p class="premium-hint">
                {t('billing.staffGrantHint', { until: paidUntil ? t('billing.activeUntil', { date: fmtDate(paidUntil) }) : '' })}
              </p>
            {:else if tebexPaid}
              <p class="premium-hint">
                {t('billing.tebexHint', {
                  state: cancelPending ? t('billing.cancelScheduled') : t('billing.activeThroughTebex'),
                  until: paidUntil ? t('billing.untilDate', { date: fmtDate(paidUntil) }) : ''
                })}
              </p>
            {:else}
              <p class="premium-hint">{t('billing.premiumActive', { until: paidUntil ? t('billing.untilDate', { date: fmtDate(paidUntil) }) : '' })}</p>
            {/if}
          </div>
          {#if canManage || planError}
            <div class="premium-hero-actions">
              {#if canManage}
                <div class="premium-actions-row">
                  <form method="POST" action="?/cancel&board={page.data.board}" onsubmit={() => (managing = true)}>
                    <Button type="submit" variant="primary" busy={managing} aria-describedby="manage-note">
                      <bb-fit>{t('billing.manageSubscription')}</bb-fit>
                    </Button>
                  </form>
                  {#if cancelPending}
                    <form method="POST" action="?/cancel&board={page.data.board}" onsubmit={() => (resuming = true)}>
                      <Button type="submit" variant="secondary" busy={resuming} aria-describedby="manage-note">
                        <bb-fit>{t('billing.resumeSubscription')}</bb-fit>
                      </Button>
                    </form>
                  {:else}
                    <Button variant="ghost" onclick={tebexPaid || paidUntil ? openCancel : confirmCancel} tone="danger">
                      <bb-fit>{t('billing.cancelSubscription')}</bb-fit>
                    </Button>
                  {/if}
                </div>
                <p class="premium-tiny-hint" id="manage-note">{t('billing.manageTiny')}</p>
                <p class="premium-tiny-hint">{t('billing.receiptsEmailed')}</p>
              {/if}
              {#if planError}
                <div class="form-error"><FieldError message={String(planError)} /></div>
              {/if}
            </div>
          {/if}
        </section>

        <section class="premium-includes">
          <Heading level={5} as="h2">{t('billing.premiumIncludes')}</Heading>
          {@render perks()}
        </section>
      {/if}
    </div>
  </div>
</section>

{#snippet perks()}
  <ul class="benefits" aria-label={t('billing.premiumIncludes')}>
    {#each premiumFeatures as feature}
      <li class="benefit"><Icon name={feature.icon} size={17} style="color:var(--tier)" />{feature.label}</li>
    {/each}
  </ul>
{/snippet}

<ConfirmDialog
  open={cancelDialogOpen}
  title={t('billing.cancelConfirmTitle')}
  body={paidUntil
    ? t('billing.cancelConfirmBody', { date: fmtDate(paidUntil) })
    : t('billing.cancelConfirmBodyNoDate')}
  confirmLabel={t('billing.cancelConfirmLabel')}
  cancelLabel={t('billing.keepSubscription')}
  busy={cancelling}
  onConfirm={confirmCancel}
  onCancel={closeCancel}
  tone="danger"
/>
<form method="POST" action="?/cancel&board={page.data.board}" bind:this={cancelForm} hidden></form>

<CelebrationModal
  bind:open={celebrateOpen}
  kind={celebrateKind}
  recipient={celebrateRecipient}
  {isPaid}
  {activationSlow}
/>

<style>
  .billing {
    --tier: var(--bb-tier-paid);
    --rule: 1px solid rgba(var(--bb-white-rgb), .14);
    --space: clamp(18px, 3.2svh, 44px);
    position: relative;
    isolation: isolate;
    flex: 1;
    min-width: 0;
    width: 100%;
    max-width: var(--shell-canvas-max);
    margin-inline: auto;
    display: flex;
    flex-direction: column;
    justify-content: center;
    padding: 16px var(--gutter) clamp(16px, 4svh, 60px);
    overflow-wrap: anywhere;
  }
  .billing-horizon {
    display: grid;
    grid-template-columns: minmax(0, 1fr) 242px;
    align-items: center;
    gap: 16px;
    --btn-w: 100%;
    --d: .4;
    --bb-muted: #e1e7ea;
    padding-block: var(--space);
  }
  .intro { color: var(--bb-muted); font-size: 14px; margin: 0; }
  .gift-short { display: none; }
  .billing-copy { min-width: 0; }
  .plan-heading { color: var(--bb-white); }
  .gift-long, .gift-short { min-width: 0; max-width: 100%; }
  .billing-body {
    container-type: inline-size;
    --bb-muted: #d0d1d6;
    --bb-tier-free: #95d3bf;
  }
  .billing-copy, .plan-summary, .premium-hero-text {
    text-shadow: 0 2px 6px rgba(0,0,0,.65);
  }
  .billing.vip { --tier: var(--bb-tier-vip); }

  .gift, .plans {
    display: grid;
    grid-template-columns: minmax(0, 1fr) minmax(0, 1.2fr);
    gap: var(--space);
    padding-block: var(--space);
    border-top: var(--rule);
  }
  .gift-copy, .gift-form {
    display: grid;
    align-content: start;
    min-width: 0;
    gap: 14px;
    --field-mb: 0;
  }
  .gift-art { width: min(76%, 250px); }
  .gift-intro { color: var(--bb-muted); font-size: 14px; line-height: 1.5; }
  .counter { align-self: end; }
  .gift-actions, .premium-actions-row {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 12px;
  }
  .gift-actions { justify-content: flex-end; }

  .prize { padding-block: 24px; border-top: var(--rule); }
  .prize-card-head { display: flex; justify-content: space-between; gap: 16px; margin-bottom: 16px; }
  .prize-mark { color: var(--bb-tier-paid); }

  .plans { row-gap: clamp(10px, 1.8svh, 20px); column-gap: 5cqw; }
  .plan {
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    grid-row: span 4;
    grid-template-rows: subgrid;
    align-items: start;
    min-width: 0;
  }
  .plan--free { --tier: var(--bb-tier-free); }
  .plan-name, .plan-price {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 10px;
    margin: 0;
  }
  .plan-head {
    display: grid;
    grid-template-columns: minmax(0, 1fr) min(54%, 290px);
    align-items: center;
    align-self: stretch;
    gap: 8px;
  }
  .plan-summary { display: grid; gap: 10px; align-content: start; }
  .plan-summary .plan-price { display: grid; gap: 4px; }
  .plan-name {
    color: var(--tier);
    font: 500 24px/1.15 var(--bb-font-display);
    letter-spacing: var(--bb-tracking-tight);
  }
  .plan-price { align-items: baseline; }
  .plan-amt, .premium-title {
    font: 500 clamp(40px, 5cqw, 56px)/1.05 var(--bb-font-display);
    letter-spacing: var(--bb-tracking-display);
    font-variant-numeric: tabular-nums;
    margin: 0;
  }
  .plan-current, .plan-suffix {
    font-size: var(--bb-text-sm);
    color: var(--bb-muted);
  }
  .plan-current[aria-hidden="true"] { visibility: hidden; }
  .plan-current { color: var(--tier); font-weight: 600; }
  .benefits {
    display: grid;
    gap: clamp(7px, 1.55svh, 18px);
    padding: 0;
    margin: 0;
    list-style: none;
  }
  .benefit {
    display: flex;
    align-items: center;
    gap: 12px;
    font-size: 15px;
    line-height: 1.45;
  }
  .plan-buttons {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 12px;
  }
  .launch-note { padding-top: 12px; }
  .plan-fine, .premium-tiny-hint {
    margin: 0;
    color: var(--bb-muted);
    font-size: 13px;
    line-height: 1.45;
  }
  .oath {
    display: flex;
    align-items: center;
    gap: 10px;
    padding-top: 14px;
    margin: 0;
    color: var(--bb-muted);
    font-size: var(--bb-text-sm);
    border-top: var(--rule);
  }
  .form-error { margin-top: 12px; }

  .membership {
    display: grid;
    grid-template-columns: minmax(0, 1fr) auto;
    align-items: center;
    gap: 24px var(--space);
    border-block: var(--rule);
    padding-block: var(--space);
  }
  .member-art { grid-area: 1 / 2; width: clamp(200px, 35cqw, 368px); }
  .premium-hero-text { display: grid; gap: 12px; }
  .premium-title { color: var(--tier); }
  .premium-price .plan-amt { font-size: 22px; }
  .premium-hint { margin: 0; color: var(--bb-muted); line-height: 1.55; max-width: 65ch; }
  .premium-hero-actions { grid-column: 1/-1; display: grid; gap: 4px; }
  .premium-actions-row { margin-bottom: 10px; }
  .premium-includes { padding-top: var(--space); }
  .premium-includes .benefits {
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 26px var(--space);
    margin-top: 30px;
  }
  @media (max-height: 820px) {
    .billing { --space: 16px; padding-block: 8px 16px; }
    .plan-summary { gap: 5px; }
    .plan-amt { font-size: 38px; }
    .plan-head { grid-template-columns: minmax(0,1fr) min(44%, 230px); }
    .benefits { gap: 9px; }
    .benefit { font-size: 14px; }
    .plan-fine { font-size: 12px; }
    .plans { row-gap: 12px; }
    .premium-includes .benefits { gap: 12px 22px; margin-top: 16px; }
  }
  @media (max-width: 760px) {
    .billing { padding-bottom: calc(100px + env(safe-area-inset-bottom,0px)); }
  }
  @container (max-width: 780px) {
    .intro, .plan-desc { display: none; }
    .billing-horizon { --d: 0; grid-template-columns: minmax(0,1fr) min(33cqw, 164px); gap: 8px; --btn-size: 13px; }
    .gift-long { display: none; }
    .gift-short { display: block; }
    .gift { grid-template-columns: minmax(0, 1fr); gap: 16px; }
    .gift-copy { grid-template-columns: 1fr auto; gap: 6px; }
    .gift-art { grid-area: 1/2/3; width: min(30cqw, 150px); }
    .plans { grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 16px 18px; }
    .plan { display: contents; }
    .plan-head { --art-limit: min(11svh, 120px); grid-row: 1; display: flex; flex-direction: column-reverse; justify-content: start; align-items: start; }
    .benefits { align-content: start; gap: 9px; }
    .benefit { align-items: flex-start; gap: 6px; font-size: 13px; line-height: 1.35; }
    .plan-actions { grid-column: 1/-1; }
    .plan-name { font-size: 21px; }
    .plan-amt { font-size: 32px; }
    .plan-summary { gap: 4px; }
    .plan-suffix, .plan-current, .oath { font-size: 12px; }
    .premium-includes .benefits { gap: 14px; margin-top: 14px; }
    .membership { column-gap: 10px; }
    .member-art { width: 34cqw; grid-row: 1/3; }
    .premium-hero-text { display: contents; }
    .premium-hint, .premium-price { grid-column: 1/-1; }
    .premium-title { font-size: 32px; }
    .premium-hint { font-size: 14px; }
  }
  @container (max-width: 540px) {
    .billing-horizon { padding-block: 8px; }
    .plan-fine { font-size: 12px; }
    .benefits { gap: 7px; }
    .plan-summary { gap: 3px; }
    .launch-note { padding-top: 6px; }
    .plan-head { gap: 4px; }
    .plans { padding-block: 12px; gap: 12px; }
    .plan-fine, .premium-tiny-hint { line-height: 1.35; }
    .oath { display: none; }
    .membership { gap: 12px; padding-block: 14px; }
    .premium-includes { padding-top: 14px; }
    .gift { padding-block: 12px; }
    .premium-actions-row { display: grid; grid-template-columns: repeat(2,minmax(0,1fr)); gap: 6px; --btn-w: 100%; margin-bottom: 4px; }
    .premium-tiny-hint { font-size: 11px; }
    .gift-actions { gap: 4px; }
  }
  @media (max-width: 760px) and (max-height: 760px) {
    .billing { padding-top: 2px; padding-bottom: calc(92px + env(safe-area-inset-bottom, 0px)); }
    .billing-horizon { padding-block: 4px; }
    .plan-head { --art-limit: 7.5svh; }
    .plans { padding-block: 6px; gap: 8px 12px; }
    .plan-amt { font-size: 24px; }
    .plan-name { font-size: 17px; }
    .benefits, .premium-includes .benefits { gap: 4px 10px; }
    .benefit { font-size: 12px; line-height: 1.2; gap: 4px; }
    .plans .benefits { grid-column: 1/-1; gap: 5px; }
    .plan--free .benefits { display: none; }
    .plans .benefit { font-size: 13px; line-height: 1.3; gap: 8px; }
    .plans .benefits::before { content: attr(aria-label); font-size: 14px; font-weight: 600; color: var(--tier); padding-bottom: 2px; }
    .plans .plan-head { --art-limit: 8svh; }
    .plan-fine, .premium-tiny-hint { font-size: 11px; line-height: 1.25; }
    .membership { gap: 6px; padding-block: 6px; }
    .premium-includes { padding-top: 6px; }
    .premium-includes .benefits { margin-top: 6px; }
    .premium-hint { font-size: 12px; line-height: 1.3; }
    .premium-title { font-size: 24px; }
    .premium-price .plan-amt { font-size: 16px; }
    .premium-hero-actions { gap: 2px; }
    .gift, .gift-form { gap: 6px; padding-block: 4px; }
    .gift-art { width: 74px; grid-row: 1; }
    .gift-copy { grid-template-columns: minmax(0, 1fr) 74px; }
    .gift-intro { grid-column: 1/-1; font-size: 12px; line-height: 1.3; }
  }
  @media (max-width: 355px) and (max-height: 700px) {
    .plans .benefit { font-size: 12px; gap: 6px; }
    .plans .benefits { gap: 3px; }
    .plan-head { gap: 2px; }
    .plans .plan-head { --art-limit: 6.5svh; }
    .plan-summary { gap: 1px; }
  }
</style>
