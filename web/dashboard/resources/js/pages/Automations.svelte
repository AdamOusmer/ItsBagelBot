<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import type { SubmitFunction } from '$app/forms';
  import { goto, invalidateAll } from '$app/navigation';
  import AlertBanner from '@bagel/ui/svelte/AlertBanner.svelte';
  import Button from '@bagel/ui/svelte/Button.svelte';
  import ConfirmDialog from '@bagel/ui/svelte/ConfirmDialog.svelte';
  import DeckList from '@bagel/ui/svelte/DeckList.svelte';
  import EmptyState from '@bagel/ui/svelte/EmptyState.svelte';
  import ModulePageHead from '#lib/components/modules/ModulePageHead.svelte';
  import CardHead from '@bagel/ui/svelte/CardHead.svelte';
  import Icon from '@bagel/ui/svelte/Icon.svelte';
  import { toast } from '@bagel/ui/svelte/toast';
  import { actionPayload, getI18n, MasterToggle, type ActionOk, type MessageKey } from '@bagel/kit';
  import type { Automation } from '@bagel/kit/automations';
  import AutomationRow from '#lib/components/automations/AutomationRow.svelte';
  import { actionFetch } from '@bagel/kit/inertia';
  import type { AutomationsPageData } from '#lib/wire/automations';
  import { reseedOnChange } from '#lib/client-actions.svelte';

  type Payload = ActionOk & { code?: string };

  let data: AutomationsPageData = $props();
  const { t } = getI18n();

  // svelte-ignore state_referenced_locally
  let automations = $state<Automation[]>(data.automations ?? []);
  // svelte-ignore state_referenced_locally
  let enabled = $state<boolean>(data.enabled ?? false);
  reseedOnChange(() => data.automations, (next) => {
    automations = next ?? [];
  });
  reseedOnChange(() => data.enabled, (next) => {
    enabled = next ?? false;
  });

  const usable = $derived(enabled && !data.degraded);
  const rows = $derived(automations.toSorted((a, b) => a.name.localeCompare(b.name)));
  let pendingDelete = $state<Automation | null>(null);

  const failure = (payload: Payload | undefined, fallback: MessageKey) =>
    toast('danger', t(payload?.code ? (`automations.err.${payload.code}` as MessageKey) : fallback));

  async function post(action: string, fields: Record<string, string>): Promise<Payload | undefined> {
    const body = new FormData();
    for (const [key, value] of Object.entries(fields)) body.set(key, value);
    return actionFetch(`?/${action}`, body)
      .then((result) => actionPayload<Payload>(result))
      .catch(() => undefined);
  }

  const toggleSubmit =
    (item: Automation): SubmitFunction =>
    () => {
      const was = item.enabled;
      automations = automations.map((a) => (a.id === item.id ? { ...a, enabled: !was } : a));
      return async ({ result }) => {
        const payload = actionPayload<Payload>(result);
        if (result.type === 'success' && payload?.ok) {
          await invalidateAll();
          return;
        }
        automations = automations.map((a) => (a.id === item.id ? { ...a, enabled: was } : a));
        failure(payload, 'automations.toastToggleFailed');
        if (payload?.code === 'conflict') await invalidateAll();
      };
    };

  async function runNow(item: Automation) {
    const res = await post('run', { name: item.name });
    if (res?.ok) toast('success', t('automations.toastRunQueued'));
    else failure(res, 'automations.err.failed');
  }

  async function confirmDelete() {
    const item = pendingDelete;
    pendingDelete = null;
    if (!item) return;
    const res = await post('remove', { id: item.id });
    if (res?.ok) {
      toast('success', t('automations.toastDeleted'));
      await invalidateAll();
    } else failure(res, 'automations.toastDeleteFailed');
  }
</script>

<section class="screen active automations" aria-label={t('automations.eyebrow')}>
  <ModulePageHead id="automations" beta description={t('automations.description')}>
    {t('automations.titlePre')}<em>{t('automations.titleEm')}</em>
    {#snippet trailing()}
      <MasterToggle
        action="?/toggle"
        bind:enabled
        label={t('automations.botOn')}
        hint={t('automations.botOnHint')}
        ariaLabel={t('automations.botOn')}
        failMessage={t('automations.toastToggleFailed')}
      />
    {/snippet}
  </ModulePageHead>

  {#if data.degraded}
    <AlertBanner>{t('automations.degraded')}</AlertBanner>
  {/if}

  {#snippet create()}
    <Button variant="primary" disabled={!usable} onclick={() => goto('/automations/new')}>
      <Icon name="plus" size={16} />
      <bb-fit>{t('automations.newAutomation')}</bb-fit>
    </Button>
  {/snippet}

  <DeckList plain>
    <div>
      {#if rows.length}
        <CardHead variant="list" headingLevel={2} title={t('modules.catalog.automations.label')} count={rows.length} actions={create} />
      {/if}
      {#each rows as item (item.id)}
        <AutomationRow
          automation={item}
          {usable}
          toggleSubmit={toggleSubmit(item)}
          onRun={() => runNow(item)}
          onDelete={() => (pendingDelete = item)}
        />
      {/each}
      {#if rows.length === 0}
        <EmptyState title={t('automations.emptyTitle')} body={enabled ? t('automations.emptySub') : t('automations.emptyOff')}>
          {@render create()}
        </EmptyState>
      {/if}
    </div>
  </DeckList>
</section>

<ConfirmDialog
  open={pendingDelete !== null}
  title={t('automations.deleteTitle')}
  body={t('automations.deleteBody', { name: pendingDelete?.name ?? '' })}
  confirmLabel={t('automations.delete')}
  cancelLabel={t('common.cancel')}
  onCancel={() => (pendingDelete = null)}
  onConfirm={confirmDelete}
  tone="danger"
/>

<style>
  .automations { container-type: inline-size; }
</style>
