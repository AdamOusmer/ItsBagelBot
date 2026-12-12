<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import Checkbox from '@bagel/ui/svelte/Checkbox.svelte';
  import { translate, type Locale } from '@bagel/kit/i18n';
  import ImportGroup from './ImportGroup.svelte';
  import type { ImportSession } from './session.svelte';

  let { session, locale }: { session: ImportSession; locale: Locale } = $props();
</script>

{#if session.automodTerms > 0}
  <ImportGroup title={translate(locale, 'import.hAutomod')} count={session.automodTerms}>
    <div class="group-note">
      <Checkbox disabled={session.submitting} bind:checked={() => session.automodPicked, (on) => session.setAutomod(on)} name="automod" value="on">
        {translate(locale, 'import.automodPick', { n: session.automodTerms })}
      </Checkbox>
    </div>
  </ImportGroup>
{/if}

<style>
  .group-note { padding: 16px 22px; }
</style>
