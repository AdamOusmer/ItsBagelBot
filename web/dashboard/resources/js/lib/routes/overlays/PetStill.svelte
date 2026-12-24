<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.

  import type { PetSettings } from '#lib/wire/overlays';
  import PetPicture from './PetPicture.svelte';
  import { petDefaults, petPicture } from './pet';

  let { pet, previewOrigin }: { pet: PetSettings; previewOrigin: string } = $props();
</script>

<span class="still">
  <PetPicture src={petPicture(previewOrigin, pet.animal, pet.color)} size="min(40%, 220px)" />
  <span class="nametag">{pet.name.trim() || petDefaults.name}</span>
</span>

<style>
  .still {
    position: absolute;
    inset: 0;
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: flex-end;
    gap: var(--bb-space-2);
    padding-block-end: var(--bb-space-4);
    pointer-events: none;
  }
  .nametag {
    padding: 2px 10px;
    border-radius: var(--bb-radius-sm);
    background: var(--bb-bg-1);
    color: var(--bb-white);
    font-weight: 600;
    white-space: nowrap;
  }
</style>
