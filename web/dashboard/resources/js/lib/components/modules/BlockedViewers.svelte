<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import Input from '@bagel/ui/svelte/Input.svelte';
  import AddForm from '#lib/components/shared/AddForm.svelte';
  import EntryList from '#lib/components/shared/EntryList.svelte';
  import SettingsRow from './SettingsRow.svelte';

  type Viewer = { id: string; n: string };

  let { viewers, busy, labels, onAdd, onRemove }: {
    viewers: Viewer[];
    busy: boolean;
    labels: { title: string; help: string; name: string; empty: string; add: string; remove: string };
    onAdd: (name: string) => Promise<boolean>;
    onRemove: (viewer: Viewer) => void;
  } = $props();

  let name = $state('');
  let adding = $state(false);

  const entries = $derived(viewers.map((viewer) => ({
    key: viewer.id,
    name: viewer.n || viewer.id,
    action: labels.remove,
    onclick: () => onRemove({ id: viewer.id, n: viewer.n })
  })));

  async function add() {
    const typed = name;
    adding = true;
    try {
      if (await onAdd(typed.trim()) && name === typed) name = '';
    } finally {
      adding = false;
    }
  }
</script>

<SettingsRow title={labels.title} help={labels.help}>
  <div class="body">
    <AddForm action={labels.add} busy={adding} disabled={busy || !name.trim()} submit={add}>
      <Input fill bind:value={name} maxlength={26} autocomplete="off" aria-label={labels.name} placeholder={labels.name} />
    </AddForm>
    <EntryList {entries} label={labels.title} empty={labels.empty} {busy} />
  </div>
</SettingsRow>

<style>
  .body { display: grid; grid-template-columns: minmax(0, 1fr); gap: 16px; }
</style>
