<script lang="ts">
	// Copyright (c) 2026 Adam Ousmer. All rights reserved.
	// Proprietary. No license granted. See LICENSE.md.
  import AlertBanner from '@bagel/ui/svelte/AlertBanner.svelte';
  import { enhance, type SubmitFunction } from '$app/forms';
  import Button from '@bagel/ui/svelte/Button.svelte';
  import AttentionList, { type AttentionIssue } from '@bagel/ui/svelte/AttentionList.svelte';
  import { getI18n } from '@bagel/kit/i18n/context';

  const { t } = getI18n();

  let {
    active,
    total,
    commandsOk = true,
    pendingShares = 0,
    sharesOk = true,
    twitchScopeGap = false,
    chatDrop = '',
    chatTestBusy = false,
    chatTestSubmit
  }: {
    active: number;
    total: number;
    commandsOk?: boolean;
    pendingShares?: number;
    sharesOk?: boolean;
    twitchScopeGap?: boolean;
    chatDrop?: string;
    chatTestBusy?: boolean;
    chatTestSubmit: SubmitFunction;
  } = $props();

  const chatDropText = $derived.by(() => {
    if (chatDrop === 'followers_only_mode') return t('overview.issueChatFollowers');
    if (chatDrop === 'automod_held') return t('overview.issueChatAutomod');
    return t('overview.issueChatBlocked');
  });

  const issues = $derived.by<AttentionIssue[]>(() => {
    const out: AttentionIssue[] = [];
    if (twitchScopeGap) {
      out.push({
        id: 'twitch-scope',
        text: t('overview.issueTwitchScope'),
        cta: t('overview.issueTwitchScopeCta'),
        href: '/auth/login?reauth=1',
        reload: true
      });
    }
    if (commandsOk && total > 0 && active === 0) {
      out.push({
        id: 'all-disabled',
        text: t('overview.issueAllDisabled'),
        cta: t('overview.issueAllDisabledCta'),
        href: '/commands'
      });
    }
    if (sharesOk && pendingShares > 0) {
      out.push({
        id: 'pending-invites',
        text: t('overview.invitesPending', { n: pendingShares }),
        cta: `${t('overview.invitesPendingCta')} (${pendingShares})`,
        href: '/settings#access',
        quiet: true
      });
    }
    return out;
  });
</script>

{#snippet chatTest()}
  <AlertBanner tone="warning" flush role="note" stack>
    {chatDropText}
    {#snippet actions()}
      <form method="POST" action="?/testChat" use:enhance={chatTestSubmit}>
        <Button variant="secondary" type="submit" busy={chatTestBusy}>{t('overview.issueChatTestCta')}</Button>
      </form>
    {/snippet}
  </AlertBanner>
{/snippet}

<AttentionList heading={t('overview.attentionHeading')} {issues} first={chatDrop ? chatTest : undefined} />
