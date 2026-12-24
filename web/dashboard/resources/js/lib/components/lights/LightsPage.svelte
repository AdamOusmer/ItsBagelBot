<script lang="ts">
	// Copyright (c) 2026 Adam Ousmer. All rights reserved.
	// Proprietary. No license granted. See LICENSE.md.
  import { enhance, type SubmitFunction } from '$app/forms';
  import { invalidateAll } from '$app/navigation';
  import { untrack, type Snippet } from 'svelte';
  import { deferred } from '@bagel/kit/inertia';
  import ModulePageHead from '#lib/components/modules/ModulePageHead.svelte';
  import Scroller from '@bagel/ui/svelte/Scroller.svelte';
  import ConfirmDialog from '@bagel/ui/svelte/ConfirmDialog.svelte';
  import EditorFooter from '@bagel/ui/svelte/EditorFooter.svelte';
  import InspectorSurface from '@bagel/ui/svelte/InspectorSurface.svelte';
  import AlertBanner from '@bagel/ui/svelte/AlertBanner.svelte';
  import DeckLayout from '@bagel/ui/svelte/DeckLayout.svelte';
  import DeckList from '@bagel/ui/svelte/DeckList.svelte';
  import EmptyState from '@bagel/ui/svelte/EmptyState.svelte';
  import Button from '@bagel/ui/svelte/Button.svelte';
  import ButtonLink from '@bagel/ui/svelte/ButtonLink.svelte';
  import Heading from '@bagel/ui/svelte/Heading.svelte';
  import Spinner from '@bagel/ui/svelte/Spinner.svelte';
  import Text from '@bagel/ui/svelte/Text.svelte';
  import { toast } from '@bagel/ui/svelte/toast';
  import { focusFirstInvalid } from '@bagel/ui/svelte/forms';
  import { createDiscardGuard } from '@bagel/ui/svelte/discard-guard';
  import {
    MasterToggle,
    getI18n,
    GOVEE_GROUP_MIN_LIGHTS,
    type GoveeBinding,
    type GoveeDevice,
    type GoveeGroup,
    type GoveeLight,
    actionPayload,
    type ActionOk
  } from '@bagel/kit';
  import { createInspector } from '@bagel/ui/svelte/inspector';
  import LightArt from '@bagel/ui/drawings/LightArt.svelte';
  import GoveeLightRow from '#lib/components/govee/GoveeLightRow.svelte';
  import {
    goveeDraftFor,
    goveeErrors,
    goveeFormFields,
    goveeGroupDraftFor,
    goveeGroupErrors,
    goveeGroupFormFields,
    type GoveeDraft
  } from '#lib/components/govee/govee-draft';
  import { warmOnIntent } from '#lib/warm-on-intent';
  import LightsConnection from './LightsConnection.svelte';
  import { LIGHT_COPY, lightDetail, type LightBrand, type LightDevices } from './lights';
  const loadGoveeRewardEditor = () => import('#lib/components/govee/GoveeRewardEditor.svelte');

  type PageData = {
    enabled: boolean;
    keyPresent: boolean;
    keyUnknown: boolean;
    needsReconnect: boolean;
    bindings: GoveeBinding[];
    groups: GoveeGroup[];
    devices: LightDevices | Promise<LightDevices>;
    colors: string[];
    degraded?: boolean;
  };

  let { brand, data, notice, connect }: { brand: LightBrand; data: PageData; notice?: Snippet; connect?: Snippet } = $props();
  const { t } = getI18n();

  // svelte-ignore state_referenced_locally
  let enabled = $state<boolean>(data.enabled ?? false);
  const linked = $derived(data.keyPresent || data.keyUnknown);
  // svelte-ignore state_referenced_locally
  let bindings = $state<GoveeBinding[]>([...(data.bindings ?? [])]);
  // svelte-ignore state_referenced_locally
  let groups = $state<GoveeGroup[]>([...(data.groups ?? [])]);
  $effect(() => {
    enabled = data.enabled ?? false;
  });
  $effect(() => {
    bindings = [...(data.bindings ?? [])];
  });
  $effect(() => {
    groups = [...(data.groups ?? [])];
  });

  const bindingFor = (deviceId: string) => bindings.find((b) => b.device === deviceId) ?? null;
  const savedDevice = (b: GoveeBinding): GoveeDevice => ({ device: b.device, sku: b.sku, name: b.deviceName, color: true });
  const unlisted = (lights: GoveeDevice[]) => bindings.filter((b) => !lights.some((d) => d.device === b.device));

  let missingScope = $state(false);

  type RewardActionOk = ActionOk & { missingScope?: boolean };

  function failed(payload: RewardActionOk | undefined, fallback: string) {
    if (payload?.missingScope) {
      missingScope = true;
      return;
    }
    toast('danger', payload?.error ?? fallback);
  }

  const isOk = (result: { type: string }, payload: RewardActionOk | undefined) =>
    result.type === 'success' && payload?.ok !== false;

  let refreshing = $state(false);
  async function refreshLights() {
    refreshing = true;
    try {
      await invalidateAll();
    } finally {
      refreshing = false;
    }
  }

  const inspector = createInspector<GoveeDraft>();
  let selected = $state<GoveeDevice | null>(null);
  let selectedGroup = $state<{ rewardId: string; options: GoveeLight[] } | null>(null);
  let draft = $state<GoveeDraft | null>(null);
  let busy = $state(false);
  let validationAttempted = $state(false);
  let formEl = $state<HTMLFormElement | null>(null);

  $effect(() => {
    const snap = draft ? { ...draft } : null;
    if (snap) untrack(() => inspector.edit(snap));
  });

  const selectedBinding = $derived(selected ? bindingFor(selected.device) : null);
  const isNew = $derived(selectedGroup ? !selectedGroup.rewardId : !selectedBinding?.rewardId);
  const canSave = $derived(isNew || inspector.dirty);

  function doClose() {
    validationAttempted = false;
    selected = null;
    selectedGroup = null;
    inspector.reset();
    draft = null;
  }
  const discard = createDiscardGuard(() => inspector.dirty, doClose);

  function openLight(d: GoveeDevice) {
    if (selected?.device === d.device) {
      closeInspector();
      return;
    }
    discard.guard(() => {
      validationAttempted = false;
      const base = goveeDraftFor(brand, d, bindingFor(d.device), (name) =>
        t('govee.defaultTitle', { name: name || t('govee.theLights') })
      );
      selected = d;
      selectedGroup = null;
      inspector.open(d.device, base);
      draft = { ...base };
    });
  }
  function closeInspector() {
    discard.guard(doClose);
  }

  function groupOptions(lights: GoveeDevice[], group: GoveeGroup | null): GoveeLight[] {
    const known = lights.map((d) => ({ device: d.device, sku: d.sku, name: d.name }));
    const gone = (group?.lights ?? []).filter((l) => !lights.some((d) => d.device === l.device));
    return [...known, ...gone];
  }

  function openGroup(lights: GoveeDevice[], group: GoveeGroup | null) {
    const rewardId = group?.rewardId ?? '';
    if (selectedGroup?.rewardId === rewardId) {
      closeInspector();
      return;
    }
    discard.guard(() => {
      validationAttempted = false;
      const base = goveeGroupDraftFor(brand, group, () => t('govee.defaultTitle', { name: t('govee.theLights') }));
      selected = null;
      selectedGroup = { rewardId, options: groupOptions(lights, group) };
      inspector.open(rewardId || 'new-group', base);
      draft = { ...base };
    });
  }

  function saveIssues(d: GoveeDraft) {
    return selectedGroup ? { ...goveeErrors(d), ...goveeGroupErrors(d) } : goveeErrors(d);
  }

  function saveFields(d: GoveeDraft) {
    return selectedGroup ? goveeGroupFormFields(brand, d, selectedGroup.rewardId) : goveeFormFields(brand, d);
  }

  const saveSubmit: SubmitFunction = (input) => {
    if (!draft) {
      input.cancel();
      return;
    }
    if (Object.keys(saveIssues(draft)).length) {
      validationAttempted = true;
      input.cancel();
      void focusFirstInvalid(formEl);
      return;
    }
    for (const [name, value] of Object.entries(saveFields(draft))) input.formData.set(name, value);
    const createdGroup = selectedGroup !== null && !selectedGroup.rewardId;
    const requestId = inspector.beginSave()?.requestId;
    busy = true;
    return async ({ result }) => {
      busy = false;
      const payload = actionPayload<RewardActionOk>(result);
      const ok = isOk(result, payload);
      if (requestId) inspector.resolved(requestId, { type: ok ? 'success' : 'error' });
      if (!ok) {
        failed(payload, t('govee.toastSaveFailed'));
        return;
      }
      if (createdGroup) doClose();
      toast('success', t('govee.toastSaved'));
      await invalidateAll();
    };
  };

  type DeleteTarget = { kind: 'light' | 'group'; id: string; name: string };
  let deleteTarget = $state<DeleteTarget | null>(null);
  let deleting = $state(false);
  let deleteForm = $state<HTMLFormElement | null>(null);

  const deleteSubmit: SubmitFunction = () => {
    deleting = true;
    return async ({ result }) => {
      deleting = false;
      const target = deleteTarget;
      deleteTarget = null;
      const payload = actionPayload<RewardActionOk>(result);
      if (!isOk(result, payload)) {
        failed(payload, t('govee.toastDeleteFailed'));
        return;
      }
      if (target && editing(target)) doClose();
      toast('success', t('govee.toastDeleted'));
      await invalidateAll();
    };
  };

  const editing = (target: DeleteTarget) =>
    target.kind === 'group' ? selectedGroup?.rewardId === target.id : selected?.device === target.id;
  const deleteLight = (d: GoveeDevice) => (deleteTarget = { kind: 'light', id: d.device, name: d.name || t('govee.thisLight') });
  const deleteGroup = (rewardId: string, name: string) => (deleteTarget = { kind: 'group', id: rewardId, name });

  const colorDevices = (devices: GoveeDevice[]) => devices.filter((d) => d.color);
