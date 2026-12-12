<script lang="ts">
	// Copyright (c) 2026 Adam Ousmer. All rights reserved.
	// Proprietary. No license granted. See LICENSE.md.
  import { namespaceReplyTemplate, replyEnabled, type ActionOk } from '@bagel/kit';
  import { ALERT_VOICE_DEFAULTS, alertVoiceKeys } from '@bagel/kit/voice-plan';
  import { untrack } from 'svelte';
  import { actionTarget, postAction, reseedOnChange } from '#lib/client-actions.svelte';
  import { invalidateAll, trackPage } from '$app/navigation';
  import Card from '@bagel/ui/svelte/Card.svelte';
  import PageHead from '@bagel/ui/svelte/PageHead.svelte';
  import Scroller from '@bagel/ui/svelte/Scroller.svelte';
  import SectionNav from '@bagel/ui/svelte/SectionNav.svelte';
  import SearchInput from '@bagel/ui/svelte/SearchInput.svelte';
  import SaveStatus from '@bagel/ui/svelte/SaveStatus.svelte';
  import Switch from '@bagel/ui/svelte/Switch.svelte';
  import Button from '@bagel/ui/svelte/Button.svelte';
  import ButtonLink from '@bagel/ui/svelte/ButtonLink.svelte';
  import InspectorSurface from '@bagel/ui/svelte/InspectorSurface.svelte';
  import ConfirmDialog from '@bagel/ui/svelte/ConfirmDialog.svelte';
  import AlertBanner from '@bagel/ui/svelte/AlertBanner.svelte';
  import DeckLayout from '@bagel/ui/svelte/DeckLayout.svelte';
  import DeckList from '@bagel/ui/svelte/DeckList.svelte';
  import EmptyState from '@bagel/ui/svelte/EmptyState.svelte';
  import Heading from '@bagel/ui/svelte/Heading.svelte';
  import Tag from '@bagel/ui/svelte/Tag.svelte';
  import Text from '@bagel/ui/svelte/Text.svelte';
  import TextLink from '@bagel/ui/svelte/TextLink.svelte';
  import { toast } from '@bagel/ui/svelte/toast';
  import { DISABLED_TRIGGERS_KEY, getI18n, groupRows, moduleDef, tModuleLabel, tModuleDescription, tModuleReplyPart, type ModuleCommandInfo, type ModuleField, type ModuleReply, type Perm, MOD } from '@bagel/kit';
  import type { SaveState } from '@bagel/ui/svelte/SaveStatus.svelte';
  import ModuleSettingsForm from '#lib/components/modules/ModuleSettingsForm.svelte';
  import ReplyRow from '#lib/components/modules/ReplyRow.svelte';
  import RowGroupHead from '#lib/components/modules/RowGroupHead.svelte';
  import { guardEdits } from '@bagel/kit/inertia';
  import ReplyEditor from '#lib/components/modules/ReplyEditor.svelte';
  import PremiumMark from '#lib/components/shared/PremiumMark.svelte';
  import ModuleCommandList from '#lib/components/modules/ModuleCommandList.svelte';
  import ModuleCommandEditor, { commandLevel } from '#lib/components/modules/ModuleCommandEditor.svelte';
  import TriggerRuleEditor from '#lib/components/modules/TriggerRuleEditor.svelte';
  import { MATCH_KEY, TriggerRules } from '#lib/components/modules/trigger-rules.svelte';
  import Divider from '@bagel/ui/svelte/Divider.svelte';
  import type { ModuleEditorPageData } from '#lib/wire/modules';

  let data: ModuleEditorPageData = $props();

  const { t } = getI18n();
  const canUpgrade = $derived(!data.delegateOf || (data.sections ?? []).includes('billing'));
  const def = $derived(data.def);
  const modLabel = $derived(tModuleLabel(t, def));
  const modDescription = $derived(tModuleDescription(t, def));
  const hasReplies = $derived(def.replies.length > 0);
  const parentDef = $derived(def.parent ? moduleDef(def.parent) : undefined);

  // svelte-ignore state_referenced_locally
  let enabled = $state(data.enabled);
  // svelte-ignore state_referenced_locally
  let confirmedEnabled = data.enabled;
  // svelte-ignore state_referenced_locally
  let config = $state<Record<string, string>>({ ...data.config });
  // svelte-ignore state_referenced_locally
  let confirmedConfig = { ...data.config };
  // svelte-ignore state_referenced_locally
  let rev = $state<number>(data.revision ?? 0);

  const isTriggers = $derived(def.id === MOD.triggers);
  const rehearsable = $derived((def.commands ?? []).some((c) => !!c.preview));
  const hasInspector = $derived(isTriggers || hasReplies || rehearsable);
  const locked = $derived(data.locked === true);
  const hasDeck = $derived(hasInspector || (def.commands?.length ?? 0) > 0);

  reseedOnChange(() => data.def.id, () => {
    writeGeneration += 1;
    resetFromData();
    doClose();
  });

  $effect(() => {
    const incoming = data.revision ?? 0;
    if (pendingWrites > 0) return;
    untrack(() => { if (incoming > rev) resetFromData(); });
  });

  let modStatus = $state<Record<string, SaveState>>({});
  const timers = new Map<string, ReturnType<typeof setTimeout>[]>();
  function setStatus(key: string, s: SaveState) {
    for (const tm of timers.get(key) ?? []) clearTimeout(tm);
    timers.delete(key);
    modStatus = { ...modStatus, [key]: s };
  }
  function ackSaved(key: string) {
    setStatus(key, 'saved');
    timers.set(key, [setTimeout(() => (modStatus = { ...modStatus, [key]: 'idle' }), 3000)]);
  }
  function flagError(key: string) {
    setStatus(key, 'error');
    timers.set(key, [setTimeout(() => (modStatus = { ...modStatus, [key]: 'idle' }), 4000)]);
  }

  type PatchOutcome = 'saved' | 'conflict' | 'failed';
  let writeChain: Promise<unknown> = Promise.resolve();
  let writeGeneration = 0;
  let pendingWrites = $state(0);
  type RefetchEdits = { partial: Record<string, string>; enabled?: boolean };
  let refetchEdits: RefetchEdits | null = null;

  function resetFromData(edits?: RefetchEdits) {
    const reply = selectedReply;
    const keepDraft = inspectorDirty;
    confirmedEnabled = data.enabled;
    confirmedConfig = { ...data.config };
    enabled = edits?.enabled ?? data.enabled;
    config = { ...confirmedConfig, ...edits?.partial };
    rev = data.revision ?? 0;
    rulesCtl.reset(config.rules ?? '');
    if (reply && !keepDraft) editMessage = namespaceReplyTemplate(def.id, reply, config[reply.messageKey] ?? '');
  }

  async function reloadAfterConflict() {
    writeGeneration += 1;
    const edits: RefetchEdits = { partial: {} };
    refetchEdits = edits;
    const id = def.id;
    try {
      await invalidateAll();
      if (id === def.id) resetFromData(edits);
    } finally {
      refetchEdits = null;
    }
  }

  type Patch = { partial: Record<string, string>; requested?: boolean; target: ReturnType<typeof actionTarget>; active: ReturnType<typeof trackPage> };

  async function runPatch({ partial, requested, target, active }: Patch): Promise<PatchOutcome> {
    const en = requested ?? confirmedEnabled;
    const id = def.id;
    const body = { is_enabled: en ? 'on' : '', expected_rev: String(rev), partial: JSON.stringify(partial) };
    const payload = await postAction<ActionOk & { rev?: number; conflict?: boolean }>('patch', body, target);
    if (id !== def.id) return 'conflict';
    if (payload?.ok) {
      if (typeof payload.rev === 'number') rev = payload.rev;
      confirmedEnabled = en;
      confirmedConfig = { ...confirmedConfig, ...partial };
      return 'saved';
    }
    if (!(await active())) return 'conflict';
    if (payload?.conflict) {
      await reloadAfterConflict().catch(() => {});
      toast('danger', t('modules.patchConflict'));
      return 'conflict';
    }
    return 'failed';
  }

  function patch(partial: Record<string, string>, en?: boolean): Promise<PatchOutcome> {
    if (refetchEdits) {
      Object.assign(refetchEdits.partial, partial);
      if (en !== undefined) refetchEdits.enabled = en;
    }
    const generation = writeGeneration;
    const edit = { partial, requested: en, target: actionTarget(), active: trackPage() };
    pendingWrites += 1;
    const result = writeChain
      .then(() => generation === writeGeneration ? runPatch(edit) : 'conflict' as const)
      .finally(() => { pendingWrites -= 1; });
    writeChain = result.catch(() => {});
    return result;
  }

  async function optimisticWrite(write: {
    key: string;
    partial: Record<string, string>;
    enabled?: boolean;
    failText: string;
    revert?: () => void;
    onSaved?: () => void;
  }) {
    setStatus(write.key, 'saving');
    const id = def.id;
    const outcome = await patch(write.partial, write.enabled);
    if (id !== def.id) return;
    if (outcome === 'saved') {
      ackSaved(write.key);
      write.onSaved?.();
      return;
    }
    flagError(write.key);
    if (outcome === 'failed') {
      write.revert?.();
      revertSettings(write.partial);
      toast('danger', write.failText);
    }
  }

  function revertSettings(partial: Record<string, string>) {
    const next = { ...config };
    for (const [key, attempted] of Object.entries(partial)) {
      if (next[key] !== attempted) continue;
      if (key in confirmedConfig) next[key] = confirmedConfig[key];
      else delete next[key];
    }
    config = next;
  }

  let toggleTicket = 0;
  async function toggleModule() {
    const ticket = ++toggleTicket;
    enabled = !enabled;
    await optimisticWrite({
      key: 'module',
      partial: {},
      enabled,
      failText: t('modules.couldNotToggle', { label: modLabel }),
      revert: () => {
        if (ticket === toggleTicket) enabled = confirmedEnabled;
      }
    });
  }

  async function saveSetting(field: ModuleField, value: string) {
    await saveConfigValue(field.key, value);
  }

  async function saveConfigValue(key: string, value: string) {
    const before = config[key] ?? '';
    if (value.trim() === before.trim()) return;
    config = { ...config, [key]: value.trim() };
    await optimisticWrite({
      key: `setting:${key}`,
      partial: { [key]: value.trim() },
      failText: t('modules.saveFailed')
    });
  }

  function voiceControl(reply: ModuleReply) {
    const kind = reply.voiceAlert;
    if (!kind) return undefined;
    const key = alertVoiceKeys(kind).enabled;
    const value = config[key];
    return {
      kind,
      chatOn: enabled && replyEnabled(reply, config),
      checked: value === 'true' || (value !== 'false' && ALERT_VOICE_DEFAULTS[kind].enabled),
      allowed: data.voiceAllowed,
      status: modStatus[`setting:${key}`] ?? 'idle',
      onToggle: (checked: boolean) => void saveConfigValue(key, String(checked))
    };
  }

  async function toggleReply(reply: ModuleReply) {
    if (!reply.enableKey) return;
    const key = reply.enableKey;
    const was = replyEnabled(reply, config);
    const next = was ? 'off' : 'on';
    config = { ...config, [key]: next };
    await optimisticWrite({
      key: reply.key,
      partial: { [key]: next },
      failText: t('modules.couldNotToggle', { label: tModuleReplyPart(t, def.id, reply, 'label') })
    });
  }

  let expanded = $state<string | null>(null);
  let editMessage = $state('');
  let busy = $state(false);
  const selectedReply = $derived(expanded ? def.replies.find((r) => r.key === expanded) : undefined);
  const expandedCommand = $derived(expanded?.startsWith('cmd:') ? expanded.slice(4) : null);
  const selectedCommand = $derived(expandedCommand ? def.commands?.find((c) => c.trigger === expandedCommand) : undefined);

  function commandRole(command: ModuleCommandInfo): Perm | undefined {
    return command.permKey ? commandLevel(config[command.permKey], command.perm) : undefined;
  }

  function openCommand(command: ModuleCommandInfo) {
    if (locked) return;
    if (expandedCommand === command.trigger) {
      closeInspector();
      return;
    }
    discard.guard(() => {
      expanded = `cmd:${command.trigger}`;
    });
  }

  const discard = guardEdits(() => inspectorDirty, { onLeave: doClose });
  function doClose() {
    expanded = null;
    rulesCtl.index = null;
  }

  function openReply(reply: ModuleReply) {
    if (locked) return;
    if (expanded === reply.key) {
      closeInspector();
      return;
    }
    discard.guard(() => {
      editMessage = namespaceReplyTemplate(def.id, reply, config[reply.messageKey] ?? '');
      expanded = reply.key;
    });
  }
  function closeInspector() {
    discard.guard(doClose);
  }

  async function saveReply() {
    const r = selectedReply;
    if (!r || busy) return;
    editMessage = namespaceReplyTemplate(def.id, r, editMessage);
    config = { ...config, [r.messageKey]: editMessage };
    busy = true;
    await optimisticWrite({
      key: r.key,
      partial: { [r.messageKey]: editMessage },
      failText: t('modules.saveFailed'),
      onSaved: () => toast('success', t('modules.saved', { label: modLabel }))
    });
    busy = false;
  }

  // svelte-ignore state_referenced_locally
  const rulesCtl = new TriggerRules(data.config.rules ?? '', {
    get expanded() {
      return expanded;
    },
    set expanded(value) {
      expanded = value;
    },
    get editMessage() {
      return editMessage;
    },
    set editMessage(value) {
      editMessage = value;
    },
    get busy() {
      return busy;
    },
    set busy(value) {
      busy = value;
    },
    get locked() {
      return locked;
    },
    text: {
      newRule: () => t('modules.newRule'),
      match: (match) => t(MATCH_KEY[match]),
      event: (rule) => t('modules.ruleEvent', { phrase: rule.phrase || '…' }),
      saveFailed: () => t('modules.saveFailed'),
      couldNotToggle: (rule) => t('modules.couldNotToggle', { label: rule.phrase }),
      saved: () => t('modules.saved', { label: modLabel })
    },
    guard: discard.guard,
    closeInspector,
    doClose,
    setSaving: (key) => setStatus(key, 'saving'),
    ackSaved,
    flagError,
    persist: async (serialized) => {
      const outcome = await patch({ rules: serialized });
      if (outcome === 'saved') config = { ...config, rules: serialized };
      return outcome;
    }
  });
  const ruleRows: ModuleReply[] = $derived(rulesCtl.rows());

  let browserZone = $state('');
  let tzZones = $state<string[]>([]);
  $effect(() => {
    try {
      browserZone = new Intl.DateTimeFormat().resolvedOptions().timeZone ?? '';
      const list: string[] = Intl.supportedValuesOf?.('timeZone') ?? [];
      tzZones = browserZone && !list.includes(browserZone) ? [...list, browserZone].sort() : list;
    } catch {
      tzZones = browserZone ? [browserZone] : [];
    }
  });

  const inspectorDirty = $derived.by(() => {
    if (!expanded) return false;
    if (isTriggers) return rulesCtl.dirty();
    if (selectedReply) return editMessage !== namespaceReplyTemplate(def.id, selectedReply, config[selectedReply.messageKey] ?? '');
    return false;
  });

  const editing = $derived(!!expanded);
  const inspectorTitle = $derived(
    isTriggers ? (rulesCtl.index === -1 ? t('modules.newTrigger') : t('modules.editTrigger')) : selectedReply ? tModuleReplyPart(t, def.id, selectedReply, 'label') : (selectedCommand?.trigger ?? t('modules.inspector'))
  );

  let replyQuery = $state('');
  const showReplyFilter = $derived(!isTriggers && def.replies.length > 6);
  const visibleReplies = $derived.by(() => {
    const q = replyQuery.trim().toLowerCase();
    const all = def.replies.map((reply, i) => ({ reply, i }));
    if (!q || !showReplyFilter) return all;
    return all.filter(({ reply }) =>
      `${tModuleReplyPart(t, def.id, reply, 'label')}\n${config[reply.messageKey] ?? ''}`.toLowerCase().includes(q)
    );
  });

  const replyGroups = $derived(groupRows(visibleReplies, ({ reply }) => reply.group));

  const hasSettings = $derived((def.settings ?? []).some((s) => !s.hidden));
  const hasCommands = $derived((def.commands?.length ?? 0) > 0);
  const navItems = $derived([
    ...(hasSettings ? [{ href: '#mod-settings', label: t('modules.settingsTitle') }] : []),
    ...(isTriggers || hasReplies ? [{ href: '#mod-replies', label: isTriggers ? t('modules.triggerRulesTitle') : t('modules.repliesLabel') }] : []),
    ...(hasCommands ? [{ href: '#mod-commands', label: t('modules.commandsTitle') }] : [])
  ]);

