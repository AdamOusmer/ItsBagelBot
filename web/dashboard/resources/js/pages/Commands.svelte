<script lang="ts">
	// Copyright (c) 2026 Adam Ousmer. All rights reserved.
	// Proprietary. No license granted. See LICENSE.md.
  import { formatCounterValue } from '@bagel/kit/validation';
  import { onDestroy, onMount, tick, untrack } from 'svelte';
  import { postAction as postActionShared, reseedOnChange } from '#lib/client-actions.svelte';
  import { invalidate, replaceState } from '$app/navigation';
  import { expectEcho } from '#lib/local-write';
  import type { SubmitFunction } from '$app/forms';
  import { createDiscardGuard } from '@bagel/ui/svelte/discard-guard';
  import { isShortcut } from '@bagel/ui/lib/hotkeys';
  import DeckLayout from '@bagel/ui/svelte/DeckLayout.svelte';
  import CardHead from '@bagel/ui/svelte/CardHead.svelte';
  import Kbd from '@bagel/ui/svelte/Kbd.svelte';
  import Icon from '@bagel/ui/svelte/Icon.svelte';
  import Label from '@bagel/ui/svelte/Label.svelte';
  import SearchInput from '@bagel/ui/svelte/SearchInput.svelte';
  import Text from '@bagel/ui/svelte/Text.svelte';
  import PageHead from '@bagel/ui/svelte/PageHead.svelte';
  import '@bagel/ui/styles/elements/collapse.css';
  import Scroller from '@bagel/ui/svelte/Scroller.svelte';
  import PageToolbar from '@bagel/ui/svelte/PageToolbar.svelte';
  import AlertBanner from '@bagel/ui/svelte/AlertBanner.svelte';
  import Button from '@bagel/ui/svelte/Button.svelte';
  import Select from '@bagel/ui/svelte/Select.svelte';
  import DeckList from '@bagel/ui/svelte/DeckList.svelte';
  import EmptyState from '@bagel/ui/svelte/EmptyState.svelte';
  import InspectorSurface from '@bagel/ui/svelte/InspectorSurface.svelte';
  import ConfirmDialog from '@bagel/ui/svelte/ConfirmDialog.svelte';
  import SegmentedControl from '@bagel/ui/svelte/SegmentedControl.svelte';
  import { toast } from '@bagel/ui/svelte/toast';
  import {
    normName,
    getI18n,
    tPerm,
    toastFailure,
    builtinDef,
    BUILTIN_NAMES,
    validateCommand,
    persistCommandActive,
    overlayLiveActive,
    usesCount,
    PERMS,
    COMMAND_NAME_MAX,
    actionPayload,
    type CommandView,
    type CommandErrors,
    type Perm
  } from '@bagel/kit';
  import type { SaveState } from '@bagel/ui/svelte/SaveStatus.svelte';
  import CommandRow from '#lib/components/commands/CommandRow.svelte';
  import type { SourceDef } from '#lib/components/commands/fetches/FetchSourcePicker.svelte';
  import BulkBar from '#lib/components/commands/BulkBar.svelte';
  import PublicPageChip from '#lib/components/commands/PublicPageChip.svelte';
  import StarterCommands from '#lib/components/commands/StarterCommands.svelte';
  import { rovingList } from '#lib/components/commands/roving';
  import { COMPOSE_PARAMS, parseComposeLink, type ComposeLink } from '#lib/components/commands/compose-link';
  import { STATE_FILTERS, bulkOutcome, indexCommands, listCommands, type BulkResult, type PermFilter, type SortKey, type StateFilter } from '#lib/components/commands/list-model';
  import { saveFailureErrors, isUnavailable, type SaveFailure } from '#lib/components/commands/save-errors';
  import type { Starter } from '#lib/components/commands/starters';
  import { loadDraft, draftSavePlan, rebaseDraft, clearDraft, saveDraft, draftedNames, draftsMatch, discardLegacyDrafts, draftRef, type CommandDraft, type DraftRef } from '#lib/components/commands/drafts';
  import { warmOnIntent } from '#lib/warm-on-intent';
  const loadInspectors = () => Promise.all([
    import('#lib/components/commands/CommandEditor.svelte'),
    import('#lib/components/commands/BuiltinInspector.svelte')
  ]);
  const loadChatPreview = () => import('#lib/components/commands/ChatPreview.svelte');

  let data = $props();

  const { t, locale } = getI18n();
  const failed = toastFailure(toast);

  // svelte-ignore state_referenced_locally
  let items = $state.raw<CommandView[]>(data.commands ?? []);

  let fetchDefs = $derived<SourceDef[]>(data.fetches?.defs ?? []);
  const fetchKeys = $derived<{ label: string }[]>(data.fetches?.keys ?? []);

  type ActionResult = SaveFailure & {
    ok: boolean;
    action?: 'created' | 'updated' | 'deleted';
    name?: string;
    original?: string;
    silent?: boolean;
    error?: string;
    command?: CommandView;
    op?: 'enable' | 'disable' | 'delete';
    results?: BulkResult[];
  };

  function replaceRows(name: string, original: string | undefined, next: CommandView[]) {
    const kept: CommandView[] = [];
    const removed: CommandView[] = [];
    for (const c of items) {
      if (c.name === name || c.name === original) removed.push(c);
      else kept.push(c);
    }
    kept.push(...next);
    items = kept;
    return removed;
  }

  function applyResult(d: ActionResult) {
    const row = d.command;
    if (!row) return;
    const prev = model.byName.get(row.name) ?? model.byName.get(d.original ?? '');
    const next = d.action === 'updated'
      ? { ...row, uses: row.uses ?? prev?.uses, created_at: row.created_at ?? prev?.created_at }
      : row;
    replaceRows(row.name, d.original, [next]);
    if (!d.silent) {
      const key = d.action === 'created' ? 'commands.toastCreated' : 'commands.toastUpdated';
      toast('success', t(key, { name: row.name }));
    }
  }

  const rowStatus = $state<Record<string, SaveState>>({});
  const rowEls = $state<Record<string, HTMLElement | null>>({});
  const statusTimers = new Map<string, ReturnType<typeof setTimeout>>();

  reseedOnChange(() => data.commands, (next) => {
    items = next ?? [];
    for (const name of Object.keys(rowStatus)) {
      if (rowStatus[name] === 'saving') delete rowStatus[name];
    }
  });

  onDestroy(() => {
    for (const timer of statusTimers.values()) clearTimeout(timer);
  });

  function setStatus(name: string, state: 'saving' | 'saved' | 'error') {
    clearTimeout(statusTimers.get(name));
    statusTimers.delete(name);
    rowStatus[name] = state;
    if (state === 'saving') return;
    const timer = setTimeout(() => {
      delete rowStatus[name];
      statusTimers.delete(name);
    }, state === 'saved' ? 3000 : 4000);
    statusTimers.set(name, timer);
  }

  const STATE_LABEL_KEYS = {
    all: 'commands.filterAll',
    active: 'commands.filterActive',
    disabled: 'commands.filterDisabled',
    builtin: 'commands.filterBuiltin',
    custom: 'commands.filterCustom'
  } as const;

  let stateFilter = $state<StateFilter>('all');
  let permFilter = $state<string>('all');
  let sortKey = $state<string>('uses');
  let search = $state('');
  let lingering = $state<ReadonlySet<string>>(new Set());

  $effect(() => {
    void [stateFilter, permFilter, search];
    lingering = new Set();
  });

  const numberFormat = $derived(new Intl.NumberFormat(locale));
  const model = $derived(indexCommands(items));
  const sorted = $derived(model.sorted(sortKey as SortKey));
  const { counts, rows, custom, builtin, usesMax } = $derived(
    listCommands(sorted, { state: stateFilter, perm: permFilter as PermFilter, search, keep: lingering })
  );
  const stateOptions = $derived(
    STATE_FILTERS.map((f) =>
      t('commands.filterWithCount', { label: t(STATE_LABEL_KEYS[f]), count: numberFormat.format(counts[f]) })
    )
  );
  const stateValue = {
    get: () => stateOptions[STATE_FILTERS.indexOf(stateFilter)],
    set: (label: string) => (stateFilter = STATE_FILTERS[stateOptions.indexOf(label)] ?? 'all')
  };
  const sortOptions = $derived([
    { value: 'uses', label: t('commands.sortUses') },
    { value: 'name', label: t('commands.sortName') },
    ...(model.hasCreatedAt ? [{ value: 'recent', label: t('commands.sortRecent') }] : [])
  ]);
  const permOptions = $derived([
    { value: 'all', label: t('commands.permAll') },
    ...PERMS.map((p) => ({ value: p, label: tPerm(t, p) }))
  ]);

  const groups = $derived(
    [
      {
        key: 'custom',
        label: t('commands.groupYours'),
        note: t('commands.groupYoursNote'),
        rows: custom
      },
      {
        key: 'builtin',
        label: t('commands.groupBuiltin'),
        note: t('commands.groupBuiltinNote'),
        rows: builtin
      }
    ].filter((g) => g.rows.length > 0)
  );

  const showStarters = $derived(
    !data.degraded &&
      model.customNames.length === 0 &&
      (stateFilter === 'all' || stateFilter === 'custom') &&
      permFilter === 'all' &&
      search === ''
  );

  const NEW = '__new__';
  let expanded = $state<string | null>(null);
  let editorDraft = $state<CommandDraft | null>(null);
  let serverErrors = $state<CommandErrors | null>(null);
  let busy = $state(false);
  let draftVersion = $state(0);

  const needsFetches = $derived(editorDraft !== null && !editorDraft.builtin && !data.fetches);
  $effect(() => {
    if (needsFetches) void loadEditorFetches();
  });

  async function loadEditorFetches() {
    await invalidate('commands:fetches').catch(() => {});
    await tick();
    if (needsFetches) toast('danger', t('commands.errUnavailable'));
  }

  function blankDraft(): CommandDraft {
    return {
      edit: false,
      name: '',
      originalName: '',
      aliases: [],
      response: '',
      perm: 'everyone',
      cooldown: 0,
      user_cooldown: 0,
      allowed_user_id: '',
      bump_counter: '',
      stream_online_only: false,
      is_active: true
    };
  }

  function fromView(c: CommandView): CommandDraft {
    return {
      edit: true,
      command_id: c.command_id,
      revision: c.revision,
      name: c.name,
      originalName: c.name,
      aliases: [...(c.aliases ?? [])],
      response: c.response,
      perm: (c.perm ?? 'everyone') as Perm,
      cooldown: c.cooldown ?? 0,
      user_cooldown: c.user_cooldown ?? 0,
      allowed_user_id: c.allowed_user_id ?? '',
      bump_counter: c.bump_counter ?? '',
      stream_online_only: c.stream_online_only === true,
      is_active: c.is_active,
      builtin: c.builtin === true
    };
  }

  let editorGen = $state(0);

  const committedDraft = $derived.by<CommandDraft | null>(() => {
    if (!editorDraft || editorDraft.builtin) return null;
    if (editorDraft.edit) {
      const cmd = model.byName.get(editorDraft.originalName);
      return cmd ? fromView(cmd) : null;
    }
    return blankDraft();
  });
  const isDirty = $derived(
    !!editorDraft && !editorDraft.builtin && committedDraft !== null && !draftsMatch(editorDraft, committedDraft, editorDraft.edit)
  );

  const discard = createDiscardGuard(
    () => isDirty,
    () => {
      if (editorDraft && !editorDraft.builtin) clearDraft(draftRef(data.board, editorDraft));
      draftVersion++;
    }
  );

  let openerKey = NEW;
  const NEW_BUTTON_ID = 'commands-new';

  function doOpenNew(seed: Partial<CommandDraft> = {}) {
    serverErrors = null;
    const draft = loadDraft({ board: data.board, name: '', edit: false }) ?? blankDraft();
    editorDraft = { ...draft, ...seed };
    expanded = NEW;
    openerKey = NEW;
    editorGen++;
  }
  function doOpenEdit(c: CommandView) {
    serverErrors = null;
    openerKey = c.name;
    expanded = c.name;
    editorGen++;
    if (c.builtin) {
      editorDraft = { ...blankDraft(), edit: true, name: c.name, originalName: c.name, is_active: c.is_active, builtin: true };
      return;
    }
    editorDraft = overlayLiveActive(loadDraft({ board: data.board, name: c.name, edit: true }) ?? fromView(c), c.is_active);
  }

  $effect(() => {
    const d = editorDraft;
    const live =
      d && d.edit && !d.builtin ? model.byName.get(d.originalName) : undefined;
    if (!d || !live) return;
    if (d.is_active === live.is_active) return;
    untrack(() => {
      editorDraft = overlayLiveActive(d, live.is_active);
    });
  });
  function restoreFocus(key: string) {
    void tick().then(() => {
      const active = document.activeElement;
      if (active && active !== document.body) return;
      const row = rowEls[key]?.querySelector<HTMLElement>('.bb-row__primary');
      (row ?? document.getElementById(NEW_BUTTON_ID))?.focus();
    });
  }

  function doCloseEditor() {
    const key = openerKey;
    editorGen++;
    expanded = null;
    editorDraft = null;
    serverErrors = null;
    draftVersion++;
    restoreFocus(key);
  }

  function openNew() {
    discard.guard(() => doOpenNew());
  }

  const typedName = $derived(normName(search));
  const canCreateTyped = $derived(
    typedName.length > 1 &&
      typedName.length <= COMMAND_NAME_MAX &&
      !model.byName.has(typedName) &&
      !BUILTIN_NAMES.has(typedName)
  );
  function createTyped() {
    const name = typedName;
    discard.guard(() => doOpenNew({ name }));
  }

  function openStarter(starter: Starter) {
    discard.guard(() => doOpenNew({ name: normName(starter.name), response: starter.response }));
  }

  function matchingCustom(name: string) {
    const row = model.byName.get(name);
    return row?.builtin ? undefined : row;
  }

  function openExisting(name: string) {
    const c = matchingCustom(name);
    if (c) discard.guard(() => doOpenEdit(c));
  }

  function showNewEditor(errors: CommandErrors | null, draft: CommandDraft) {
    serverErrors = errors;
    editorDraft = draft;
    expanded = NEW;
    editorGen++;
  }

  let composeDraft = $state<CommandDraft | null>(null);
  let confirmDraftSave = $state<(() => void) | null>(null);
  let composeBusy = $state(false);
  const composeName = $derived(composeDraft?.edit ? composeDraft.originalName : composeDraft?.name ?? '');
  const composeReplaces = $derived(!!confirmDraftSave || !!matchingCustom(composeName));

  onMount(() => {
    discardLegacyDrafts();
    const url = new URL(window.location.href);
    if (url.hash === '#' + NEW_BUTTON_ID) {
      openNew();
      url.hash = '';
      setTimeout(() => replaceState(url, {}), 0);
      return;
    }
    if (url.searchParams.get('compose') !== '1') return;
    stageComposeLink(parseComposeLink(url.searchParams));
    for (const key of COMPOSE_PARAMS) url.searchParams.delete(key);
    setTimeout(() => replaceState(url, {}), 0);
  });

  function stageComposeLink(link: ComposeLink) {
    const draft: CommandDraft = { ...blankDraft(), ...link };
    const problems = validateCommand({
      name: draft.name,
      aliases: draft.aliases,
      response: draft.response,
      cooldown: draft.cooldown,
      userCooldown: draft.user_cooldown,
      allowedUserId: '',
      bumpCounter: ''
    });
    if (BUILTIN_NAMES.has(draft.name)) problems.name = t('commands.errBuiltinName');
    if (Object.keys(problems).length === 0) composeDraft = draft;
    else showNewEditor(problems, draft);
  }

  function composeCancel() {
    if (composeBusy) return;
    confirmDraftSave = null;
    composeDraft = null;
  }

  async function composeConfirm() {
    const d = composeDraft;
    if (!d || composeBusy) return;
    if (confirmDraftSave) {
      const submit = confirmDraftSave;
      composeCancel();
      submit();
      return;
    }
    composeBusy = true;
    const existing = matchingCustom(d.name);
    const view = optimisticView(d, d.name, existing?.is_active ?? true, existing);
    const body = formDataFor(view);
    if (existing) {
      body.set('edit', '1');
      body.set('original_name', d.name);
      setCommandGuard(body, existing);
    }
    setStatus(d.name, 'saving');
    const payload = await postAction('save', body);
    composeBusy = false;
    composeDraft = null;
    if (payload?.ok) {
      landCompose(view, payload);
      return;
    }
    setStatus(d.name, 'error');
    showNewEditor(saveFailureErrors(payload, t), d);
    if (!serverErrors) failed(payload, t('commands.toastSaveFailed'));
  }

  function landCompose(view: CommandView, payload: ActionResult) {
    applyResult(payload);
    if (!payload.command) replaceRows(view.name, undefined, [view]);
    setStatus(view.name, 'saved');
  }
  function openEdit(c: CommandView) {
    if (expanded === c.name) {
      closeEditor();
      return;
    }
    discard.guard(() => doOpenEdit(c));
  }
  function closeEditor() {
    discard.guard(doCloseEditor);
  }

  const draftedRows = $derived.by(() => {
    void draftVersion;
    return draftedNames(data.board);
  });

  function canSubmitDraft(draft: CommandDraft, live: CommandView | undefined, form: HTMLFormElement) {
    const plan = draftSavePlan(draft, live);
    if (plan === 'save') return true;
    if (plan === 'unavailable') {
      toast('danger', t('commands.errUnavailable'));
      return false;
    }
    const generation = editorGen;
    composeDraft = draft;
    confirmDraftSave = () => {
      if (editorGen !== generation || !editorDraft) return;
      Object.assign(editorDraft, plan);
      form.requestSubmit();
    };
    return false;
  }

  const saveSubmit: SubmitFunction = ({ formData, formElement, cancel }) => {
    const d = editorDraft;
    if (!d) return cancel();
    const key = normName(d.name);
    const currentName = d.edit ? normName(d.originalName) : key;
    const submittedGen = editorGen;
    const live = model.byName.get(currentName);
    if (!canSubmitDraft(d, live, formElement)) return cancel();
    const submitted = $state.snapshot(d) as CommandDraft;
    expectEcho(data.board);
    const isActive = persistCommandActive(d.edit, d.is_active, live?.is_active);
    formData.set('is_active', isActive ? 'on' : '');
    if (d.edit) setCommandGuard(formData, d);

    const prevRows = replaceRows(key, currentName, [optimisticView(d, key, isActive, live)]);
    busy = true;
    setStatus(key, 'saving');

    return async ({ result }) => {
      busy = false;
      const payload = actionPayload<ActionResult>(result);
      const stillOpen = editorGen === submittedGen;

      if (result.type === 'success' && payload?.ok) {
        landSave(submitted, key, payload, stillOpen);
        return;
      }

      replaceRows(key, currentName, prevRows);
      delete rowStatus[key];
      setStatus(currentName, 'error');
      reportSaveFailure(payload, stillOpen);
    };
  };

  function optimisticView(d: CommandDraft, key: string, isActive: boolean, live: CommandView | undefined): CommandView {
    return {
      name: key,
      command_id: live?.command_id,
      revision: live?.revision,
      aliases: d.aliases.map(normName).filter(Boolean),
      response: d.response,
      is_active: isActive,
      stream_online_only: d.stream_online_only,
      perm: d.perm,
      cooldown: Math.floor(Number(d.cooldown) || 0),
      user_cooldown: Math.floor(Number(d.user_cooldown) || 0),
      allowed_user_id: d.allowed_user_id.replace(/\D/g, ''),
      bump_counter: d.bump_counter,
      uses: live?.uses,
      created_at: live?.created_at
    };
  }

  function landSave(submitted: CommandDraft, key: string, payload: ActionResult, stillOpen: boolean) {
    applyResult({ ...payload, silent: true });
    setStatus(key, 'saved');
    const ref = draftRef(data.board, submitted);
    const current = stillOpen ? editorDraft : loadDraft(ref);
    const saved = payload.command;
    if (!saved) return;
    const editedSince = current && !draftsMatch(current, submitted, submitted.edit);
    const next = editedSince ? rebaseDraft(current, saved) : fromView(saved);
    clearDraft(ref);
    if (editedSince) saveDraft(draftRef(data.board, next), next);
    draftVersion++;
    if (!stillOpen) return;
    editorDraft = next;
    expanded = saved.name;
    openerKey = saved.name;
    serverErrors = null;
    editorGen++;
  }

  function reportSaveFailure(payload: ActionResult | undefined, stillOpen: boolean) {
    const errs = saveFailureErrors(payload, t);
    if (stillOpen) serverErrors = errs;
    if (errs && stillOpen) return;
    failed(payload, t(isUnavailable(payload) ? 'commands.errUnavailable' : 'commands.toastSaveFailed'));
  }

  function linger(names: Iterable<string>) {
    lingering = new Set([...lingering, ...names]);
  }

  type FailKey = 'commands.toastToggleFailed' | 'commands.toastSaveFailed';

  function forgetMissing(name: string) {
    if (expanded === name) doCloseEditor();
    delete rowStatus[name];
  }

  function removeMissing(row: CommandView) {
    items = items.filter((x) => x !== row);
    forgetMissing(row.name);
    if (selected.has(row.name)) toggleSelect(row.name);
  }

  function patchRow(before: CommandView, patch: Partial<CommandView>, failKey: FailKey) {
    const { name } = before;
    const next = { ...before, ...patch };
    items = items.map((x) => (x === before ? next : x));
    if ('is_active' in patch) linger([name]);
    setStatus(name, 'saving');

    return (payload: ActionResult | null | undefined) => settleRow(before, next, payload, failKey);
  }

  function settleRow(before: CommandView, next: CommandView, payload: ActionResult | null | undefined, failKey: FailKey) {
    const { name } = next;
    if (model.byName.get(name) !== next) return;
    if (payload?.ok) {
      const saved = payload.command;
      if (saved?.command_id && saved.command_id === editorDraft?.command_id && editorDraft.revision === before.revision) {
        editorDraft.revision = saved.revision;
      }
      applyResult(payload);
      setStatus(name, 'saved');
      return;
    }
    if (payload?.code === 'missing') {
      removeMissing(next);
    } else {
      items = items.map((x) => (x === next ? before : x));
      setStatus(name, 'error');
    }
    failed(payload, t(failKey));
  }

  const rowSubmit =
    (c: CommandView, patch: (formData: FormData, row: CommandView) => Partial<CommandView>, failKey: FailKey): SubmitFunction =>
    ({ formData }) => {
      setCommandGuard(formData, c);
      const settle = patchRow(c, patch(formData, c), failKey);
      return ({ result }) => settle(actionPayload<ActionResult>(result));
    };

  const toggleSubmit = (c: CommandView) =>
    rowSubmit(c, (_, row) => ({ is_active: !row.is_active }), 'commands.toastToggleFailed');
  const replySubmit = (c: CommandView) =>
    rowSubmit(c, (formData) => ({ response: String(formData.get('reply') ?? '') }), 'commands.toastSaveFailed');
  const accessSubmit = (c: CommandView) =>
    rowSubmit(c, (formData) => ({ perm: String(formData.get('perm') ?? '') as Perm }), 'commands.toastSaveFailed');

  function postAction(action: string, body: FormData): Promise<ActionResult | null> {
    expectEcho(data.board);
    return postActionShared<ActionResult>(action, body);
  }

  function setCommandGuard(body: FormData, row: Pick<CommandView, 'command_id' | 'revision'>, suffix = '') {
    if (!row.command_id || !row.revision) return;
    body.set('expected_id' + suffix, String(row.command_id));
    body.set('expected_rev' + suffix, String(row.revision));
  }

  function formDataFor(c: CommandView): FormData {
    const body = new FormData();
    body.set('name', c.name);
    for (const a of c.aliases ?? []) body.append('aliases', a);
    body.set('response', c.response);
    body.set('perm', c.perm ?? 'everyone');
    body.set('cooldown', String(c.cooldown ?? 0));
    body.set('user_cooldown', String(c.user_cooldown ?? 0));
    body.set('allowed_user_id', c.allowed_user_id ?? '');
    body.set('bump_counter', c.bump_counter ?? '');
    body.set('stream_online_only', c.stream_online_only ? 'on' : '');
    body.set('is_active', c.is_active ? 'on' : '');
    return body;
  }

  function editRef(name: string): DraftRef {
    return { board: data.board, name, edit: true };
  }

  async function restore(snapshot: CommandView, draft: CommandDraft | null) {
    if (model.byName.has(snapshot.name)) {
      toast('danger', t('commands.errNameTaken', { name: snapshot.name }));
      return;
    }
    replaceRows(snapshot.name, undefined, [snapshot]);
    setStatus(snapshot.name, 'saving');
    const body = formDataFor(snapshot);
    body.set('restore', '1');
    body.set('restore_uses', String(usesCount(snapshot)));
    const payload = await postAction('save', body);
    if (!payload?.ok) {
      if (model.byName.get(snapshot.name) === snapshot) removeMissing(snapshot);
      const key = payload?.code === 'name_taken' ? 'commands.errNameTaken' : 'commands.toastCouldNotRestore';
      toast('danger', t(key, { name: snapshot.name }));
      return;
    }
    if (draft && payload.command) {
      saveDraft(editRef(snapshot.name), rebaseDraft(draft, payload.command));
      draftVersion++;
    }
    landRestore(snapshot, payload);
  }

  function landRestore(snapshot: CommandView, payload: ActionResult) {
    if (model.byName.get(snapshot.name) === snapshot) {
      applyResult({ ...payload, silent: true });
      setStatus(snapshot.name, 'saved');
    }
    toast('success', t('commands.toastRestored', { name: snapshot.name }));
  }

  const UNDO_TTL_MS = 10_000;

  async function requestDelete(c: CommandView) {
    const snapshot = { ...c, aliases: [...(c.aliases ?? [])] };
    items = items.filter((x) => x.name !== c.name);
    if (expanded === c.name) doCloseEditor();

    const body = new FormData();
    body.set('name', c.name);
    setCommandGuard(body, c);
    const deletion = postAction('delete', body);
    let recovered: CommandDraft | null = null;
    toast('success', t('commands.toastDeletedShort', { name: c.name }), {
      ttlMs: UNDO_TTL_MS,
      undoLabel: t('commands.undo'),
      onUndo: async () => {
        if ((await deletion)?.ok) await restore(snapshot, recovered);
      }
    });

    const payload = await deletion;
    draftVersion++;
    if (payload?.ok) {
      recovered = loadDraft(editRef(c.name));
      clearDraft(editRef(c.name));
      return;
    }
    if (!model.byName.has(c.name)) items = [...items, snapshot];
    toast('danger', payload?.error ?? t('commands.toastDeleteFailed', { name: c.name }));
  }

  let selecting = $state(false);
  let selected = $state<ReadonlySet<string>>(new Set());
  let bulkBusy = $state(false);
  let bulkDeleteOpen = $state(false);

  const selectedCustom = $derived([...selected].filter(matchingCustom));

  function toggleSelect(name: string) {
    const next = new Set(selected);
    if (!next.delete(name)) next.add(name);
    selected = next;
  }
  function selectAllShown() {
    selected = new Set(rows.map((c) => c.name));
  }
  function exitSelect() {
    selecting = false;
    selected = new Set();
  }
  function enterSelect() {
    discard.guard(() => {
      if (editorDraft) doCloseEditor();
      selecting = true;
    });
  }
  const toggleSelecting = () => (selecting ? exitSelect() : enterSelect());
  const onRowActivate = (c: CommandView) => (selecting ? toggleSelect(c.name) : openEdit(c));

  type BulkOp = 'enable' | 'disable' | 'delete';
  const BULK_DONE_KEYS = {
    enable: 'commands.bulkEnabled',
    disable: 'commands.bulkDisabled',
    delete: 'commands.bulkDeleted'
  } as const;

  function applyBulk(op: BulkOp, names: ReadonlySet<string>) {
    items =
      op === 'delete'
        ? items.filter((c) => !names.has(c.name))
        : items.map((c) => (names.has(c.name) ? { ...c, is_active: op === 'enable' } : c));
    if (op !== 'delete') linger(names);
    for (const n of names) setStatus(n, 'saving');
  }

  function settleBulk(op: BulkOp, before: CommandView[], pending: Map<string, CommandView>, payload: ActionResult | null) {
    const results = payload?.ok ? payload.results : undefined;
    const outcome = bulkOutcome(before, pending, model.byName, results);
    const { saved, retry, missing } = outcome;
    const revisions = new Map(results?.map((result) => [result.name, result.revision]));
    saved.forEach((name) => {
      const row = model.byName.get(name);
      const revision = revisions.get(name);
      if (row && revision) row.revision = revision;
      setStatus(name, 'saved');
    });
    retry.forEach((row) => setStatus(row.name, 'error'));
    missing.forEach(forgetMissing);
    if (retry.size || missing.size) {
      const kept = items.filter((c) => !retry.has(c.name) && !missing.has(c.name));
      items = [...kept, ...retry.values()];
    }
    selected = new Set(retry.keys());
    if (results) reportBulk(op, outcome);
    else toast('danger', t('commands.bulkFailed'));
  }

  function reportBulk(op: BulkOp, { saved, retry, missing }: ReturnType<typeof bulkOutcome>) {
    if (saved.length) toast('success', t(BULK_DONE_KEYS[op], { count: numberFormat.format(saved.length) }));
    if (retry.size) toast('danger', t('commands.bulkPartial', { failed: numberFormat.format(retry.size) }));
    if (missing.size) toast('danger', t('commands.toastToggleFailed'));
  }

  async function runBulk(op: BulkOp) {
    const names = op === 'delete' ? new Set(selectedCustom) : selected;
    if (names.size === 0 || bulkBusy) return;
    bulkBusy = true;
    const before = items.filter((c) => names.has(c.name));
    if (expanded && names.has(expanded)) doCloseEditor();
    applyBulk(op, names);
    const pending = model.byName;
    const body = new FormData();
    body.set('op', op);
    for (const n of names) body.append('name', n);
    for (const row of before) setCommandGuard(body, row, '_' + row.name);
    const payload = await postAction('bulk', body);
    settleBulk(op, before, pending, payload);
    bulkBusy = false;
  }

  function confirmBulkDelete() {
    bulkDeleteOpen = false;
    void runBulk('delete');
  }

  const rovingHandlers = {
    onSpace(name: string) {
      if (selecting) return toggleSelect(name);
      if (rowStatus[name] === 'saving') return;
      rowEls[name]?.querySelector('form')?.requestSubmit();
    },
    onDelete(name: string) {
      if (selecting) return;
      const c = matchingCustom(name);
      if (c) void requestDelete(c);
    },
    rowOf(el: Element) {
      return Object.keys(rowEls).find((name) => rowEls[name]?.contains(el)) ?? '';
    }
  };

  const selectedCmd = $derived(
    expanded && expanded !== NEW ? model.byName.get(expanded) : undefined
  );

  function setSelectedActive(next: boolean) {
    const c = matchingCustom(expanded ?? '');
    if (!c || c.is_active === next) return;
    const settle = patchRow(c, { is_active: next }, 'commands.toastToggleFailed');
    const body = new FormData();
    body.set('name', c.name);
    body.set('is_active', next ? 'on' : '');
    setCommandGuard(body, c);
    void postAction('toggle', body).then(settle);
  }

  type FooterStatus = 'idle' | 'saving' | 'saved' | 'error' | 'conflict';
  function footerStatus(): FooterStatus {
    if (busy) return 'saving';
    const s = rowStatus[expanded ?? ''] ?? 'idle';
    return s === 'live' ? 'saved' : (s as FooterStatus);
  }

  let searchInput = $state<HTMLInputElement | undefined>(undefined);

  const createOnEnter = $derived(canCreateTyped && rows.length === 0);
  const canExitSelection = $derived(selecting && !editorDraft);
  const dialogOpen = $derived(!!composeDraft || discard.open || bulkDeleteOpen);

  function onSearchKey(e: KeyboardEvent) {
    if (e.key === 'Escape') {
      e.preventDefault();
      e.stopPropagation();
      if (search) search = '';
      else searchInput?.blur();
    } else if (e.key === 'Enter' && createOnEnter) {
      e.preventDefault();
      createTyped();
    }
  }

  function onKey(e: KeyboardEvent) {
    if (dialogOpen || !isShortcut(e)) return;
    if (e.key === 'Escape' && canExitSelection) {
      exitSelect();
    } else if (e.key === '/') {
      e.preventDefault();
      searchInput?.focus();
    } else if (e.key.toLowerCase() === 'n') {
      e.preventDefault();
      openNew();
    }
  }
