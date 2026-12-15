<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import Bolota from '@bagel/ui/svelte/Bolota.svelte';
  import { enhance, type SubmitFunction } from '$app/forms';
  import { getI18n } from '@bagel/kit/i18n/context';
  import Button from '@bagel/ui/svelte/Button.svelte';
  import CardHead from '@bagel/ui/svelte/CardHead.svelte';
  import DeckList from '@bagel/ui/svelte/DeckList.svelte';
  import EmptyState from '@bagel/ui/svelte/EmptyState.svelte';
  import ManagementRow from '@bagel/ui/svelte/ManagementRow.svelte';
  import Badge from '@bagel/ui/svelte/Badge.svelte';
  import { giveawayExclusionLabel } from '#lib/giveaway-workflow';
  import type { GiveawayExcludedWire } from '#lib/wire/giveaways';

  let { accounts, editable, ready, busy, submit }: {
    accounts: GiveawayExcludedWire[];
    editable: boolean;
    ready: boolean;
    busy: boolean;
    submit: SubmitFunction;
  } = $props();
  const { t } = getI18n();
</script>

<DeckList plain as="section">
  <CardHead variant="list" title={t('admin.giveaways.excludedAccounts')} headingLevel={2} count={ready ? accounts.length : undefined} />
  <div class="accounts">
    {#if accounts.length}
        <ul class="bb-list">
          {#each accounts as account (account.userId)}
            {@const actionable = editable && account.includable}
            {@const actionLabel = t(account.included ? 'admin.giveaways.undoAddBack' : 'admin.giveaways.addBack')}
            <ManagementRow
              as="li"
              href={`/users?q=${encodeURIComponent(account.userId)}`}
              title={`@${account.login}`}
              meta={`${giveawayExclusionLabel(account.reason, t)} · ${account.userId}`}
              stackActions
            >
              {#snippet leading()}
                <Bolota name={account.login} size={32} cycle={false} />
              {/snippet}
              {#snippet marks()}
                <span class="account-status">
                  <Badge shape="status" tone={account.included ? 'success' : 'neutral'}>
                    <bb-fit><span data-fit>{t(account.included ? 'admin.giveaways.addedBack' : 'admin.giveaways.stillExcluded')}</span></bb-fit>
                  </Badge>
                </span>
              {/snippet}
              {#snippet actions()}
                <form
                  class="account-action"
                  class:available={actionable}
                  inert={!actionable}
                  method="POST"
                  action={account.included ? '?/exclude' : '?/include'}
                  use:enhance={submit}
                >
                  <input type="hidden" name="user_id" value={account.userId} />
                  <Button type="submit" variant="secondary" block disabled={!actionable || busy} aria-label={`${actionLabel} · @${account.login}`}>
                    <bb-fit><span data-fit>{actionLabel}</span></bb-fit>
                  </Button>
                </form>
              {/snippet}
            </ManagementRow>
          {/each}
        </ul>
    {:else}
      <EmptyState title={t(ready ? 'admin.giveaways.noExcluded' : 'admin.giveaways.excludedPreviewHint')} />
    {/if}
  </div>
</DeckList>

<style>
  .accounts {
    min-block-size: 13rem;
  }

  .account-action {
    inline-size: 7rem;
    opacity: 0;
    transition: opacity var(--bb-dur-fast);
  }

  .account-status {
    display: inline-grid;
    inline-size: 6rem;
  }

  .available {
    opacity: 1;
  }
</style>