</script>

<section class="screen active">
  <nav class="crumbs" aria-label={t('modules.breadcrumbLabel')}>
    <ol>
      <li><TextLink variant="quiet" touch icon="arrowLeft" href="/modules" label={t('modules.allModules')} /></li>
      <li class="crumb-sep" aria-hidden="true"><Text as="span" size="sm" tone="muted">/</Text></li>
      <li><Text as="span" size="sm" tone="accent" aria-current="page">{modLabel}</Text></li>
    </ol>
  </nav>

  <PageHead eyebrow={t('modules.detailEyebrow')} description={modDescription} clip>{modLabel}</PageHead>

  {#if data.degraded}
    <AlertBanner>{t('modules.degraded')}</AlertBanner>
  {/if}

  {#if data.locked}
    <AlertBanner tone="warning">
      {t('modules.betaLockedBody')}{#if !canUpgrade} {t('modules.betaAskOwner', { login: data.delegateLogin ?? '' })}{/if}
      {#snippet actions()}
        {#if canUpgrade}
          <ButtonLink href="/billing" variant="ghost">{t('modules.betaUpgrade')}</ButtonLink>
        {/if}
      {/snippet}
    </AlertBanner>
  {/if}

  {#if parentDef}
    <AlertBanner tone="warning">
      {t('modules.nestedUnder', { parent: tModuleLabel(t, parentDef) })}
      {#snippet actions()}
        <ButtonLink href={parentDef.href ?? `/modules/${parentDef.id}`} variant="ghost">{t('modules.nestedUnderLink', { parent: tModuleLabel(t, parentDef) })}</ButtonLink>
      {/snippet}
    </AlertBanner>
  {/if}

  {#if navItems.length > 1}
    <SectionNav label={t('modules.sectionNav')} items={navItems} />
  {/if}

  {#if !def.parent}
  <div class="settings-card">
    <Card flush>
      <div class="master-row">
        <div class="tr-text">
          <Heading level={6} as="h2">{t('modules.moduleStatus')}</Heading>
          <Text as="span" size="xs" tone="muted">{t('modules.enabledHelp')}</Text>
        </div>
        {#if data.locked}
          <PremiumMark />
          <Switch checked={false} disabled label={t('modules.toggleAria', { label: modLabel })} />
        {:else}
          <Tag tone={enabled ? 'live' : 'quiet'} mark={enabled ? 'solid' : 'hollow'}>
            {enabled ? t('modules.statusOn') : t('modules.statusOff')}
          </Tag>
          <SaveStatus state={modStatus['module'] ?? 'idle'} />
          <Switch
            checked={enabled}
            label={t('modules.toggleAria', { label: modLabel })}
            busy={modStatus['module'] === 'saving'}
            onCheckedChange={toggleModule}
          />
        {/if}
      </div>
      {#if !enabled}
        <Divider flush />
        <div class="disabled-note">
          <AlertBanner tone="warning" role="status" flush strong>
            {t('modules.offBanner')}
            {#snippet actions()}{#if !data.locked}<Button onclick={toggleModule}>{t('modules.turnOn')}</Button>{/if}{/snippet}
          </AlertBanner>
        </div>
      {/if}
    </Card>
  </div>
  {/if}

  {#if (def.settings ?? []).length}
    <div id="mod-settings" class="settings-card anchor" tabindex="-1">
      <Card flush>
        <div class="section-head">
          <Heading level={6} as="h2" variant="eyebrow">{t('modules.settingsTitle')}</Heading>
          {#if locked}
            <span class="lock-hint"><PremiumMark /></span>
          {:else}
            <span class="autosave"><Text as="span" size="xs" tone="muted">{t('modules.autoSaveNote')}</Text></span>
          {/if}
        </div>
        <ModuleSettingsForm
          {def} {config} {modStatus} {saveSetting} {locked}
          requiresOff={data.requiresOff} {browserZone} {tzZones}
        />
      </Card>
    </div>
  {/if}

  {#if hasDeck}
    <DeckLayout inspecting={editing && hasInspector}>
      <DeckList>
        {#if isTriggers}
          <div class="section-head rules-head anchor" id="mod-replies" tabindex="-1">
            <div class="rh-text">
              <Heading level={6} as="h2" variant="eyebrow">{t('modules.triggerRulesTitle')}</Heading>
              <Text as="span" size="xs" tone="muted">{t('modules.triggerRulesHint')}</Text>
            </div>
            {#if locked}<span class="lock-hint"><PremiumMark /></span>{/if}
            <Button variant="ghost" onclick={() => rulesCtl.add()} disabled={locked || busy}>{t('modules.addTrigger')}</Button>
          </div>
          <Divider flush />
          {#if ruleRows.length}
            <ul class="list" aria-label={t('modules.triggerRulesTitle')}>
              {#each ruleRows as reply, i (reply.key)}
                <li>
                  <ReplyRow
                    moduleId={def.id}
                    {reply}
                    message={rulesCtl.rules[i].response}
                    index={i + 1}
                    status={modStatus[reply.key] ?? 'idle'}
                    expanded={expanded === reply.key}
                    enabled={rulesCtl.rules[i].enabled}
                    disabled={locked || busy}
                    onExpand={() => { if (!busy) rulesCtl.open(i); }}
                    onToggle={() => rulesCtl.toggle(i)}
                  />
                </li>
              {/each}
            </ul>
          {:else}
            <EmptyState title={t('modules.noTriggersTitle')} body={t('modules.noTriggersBody')} />
          {/if}
        {:else if hasReplies}
          <div class="section-head rules-head anchor" id="mod-replies" tabindex="-1">
            <div class="rh-text"><Heading level={6} as="h2" variant="eyebrow">{t('modules.repliesLabel')}</Heading></div>
            {#if locked}<span class="lock-hint"><PremiumMark /></span>{/if}
            {#if showReplyFilter}
              <div class="reply-filter">
                <SearchInput bind:value={replyQuery} placeholder={t('modules.replyFilterPh')} aria-label={t('modules.replyFilterLabel')} clearLabel={t('modules.searchClear')} autocomplete="off" fill />
              </div>
            {/if}
          </div>
          <Divider flush />
          {#each replyGroups as group (group.label)}
            {#if group.label}<RowGroupHead label={group.label} count={group.rows.length} />{/if}
            <ul class="list" aria-label={group.label || t('modules.repliesLabel')}>
              {#each group.rows as { reply, i } (reply.key)}
                <li>
                  <ReplyRow
                    moduleId={def.id}
                    {reply}
                    message={config[reply.messageKey] ?? ''}
                    index={i + 1}
                    status={modStatus[reply.key] ?? 'idle'}
                    expanded={expanded === reply.key}
                    enabled={reply.enableKey ? replyEnabled(reply, config) : undefined}
                    disabled={locked}
                    onExpand={() => openReply(reply)}
                    onToggle={() => toggleReply(reply)}
                  />
                </li>
              {/each}
            </ul>
          {/each}
          {#if visibleReplies.length === 0}
            <div class="reply-none"><Text size="sm" tone="muted">{t('modules.replyFilterNone')}</Text></div>
          {/if}
        {/if}

        <ModuleCommandList
          sectionId="mod-commands"
          moduleId={def.id}
          commands={def.commands ?? []}
          expanded={expandedCommand}
          roleOf={commandRole}
          onExpand={rehearsable ? openCommand : undefined}
          disabledTriggers={config[DISABLED_TRIGGERS_KEY] ?? ''}
          {locked}
          status={modStatus[`setting:${DISABLED_TRIGGERS_KEY}`] ?? 'idle'}
          onDisabledTriggersChange={(next) => saveConfigValue(DISABLED_TRIGGERS_KEY, next)}
          replyConfig={config}
        />
      </DeckList>

      {#if hasInspector && editing}
        <InspectorSurface
          open
          title={inspectorTitle}
          controls="module-editor"
          closeLabel={t('modules.closeEditor')}
          onClose={closeInspector}
        >
          {#if isTriggers}
            <Scroller fill padding="16px" smooth>
              {#key expanded}
                <TriggerRuleEditor
                  bind:phrase={rulesCtl.phrase}
                  bind:match={rulesCtl.match}
                  bind:message={editMessage}
                  {busy}
                  isNew={rulesCtl.index === -1}
                  onSave={() => rulesCtl.save()}
                  onCancel={closeInspector}
                  onDelete={() => rulesCtl.askDelete()}
                />
              {/key}
            </Scroller>
          {:else if selectedReply}
            <Scroller fill padding="16px" smooth>
              {#key selectedReply.key}
                <ReplyEditor moduleId={def.id} reply={selectedReply} bind:message={editMessage} {busy}
                  voice={voiceControl(selectedReply)} voiceDisabled={locked} onCancel={closeInspector} onSave={saveReply} />
              {/key}
            </Scroller>
          {:else if selectedCommand}
            <Scroller fill padding="16px" smooth>
              <ModuleCommandEditor
                moduleId={def.id}
                command={selectedCommand}
                role={commandRole(selectedCommand)}
                status={modStatus[`setting:${selectedCommand.permKey}`] ?? 'idle'}
                disabled={locked}
                onRole={(role) => saveConfigValue(selectedCommand.permKey ?? '', role)}
              />
            </Scroller>
          {/if}
        </InspectorSurface>
      {/if}
    </DeckLayout>
  {/if}
</section>

<ConfirmDialog
  open={rulesCtl.deleteIndex !== null}
  title={t('modules.deleteRuleTitle')}
  body={t('modules.deleteRuleBody', { phrase: rulesCtl.deletePhrase })}
  confirmLabel={t('common.delete')}
  cancelLabel={t('common.cancel')}
  onCancel={() => (rulesCtl.deleteIndex = null)}
  onConfirm={() => rulesCtl.confirmDelete()}
  tone="danger"
/>

<ConfirmDialog
  open={discard.open}
  title={t('modules.discardTitle')}
  body={t('modules.discardBody')}
  confirmLabel={t('modules.discard')}
  cancelLabel={t('modules.keepEditing')}
  onCancel={discard.cancel}
  onConfirm={discard.confirm}
  tone="danger"
/>

<style>
  .crumbs { margin-bottom: 8px; }
  .crumbs ol {
    display: flex;
    align-items: center;
    flex-wrap: wrap;
    gap: 8px;
    margin: 0;
    padding: 0;
    list-style: none;
  }
  .crumb-sep { opacity: 0.5; }

  .settings-card { margin-bottom: 16px; }
  .master-row { display: flex; align-items: center; gap: 12px; padding: 16px; }
  .tr-text { display: flex; flex-direction: column; gap: 4px; margin-right: auto; min-width: 0; }

  .section-head {
    display: flex;
    align-items: center;
    gap: 12px;
    padding: 12px 16px;
  }

  .list { list-style: none; margin: 0; padding: 0; }

  .anchor { scroll-margin-top: calc(58px + env(safe-area-inset-top, 0px) + 56px); }
  .anchor:focus { outline: none; }
  .lock-hint { flex: none; }
  .autosave { margin-left: auto; }
  .reply-filter { width: min(260px, 44vw); flex: none; }
  .reply-none { padding: 16px; }
  .rh-text { display: flex; flex-direction: column; gap: 4px; margin-right: auto; min-width: 0; }
</style>
