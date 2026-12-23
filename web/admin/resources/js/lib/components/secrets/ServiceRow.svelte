<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import Button from '@bagel/ui/svelte/Button.svelte';
  import ManagementRow from '@bagel/ui/svelte/ManagementRow.svelte';
  import Tag from '@bagel/ui/svelte/Tag.svelte';
  import Text from '@bagel/ui/svelte/Text.svelte';
  import { getI18n } from '@bagel/kit/i18n/context';
  import type { DbCredentialStatus } from '#lib/wire/secrets';
  import { SECRET_DIALOGS, type SecretVerb } from './secret-dialogs';

  let { service, canManage, refreshing, onAction }: {
    service: DbCredentialStatus;
    canManage: boolean;
    refreshing: boolean;
    onAction: (verb: SecretVerb) => void;
  } = $props();

  const { t } = getI18n();
  const verbs = ['rotate', 'set', 'revoke'] as const;

  const tokenMissing = $derived(service.tokenSource === 'missing');
  const status = $derived(tokenMissing ? 'missing' : service.canReadDoppler ? 'scoped' : 'unreadable');
  const statuses = {
    scoped: { text: 'admin.secrets.tokenScoped', tone: 'free' },
    missing: { text: 'admin.secrets.tokenMissing', tone: 'banned' },
    unreadable: { text: 'admin.secrets.tokenUnreadable', tone: 'inactive' }
  } as const;
  const needsAttention = $derived(status !== 'scoped');

  const dbUserMissing = $derived(service.canReadDoppler && !service.dbUser);
  const dbUserLabel = $derived(
    service.canReadDoppler ? service.dbUser || t('admin.secrets.userUnset') : t('admin.secrets.userUnreadable')
  );
  const source = $derived(`${service.project}/${service.config}`);
  const meta = $derived(service.schema ? `${source} · ${service.schema}` : source);
</script>

{#snippet rowActions()}
  <div class="row-actions" class:refreshing>
    {#each verbs as verb (verb)}
      <Button
        variant="ghost"
        tone={SECRET_DIALOGS[verb].danger ? 'danger' : 'neutral'}
        aria-label={t('admin.secrets.credentialAction', { action: t(SECRET_DIALOGS[verb].label), service: service.label })}
        aria-disabled={refreshing}
        onclick={() => { if (!refreshing) onAction(verb); }}
      >
        <bb-fit><span data-fit>{t(SECRET_DIALOGS[verb].label)}</span></bb-fit>
      </Button>
    {/each}
  </div>
{/snippet}

<ManagementRow
  as="li"
  selectable={false}
  stackActions
  title={service.label}
  {meta}
  actions={canManage ? rowActions : undefined}
>
  {#snippet marks()}
    {#if needsAttention}<Tag tone={statuses[status].tone}>{t(statuses[status].text)}</Tag>{/if}
    <Text as="span" size="xs" mono tone={dbUserMissing ? 'danger' : 'muted'}>{dbUserLabel}</Text>
  {/snippet}
</ManagementRow>

<style>
  .row-actions {
    display: flex;
    gap: var(--bb-space-1);
    transition: opacity var(--bb-dur-fast) ease;
  }

  .row-actions.refreshing {
    opacity: 0.6;
  }
</style>
