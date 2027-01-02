<script lang="ts">
	// Copyright (c) 2026 Adam Ousmer. All rights reserved.
	// Proprietary. No license granted. See LICENSE.md.
  import { enhance, type SubmitFunction } from '$app/forms';
  import { invalidateAll } from '$app/navigation';
  import { untrack } from 'svelte';
  import { deferred } from '@bagel/kit/inertia';
  import ModulePageHead from '#lib/components/modules/ModulePageHead.svelte';
  import CardHead from '@bagel/ui/svelte/CardHead.svelte';
  import Icon from '@bagel/ui/svelte/Icon.svelte';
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
  import Input from '@bagel/ui/svelte/Input.svelte';
  import Spinner from '@bagel/ui/svelte/Spinner.svelte';
  import Text from '@bagel/ui/svelte/Text.svelte';
  import Tag from '@bagel/ui/svelte/Tag.svelte';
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
  import { MOD } from '@bagel/kit/catalog';
  import { createInspector } from '@bagel/ui/svelte/inspector';
  import LightArt from '@bagel/ui/drawings/LightArt.svelte';
  import GoveeLightRow from '#lib/components/govee/GoveeLightRow.svelte';
  import GoveeSetup from '#lib/components/govee/GoveeSetup.svelte';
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
  const loadGoveeRewardEditor = () => import('#lib/components/govee/GoveeRewardEditor.svelte');

  let data = $props();
  const { t } = getI18n();

  // svelte-ignore state_referenced_locally
  let enabled = $state<boolean>(data.enabled ?? false);
  // svelte-ignore state_referenced_locally
  let keyPresent = $state<boolean>(data.keyPresent ?? false);
  const keyUnknown = $derived<boolean>(data.keyUnknown ?? false);
  const linked = $derived(keyPresent || keyUnknown);
  // svelte-ignore state_referenced_locally
  let setupOpen = $state(!(data.keyPresent || data.keyUnknown));
  const showSetup = $derived(!data.degraded && !keyUnknown && (!keyPresent || setupOpen));
  const bindings = $derived<GoveeBinding[]>(data.bindings ?? []);
  // svelte-ignore state_referenced_locally
  let groups = $state<GoveeGroup[]>([...(data.groups ?? [])]);
  $effect(() => {
    enabled = data.enabled ?? false;
  });
  $effect(() => {
    keyPresent = data.keyPresent ?? false;
  });
  $effect(() => {
    groups = [...(data.groups ?? [])];
  });

  const bindingFor = (deviceId: string) => bindings.find((b) => b.device === deviceId) ?? null;
  const rewardOn = (deviceId: string) => bindingFor(deviceId)?.rewardId ?? '';
  const savedDevice = (b: GoveeBinding): GoveeDevice => ({ device: b.device, sku: b.sku, name: b.deviceName, color: true });
  const unlisted = (lights: GoveeDevice[]) => bindings.filter((b) => !lights.some((d) => d.device === b.device));

  let missingScope = $state(false);

  type GoveeActionOk = ActionOk & { missingScope?: boolean; code?: string };

  function failed(payload: GoveeActionOk | undefined, fallback: string) {
    if (payload?.missingScope) {
      missingScope = true;
      return;
    }
    if (payload?.code === 'key_invalid') {
      toast('danger', t('govee.keyInvalid'));
      return;
    }
    toast('danger', payload?.error ?? fallback);
  }

  const isOk = (result: { type: string }, payload: GoveeActionOk | undefined) =>
    result.type === 'success' && payload?.ok !== false;

  let keySaving = $state(false);
  const saveKeySubmit: SubmitFunction = () => {
    keySaving = true;
    return async ({ result }) => {
      keySaving = false;
      const payload = actionPayload<GoveeActionOk>(result);
      if (!isOk(result, payload)) {
        failed(payload, t('govee.keySaveFailed'));
        return;
      }
      if (payload?.code === 'key_unchecked') {
        toast('info', t('govee.keyUnchecked'));
      } else {
        toast('success', t('govee.keySaved'));
      }
      await invalidateAll();
    };
  };

  let keyRemovePending = $state(false);
  let keyRemoving = $state(false);
  let keyRemoveForm = $state<HTMLFormElement | null>(null);
  const clearKeySubmit: SubmitFunction = () => {
    keyRemoving = true;
    return async ({ result }) => {
      keyRemoving = false;
      keyRemovePending = false;
      const payload = actionPayload<GoveeActionOk>(result);
      if (!isOk(result, payload)) {
        failed(payload, t('govee.keyRemoveFailed'));
        return;
      }
      keyPresent = false;
      setupOpen = true;
      doClose();
      toast('success', t('govee.keyRemoved'));
      await invalidateAll();
    };
  };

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
  let openedReward = $state('');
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
  const isNew = $derived(selectedGroup ? !selectedGroup.rewardId : !openedReward);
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
      const base = goveeDraftFor(d, bindingFor(d.device), (name) =>
        t('govee.defaultTitle', { name: name || t('govee.theLights') })
      );
      selected = d;
      openedReward = rewardOn(d.device);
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
      const base = goveeGroupDraftFor(group, () => t('govee.defaultTitle', { name: t('govee.theLights') }));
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
    return selectedGroup ? goveeGroupFormFields(d, selectedGroup.rewardId) : goveeFormFields(d, openedReward);
  }

  async function relink(light?: string) {
    await invalidateAll();
    if (data.degraded) return;
    if (selected && selected.device === light) openedReward = rewardOn(selected.device);
    const open = selectedGroup;
    const saved: GoveeGroup[] = data.groups ?? [];
    if (open && !saved.some((g) => g.rewardId === open.rewardId)) selectedGroup = { ...open, rewardId: '' };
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
    const savedLight = selected?.device;
    const requestId = inspector.beginSave()?.requestId;
    busy = true;
    return async ({ result }) => {
      busy = false;
      const payload = actionPayload<GoveeActionOk>(result);
      const ok = isOk(result, payload);
      if (requestId) inspector.resolved(requestId, { type: ok ? 'success' : 'error' });
      if (!ok) {
        failed(payload, t('govee.toastSaveFailed'));
        if (payload?.code === 'not_found') await relink(savedLight);
        return;
      }
      if (createdGroup) doClose();
      toast('success', t('govee.toastSaved'));
      await invalidateAll();
      if (savedLight && savedLight === selected?.device) openedReward ||= rewardOn(savedLight);
    };
  };

  type DeleteTarget = { kind: 'light' | 'group'; device?: string; rewardId: string; name: string };
  let deleteTarget = $state<DeleteTarget | null>(null);
  let deleting = $state(false);
  let deleteForm = $state<HTMLFormElement | null>(null);

  const deleteSubmit: SubmitFunction = () => {
    deleting = true;
    return async ({ result }) => {
      deleting = false;
      const target = deleteTarget;
      deleteTarget = null;
      const payload = actionPayload<GoveeActionOk>(result);
      const deleted = isOk(result, payload);
      if (deleted) toast('success', t('govee.toastDeleted'));
      else failed(payload, t('govee.toastDeleteFailed'));
      if (!deleted && payload?.code !== 'not_found') return;
      if (target && editing(target)) doClose();
      await invalidateAll();
    };
  };

  const editing = (target: DeleteTarget) =>
    target.kind === 'group' ? selectedGroup?.rewardId === target.rewardId : selected?.device === target.device;
  const deleteLight = (d: GoveeDevice, rewardId = rewardOn(d.device)) =>
    (deleteTarget = { kind: 'light', device: d.device, rewardId, name: d.name || t('govee.thisLight') });
  const deleteGroup = (rewardId: string, name: string) => (deleteTarget = { kind: 'group', rewardId, name });

  const colorDevices = (devices: GoveeDevice[]) => devices.filter((d) => d.color);
