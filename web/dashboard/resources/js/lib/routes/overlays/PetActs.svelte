<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.

  import { getI18n } from '@bagel/kit/i18n/context';
  import Button from '@bagel/ui/svelte/Button.svelte';
  import Text from '@bagel/ui/svelte/Text.svelte';
  import PetPicture from './PetPicture.svelte';
  import { actPicture, petActs } from './pet';

  let { previewOrigin, disabled, onAct }: {
    previewOrigin: string;
    disabled: boolean;
    onAct: (act: object) => void;
  } = $props();
  const { t } = getI18n();
  const uid = $props.id();
</script>

{#each Object.entries(petActs) as [group, acts] (group)}
  <div class="group" role="group" aria-labelledby="{uid}-{group}">
    <Text as="span" size="xs" tone="muted" id="{uid}-{group}"><bb-fit>{t(`overlays.pet.${group}`)}</bb-fit></Text>
    <div class="toys">
      {#each Object.entries(acts) as [name, act] (name)}
        <Button variant="secondary" {disabled} onclick={() => onAct(act)}>
          <span class="toy">
            <PetPicture src={actPicture(previewOrigin, name)} size="32px" />
            <bb-fit>{t(`overlays.pet.acts.${name}`)}</bb-fit>
          </span>
        </Button>
      {/each}
    </div>
  </div>
{/each}

<style>
  .group {
    display: grid;
    gap: var(--bb-space-1);
    --btn-min-h: 58px;
    --btn-pad: 4px 2px;
    --btn-size: var(--bb-text-xs);
    --btn-w: 100%;
  }
  .toys { display: grid; grid-template-columns: repeat(4, 60px); gap: var(--bb-space-1); }
  .toy { display: grid; justify-items: center; gap: 2px; inline-size: 54px; }
  @media (min-width: 761px) { .group + .group { margin-inline-start: var(--bb-space-2); } }
  @media (max-width: 760px) {
    .group { inline-size: 100%; }
    .toys { grid-template-columns: repeat(4, minmax(0, 1fr)); }
  }
</style>
