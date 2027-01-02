<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.

  import { getI18n } from '@bagel/kit/i18n/context';
  import type { PetPageSettings } from '#lib/wire/overlays';
  import { OverlayEditor } from './overlay-editor.svelte';
  import { petConfig, petFields } from './pet';
  import PetControls from './PetControls.svelte';
  import StudioFrame from './StudioFrame.svelte';
  import StudioPreview from './StudioPreview.svelte';
  import SystemLink from './SystemLink.svelte';

  let { settings, previewOrigin, extensionId }: {
    settings: PetPageSettings;
    previewOrigin: string;
    extensionId: string;
  } = $props();

  const { t } = getI18n();
  const editor = new OverlayEditor<ReturnType<typeof petConfig>>({
    settings: () => settings,
    read: () => petConfig(settings.widget?.settings),
    fields: petFields
  });
</script>

<StudioFrame page controls="start" title={t('overlays.pet.title')} {editor}>
  {#snippet source()}
    <SystemLink id={settings.id} sourceWidth={1920} sourceHeight={1080} />
  {/snippet}
  {#snippet inspector()}
    <PetControls config={editor.config.settings} {previewOrigin} {extensionId}
      onChange={next => editor.change(petConfig(next))} />
  {/snippet}
  {#snippet children(comparing, tools)}
    <StudioPreview {tools} config={comparing ? editor.saved : editor.config} page premium={false} {previewOrigin}
      {comparing} label={t('overlays.pet.preview')} />
  {/snippet}
</StudioFrame>
