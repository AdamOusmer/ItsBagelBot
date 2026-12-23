<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import type { Snippet } from 'svelte';
  import { getI18n, groupRows, tModuleReplyPart, type ModuleDef, type ModuleReply } from '@bagel/kit';
  import CardHead from '@bagel/ui/svelte/CardHead.svelte';
  import type { SaveState } from '@bagel/ui/svelte/SaveStatus.svelte';
  import SearchInput from '@bagel/ui/svelte/SearchInput.svelte';
  import Text from '@bagel/ui/svelte/Text.svelte';
  import ReplyRow from './ReplyRow.svelte';
  import RowGroupHead from './RowGroupHead.svelte';

  let { def, config, statuses, selected, locked, sectionId, mark, replyOn, onOpen, onToggle }: {
    def: ModuleDef;
    config: Record<string, string>;
    statuses: Record<string, SaveState>;
    selected: string | null;
    locked: boolean;
    sectionId?: string;
    mark?: Snippet;
    replyOn: (reply: ModuleReply) => boolean;
    onOpen: (reply: ModuleReply) => void;
    onToggle: (reply: ModuleReply) => void;
  } = $props();

  const { t } = getI18n();

  let query = $state('');
  const filterable = $derived(def.replies.length > 6);
  const visible = $derived.by(() => {
    const q = query.trim().toLowerCase();
    if (!q || !filterable) return def.replies;
    return def.replies.filter((reply) =>
      `${tModuleReplyPart(t, def.id, reply, 'label')}\n${config[reply.messageKey] ?? ''}`.toLowerCase().includes(q)
    );
  });
  const groups = $derived(groupRows(visible, (reply) => reply.group));
</script>

<div class="anchor" id={sectionId} tabindex="-1">
  <CardHead variant="list" headingLevel={2} title={t('modules.repliesLabel')} count={visible.length}>
    {#snippet actions()}
      {@render mark?.()}
      {#if filterable}
        <div class="reply-filter">
          <SearchInput bind:value={query} placeholder={t('modules.replyFilterPh')} aria-label={t('modules.replyFilterLabel')} clearLabel={t('modules.searchClear')} autocomplete="off" fill />
        </div>
      {/if}
    {/snippet}
  </CardHead>
</div>
{#each groups as group (group.label)}
  {#if group.label}<RowGroupHead label={group.label} count={group.rows.length} />{/if}
  <ul class="list" aria-label={group.label || t('modules.repliesLabel')}>
    {#each group.rows as reply (reply.key)}
      <li>
        <ReplyRow
          moduleId={def.id}
          {reply}
          message={config[reply.messageKey] ?? ''}
          status={statuses[reply.key] ?? 'idle'}
          expanded={selected === reply.key}
          enabled={reply.enableKey ? replyOn(reply) : undefined}
          disabled={locked}
          onExpand={() => onOpen(reply)}
          onToggle={() => onToggle(reply)}
        />
      </li>
    {/each}
  </ul>
{/each}
{#if visible.length === 0}
  <div class="reply-none"><Text size="sm" tone="muted">{t('modules.replyFilterNone')}</Text></div>
{/if}

<style>
  .list { list-style: none; margin: 0; padding: 0; }
  .anchor { scroll-margin-top: calc(58px + env(safe-area-inset-top, 0px) + 56px); }
  .anchor:focus { outline: none; }
  .reply-filter { width: min(280px, 100%); }
  .reply-none { padding: 24px 0; }
  @media (max-width: 600px) {
    .reply-filter { width: 100%; }
  }
</style>
