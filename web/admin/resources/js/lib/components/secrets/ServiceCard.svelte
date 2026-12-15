<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import Heading from '@bagel/ui/svelte/Heading.svelte';
  import Icon from '@bagel/ui/svelte/Icon.svelte';
  import IconTile from '@bagel/ui/svelte/IconTile.svelte';
  import Button from '@bagel/ui/svelte/Button.svelte';
  import FactList from '@bagel/ui/svelte/FactList.svelte';
  import Fact from '@bagel/ui/svelte/Fact.svelte';
  import Tag from '@bagel/ui/svelte/Tag.svelte';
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
  const actions = ['rotate', 'set', 'revoke'] as const;

  const tokenMissing = $derived(service.tokenSource === 'missing');
  const status = $derived(tokenMissing ? 'missing' : service.canReadDoppler ? 'scoped' : 'unreadable');
  const statuses = {
    scoped: { text: 'admin.secrets.tokenScoped', tone: 'free' },
    missing: { text: 'admin.secrets.tokenMissing', tone: 'banned' },
    unreadable: { text: 'admin.secrets.tokenUnreadable', tone: 'inactive' }
  } as const;

  const dbUserMissing = $derived(service.canReadDoppler && !service.dbUser);
  const dbUserLabel = $derived(
    service.canReadDoppler ? service.dbUser || t('admin.secrets.userUnset') : t('admin.secrets.userUnreadable')
  );
</script>

<article class="entry">
  <div class="service-content">
    <header class="service-head">
      <IconTile size="sm" tone={status === 'scoped' ? 'success' : undefined}><Icon name="server" size={16} /></IconTile>
      <Heading level={5} as="h2" title={service.label}><bb-fit>{service.label}</bb-fit></Heading>
      <Tag tone={statuses[status].tone} bare contain literal style="justify-content: end">
        <bb-fit>{t(statuses[status].text)}</bb-fit>
      </Tag>
    </header>

    <FactList>
      <Fact term={t('admin.secrets.factDoppler')} title={service.project + '/' + service.config} class="credential-fact" truncate fit>
        {service.project}/{service.config}
      </Fact>
      <Fact term={t('admin.secrets.factSchema')} title={service.schema} class="credential-fact" truncate fit>{service.schema || '–'}</Fact>
      <Fact term={t('admin.secrets.factDbUser')} title={dbUserLabel} tone={dbUserMissing ? 'danger' : undefined} class="credential-fact" truncate fit>
        {dbUserLabel}
      </Fact>
      <Fact term={t('admin.secrets.factAutoMigrate')} title={t('admin.secrets.autoMigrateNote')} class="credential-fact" truncate fit>
        {service.autoMigrate || '–'}
      </Fact>
    </FactList>

    {#if canManage}
      <div class="credential-actions" class:refreshing>
        {#each actions as verb (verb)}
          <Button
            block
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
    {/if}
  </div>
</article>

<style>
  .entry {
    min-inline-size: 0;
    block-size: 100%;
    border-block-start: 1px solid var(--bb-rule);
    padding-block-start: var(--bb-space-4);
  }

  .service-content {
    display: flex;
    flex-direction: column;
    gap: var(--bb-space-3);
    block-size: 100%;
    min-inline-size: 0;
  }

  .service-head {
    display: grid;
    grid-template-columns: auto minmax(0, 1fr) min(42%, 9rem);
    gap: var(--bb-space-2);
    align-items: center;
  }

  .service-content :global(.credential-fact) {
    display: grid;
    grid-template-columns: minmax(0, 2fr) minmax(0, 3fr);
  }

  .credential-actions {
    --btn-pad: 0 var(--bb-space-1);
    display: grid;
    grid-template-columns: repeat(3, minmax(0, 1fr));
    gap: var(--bb-space-1);
    margin-block-start: auto;
    transition: opacity var(--bb-dur-fast) ease;
  }

  .credential-actions.refreshing {
    opacity: 0.6;
  }
</style>
