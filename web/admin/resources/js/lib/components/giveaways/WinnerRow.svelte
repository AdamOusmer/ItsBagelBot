<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import { enhance, type SubmitFunction } from '$app/forms';
  import { getI18n } from '@bagel/kit/i18n/context';
  import Badge from '@bagel/ui/svelte/Badge.svelte';
  import Bolota from '@bagel/ui/svelte/Bolota.svelte';
  import Button from '@bagel/ui/svelte/Button.svelte';
  import Fact from '@bagel/ui/svelte/Fact.svelte';
  import FactList from '@bagel/ui/svelte/FactList.svelte';
  import Icon from '@bagel/ui/svelte/Icon.svelte';
  import ManagementRow from '@bagel/ui/svelte/ManagementRow.svelte';
  import Text from '@bagel/ui/svelte/Text.svelte';
  import TextLink from '@bagel/ui/svelte/TextLink.svelte';
  import { AWARD_STATUS, BILLING_STATUS, EMAIL_STATUS, canRetryAward, giveawayDate } from '#lib/giveaway-workflow';
  import type { GiveawayWinnerWire } from '#lib/wire/giveaways';

  let { winner, busy, submit }: { winner: GiveawayWinnerWire; busy: boolean; submit: SubmitFunction } = $props();

  const { locale, t } = getI18n();
  const formatter = new Intl.DateTimeFormat(locale, {
    year: 'numeric', month: 'short', day: 'numeric', hour: 'numeric', minute: '2-digit', timeZone: 'UTC', timeZoneName: 'short'
  });

  let open = $state(false);
  const award = $derived(AWARD_STATUS[winner.awardState]);
  const billing = $derived(BILLING_STATUS[winner.billingState]);
  const email = $derived(EMAIL_STATUS[winner.emailState]);
  const canRetry = $derived(canRetryAward(winner));
  const emailNote = $derived(winner.emailState === 'missing_contact' ? t('admin.giveaways.missingEmail') : winner.emailWarning);
  const problems = $derived([
    { term: 'admin.giveaways.billing', status: billing },
    { term: 'admin.giveaways.email', status: email }
  ].filter(({ status }) => status.tone === 'warning' || status.tone === 'danger'));

  function when(value?: string | null) {
    return giveawayDate(value, formatter, t);
  }
</script>

{#snippet leading()}
  <Bolota name={winner.login} size={32} cycle={false} />
{/snippet}

{#snippet marks()}
  <span class="marks">
    {#each problems as { term, status } (term)}
      <Badge tone={status.tone}>{t(term)}: {t(status.label)}</Badge>
    {/each}
    <Badge tone={award.tone}>{t(award.label)}</Badge>
    <span class="chevron" class:open aria-hidden="true"><Icon name="chevron" size={14} /></span>
  </span>
{/snippet}

{#snippet retry()}
  <form method="POST" action="?/retry" use:enhance={submit}>
    <input type="hidden" name="award_id" value={winner.id} />
    <Button type="submit" variant="secondary" disabled={busy} aria-label={`${t('admin.giveaways.retry')} · @${winner.login}`}>
      <bb-fit><span data-fit>{t('admin.giveaways.retry')}</span></bb-fit>
    </Button>
  </form>
{/snippet}

{#snippet details()}
  <div class="details">
    <FactList>
      <Fact term={t('admin.giveaways.award')} fit>{t(award.label)}</Fact>
      <Fact term={t('admin.giveaways.selectedAt')} fit>{when(winner.selectedAt)}</Fact>
      <Fact term={t('admin.giveaways.start')} fit>{when(winner.startAt)}</Fact>
      <Fact term={t('admin.giveaways.end')} fit>{when(winner.endAt)}</Fact>
    </FactList>
    <FactList>
      <Fact term={t('admin.giveaways.billing')} fit>{t(billing.label)}</Fact>
      <Fact term={t('admin.giveaways.nextCharge')} fit>{when(winner.nextChargeAt)}</Fact>
      <Fact term={t('admin.giveaways.providerVerified')} fit>{when(winner.providerVerifiedAt)}</Fact>
      <Fact term={t('admin.giveaways.email')} fit>{t(email.label)}</Fact>
    </FactList>
    <div class="account">
      <TextLink variant="arrow" href={`/users?q=${encodeURIComponent(winner.userId)}`}>@{winner.login}</TextLink>
      {#if emailNote}<Text size="xs" tone="muted">{emailNote}</Text>{/if}
    </div>
  </div>
{/snippet}

<ManagementRow
  as="li"
  stackActions
  selected={open}
  expanded={open}
  onSelect={() => (open = !open)}
  title={`@${winner.login}`}
  meta={winner.failureReason || winner.userId}
  {leading}
  {marks}
  actions={canRetry ? retry : undefined}
  below={open ? details : undefined}
/>

<style>
  .marks {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    justify-content: end;
    gap: var(--bb-space-2);
  }

  .chevron {
    display: inline-flex;
    color: var(--bb-muted);
    transition: transform var(--bb-dur-fast) ease;
  }

  .chevron.open {
    transform: rotate(180deg);
  }

  .details {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(min(20rem, 100%), 1fr));
    gap: var(--bb-space-3) var(--bb-space-6);
    justify-items: stretch;
    padding-block: var(--bb-space-2);
  }

  .account {
    grid-column: 1 / -1;
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--bb-space-2) var(--bb-space-4);
  }

  @media (prefers-reduced-motion: reduce) {
    .chevron { transition: none; }
  }
</style>