</script>

<section class="screen active" aria-label={t('commands.eyebrow')} use:warmOnIntent={[loadInspectors, loadChatPreview]}>
  <PageHead compact description={items.length ? undefined : t('commands.description')}>
    {t('commands.titlePre')}<em>{t('commands.titleEm')}</em>
    {#snippet trailing()}
      <div class="deck-actions">
        <Button variant="secondary" aria-pressed={selecting} onclick={toggleSelecting}>
          <bb-fit>{selecting ? t('commands.selectDone') : t('commands.selectMode')}</bb-fit>
        </Button>
        <Button variant="primary" id={NEW_BUTTON_ID} onclick={openNew} disabled={expanded === NEW}>
          <Icon name="plus" size={16} />
          <bb-fit>{t('commands.newCommand')}</bb-fit>
        </Button>
      </div>
    {/snippet}
  </PageHead>

  <div class="deck-overview">
    <dl class="deck-stats">
      <div class="ds-cell">
        <dt><Label as="span">{t('commands.statActive')}</Label></dt>
        <dd class="ds-value">{model.activeCount}<Text as="span" size="sm" tone="muted">/{items.length}</Text></dd>
      </div>
      <div class="ds-cell">
        <dt><Label as="span">{t('commands.statFires')}</Label></dt>
        <dd class="ds-value">{formatCounterValue(model.fires.toString())}</dd>
      </div>
      <div class="ds-cell">
        <dt><Label as="span">{t('commands.statBusiest')}</Label></dt>
        <dd class="ds-value ds-command" title={model.busiest ? '!' + model.busiest.name : undefined}>
          {model.busiest ? `!${model.busiest.name}` : t('commands.statNone')}
        </dd>
      </div>
    </dl>
    {#if data.publicPage}
      <PublicPageChip on={data.publicPage.on} url={data.publicPage.url} />
    {/if}
  </div>

  {#if data.degraded}
    <AlertBanner>{t('commands.degraded')}</AlertBanner>
  {/if}

  <div class="tb-wrap">
    <PageToolbar class="cmd-toolbar">
      {#snippet leading()}
        <div class="toolbar-search">
          <SearchInput placeholder={t('commands.searchPlaceholder')} clearLabel={t('quotes.searchClear')}
            aria-label={t('commands.searchPlaceholder')} bind:value={search} bind:element={searchInput} onkeydown={onSearchKey} fill />
        </div>
      {/snippet}
      {#snippet trailing()}
        <div class="toolbar-filters">
          <Select fill bind:value={permFilter} options={permOptions} label={t('commands.permLabel')} />
          <Select fill bind:value={sortKey} options={sortOptions} label={t('commands.sortLabel')} />
        </div>
      {/snippet}
    </PageToolbar>
    <div class="toolbar-states">
      <SegmentedControl even class="bb-tabs--plain" options={stateOptions} bind:value={stateValue.get, stateValue.set} label={t('commands.filterLabel')} />
      <span class="keys" aria-hidden="true"><Kbd>/</Kbd> {t('commands.keysSearch')} <Kbd>N</Kbd> {t('commands.keysNew')} <Kbd>Esc</Kbd> {t('commands.keysClear')}</span>
    </div>
  </div>

  <DeckLayout easeOpen inspecting={!!editorDraft}>
    <div class="main-col">
      <DeckList plain>
        <div class="list" use:rovingList={rovingHandlers}>
          {#if showStarters}
            <div class="group">
              <CardHead variant="list" headingLevel={2} title={t('commands.groupYours')}>
                {#snippet actions()}<Label as="span">{t('commands.groupYoursNote')}</Label>{/snippet}
              </CardHead>
              <StarterCommands onNew={openNew} onPick={openStarter} />
            </div>
          {/if}
          {#each groups as g (g.key)}
            <div class="group">
              <CardHead variant="list" headingLevel={2} title={g.label} count={g.rows.length}>
                {#snippet actions()}<Label as="span">{g.note}</Label>{/snippet}
              </CardHead>
              {#each g.rows as c (c.name)}
                <CommandRow
                  command={c}
                  {usesMax}
                  status={rowStatus[c.name] ?? 'idle'}
                  unsaved={draftedRows.has(c.name) && expanded !== c.name}
                  expanded={!selecting && expanded === c.name}
                  {selecting}
                  checked={selected.has(c.name)}
                  bind:rowEl={() => rowEls[c.name] ?? null, (element) => (rowEls[c.name] = element)}
                  onExpand={() => onRowActivate(c)}
                  onDelete={() => requestDelete(c)}
                  toggleSubmit={toggleSubmit(c)}
                />
              {/each}
            </div>
          {/each}
          {#if rows.length === 0 && !showStarters}
            <EmptyState title={t('commands.noneMatch')} body={t('commands.noneMatchSub')} />
          {/if}
          <div class="bb-collapse create-hint" class:is-open={canCreateTyped} aria-hidden={!canCreateTyped} inert={!canCreateTyped}>
            <div>
              <div class="create-hint-body">
                <Button variant="add" onclick={createTyped} aria-label={t('commands.createHintAria', { name: typedName })}>
                  <span class="ch-name">!{typedName}</span>
                  <Text as="span" size="sm" tone="muted">{t('commands.createHint')}</Text>
                  {t('commands.createHintCta')}
                </Button>
              </div>
            </div>
          </div>
        </div>
      </DeckList>
      {#if selecting}
        <BulkBar
          count={selected.size}
          deletable={selectedCustom.length}
          busy={bulkBusy}
          onEnable={() => runBulk('enable')}
          onDisable={() => runBulk('disable')}
          onDelete={() => (bulkDeleteOpen = true)}
          onAll={selectAllShown}
          onDone={exitSelect}
        />
      {/if}
    </div>

    {#if editorDraft}
      <InspectorSurface
        open
        title={editorDraft.builtin
          ? `!${editorDraft.name}`
          : editorDraft.edit
            ? t('commands.editing', { name: editorDraft.originalName })
            : t('commands.newCommand')}
        controls="command-editor"
        style="--bb-chat-entry: none"
        closeLabel={t('commands.closeEditor')}
        onClose={closeEditor}
      >
        {#await loadInspectors() then [{ default: CommandEditor }, { default: BuiltinInspector }]}
          {#key expanded + '#' + editorGen}
            {#if editorDraft.builtin && selectedCmd}
              {@const def = builtinDef(selectedCmd.name)}
              {#if def}
                <Scroller fill padding="16px" smooth>
                  <BuiltinInspector
                    command={selectedCmd}
                    {def}
                    toggleSubmit={toggleSubmit(selectedCmd)}
                    replySubmit={replySubmit(selectedCmd)}
                    accessSubmit={accessSubmit(selectedCmd)}
                    {busy}
                  />
                </Scroller>
              {/if}
            {:else}
              <CommandEditor
                bind:draft={editorDraft}
                board={data.board}
                {serverErrors}
                status={footerStatus()}
                dirty={isDirty}
                canSave={editorDraft.edit ? isDirty : true}
                {fetchDefs}
                {fetchKeys}
                onFetchDefsChanged={(next) => (fetchDefs = next)}
                onCancel={closeEditor}
                onSubmit={saveSubmit}
                liveActive={selectedCmd?.is_active ?? editorDraft.is_active}
                onToggleActive={setSelectedActive}
                customNames={model.customNames}
                onOpenExisting={openExisting}
              />
            {/if}
          {/key}
        {/await}
      </InspectorSurface>
    {/if}
  </DeckLayout>
</section>

<ConfirmDialog
  open={composeDraft !== null}
  title={composeDraft?.edit ? t('commands.editing', { name: composeName }) : t('commands.composeTitle', { name: composeName })}
  body={composeReplaces ? t('commands.composeReplace', { name: composeName }) : undefined}
  confirmLabel={composeReplaces ? t('commandEditor.saveChanges') : t('commandEditor.create')}
  cancelLabel={t('common.cancel')}
  busy={composeBusy}
  onConfirm={composeConfirm}
  onCancel={composeCancel}
>
  {#if composeDraft}
    <div class="compose-meta">
      <Text as="span" size="xs" mono tone="muted">{tPerm(t, composeDraft.perm)}</Text>
      <Text as="span" size="xs" mono tone="muted">{t('commandRow.cooldown')} {composeDraft.cooldown}s</Text>
      {#if composeDraft.aliases.length}
        <Text as="span" size="xs" mono tone="muted">{t('commandRow.also', { aliases: composeDraft.aliases.map((a) => '!' + a).join(' ') })}</Text>
      {/if}
    </div>
    {#await loadChatPreview() then { default: ChatPreview }}
      <ChatPreview name={composeDraft.name} response={composeDraft.response} />
    {/await}
  {/if}
</ConfirmDialog>

<ConfirmDialog
  open={bulkDeleteOpen}
  title={t('commands.bulkDeleteTitle')}
  body={t('commands.bulkDeleteBody', { count: numberFormat.format(selectedCustom.length) })}
  confirmLabel={t('commands.bulkDeleteConfirm', { count: numberFormat.format(selectedCustom.length) })}
  cancelLabel={t('common.cancel')}
  onCancel={() => (bulkDeleteOpen = false)}
  onConfirm={confirmBulkDelete}
  tone="danger"
/>

<ConfirmDialog
  open={discard.open}
  title={t('commands.discardTitle')}
  body={t('commands.discardBody')}
  confirmLabel={t('commands.discard')}
  cancelLabel={t('commands.keepEditing')}
  onCancel={discard.cancel}
  onConfirm={discard.confirm}
  tone="danger"
/>

<svelte:window onkeydown={onKey} />
<svelte:document onvisibilitychange={() => {
  if (data.delegateOf && document.visibilityState === 'visible') void invalidate('app:commands');
}} />

<style>
  .compose-meta {
    display: flex;
    flex-wrap: wrap;
    gap: 8px 16px;
    margin-bottom: 4px;
  }

  .deck-actions {
    display: grid;
    grid-template-columns: minmax(0, 2fr) minmax(0, 3fr);
    gap: 8px;
    width: min(280px, 100vw - 2 * var(--gutter));
    --btn-pad: 0 12px;
  }
  .deck-overview {
    display: flex;
    justify-content: space-between;
    flex-wrap: wrap;
    align-items: center;
    gap: 16px 32px;
    padding-block: 8px 28px;
    margin-bottom: 28px;
    border-bottom: 1px solid rgba(var(--bb-white-rgb), .1);
  }
  .deck-stats {
    display: flex;
    gap: clamp(24px, 4vw, 64px);
    min-width: 0;
    margin: 0;
  }
  .ds-cell { display: grid; min-width: 0; gap: 6px; }
  .ds-value {
    display: flex;
    align-items: baseline;
    gap: 4px;
    margin: 0;
    color: var(--bb-white);
    font: 500 24px/1.2 var(--bb-font-display);
    font-variant-numeric: tabular-nums;
  }
  .ds-command {
    display: block;
    align-self: center;
    max-width: 18ch;
    overflow: hidden;
    white-space: nowrap;
    text-overflow: ellipsis;
    color: var(--bb-tan-light);
    font: 500 16px/1.4 var(--bb-font-mono);
  }

  .list { container-type: inline-size; }
  .main-col { min-width: 0; }

  .create-hint {
    --btn-w: 100%;
    --btn-min-h: 52px;
    margin-inline: 16px;
  }
  .create-hint-body { padding-block-start: 16px; }
  .ch-name { font-family: var(--bb-font-mono); }

  .group + .group { margin-top: 40px; }

  .tb-wrap {
    container-type: inline-size;
    --page-toolbar-after: 16px;
    --page-toolbar-gap: 8px;
    margin-bottom: 24px;
  }
  .tb-wrap :global(.cmd-toolbar) { flex-wrap: wrap; }
  .toolbar-search { flex: 1 1 calc(100% - 384px); min-width: 0; }
  .toolbar-filters {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    align-items: center;
    gap: 12px;
    flex: 0 0 360px;
    min-width: 0;
  }
  .toolbar-states {
    display: grid;
    grid-template-columns: minmax(0, 490px);
    --tab-columns: .72fr 1fr 1.2fr 1.1fr 1.08fr;
    justify-content: space-between;
    align-items: center;
    gap: 18px;
  }
  .keys {
    display: none;
    font: 500 var(--bb-text-xs)/1.4 var(--bb-font-body);
    color: var(--bb-muted);
    align-items: center;
    gap: 6px;
    white-space: nowrap;
  }
  @media (hover: hover) and (pointer: fine) and (min-width: 1440px) {
    .toolbar-states { grid-template-columns: minmax(0, 490px) auto; }
    .keys { display: inline-flex; }
  }
  @media (max-width: 760px) {
    .deck-overview { gap: 10px; padding-block: 0 16px; margin-bottom: 20px; }
    .deck-stats { width: 100%; gap: 16px; justify-content: space-between; }
    .ds-value { font-size: 20px; }
    .ds-command { font-size: 14px; }
  }
  @container (max-width: 720px) {
    .tb-wrap :global(.cmd-toolbar) { flex-wrap: wrap; }
    .toolbar-search { flex: 1 0 100%; }
    .toolbar-filters { flex: 1 0 100%; gap: 8px; }
  }
</style>
