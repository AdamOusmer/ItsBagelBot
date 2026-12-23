<script module lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  export type Entry = {
    key: string;
    name: string;
    detail?: string;
    tag?: string;
    action: string;
    disabled?: boolean;
    onclick: () => void;
  };
</script>

<script lang="ts">
  import Button from '@bagel/ui/svelte/Button.svelte';
  import Tag from '@bagel/ui/svelte/Tag.svelte';
  import Text from '@bagel/ui/svelte/Text.svelte';

  let { entries, label, empty, busy }: { entries: Entry[]; label: string; empty: string; busy: boolean } = $props();
</script>

<ul class="rows" aria-label={label}>
  {#each entries as row (row.key)}
    <li class="row">
      <span class="who">
        <Text as="span" size="sm">{row.name}</Text>
        {#if row.detail}<Text as="span" size="xs" tone="muted">{row.detail}</Text>{/if}
      </span>
      {#if row.tag}<Tag tone="quiet" contain><bb-fit><span data-fit="">{row.tag}</span></bb-fit></Tag>{/if}
      <span class="act">
        <Button block variant="secondary" size="sm" type="button" disabled={busy || row.disabled} aria-label={`${row.action}: ${row.name}`} onclick={row.onclick}>
          <bb-fit><span data-fit="">{row.action}</span></bb-fit>
        </Button>
      </span>
    </li>
  {:else}
    <li><Text size="sm" tone="muted">{empty}</Text></li>
  {/each}
</ul>

<style>
  .rows { list-style: none; margin: 0; padding: 0; display: grid; max-height: 24rem; overflow-y: auto; overscroll-behavior: contain; }
  .row { display: flex; align-items: center; gap: 12px; padding-block: 8px; }
  .who { flex: 1; min-width: 0; display: grid; gap: 2px; overflow-wrap: anywhere; }
  .act { flex: 0 0 7rem; }
</style>