</script>

{#snippet devicesError(code?: string)}
  <div class="err-block" role="alert">
    <Text size="sm" tone="danger">{t(code === 'key_rejected' ? LIGHT_COPY[brand].rejected : LIGHT_COPY[brand].unreachable)}</Text>
    <Button variant="secondary" type="button" busy={refreshing} onclick={refreshLights}>{t('govee.devicesRetry')}</Button>
  </div>
{/snippet}

{#snippet savedLinks(lights: GoveeDevice[])}
  {@const extra = unlisted(lights)}
  {#if extra.length}
    <div>
      {#each extra as b (b.device)}
        <GoveeLightRow
          name={b.deviceName || b.device}
          detail={lightDetail(t, b.sku)}
          binding={b}
          expanded={selected?.device === b.device}
          onExpand={() => openLight(savedDevice(b))}
          onDelete={() => deleteLight(savedDevice(b))}
        />
      {/each}
    </div>
  {/if}
  {#if groups.length || lights.length}
    <div class="groups">
      <div class="groups-lead">
        <div class="groups-title">
          <Heading level={6} as="h2">{t('govee.groupsTitle')}</Heading>
          <Text size="sm" tone="muted">{t('govee.groupsBody')}</Text>
        </div>
        {#if lights.length >= GOVEE_GROUP_MIN_LIGHTS}
          <Button variant="secondary" type="button" onclick={() => openGroup(lights, null)}>{t('govee.groupNew')}</Button>
        {/if}
      </div>
      {#each groups as g (g.rewardId)}
        <GoveeLightRow
          name={g.name}
          detail={t('govee.groupLightCount', { n: g.lights.length })}
          binding={g}
          expanded={selectedGroup?.rewardId === g.rewardId}
          onExpand={() => openGroup(lights, g)}
          onDelete={() => deleteGroup(g.rewardId, g.name)}
        />
      {/each}
    </div>
  {/if}
{/snippet}

<section class="screen active lights-page" aria-label={t('govee.eyebrow')} use:warmOnIntent={[loadGoveeRewardEditor]}>
  <ModulePageHead id={brand} description={t(LIGHT_COPY[brand].description)}>
    {t(LIGHT_COPY[brand].titlePre)} <em>{t(LIGHT_COPY[brand].titleEm)}</em>
    {#snippet trailing()}
      <MasterToggle
        action="?/toggle"
        bind:enabled
        label={t(LIGHT_COPY[brand].masterLabel)}
        hint={enabled ? t('govee.masterHintOn') : t('govee.masterHintOff')}
        ariaLabel={t(LIGHT_COPY[brand].masterAria)}
        failMessage={t(LIGHT_COPY[brand].masterFail)}
      />
    {/snippet}
  </ModulePageHead>

  {#if data.degraded}
    <AlertBanner>{t('govee.degraded')}</AlertBanner>
  {/if}

  {#if missingScope}
    <AlertBanner tone="warning">
      {t('govee.reconnect')}
      {#snippet actions()}
        <ButtonLink variant="primary" href="/login?next=/{brand}" data-sveltekit-reload>{t('govee.reconnectCta')}</ButtonLink>
      {/snippet}
    </AlertBanner>
  {/if}

  {@render notice?.()}

  {#if linked}
    <div class="lights">
      <DeckLayout easeOpen inspecting={inspector.isOpen} width="440px">
        <DeckList plain class="device-list">
          <div class="lights-head">
            <Heading level={5} as="h2">{t('govee.lightsTitle')}</Heading>
            <Button variant="ghost" type="button" busy={refreshing} onclick={refreshLights}>{t('govee.noLightsCta')}</Button>
          </div>
          {#await deferred(data.devices)}
            <div class="state" role="status"><Spinner /><Text as="span" size="sm" tone="muted">{t(LIGHT_COPY[brand].loading)}</Text></div>
          {:then dr}
            {@const lights = colorDevices(dr.devices ?? [])}
            {#if dr.error}
              {@render devicesError(dr.code)}
            {:else if (dr.devices ?? []).length === 0}
              <EmptyState title={t(LIGHT_COPY[brand].noDevices)} body={t(LIGHT_COPY[brand].noDevicesBody)} />
            {:else if lights.length === 0}
              <EmptyState title={t(LIGHT_COPY[brand].noLights)} body={t(LIGHT_COPY[brand].noLightsBody)} />
            {:else}
              <div class="fixtures">
                <div class="art"><LightArt /></div>
                <div class="devices">
                {#each lights as d (d.device)}
                  <GoveeLightRow
                    name={d.name || d.device}
                    detail={lightDetail(t, d.sku)}
                    binding={bindingFor(d.device)}
                    expanded={selected?.device === d.device}
                    onExpand={() => openLight(d)}
                    onDelete={() => deleteLight(d)}
                  />
                {/each}
                </div>
              </div>
            {/if}
            {@render savedLinks(lights)}
          {:catch}
            {@render devicesError()}
            {@render savedLinks([])}
          {/await}
        </DeckList>

        {#if (selected || selectedGroup) && draft}
          <InspectorSurface
            open
            title={selectedGroup ? draft.name.trim() || t('govee.groupNew') : selected?.name || t('govee.thisLight')}
            controls="govee-editor"
            closeLabel={t('govee.closeEditor')}
            onClose={closeInspector}
          >
            <form
              method="POST"
              action={selectedGroup ? '?/saveGroup' : '?/saveReward'}
              novalidate
              use:enhance={saveSubmit}
              class="inspector-form"
              bind:this={formEl}
            >
              {#if selected}
                <input type="hidden" name="device" value={selected.device} />
                <input type="hidden" name="sku" value={selected.sku} />
                <input type="hidden" name="deviceName" value={selected.name} />
              {/if}
              <Scroller fill padding="16px" smooth>
                {#key selected?.device ?? `group:${selectedGroup?.rewardId}`}
                  {#await loadGoveeRewardEditor() then { default: GoveeRewardEditor }}
                    <GoveeRewardEditor
                      {brand}
                      bind:draft
                      colors={data.colors}
                      groupOptions={selectedGroup?.options ?? null}
                      canDelete={selectedGroup ? !!selectedGroup.rewardId : !!selectedBinding}
                      {busy}
                      attempted={validationAttempted}
                      onRequestDelete={() => {
                        if (selected) deleteLight(selected);
                        else if (selectedGroup) deleteGroup(selectedGroup.rewardId, draft?.name ?? '');
                      }}
                    />
                  {/await}
                {/key}
              </Scroller>
              <EditorFooter
                status={inspector.status}
                dirty={inspector.dirty}
                canSave={canSave && !busy}
                saveLabel={isNew ? t('govee.create') : t('govee.saveChanges')}
                cancelLabel={t('common.cancel')}
                savingLabel={t('govee.saving')}
                savedLabel={t('govee.saved')}
                errorLabel={t('govee.toastSaveFailed')}
                dirtyLabel={t('govee.unsavedChanges')}
                onCancel={closeInspector}
              />
            </form>
          </InspectorSurface>
        {/if}
      </DeckLayout>
    </div>
  {/if}

  <LightsConnection
    {brand}
    present={data.keyPresent}
    unknown={data.keyUnknown}
    needsReconnect={data.needsReconnect}
    {refreshing}
    onRefresh={refreshLights}
    {connect}
  />
</section>

<ConfirmDialog
  open={discard.open}
  title={t('govee.discardTitle')}
  body={t('govee.discardBody')}
  confirmLabel={t('govee.discard')}
  cancelLabel={t('govee.keepEditing')}
  onCancel={discard.cancel}
  onConfirm={discard.confirm}
  tone="danger"
/>

<ConfirmDialog
  open={deleteTarget !== null}
  title={t('govee.deleteTitle')}
  body={t(deleteTarget?.kind === 'group' ? 'govee.groupDeleteBody' : 'govee.deleteBody', { name: deleteTarget?.name ?? '' })}
  confirmLabel={t('govee.deleteConfirm')}
  cancelLabel={t('govee.deleteCancel')}
  busy={deleting}
  onCancel={() => (deleteTarget = null)}
  onConfirm={() => deleteForm?.requestSubmit()}
  tone="danger"
/>
<form method="POST" action={deleteTarget?.kind === 'group' ? '?/deleteGroup' : '?/deleteReward'} use:enhance={deleteSubmit} bind:this={deleteForm} hidden>
  <input type="hidden" name={deleteTarget?.kind === 'group' ? 'reward_id' : 'device'} value={deleteTarget?.id ?? ''} />
</form>

<style>
  .lights-page { container-type: inline-size; --section-gap: clamp(32px, 4vw, 64px); }
  .groups {
    margin-top: var(--section-gap);
    padding-top: var(--section-gap);
    border-top: 1px solid rgba(var(--bb-white-rgb), .12);
  }

  .lights { padding-top: 12px; }
  .lights :global(.device-list) { container-type: inline-size; }
  .lights-head { display: flex; align-items: center; justify-content: space-between; flex-wrap: wrap; gap: 8px; margin-bottom: 22px; }
  .fixtures { display: grid; grid-template-columns: minmax(0, 1fr) minmax(0, 2fr); align-items: center; gap: var(--section-gap); }
  .devices { min-width: 0; }
  .art { justify-self: center; }
  @container (max-width: 900px) {
    .fixtures { grid-template-columns: minmax(0, 1fr); gap: 16px; }
    .art { zoom: .68; }
  }
  .groups-lead { margin-bottom: 16px; }

  .state { display: flex; align-items: center; gap: 10px; padding-block: 16px; }
  .err-block { display: flex; align-items: center; justify-content: space-between; flex-wrap: wrap; gap: 10px; padding-block: 16px; }

  .inspector-form { display: flex; flex-direction: column; min-height: 0; flex: 1; }
</style>