</script>

{#snippet devicesError(code?: string)}
  <div class="err-block" role="alert">
    <Text size="sm" tone="danger">{t(code === 'key_rejected' ? 'govee.devicesKeyRejected' : 'govee.devicesError')}</Text>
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
          detail={b.sku}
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

{#if showSetup}
  <GoveeSetup name={data.displayName} devices={deferred(data.devices)} onFinish={() => (setupOpen = false)} />
{:else}
<section class="screen active govee" aria-label={t('govee.eyebrow')} use:warmOnIntent={[loadGoveeRewardEditor]}>
  <ModulePageHead id={MOD.govee} description={t('govee.description')}>
    {t('govee.titlePre')} <em>{t('govee.titleEm')}</em>
    {#snippet trailing()}
      <MasterToggle
        action="?/toggle"
        bind:enabled
        label={t('govee.masterLabel')}
        hint={enabled ? t('govee.masterHintOn') : t('govee.masterHintOff')}
        ariaLabel={t('govee.masterAria')}
        failMessage={t('govee.masterFail')}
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
        <ButtonLink variant="primary" href="/login?next=/govee" data-sveltekit-reload>{t('govee.reconnectCta')}</ButtonLink>
      {/snippet}
    </AlertBanner>
  {/if}

  {#if linked}
    <div class="lights">
      <DeckLayout easeOpen inspecting={inspector.isOpen} width="440px">
        <DeckList plain class="device-list">
          <div class="lights-head">
            <Heading level={5} as="h2">{t('govee.lightsTitle')}</Heading>
            <Button variant="ghost" type="button" busy={refreshing} onclick={refreshLights}>{t('govee.noLightsCta')}</Button>
          </div>
          {#await deferred(data.devices)}
            <div class="state" role="status"><Spinner /><Text as="span" size="sm" tone="muted">{t('govee.loadingLights')}</Text></div>
          {:then dr}
            {@const lights = colorDevices(dr.devices ?? [])}
            {#if dr.error}
              {@render devicesError(dr.code)}
            {:else if (dr.devices ?? []).length === 0}
              <EmptyState title={t('govee.noDevices')} body={t('govee.noDevicesBody')} />
            {:else if lights.length === 0}
              <EmptyState title={t('govee.noLights')} body={t('govee.noLightsBody')} />
            {:else}
              <div class="fixtures">
                <div class="art"><LightArt /></div>
                <div class="devices">
                {#each lights as d (d.device)}
                  <GoveeLightRow
                    name={d.name || d.device}
                    detail={d.sku}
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
                      bind:draft
                      colors={data.colors}
                      groupOptions={selectedGroup?.options ?? null}
                      canDelete={selectedGroup ? !!selectedGroup.rewardId : !!selectedBinding}
                      {busy}
                      attempted={validationAttempted}
                      onRequestDelete={() => {
                        if (selected) deleteLight(selected, openedReward);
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

  <section class="key" aria-labelledby="govee-key">
    {#if keyPresent}
      <div class="row">
        <Heading level={6} as="h2" id="govee-key">{t('govee.keyCardTitle')}</Heading>
        <Tag bare tone="live" mark="solid">{t('govee.keyOnFile')}</Tag>
        <div class="key-remove">
          <Button variant="ghost" type="button" onclick={() => (keyRemovePending = true)} tone="danger">{t('govee.keyRemove')}</Button>
        </div>
      </div>
    {:else if keyUnknown}
      <div class="row" role="status">
        <Text id="govee-key" size="sm" tone="muted">{t('govee.keyStatusUnknown')}</Text>
        <Button variant="secondary" type="button" busy={refreshing} onclick={refreshLights}>{t('govee.devicesRetry')}</Button>
      </div>
    {:else}
      <Heading level={6} as="h2" id="govee-key">{t('govee.keyTitle')}</Heading>
      <Text size="sm" tone="muted">
        {t('govee.keyHelpPre')} <strong class="key-path">{t('govee.keyPath')}</strong>. {t('govee.keyHelpPost')}
      </Text>
      <form method="POST" action="?/saveKey" use:enhance={saveKeySubmit} class="row key-form">
        <span class="key-input">
          <Input fill type="password" name="key" placeholder={t('govee.keyPlaceholder')} aria-label={t('govee.keyFieldLabel')} autocomplete="off" required />
        </span>
        <Button variant="primary" type="submit" busy={keySaving}>{t('govee.keySave')}</Button>
      </form>
    {/if}
  </section>
</section>
{/if}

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
  {#if deleteTarget?.device}<input type="hidden" name="device" value={deleteTarget.device} />{/if}
  <input type="hidden" name="reward_id" value={deleteTarget?.rewardId ?? ''} />
</form>

<ConfirmDialog
  open={keyRemovePending}
  title={t('govee.keyRemoveTitle')}
  body={t('govee.keyRemoveBody')}
  confirmLabel={t('govee.keyRemove')}
  cancelLabel={t('govee.deleteCancel')}
  busy={keyRemoving}
  onCancel={() => (keyRemovePending = false)}
  onConfirm={() => keyRemoveForm?.requestSubmit()}
  tone="danger"
/>
<form method="POST" action="?/clearKey" use:enhance={clearKeySubmit} bind:this={keyRemoveForm} hidden></form>

<style>
  .govee { container-type: inline-size; --section-gap: clamp(32px, 4vw, 64px); }
  .key, .groups {
    margin-top: var(--section-gap);
    padding-top: var(--section-gap);
    border-top: 1px solid rgba(var(--bb-white-rgb), .12);
  }
  .key { display: grid; gap: 8px; }
  .key-remove { margin-inline-start: auto; }
  .key-path { color: var(--bb-tan-light); font-weight: 600; }

  .row { display: flex; gap: 10px; align-items: center; flex-wrap: wrap; }
  .key-form { margin-top: 8px; }
  .key-input { min-width: min(100%, 13rem); flex: 1; max-width: 26rem; }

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
