<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import { onMount, tick, untrack } from 'svelte';
  import { beforeNavigate, goto, invalidate, invalidateAll } from '$app/navigation';
  import { page } from '$app/state';
  import Button from '@bagel/ui/svelte/Button.svelte';
  import ButtonLink from '@bagel/ui/svelte/ButtonLink.svelte';
  import ConfirmDialog from '@bagel/ui/svelte/ConfirmDialog.svelte';
  import EditorStage from '@bagel/ui/svelte/EditorStage.svelte';
  import EmptyState from '@bagel/ui/svelte/EmptyState.svelte';
  import Icon from '#lib/components/flow/FlowIcon.svelte';
  import Input from '@bagel/ui/svelte/Input.svelte';
  import Tooltip from '@bagel/ui/svelte/Tooltip.svelte';
  import { createDiscardGuard } from '@bagel/ui/svelte/discard-guard';
  import { dismissToast, toast } from '@bagel/ui/svelte/toast';
  import { getI18n } from '@bagel/kit';
  import FlowCanvas, { type FlowCanvasApi, type FlowTrace } from '#lib/components/flow/FlowCanvas.svelte';
  import type { LibraryMode } from '#lib/components/flow/StepLibrary.svelte';
  import { postAction } from '#lib/client-actions.svelte';
  import { FlowHistory } from '#lib/flow/history';
  import { requirementTrigger, stepLabel } from '#lib/flow/copy';
  import { tidy } from '#lib/flow/layout';
  import { allowed, resolveShortcut, type Scopes, type Shortcut } from '#lib/flow/keyboard';
  import { isStale, issueMessage, saveMessage, stepOf, toggleMessage, upgradeNotes, warningMessages } from '#lib/flow/messages';
  import { fieldIssues, missingField, type FieldIssue } from '#lib/flow/issues';
  import { starterFlow } from '#lib/flow/starters';
  import { awaitingSetup } from '#lib/flow/setup';
  import { addStep as insertStep, selectedAddPoint, selectedPlacement, selectionAfterHistory } from '#lib/flow/editor';
  import { keyboardSize, panelInsets } from '#lib/flow/touch';
  import { newFlow, specFor, type Flow } from '#lib/flow/model';
  import { prepareRehearsal, rehearsalRunOf, rehearseDraft } from '#lib/flow/rehearse';
  import { rehearsalStatusOf, remoteRehearsal, sameScenario, scenarioKey, type RehearsalStatus } from '#lib/flow/rehearse-remote';
  import type { RehearsalResult } from '@bagel/kit/automations';
  import { rehearsalTrace } from '#lib/flow/rehearsal-view';
  import { permRank, scenarioPatches } from '@bagel/kit/automations';
  import type { RehearsalRun, RehearsalScenario } from '#lib/flow/rehearse';
  import { flowRouteId, legacyEditorHref, parseFlowRouteId } from '#lib/flow/ref';
  import type { SaveReply, ToggleReply } from '#lib/flow/replies';
  import type { FlowEditorPageData, UpgradeReport } from '#lib/wire/flows';
  import { editingInSheet, revealFocusedField, SHEET_MIN, sheetDrag } from '#lib/flow/sheet';
  import Switch from '@bagel/ui/svelte/Switch.svelte';

  let data: FlowEditorPageData = $props();

  const TOOLS = [
    { mode: 'trigger', icon: 'bolt' },
    { mode: 'condition', icon: 'branch' },
    { mode: 'reply', icon: 'messageSquare' }
  ] as const;

  const toolLabel = (mode: (typeof TOOLS)[number]['mode']) => {
    if (mode === 'trigger') return t('flows.board.when');
    return mode === 'condition' ? t('flows.board.onlyIf') : t('flows.board.do');
  };

  const PANEL_ROOM = 392;
  const SHEET_SHARE = 0.56;
  const TALL_SHEET_SHARE = 0.44;
  const TALL_VIEWPORT = 900;
  const TABLET_BOARD_ROOM = 320;
  const PHONE_QUERY = '(max-width: 760px)';

  const loadInspector = () => import('#lib/components/flow/NodeInspector.svelte');
  const loadLibrary = () => import('#lib/components/flow/StepLibrary.svelte');
  const loadTestRun = () => import('#lib/components/flow/TestRunPanel.svelte');
  const loadRecipe = () => import('#lib/components/flow/RecipePanel.svelte');

  const { t, locale } = getI18n();

  const starter = untrack(() => data.routeId === 'new' ? starterFlow(page.url.searchParams.get('starter'), t) : null);
  function openDraft(seed: Flow): Flow {
    const draft = structuredClone(seed);
    const positions = tidy(draft);
    for (const node of draft.nodes) Object.assign(node, positions.get(node.id));
    draft.name ||= t('flows.page.untitled');
    return draft;
  }
  let flow = $state(openDraft(untrack(() => starter ?? data.flow ?? newFlow(''))));
  const contentOf = (f: Pick<Flow, 'name' | 'queue' | 'edges' | 'nodes'>) =>
    JSON.stringify({ name: f.name, queue: f.queue ?? '', edges: f.edges, nodes: f.nodes.map((n) => ({ id: n.id, type: n.type, config: n.config })) });

  let baseline = $state(contentOf(untrack(() => starter ? newFlow('') : flow)));
  const drawable = untrack(() => data.flow !== null);
  let ref = $state(untrack(() => data.ref));
  let revision = $state(untrack(() => data.revision));
  let saveInProgress = $state<'update' | 'transition' | null>(null);
  const saving = $derived(saveInProgress !== null);
  const transitioning = $derived(saveInProgress === 'transition');
  let toggling = $state(false);
  let running = $state(false);
  let runsRevision = $state(0);
  let staleLatest = $state<string | null>(null);
  let upgrade = $state<UpgradeReport | null>(null);
  let selectedId = $state<string | null>(null);
  let testRunOpen = $state(false);
  let returnToTestRun = false;
  let recipeOpen = $state(false);
  let scenario = $state<Partial<RehearsalScenario>>({});
  let overrides = $state<Record<string, string>>({});
  let graphRevision = $state(0);
  const draftGraph = $derived.by(() => {
    void graphRevision;
    return untrack(() => edits.snapshot);
  });
  const rehearsalDraft = $derived.by(() => {
    const graph = draftGraph;
    const queue = flow.queue;
    return untrack(() => prepareRehearsal({ ...flow, ...graph, queue }));
  });
  const runRehearsal = remoteRehearsal(locale);
  const rehearsalRun = $derived(rehearsalRunOf(rehearsalDraft, t, { scenario, overrides }));
  const seeded = untrack(() => data.rehearsal ?? null);
  const runKey = $derived(rehearsalRun ? scenarioKey(rehearsalRun) : '');
  let rehearsed = $state<{ key: string; result: RehearsalResult | null } | null>(null);
  let rehearsalAttempt = $state(0);
  const rehearsalResult = $derived(rehearsed?.key === runKey ? rehearsed.result : null);
  const rehearsalStatus = $derived<RehearsalStatus>(rehearsalStatusOf(rehearsalRun, rehearsalResult, rehearsed?.key === runKey));
  let seedDefinition: unknown = null;
  const seedCovers = (run: RehearsalRun) =>
    sameScenario(run.scenario, seeded!.scenario) && Object.keys(run.overrides).length === 0 && (seedDefinition === null || sameScenario(run.definition, seedDefinition));
  let seedPending = seeded !== null;
  $effect(() => {
    const run = rehearsalRun;
    const key = runKey;
    void rehearsalAttempt;
    if (!run) return;
    if (seedPending && seedCovers(run)) {
      seedDefinition ??= run.definition;
      rehearsed = { key, result: seeded!.result };
      return;
    }
    seedPending = false;
    let stale = false;
    const timer = setTimeout(() => {
      void runRehearsal(run).then((result) => {
        if (!stale) rehearsed = { key, result };
      });
    }, 150);
    return () => {
      stale = true;
      clearTimeout(timer);
    };
  });
  function retryRehearsal() {
    rehearsed = null;
    rehearsalAttempt++;
  }
  const rehearsal = $derived(rehearseDraft(rehearsalDraft, t, { scenario, overrides }, { result: rehearsalResult, run: runRehearsal }));
  const permissionRank = $derived(rehearsalDraft.compiled.ok ? permRank(rehearsalDraft.compiled.value.definition.conditions ?? []) : -1);
  const runTrace = $derived(rehearsalTrace(rehearsalDraft.flow, rehearsal.steps));
  const trace = $derived<FlowTrace | null>(testRunOpen ? { ...runTrace, current: selectedId } : null);
  let autoTidy = $state(true);
  let canvas = $state<FlowCanvasApi>();
  let libMode = $state<LibraryMode | null>(untrack(() => (flow.nodes.length === 0 ? 'trigger' : null)));
  const libraryLabel = $derived.by(() => {
    const selected = flow.nodes.find((node) => node.id === selectedId);
    const spec = selected && specFor(selected.type);
    return spec ? stepLabel(t, spec) : undefined;
  });
  const requirementsTrigger = $derived(requirementTrigger(flow));
  let editorEl = $state<HTMLDivElement>();
  let barEl = $state<HTMLElement>();
  let railEl = $state<HTMLElement>();
  let boardEl = $state<HTMLDivElement>();
  let leftPanelEl = $state<HTMLDivElement>();
  let rightPanelEl = $state<HTMLDivElement>();
  let boardFrame = $state<{ board: DOMRect; bar: DOMRect; rail: DOMRect }>();
  let sheetMode = $state(false);
  let sheetRevision = $state(0);
  let wideBoard = $state(false);
  let inspecting = $state(false);
  let inspectFocus = $state(0);
  let inspectField = $state<string>();
  let issues = $state<FieldIssue[]>([]);
  let libFocus = $state(0);
  let libReturn: HTMLElement | null = null;
  let runReturn: HTMLElement | null = null;
  let recipeReturn: HTMLElement | null = null;

  let edits = new FlowHistory(untrack(() => flow));
  let canUndo = $state(false);
  let canRedo = $state(false);
  let deletionToast: { id: number; entry: object | null } | null = null;
  let saveErrorToast: number | undefined;
  const switchLabel = $derived(ref ? t('flows.clarity.liveNow') : t(flow.enabled ? 'flows.clarity.liveOnSave' : 'flows.clarity.staysOff'));
  const dirty = $derived(contentOf({ ...draftGraph, name: flow.name, queue: flow.queue }) !== baseline);
  const inspectorVisible = $derived(Boolean(selectedId && inspecting && (!testRunOpen || wideBoard)));
  const initialInspectorId = untrack(() => flow.nodes.find((node) => specFor(node.type)?.fields.some((field) => field.type === 'template'))?.id);
  const panelRoom = $derived.by(() => {
    if (testRunOpen && inspectorVisible) return PANEL_ROOM * 2;
    return inspectorVisible || testRunOpen || recipeOpen ? PANEL_ROOM : 0;
  });

  function changeScenario(patch: Partial<RehearsalScenario>) {
    scenario = { ...scenario, ...patch };
  }

  function changeOverride(key: keyof typeof overrides, value: string) {
    overrides = { ...overrides, [key]: value };
  }

  const trigger = $derived(rehearsalDraft.flow.nodes.find((node) => specFor(node.type)?.kind === 'trigger'));
  const triggerKind = $derived(`${trigger?.type}:${trigger?.config.variant ?? ''}`);
  const isManual = $derived(trigger?.type === 'schedule.manual');
  const canRun = $derived(isManual && ref?.layer === 'automation' && !dirty && !saving && !toggling);

  $effect(() => {
    if (triggerKind) untrack(() => { scenario = scenarioPatches(rehearsal.fields, scenario); });
  });

  $effect(() => {
    const changed = edits.sync(flow);
    untrack(() => {
      if (changed) graphRevision++;
      refreshHistory();
    });
  });

  function refreshHistory() {
    canUndo = edits.canUndo;
    canRedo = edits.canRedo;
    if (deletionToast && deletionToast.entry !== edits.undoEntry) {
      dismissToast(deletionToast.id);
      deletionToast = null;
    }
  }

  function history(way: 'undo' | 'redo'): boolean {
    if (edits.sync(flow)) graphRevision++;
    const before = new Set(flow.nodes.map((node) => node.id));
    const parent = flow.edges.find((edge) => edge.to === selectedId)?.from ?? null;
    const fallback = selectedId;
    const kind = edits[way](flow);
    if (kind === 'edit') graphRevision++;
    selectedId = selectionAfterHistory(flow, before, fallback) ?? selectionAfterHistory(flow, before, parent);
    refreshHistory();
    const changed = settle(kind, way === 'undo' ? t('flows.noteUndo') : t('flows.noteRedo'));
    if (changed && selectedId) canvas?.focusNode(selectedId);
    return changed;
  }

  function removed(count: number, keepYes: boolean) {
    inspecting = false;
    if (edits.sync(flow)) graphRevision++;
    refreshHistory();
    if (deletionToast) dismissToast(deletionToast.id);
    const entry = edits.undoEntry;
    const message = keepYes ? checkRemovedText(count - 1) : count === 1 ? t('flows.board.stepRemoved') : t('flows.board.stepsRemoved', { n: count });
    const id = toast('success', message, { undoLabel: t('flows.board.undo'), onUndo: () => undoRemoval(entry) });
    deletionToast = { id, entry };
  }

  function checkRemovedText(noPathSteps: number) {
    if (noPathSteps === 0) return t('flows.board.checkRemoved');
    return noPathSteps === 1 ? t('flows.board.checkRemovedOne') : t('flows.board.checkRemovedMany', { n: noPathSteps });
  }

  function undoRemoval(entry: object | null) {
    if (edits.sync(flow)) graphRevision++;
    refreshHistory();
    if (edits.undoEntry === entry) history('undo');
  }

  const layoutHeight = () => document.documentElement.clientHeight;
  let restingLayout = 0;
  const restingHeight = () => restingLayout || layoutHeight();
  const headerBottom = () => barEl?.getBoundingClientRect().bottom ?? 190;
  const sheetLimit = () => Math.max(SHEET_MIN, restingHeight() - headerBottom() - 52);

  let draggedSheet: number | null = null;

  function defaultSheet() {
    const height = restingHeight();
    const share = Math.max(SHEET_MIN, Math.round(height * (height >= TALL_VIEWPORT ? TALL_SHEET_SHARE : SHEET_SHARE)));
    if (matchMedia(PHONE_QUERY).matches) return share;
    return Math.min(share, Math.max(SHEET_MIN, height - headerBottom() - TABLET_BOARD_ROOM));
  }

  const sheetHeight = () => Math.min(sheetLimit(), draggedSheet ?? defaultSheet());

  const sheetShown = $derived(panelRoom > 0 || Boolean(libMode));

  $effect(() => {
    if (!sheetShown) untrack(forgetDraggedSheet);
  });

  function forgetDraggedSheet() {
    if (draggedSheet === null) return;
    draggedSheet = null;
    syncViewport();
    sheetRevision++;
  }

  function clearSheetSizing() {
    draggedSheet = null;
    for (const name of ['--stage-kb', '--stage-vvh', '--stage-sheet-h', '--stage-sheet-drag', '--stage-sheet-limit', '--stage-board-left']) editorEl?.style.removeProperty(name);
  }

  function syncViewport() {
    const style = editorEl?.style;
    if (!style || !sheetMode) return;
    if (!editingInSheet()) restingLayout = layoutHeight();
    const { height, keyboard } = keyboardSize(layoutHeight(), visualViewport);
    style.setProperty('--stage-kb', `${keyboard}px`);
    style.setProperty('--stage-vvh', `${height}px`);
    style.setProperty('--stage-sheet-h', `${sheetHeight()}px`);
    if (draggedSheet === null) style.removeProperty('--stage-sheet-drag');
    else style.setProperty('--stage-sheet-drag', `${sheetHeight()}px`);
    style.setProperty('--stage-sheet-limit', `${sheetLimit()}px`);
    style.setProperty('--stage-board-left', `${boardEl?.getBoundingClientRect().left ?? 0}px`);
    if (keyboard === 0 && scrollY !== 0) scrollTo(0, 0);
    revealFocusedField(visualViewport);
  }

  function revealFieldOnFocus() {
    if (sheetMode) requestAnimationFrame(() => revealFocusedField(visualViewport));
  }

  function viewInsets() {
    if (!boardFrame) return null;
    const { board, bar, rail } = boardFrame;
    if (sheetMode) {
      void sheetRevision;
      const height = (libMode ? leftPanelEl : rightPanelEl)?.offsetHeight || sheetHeight();
      return panelInsets({ board, bar, rail }, sheetShown ? height : 0);
    }
    const panels = [libMode ? leftPanelEl : null, panelRoom > 0 ? rightPanelEl : null].filter((panel): panel is HTMLDivElement => Boolean(panel));
    return panelInsets({ board, bar, rail, panels: panels.map((panel) => panel.getBoundingClientRect()) });
  }

  onMount(() => {
    const measure = () => {
      if (!boardEl) return;
      if (!barEl) return;
      if (!railEl) return;
      boardFrame = { board: boardEl.getBoundingClientRect(), bar: barEl.getBoundingClientRect(), rail: railEl.getBoundingClientRect() };
    };
    const observer = new ResizeObserver(measure);
    for (const element of [boardEl, barEl, railEl]) if (element) observer.observe(element);
    measure();
    canvas?.fitView(0, true);
    return () => observer.disconnect();
  });

  onMount(() => {
    const query = matchMedia('(max-width: 1279px), (pointer: coarse) and (max-height: 520px)');
    const wide = matchMedia('(min-width: 1280px)');
    const onWidth = () => {
      wideBoard = wide.matches;
      if (!wideBoard && libMode) closeRightPanels();
    };
    onWidth();
    wide.addEventListener('change', onWidth);
    const onQuery = () => {
      sheetMode = query.matches;
      if (!sheetMode) clearSheetSizing();
      syncViewport();
    };
    onQuery();
    if (sheetMode) canvas?.fitView(0, true);
    query.addEventListener('change', onQuery);
    visualViewport?.addEventListener('resize', syncViewport);
    visualViewport?.addEventListener('scroll', syncViewport);
    document.addEventListener('focusin', revealFieldOnFocus);
    return () => {
      wide.removeEventListener('change', onWidth);
      query.removeEventListener('change', onQuery);
      visualViewport?.removeEventListener('resize', syncViewport);
      visualViewport?.removeEventListener('scroll', syncViewport);
      document.removeEventListener('focusin', revealFieldOnFocus);
    };
  });

  onMount(() => {
    const preload = () => {
      void loadInspector();
      void loadLibrary();
      void loadTestRun();
      void loadRecipe();
    };
    if ('requestIdleCallback' in window) {
      const id = requestIdleCallback(preload);
      return () => cancelIdleCallback(id);
    }
    const id = setTimeout(preload, 200);
    return () => clearTimeout(id);
  });

  const active = () => (document.activeElement instanceof HTMLElement && document.activeElement !== document.body ? document.activeElement : null);

  function toggleLibrary(mode: LibraryMode, byKey = false) {
    libReturn = active();
    libMode = libMode === mode ? null : mode;
    if (!wideBoard) closeRightPanels();
    if (libMode && byKey) libFocus++;
  }

  function closeRightPanels() {
    returnToTestRun = false;
    inspecting = false;
    testRunOpen = false;
    recipeOpen = false;
  }

  function closeLibrary(restore = false) {
    libMode = null;
    const back = restore ? libReturn : null;
    libReturn = null;
    if (back) void tick().then(() => back.isConnected && back.focus({ preventScroll: true }));
  }

  function openSettings(id: string) {
    if (!wideBoard) {
      returnToTestRun = testRunOpen || returnToTestRun;
      testRunOpen = false;
      libMode = null;
    }
    selectedId = id;
    inspecting = true;
    if (!testRunOpen) inspectFocus++;
    void tick().then(() => canvas?.revealNode(id));
  }

  function closeInspector() {
    inspecting = false;
    testRunOpen = returnToTestRun || testRunOpen;
    returnToTestRun = false;
    if (selectedId) void tick().then(() => selectedId && canvas?.focusNode(selectedId));
  }

  function addStep(other: boolean): boolean {
    if (selectedId) return canvas?.openAddMenu(other) ?? false;
    libReturn = active();
    libMode = 'trigger';
    libFocus++;
    return true;
  }

  function settle(kind: 'edit' | 'move' | null, message: string): boolean {
    if (!kind) return false;
    if (selectedId && !flow.nodes.some((n) => n.id === selectedId)) selectedId = null;
    canvas?.settle(kind === 'edit');
    canvas?.announce(message);
    return true;
  }

  function escape(): boolean {
    if (canvas?.dismissMenu()) return true;
    if (dismissPanel()) return true;
    if (!selectedId) return false;
    selectedId = null;
    return true;
  }

  function dismissPanel(): boolean {
    if (libMode) closeLibrary(true);
    else if (inspectorVisible) closeInspector();
    else if (testRunOpen) closeTestRun(true);
    else if (recipeOpen) closeRecipe(true);
    else return false;
    return true;
  }

  function run(s: Shortcut, e: KeyboardEvent): boolean {
    const actions = {
      escape,
      delete: () => canvas?.removeSelected() ?? false,
      walk: () => moveSelection(s, 'walk'),
      nudge: () => moveSelection(s, 'nudge'),
      open: () => inspectTarget(e.target),
      undo: () => history('undo'),
      redo: () => history('redo'),
      duplicate: () => canvas?.duplicateSelected() ?? false,
      save: saveShortcut,
      'zoom-in': () => zoomShortcut(1.2),
      'zoom-out': () => zoomShortcut(1 / 1.2),
      fit: fitShortcut,
      add: () => addStep(false),
      'add-other': () => addStep(true)
    };
    return actions[s.id]();
  }

  function moveSelection(shortcut: Shortcut, action: 'walk' | 'nudge'): boolean {
    return shortcut.dir ? canvas?.[action](shortcut.dir) ?? false : false;
  }

  function inspectTarget(target: EventTarget | null): boolean {
    const id = canvas?.nodeIdAt(target);
    if (id) openSettings(id);
    return Boolean(id);
  }

  function saveShortcut(): boolean {
    if (dirty) void save();
    return true;
  }

  function zoomShortcut(factor: number): boolean {
    canvas?.zoomBy(factor);
    return true;
  }

  function fitShortcut(): boolean {
    canvas?.fitView(panelRoom);
    return true;
  }

  const scopes: Scopes = {
    canvas: (target) => canvas?.hasTarget(target) ?? false,
    editor: (target) => editorEl?.contains(target as Node | null) ?? false,
    node: (target) => canvas?.nodeIdAt(target) !== undefined
  };

  function onKeyDown(e: KeyboardEvent) {
    const s = resolveShortcut(e);
    if (!s || e.isComposing) return;
    const target = e.target as HTMLElement | null;
    if (s.id === 'save') e.preventDefault();
    if (transitioning) return;
    if (!allowed(s, target, scopes)) return;
    if (e.repeat && !s.repeat) return;
    if (run(s, e)) e.preventDefault();
  }

  function onAdd(type: string) {
    const { node, replaced } = insertStep(flow, {
      type,
      at: selectedAddPoint(flow, selectedId),
      placement: selectedPlacement(flow, selectedId),
      chatMessage: t('flows.board.defaultChatMessage'),
      plainMessage: t('flows.board.defaultPlainMessage')
    });
    if (sheetMode || specFor(type)?.kind === 'trigger') libMode = null;
    stepAdded(node.id);
    if (replaced) canvas?.announce(t('flows.board.triggerReplaced'));
    if (autoTidy) queueMicrotask(() => canvas?.tidyNow());
  }

  function stepAdded(id: string) {
    if (!matchMedia(PHONE_QUERY).matches) return openSettings(id);
    const node = flow.nodes.find((entry) => entry.id === id);
    inspectField = node && missingField(node);
    if (inspectField) return openSettings(id);
    selectedId = id;
    void tick().then(() => canvas?.focusNode(id));
  }

  function onBoardPointerDown(e: PointerEvent) {
    if (!libMode || !leftPanelEl) return;
    if (!leftPanelEl.contains(e.target as Node)) libMode = null;
  }

  function rightPanelDismiss(): void {
    if (inspectorVisible) closeInspector();
    else if (testRunOpen) closeTestRun();
    else if (recipeOpen) closeRecipe();
  }

  function resizeSheet(height: number) {
    draggedSheet = height;
    syncViewport();
    sheetRevision++;
    if (selectedId) canvas?.revealNode(selectedId);
  }

  $effect(() => {
    if (!leftPanelEl) return;
    const drag = sheetDrag(leftPanelEl, () => (libMode = null), resizeSheet);
    return () => drag.destroy();
  });

  $effect(() => {
    if (!rightPanelEl) return;
    const drag = sheetDrag(rightPanelEl, rightPanelDismiss, resizeSheet);
    return () => drag.destroy();
  });

  const discard = createDiscardGuard(() => dirty);

  beforeNavigate(({ cancel, resume, type }) => {
    if (!dirty) return;
    cancel();
    if (type !== 'leave') discard.guard(resume);
  });

  function focusStep(id: string) {
    openSettings(id);
    canvas?.focusNode(id);
  }

  function announceWarnings(warnings: Extract<SaveReply, { ok: true }>['warnings']) {
    for (const text of warningMessages(t, warnings)) toast('info', text, { ttlMs: 8000 });
  }

  function adoptRewardId(drawn: Flow, rewardId: string | undefined) {
    if (!rewardId) return;
    for (const node of drawn.nodes) if (node.type === 'twitch.reward') node.config.reward = rewardId;
  }

  async function saved(reply: Extract<SaveReply, { ok: true }>, sent: Flow) {
    if (saveErrorToast) dismissToast(saveErrorToast);
    saveErrorToast = undefined;
    issues = [];
    ref = parseFlowRouteId(reply.id);
    revision = reply.revision;
    if (flow.name === sent.name) flow.name = reply.name;
    if (flow.enabled === sent.enabled) flow.enabled = reply.enabled;
    for (const drawn of [flow, sent]) adoptRewardId(drawn, reply.rewardId);
    baseline = contentOf({ ...sent, name: reply.name });
    toast('success', t('flows.saved', { name: reply.name }), { ttlMs: sheetMode ? 2000 : undefined });
    announceWarnings(reply.warnings);
    await tick();
    if (reply.id !== page.params.id) await goto(`/flows/${reply.id}`, { replaceState: true });
    else await invalidate('flows:choices');
  }

  function refused(reply: Extract<SaveReply, { ok: false }>) {
    if (reply.reason === 'needs_upgrade' && reply.upgrade) {
      upgrade = reply.upgrade;
      return;
    }
    if (isStale(reply) && reply.latestRevision) {
      staleLatest = reply.latestRevision;
      return;
    }
    showSaveIssues(reply);
  }

  function showSaveIssues(reply: Extract<SaveReply, { ok: false }>) {
    issues = fieldIssues(reply.issues ?? [], flow.nodes);
    const step = stepOf(reply.issues ?? [], flow.nodes);
    const message = saveMessage(t, reply);
    failSave(step ? `${message} ${t('flows.saveStep')}` : message);
    if (!step) return;
    inspectField = issues.find((issue) => issue.nodeId === step && issue.fieldKey)?.fieldKey;
    testRunOpen = false;
    focusStep(step);
  }

  function failSave(message: string) {
    if (saveErrorToast) dismissToast(saveErrorToast);
    saveErrorToast = toast('danger', message, { ttlMs: 9000 });
  }

  async function save(extra: { revision?: string; confirmUpgrade?: boolean } = {}) {
    if (saving || toggling) return;
    saveInProgress = !ref || extra.confirmUpgrade ? 'transition' : 'update';
    const sent = $state.snapshot(flow) as Flow;
    const body = new FormData();
    body.set('payload', JSON.stringify({ flow: sent, ref, expectedRevision: extra.revision ?? revision ?? undefined, confirmUpgrade: extra.confirmUpgrade }));
    try {
      const reply = await postAction<SaveReply>('save', body);
      if (reply?.ok) {
        await saved(reply, sent);
        return;
      }
      saveInProgress = null;
      await tick();
      if (reply) refused(reply);
      else failSave(t('flows.saveFailed'));
    } finally {
      saveInProgress = null;
    }
  }

  type RunFailure = { ok: false; code: string; error?: string };

  function runError(reply: RunFailure | null) {
    if (reply?.error) return reply.error;
    if (reply?.code === 'not_found') return t('flows.board.runMissing');
    if (reply?.code === 'forbidden') return t('flows.board.runForbidden');
    return t('flows.board.runFailed');
  }

  async function runNow() {
    if (!canRun || running) return;
    running = true;
    const body = new FormData();
    body.set('name', flow.name);
    const reply = await postAction<{ ok: true } | RunFailure>('run', body);
    running = false;
    if (!reply?.ok) {
      toast('danger', runError(reply), { ttlMs: 9000 });
      return;
    }
    toast('success', t('flows.board.runStarted'), { ttlMs: sheetMode ? 2000 : undefined });
    if (recipeOpen) runsRevision++;
  }

  async function refuseUntilSetUp(step: string) {
    flow.enabled = true;
    await tick();
    flow.enabled = false;
    toast('danger', t('flows.setup.refused'), { ttlMs: 9000 });
    focusStep(step);
  }

  async function setEnabled(next: boolean) {
    if (saving || toggling) return;
    toggling = true;
    try {
      await toggleLive(next);
    } finally {
      toggling = false;
    }
  }

  async function toggleLive(next: boolean) {
    const unfinished = next ? flow.nodes.find(awaitingSetup) : undefined;
    if (unfinished) return refuseUntilSetUp(unfinished.id);
    const before = flow.enabled;
    flow.enabled = next;
    if (!ref) return;
    const body = new FormData();
    body.set('id', flowRouteId(ref));
    body.set('enabled', next ? '1' : '0');
    body.set('revision', revision ?? '');
    const reply = await postAction<ToggleReply>('toggle', body, '/flows');
    if (reply?.ok) {
      flow.enabled = reply.enabled;
      revision = reply.revision;
      announceWarnings(reply.warnings);
      return;
    }
    flow.enabled = before;
    toast('danger', reply ? toggleMessage(t, reply) : t('flows.toggleFailed'));
    if (reply?.ok === false && reply.reason === 'conflict') await refreshAfterConflict();
  }

  async function refreshAfterConflict() {
    await invalidateAll();
    if (dirty || !data.flow || revision === data.revision) return;
    flow = openDraft(data.flow);
    revision = data.revision;
    baseline = contentOf(flow);
    edits = new FlowHistory(flow);
    graphRevision++;
    refreshHistory();
    selectedId = null;
  }

  async function testRun() {
    returnToTestRun = false;
    if (!wideBoard) libMode = null;
    runReturn = active();
    recipeOpen = false;
    testRunOpen = !testRunOpen;
    await tick();
    syncViewport();
    await new Promise<void>((resolve) => requestAnimationFrame(() => resolve()));
    canvas?.openView(rehearsal.stoppedAt ?? rehearsal.steps.find((step) => step.status === 'failed')?.id ?? selectedId ?? undefined);
  }

  async function toggleRecipe() {
    returnToTestRun = false;
    if (!wideBoard) libMode = null;
    recipeReturn = active();
    selectedId = null;
    testRunOpen = false;
    recipeOpen = !recipeOpen;
    await tick();
    canvas?.fitView(recipeOpen ? PANEL_ROOM : 0);
  }

  function closeRecipe(restore = false) {
    recipeOpen = false;
    canvas?.fitView();
    const back = restore ? recipeReturn : null;
    if (back) void tick().then(() => back.isConnected && back.focus({ preventScroll: true }));
  }

  function closeTestRun(restore = false) {
    returnToTestRun = false;
    testRunOpen = false;
    const id = selectedId;
    if (id) void tick().then(() => canvas?.revealNode(id));
    const back = restore ? runReturn : null;
    if (back) void tick().then(() => back.isConnected && back.focus({ preventScroll: true }));
  }

  $effect(() => {
    if (!selectedId) inspecting = false;
  });

  $effect(() => {
    if (!inspecting) inspectFocus = 0;
  });

  $effect(() => {
    if (inspecting && selectedId) {
      recipeOpen = false;
    }
  });
