<script lang="ts">
	// Copyright (c) 2026 Adam Ousmer. All rights reserved.
	// Proprietary. No license granted. See LICENSE.md.
	import '@bagel/ui/styles/elements/layout.css';
  import CardHead from '@bagel/ui/svelte/CardHead.svelte';
  import type { SaveState } from '@bagel/ui/svelte/SaveStatus.svelte';
  import Text from '@bagel/ui/svelte/Text.svelte';
  import {
    commandGroup,
    commandHeadTrigger,
    getI18n,
    groupRows,
    moduleAllowedTriggers,
    moduleCommandTriggerMap,
    moduleDef,
    parseDisabledTriggers,
    toggleTriggersInList,
    type ModuleCommandInfo,
    type ModuleReply,
    type Perm
  } from '@bagel/kit';
  import ModuleCommandRow from './ModuleCommandRow.svelte';
  import RowGroupHead from './RowGroupHead.svelte';

  const { t } = getI18n();

  let {
    commands,
    moduleId,
    headingId = 'module-cmds-h',
    sectionId = undefined as string | undefined,
    separated = false,
    expanded = null as string | null,
    roleOf = undefined,
    onExpand = undefined,
    expandable = (command) => !!command.preview,
    disabledTriggers = '',
    locked = false,
    status = 'idle' as SaveState,
    onDisabledTriggersChange = undefined,
    replyOn = undefined
  }: {
    commands: readonly ModuleCommandInfo[];
    moduleId: string;
    headingId?: string;
    sectionId?: string;
    separated?: boolean;
    expanded?: string | null;
    roleOf?: (command: ModuleCommandInfo) => Perm | undefined;
    onExpand?: (command: ModuleCommandInfo) => void;
    expandable?: (command: ModuleCommandInfo) => boolean;
    disabledTriggers?: string;
    locked?: boolean;
    status?: SaveState;
    onDisabledTriggersChange?: (next: string) => void;
    replyOn?: (reply: ModuleReply) => boolean;
  } = $props();

  let activeRow = $state<string | null>(null);

  const def = $derived(moduleDef(moduleId));
  const triggerMap = $derived(def ? moduleCommandTriggerMap(def) : new Map<string, string[]>());
  const allowed = $derived(def ? moduleAllowedTriggers(def) : new Set<string>());
  const disabledSet = $derived(parseDisabledTriggers(disabledTriggers));
  const commandGroups = $derived(groupRows(commands, (command) => commandGroup(def, command)));
  const interactive = $derived(!!onDisabledTriggersChange && allowed.size > 0);

  const headOff = $derived.by(() => {
    const off = new Map<string, boolean>();
    for (const owned of triggerMap.values()) {
      if (owned.length > 0) off.set(owned[0], owned.every((tr) => disabledSet.has(tr)));
    }
    return off;
  });

  function isParentOff(command: ModuleCommandInfo, owned: readonly string[]): boolean {
    if (owned.length > 0) return false;
    return headOff.get(commandHeadTrigger(command)) === true;
  }

  function replyOff(command: ModuleCommandInfo): boolean {
    if (!command.enableKey || !replyOn) return false;
    const reply = def?.replies.find((r) => r.enableKey === command.enableKey);
    return reply ? !replyOn(reply) : false;
  }

  function toggle(rowTrigger: string, triggers: readonly string[], enabled: boolean) {
    if (!onDisabledTriggersChange) return;
    activeRow = rowTrigger;
    onDisabledTriggersChange(toggleTriggersInList(disabledTriggers, triggers, enabled, allowed));
  }
</script>

{#if commands.length}
  <div class="cmd-head" class:separated id={sectionId} tabindex="-1">
    <CardHead variant="list" headingLevel={2} {headingId} title={t('modules.commandsTitle')} count={commands.length} />
    <Text size="sm" tone="muted">{t(interactive ? 'modules.commandsToggleHint' : 'modules.commandsHint')}</Text>
  </div>
  {#each commandGroups as group (group.label)}
    {#if group.label}<RowGroupHead label={group.label} count={group.rows.length} />{/if}
    <ul class="bb-list" aria-labelledby={group.label ? undefined : headingId} aria-label={group.label || undefined}>
      {#each group.rows as command (command.trigger)}
        {@const owned = triggerMap.get(command.trigger) ?? []}
        <li>
          <ModuleCommandRow
            {moduleId}
            {command}
            role={roleOf?.(command)}
            expanded={expanded === command.trigger}
            onExpand={onExpand && expandable(command) ? () => onExpand(command) : undefined}
            triggers={interactive ? owned : []}
            disabledTriggers={disabledSet}
            parentOff={isParentOff(command, owned)}
            replyOff={replyOff(command)}
            {locked}
            status={activeRow === command.trigger ? status : 'idle'}
            onToggleTrigger={interactive ? (tr, on) => toggle(command.trigger, [tr], on) : undefined}
            onToggleAll={interactive ? (trs, on) => toggle(command.trigger, trs, on) : undefined}
          />
        </li>
      {/each}
    </ul>
  {/each}
{/if}

<style>
  .cmd-head {
    margin-bottom: 16px;
    scroll-margin-top: calc(58px + env(safe-area-inset-top, 0px) + 56px);
  }
  .cmd-head.separated { margin-top: clamp(28px, 4vw, 52px); }
  .cmd-head:focus { outline: none; }
</style>
