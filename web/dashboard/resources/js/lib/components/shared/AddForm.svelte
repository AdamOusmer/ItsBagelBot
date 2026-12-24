<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import type { Snippet } from 'svelte';
  import type { SvelteHTMLElements } from 'svelte/elements';
  import Button from '@bagel/ui/svelte/Button.svelte';

  type Own = { action: string; busy?: boolean; disabled?: boolean; submit: () => void; children: Snippet };

  let { action, busy = false, disabled = false, submit, children, ...rest }: Own & Omit<SvelteHTMLElements['form'], keyof Own> = $props();

  function send(event: SubmitEvent) {
    event.preventDefault();
    if (!busy && !disabled) submit();
  }
</script>

<form class="add" onsubmit={send} {...rest}>
  {@render children()}
  <Button block variant="secondary" type="submit" {busy} {disabled}>
    <bb-fit><span data-fit="">{action}</span></bb-fit>
  </Button>
</form>

<style>
  .add { display: grid; grid-template-columns: minmax(0, 1fr) 8rem; gap: 8px; align-items: center; }
</style>
