<script lang="ts">
	// Copyright (c) 2026 Adam Ousmer. All rights reserved.
	// Proprietary. No license granted. See LICENSE.md.
  import TextLink from '@bagel/ui/svelte/TextLink.svelte';
  import { getI18n } from '@bagel/kit/i18n/context';

  const { t } = getI18n();

  let {
    active,
    commandsOk = true,
    modulesOn,
    modulesOk = true,
    planLabel,
    people,
    sharesOk = true
  }: {
    active: number;
    commandsOk?: boolean;
    modulesOn: number;
    modulesOk?: boolean;
    planLabel: string;
    people: number;
    sharesOk?: boolean;
  } = $props();

  type SummaryLink = { id: string; href: string; label: string };

  const links = $derived.by<SummaryLink[]>(() => [
    {
      id: 'commands',
      href: '/commands',
      label: !commandsOk
        ? t('overview.allCommands')
        : active > 0
          ? t('overview.summaryCommands', { active })
          : t('overview.summaryCommandsEmpty')
    },
    {
      id: 'modules',
      href: '/modules',
      label: !modulesOk
        ? t('overview.quickModules')
        : modulesOn > 0
          ? t('overview.summaryModules', { on: modulesOn })
          : t('overview.summaryModulesEmpty')
    },
    {
      id: 'plan',
      href: '/billing',
      label: t('overview.summaryPlan', { plan: planLabel })
    },
    {
      id: 'shares',
      href: '/settings#access',
      label: !sharesOk
        ? t('overview.manageInSettings')
        : people > 1
          ? t('overview.summaryShares', { n: people })
          : people === 1
            ? t('overview.summarySharesOne')
            : t('overview.summarySharesEmpty')
    }
  ]);
</script>

<nav class="ov-summary" aria-label={t('overview.summaryHeading')}>
  {#each links as link (link.id)}
    <TextLink variant="quiet" href={link.href}>{link.label}</TextLink>
  {/each}
</nav>

<style>
  .ov-summary {
    display:flex;
    flex-wrap:wrap;
    align-items:center;
    justify-content:space-between;
    gap:18px;
    border-top:1px solid rgba(var(--bb-white-rgb),.1);
    padding:clamp(24px, 2.5vw, 40px) 0;
  }
</style>