</script>

<svelte:head><title>{flow.name} · {data.navLabels['nav.flows']} · ItsBagelBot</title></svelte:head>

<svelte:window onkeydown={onKeyDown} />

{#snippet topStart()}
  <ButtonLink class="back" variant="ghost" href="/flows" aria-label={data.navLabels['nav.flows']}>
    <Icon name="arrowLeft" size={16} />
    <span class="back-text bb-fit-box"><bb-fit>{data.navLabels['nav.flows']}</bb-fit></span>
  </ButtonLink>
  <span class="flow-name"><Input fill maxlength={64} aria-label={t('flows.nameLabel')} bind:value={flow.name} /></span>
{/snippet}

{#snippet topEnd()}
  <div class="live-control">
  <Switch
    checked={flow.enabled}
    busy={saving || toggling}
    label={switchLabel}
    title={switchLabel}
    onCheckedChange={(next) => void setEnabled(next)}
  />
  <span class="live-hint bb-fit-box" class:invisible={Boolean(ref)} aria-hidden={Boolean(ref)}><bb-fit>{t(flow.enabled ? 'flows.clarity.liveOnSave' : 'flows.clarity.staysOff')}</bb-fit></span>
  </div>
  <Button class="run-button" variant="ghost" aria-label={t('flows.board.testRun')} onclick={testRun}><Icon name="play" size={14} /> <span class="run-text bb-fit-box"><bb-fit>{t('flows.board.testRun')}</bb-fit></span></Button>
  <div class="manual-run" class:invisible={!isManual} inert={!isManual}>
    <Button class="run-button" variant="ghost" aria-label={t('flows.board.runNow')} disabled={!canRun} busy={running} onclick={runNow}>
      <Icon name="send" size={14} /> <span class="run-text bb-fit-box"><bb-fit>{t('flows.board.runNow')}</bb-fit></span>
    </Button>
  </div>
  <Button class="save-button" variant="primary" disabled={!dirty || toggling} busy={saving} onclick={() => void save()}><bb-fit>{t('flows.page.save')}</bb-fit></Button>
{/snippet}

{#snippet rail()}
  {#each TOOLS as tool (tool.mode)}
    <Button
      class="tool"
      variant="ghost"
      pressed={libMode === tool.mode}
      onpointerenter={loadLibrary}
      onclick={(e) => toggleLibrary(tool.mode, e.detail === 0)}
    >
      <span class="tool-inner">
        <Icon name={tool.icon} size={22} />
        <span class="tool-label bb-fit-box"><bb-fit>{toolLabel(tool.mode)}</bb-fit></span>
      </span>
    </Button>
  {/each}
  <Tooltip text={t('flows.board.searchAll')} placement="bottom">
    <Button class="tool" variant="ghost" aria-label={t('flows.board.searchAll')} pressed={libMode === 'search'} onclick={(e) => toggleLibrary('search', e.detail === 0)}>
      <Icon name="search" size={22} />
    </Button>
  </Tooltip>
  <Tooltip text={t('flows.recipe.title')} placement="bottom">
    <Button class="tool" variant="ghost" aria-label={t('flows.recipe.title')} pressed={recipeOpen} onpointerenter={loadRecipe} onclick={toggleRecipe}>
      <Icon name="settings" size={22} />
    </Button>
  </Tooltip>
{/snippet}

{#snippet leftPanel()}
  {#await loadLibrary() then { default: StepLibrary }}
    <StepLibrary mode={libMode ?? 'trigger'} trigger={requirementsTrigger} selectedLabel={libraryLabel} focusToken={libFocus} onModeChange={(mode) => (libMode = mode)} {onAdd} onClose={() => closeLibrary(true)} />
  {/await}
{/snippet}

{#snippet rightPanel()}
  <div class="panels">
    <div class="panel-slot inspector-slot" class:parked={!inspectorVisible} inert={!inspectorVisible}>
    {#await loadInspector() then { default: NodeInspector }}
      <NodeInspector bind:flow bind:selectedId fallbackId={initialInspectorId} active={inspectorVisible} {rehearsal} {issues} {permissionRank} focusField={inspectField} focusToken={inspectFocus} onclose={closeInspector} onremove={(id, keepYes) => canvas?.removeStep(id, keepYes)} oncheck={() => { if (autoTidy) queueMicrotask(() => canvas?.tidyNow()); }} ontest={() => { if (!testRunOpen) void testRun(); }} onResponseSample={(id, sample) => changeOverride(`${id}.response`, sample)} />
    {/await}
    </div>
  {#if testRunOpen}
    <div class="panel-slot">
    {#await loadTestRun() then { default: TestRunPanel }}
      <TestRunPanel view={rehearsal} status={rehearsalStatus} onRetry={retryRehearsal} {overrides} onScenario={changeScenario} onOverride={changeOverride} onSelect={(id, fieldKey) => { inspectField = fieldKey; openSettings(id); }} onClose={closeTestRun} />
    {/await}
    </div>
  {:else if recipeOpen}
    {#await loadRecipe() then { default: RecipePanel }}
      {#key runsRevision}
        <RecipePanel bind:flow {ref} onclose={() => closeRecipe(true)} />
      {/key}
    {/await}
  {/if}
  </div>
{/snippet}

{#snippet boardChildren()}
  <FlowCanvas
    bind:this={canvas}
    bind:flow
    bind:selectedId
    bind:autoTidy
    {trace}
    insets={viewInsets}
    room={panelRoom}
    onmoved={(moves) => { edits.moved(moves); refreshHistory(); }}
    oninspect={() => { if (selectedId) openSettings(selectedId); }}
    onadded={stepAdded}
    onremoved={removed}
    onundo={() => history('undo')}
    onredo={() => history('redo')}
    {canUndo}
    {canRedo}
    onstart={(byKey) => toggleLibrary('trigger', byKey)}
  />
{/snippet}

{#if drawable}
<EditorStage
  class="bb-editor-stage--compact-panels"
  inert={transitioning}
  aria-busy={saving}
  stackBar
  style="--editor-panel-right: {testRunOpen && inspectorVisible ? 'min(720px, calc(100vw - 112px))' : '360px'}"
  height="100dvh"
  topInset="calc(var(--bb-topbar-height) + var(--flows-top-gap, 6px))"
  bottomRoom="var(--flows-bottom-room, 0px)"
  railLabel={t('flows.board.stepTools')}
  bind:editorEl
  bind:barEl
  bind:railEl
  bind:boardEl
  bind:leftPanelEl
  bind:rightPanelEl
  {topStart}
  {topEnd}
  {rail}
  leftPanel={libMode ? leftPanel : undefined}
  {rightPanel}
  rightPanelHidden={!inspectorVisible && !testRunOpen && !recipeOpen}
  onboardpointerdown={onBoardPointerDown}
  children={boardChildren}
/>

<ConfirmDialog
  open={discard.open}
  title={t('flows.discardTitle')}
  body={t('flows.discardBody')}
  confirmLabel={t('flows.discardConfirm')}
  cancelLabel={t('flows.discardKeep')}
  tone="danger"
  onCancel={discard.cancel}
  onConfirm={discard.confirm}
/>

<ConfirmDialog
  open={staleLatest !== null}
  title={t('flows.staleTitle')}
  body={t('flows.staleBody')}
  confirmLabel={t('flows.staleOverwrite')}
  cancelLabel={t('flows.staleKeep')}
  onCancel={() => (staleLatest = null)}
  onConfirm={() => {
    const latest = staleLatest ?? undefined;
    staleLatest = null;
    void save({ revision: latest });
  }}
/>

<ConfirmDialog
  open={upgrade !== null}
  title={t('flows.upgradeTitle')}
  body={upgrade?.from === 'alert' ? t('flows.upgradeAlertBody') : t('flows.upgradeCommandBody')}
  confirmLabel={t('flows.upgradeConfirm')}
  onCancel={() => (upgrade = null)}
  onConfirm={() => {
    upgrade = null;
    void save({ confirmUpgrade: true });
  }}
>
  <ul class="notes">
    {#each upgrade ? upgradeNotes(t, upgrade) : [] as note (note)}<li>{note}</li>{/each}
  </ul>
</ConfirmDialog>
{:else}
  <div class="unsupported">
    <EmptyState title={t('flows.unsupportedTitle')} body={t('flows.unsupportedBody')}>
      {#each data.issues ?? [] as issue, i (i)}<p class="note">{issueMessage(t, issue)}</p>{/each}
      {#if data.ref}<ButtonLink variant="primary" href={legacyEditorHref(data.ref)}>{t('flows.unsupportedCta')}</ButtonLink>{/if}
    </EmptyState>
  </div>
{/if}

<style>
  .panels { position: relative; display: flex; height: 100%; min-height: 0; gap: 12px; }
  .panel-slot { flex: 1; min-width: 0; height: 100%; }
  .inspector-slot.parked { position: absolute; inset: 0; visibility: hidden; pointer-events: none; }
  .notes {
    display: flex;
    flex-direction: column;
    gap: 6px;
    margin: 0 0 12px;
    padding-left: 18px;
  }
  .unsupported {
    display: flex;
    justify-content: center;
    padding-top: 48px;
  }
  :global(:root) {
    --flows-top-gap: 6px;
  }
  @media (max-width: 760px) {
    :global(:root) {
      --flows-top-gap: 10px;
    }
  }
  @media (max-width: 760px), (pointer: coarse) and (max-height: 520px) {
    :global(:root) {
      --flows-bottom-room: calc(81px + 8px + env(safe-area-inset-bottom, 0px));
    }
  }
  @media (min-width: 761px) and (pointer: coarse) and (max-height: 520px) {
    :global(:root) {
      --flows-bottom-room: calc(8px + env(safe-area-inset-bottom, 0px));
    }
  }
  :global(.back) {
    flex: none;
    --btn-icon-size: 16px;
  }
  .flow-name {
    display: block;
    min-width: 152px;
    width: clamp(152px, 24vw, 280px);
    flex: 1;
  }
  .live-control { display: flex; align-items: center; gap: 8px; flex: none; }
  .live-hint { width: 128px; font-size: 11px; line-height: 1.2; white-space: nowrap; color: var(--bb-muted-light); pointer-events: none; transition: opacity var(--bb-dur-fast), visibility var(--bb-dur-fast); }
  .manual-run { display: flex; flex: none; transition: opacity var(--bb-dur-fast), visibility var(--bb-dur-fast); }
  .invisible { visibility: hidden; opacity: 0; }
  .run-text { display: block; width: 72px; white-space: nowrap; }
  :global(.run-button) { width: 124px; --btn-pad: 0 10px; }
  :global(.save-button) { width: 100px; --btn-pad: 0 12px; }
  .back-text { width: 56px; white-space: nowrap; }
  .tool-label { width: 100%; height: 18px; white-space: nowrap; }
  .tool-inner {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    gap: 6px;
  }
  :global(.tool) {
    --btn-w: 100%;
    --btn-min-h: 60px;
    --btn-icon-size: 22px;
    flex: none;
  }
  @media (pointer: coarse) {
    :global(.back) {
      --btn-min-h: 44px;
    }
  }
  @media (max-width: 760px), (pointer: coarse) and (max-height: 520px) {
    :global(.run-button) { width: 44px; }
    :global(.save-button) { width: 72px; }
    :global(.back) {
      --btn-w: 44px;
      --btn-min-h: 44px;
      --btn-pad: 0;
    }
    .live-hint,
    .back-text,
    .run-text {
      position: absolute;
      width: 1px;
      height: 1px;
      overflow: hidden;
      clip-path: inset(50%);
      white-space: nowrap;
    }
    .flow-name {
      flex: 1;
    }
    .tool-inner {
      gap: 4px;
    }
    :global(.tool) {
      height: 100%;
      --btn-min-h: 44px;
    }
  }
  @media (min-width: 761px) and (max-width: 1000px) {
    :global(.run-button) { width: 44px; }
    .run-text, .back-text { display: none; }
    :global(.back) { --btn-w: 40px; --btn-pad: 0; }
  }
</style>
