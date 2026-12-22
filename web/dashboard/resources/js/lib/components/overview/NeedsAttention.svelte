<script lang="ts">
	// Copyright (c) 2026 Adam Ousmer. All rights reserved.
	// Proprietary. No license granted. See LICENSE.md.
  import AlertBanner from '@bagel/ui/svelte/AlertBanner.svelte';
  import { enhance, type SubmitFunction } from '$app/forms';
  import Button from '@bagel/ui/svelte/Button.svelte';
  import ButtonLink from '@bagel/ui/svelte/ButtonLink.svelte';
  import TextLink from '@bagel/ui/svelte/TextLink.svelte';
  import Heading from '@bagel/ui/svelte/Heading.svelte';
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

  type Issue = { id: string; text: string; cta: string; href: string; reload?: boolean };

  const issues = $derived.by<Issue[]>(() => {
    const out: Issue[] = [];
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
        cta: t('overview.invitesPendingCta'),
        href: '/settings#access'
      });
    }
    return out;
  });
</script>

{#if chatDrop || issues.length}
  <section class="ov-attention" aria-labelledby="ov-attention-h">
    <Heading level={6} as="h2" variant="title" id="ov-attention-h">{t('overview.attentionHeading')}</Heading>
    <ul class="ov-attention__list">
      {#if chatDrop}
        <li>
          <AlertBanner tone="warning" flush role="note" stack>
            {chatDropText}
            {#snippet actions()}
              <form method="POST" action="?/testChat" use:enhance={chatTestSubmit}>
                <Button variant="secondary" type="submit" busy={chatTestBusy}>{t('overview.issueChatTestCta')}</Button>
              </form>
            {/snippet}
          </AlertBanner>
        </li>
      {/if}
      {#each issues as issue (issue.id)}
        <li>
          {#if issue.id === 'pending-invites'}
            <TextLink href={issue.href} variant="inline">{issue.cta} ({pendingShares})</TextLink>
          {:else}
          <AlertBanner tone="warning" flush role="note" stack>
            {issue.text}
            {#snippet actions()}
              <ButtonLink href={issue.href} variant="secondary" data-sveltekit-reload={issue.reload ? '' : undefined}>{issue.cta}</ButtonLink>
            {/snippet}
          </AlertBanner>
          {/if}
        </li>
      {/each}
    </ul>
  </section>
{/if}

<style>
  .ov-attention {
    display: grid;
    gap: 12px;
    margin-bottom: var(--row-gap);
  }
  .ov-attention__list {
    --btn-min-h: 44px;
    list-style: none;
    margin: 0;
    padding: 0;
    display: flex;
    flex-direction: column;
    gap: 8px;
  }
</style>
