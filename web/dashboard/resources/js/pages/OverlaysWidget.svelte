<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.

  import WidgetStudio from '#lib/routes/overlays/WidgetStudio.svelte';
  import { getI18n } from '@bagel/kit/i18n/context';
  import type { SystemSettings } from '#lib/wire/overlays';
  import type { ChatWidget } from '@bagel/kit/chatbox';

  let { settings }: { settings: SystemSettings & { widget: ChatWidget } } = $props();
  const { t } = getI18n();
</script>

<svelte:head><title>{t(`overlayEditor.kind.${settings.widget.kind}`)}</title></svelte:head>

{#key settings.id}
  <WidgetStudio page {settings} widget={settings.widget} />
{/key}
