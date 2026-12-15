<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import { getI18n } from '@bagel/kit';
  import lake from '@bagel/kit/components/billing/lake.svg?url';
  import Button from '@bagel/ui/svelte/Button.svelte';
  import Heading from '@bagel/ui/svelte/Heading.svelte';
  import Modal from '@bagel/ui/svelte/Modal.svelte';
  import Spinner from '@bagel/ui/svelte/Spinner.svelte';
  import Text from '@bagel/ui/svelte/Text.svelte';
  import PlanArt from '@bagel/ui/drawings/PlanArt.svelte';

  let {
    open = $bindable(false),
    kind,
    recipient,
    isPaid,
    activationSlow
  }: {
    open: boolean;
    kind: 'premium' | 'gift';
    recipient: string;
    isPaid: boolean;
    activationSlow: boolean;
  } = $props();

  const { t } = getI18n();
  const descriptionId = $props.id();
  const gift = $derived(kind === 'gift');
  const complete = $derived(gift || isPaid);
  const status = $derived.by(() => {
    if (gift) return { label: t('billing.giftSent'), body: t('billing.giftSentBody'), action: t('common.done') };
    if (isPaid) return { label: t('billing.premiumActivated'), body: t('billing.premiumActivatedBody'), action: t('billing.explorePremium') };
    if (activationSlow) return { label: t('billing.paymentReceived'), body: t('billing.paymentSlowBody'), action: t('common.gotIt') };
    return { label: t('billing.paymentReceivedTitle'), body: t('billing.paymentReceivedBody'), action: t('common.gotIt') };
  });
</script>

<Modal bind:open label={status.label} describedBy={descriptionId}>
  <div class="celebration" class:complete>
    <div class="sky" aria-hidden="true">
      <div class="aurora"></div>
      <img class="lake" src={lake} alt="" />
      <div class="shooting-star"></div>
    </div>
    <div class="art" aria-hidden="true">
      <PlanArt scene={kind} />
    </div>
    <div class="message" role="status" aria-atomic="true">
      <div class="title">
        {#if !complete && !activationSlow}<Spinner size="md" />{/if}
        <Heading level={3}>{status.label}</Heading>
      </div>
      <Text id={descriptionId} size="sm" tone="muted">
        {#if gift && recipient}
          {t('billing.giftSentNamedPre')}<Text as="span" size="sm" tone="accent"><strong>@{recipient}</strong></Text>{t('billing.giftSentNamedPost')}
        {:else}
          {status.body}
        {/if}
      </Text>
    </div>
    <div class="bb-modal__actions actions">
      <Button variant="primary" onclick={() => (open = false)}>{status.action}</Button>
    </div>
  </div>
</Modal>

<style>
  .celebration {
    --art-limit: clamp(84px, 23svh, 130px);
    text-align: center;
    text-wrap: balance;
    overflow-wrap: anywhere;
  }
  .sky {
    position: absolute;
    inset: 0 0 auto;
    height: calc(var(--art-limit) + 72px);
    overflow: hidden;
    pointer-events: none;
    background: linear-gradient(#101722, #1b353e);
    mask-image: linear-gradient(black 36%, transparent 100%);
  }
  .aurora {
    position: absolute;
    inset: -35% -20% 0;
    background:
      radial-gradient(ellipse 11% 66% at 37% 49%, #d8bf9161, transparent),
      radial-gradient(ellipse 18% 78% at 56% 49%, #62a59382, transparent),
      radial-gradient(ellipse 8% 60% at 73% 29%, #87c0ad52, transparent);
    transform: skewX(-22deg);
  }
  .lake { position: absolute; inset: 0; width: 100%; height: 100%; }
  .art { position: relative; margin: 0 auto 16px; }
  .message { position: relative; display: grid; gap: 10px; }
  .title { display: flex; align-items: center; justify-content: center; gap: 10px; }
  .actions { justify-content: center; margin-top: 24px; }

  @media (prefers-reduced-motion: no-preference) {
    .art { animation: arrive 650ms var(--bb-ease-out-expo) both; }
    .complete .aurora { animation: glow 1600ms ease-in-out; }
    .complete .shooting-star {
      position: absolute;
      top: 9%;
      right: 9%;
      width: 22%;
      height: 2px;
      background: linear-gradient(to right, var(--bb-tan-pale), transparent);
      rotate: -24deg;
      animation: shoot 900ms 180ms ease-out both;
    }
  }
  @keyframes arrive {
    from { opacity: 0; transform: translateY(12px) scale(.92); }
  }
  @keyframes glow {
    0% { opacity: .35; transform: skewX(-30deg) translateX(12%); }
    50% { opacity: 1; transform: skewX(-20deg) translateX(-2%); }
  }
  @keyframes shoot {
    0% { opacity: 0; transform: translateX(100%) scaleX(.1); }
    30% { opacity: 1; }
    100% { opacity: 0; transform: translateX(-130%) scaleX(1.25); }
  }
</style>
