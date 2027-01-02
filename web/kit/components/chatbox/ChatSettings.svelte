<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.

  import Disclosure from '@bagel/ui/svelte/Disclosure.svelte';
  import Stack from '@bagel/ui/svelte/Stack.svelte';
  import { getI18n } from '../../lib/i18n/context';
  import { chatFields, typography, type Settings } from '../../lib/chatbox';
  import ChatAppearance from './ChatAppearance.svelte';
  import SettingControl from './SettingControl.svelte';

  let { settings, update }: { settings: Settings; update: (next: Settings) => void } = $props();
  const { t } = getI18n();
  const font = $derived(settings.style as Settings);

  function change(key: string, value: unknown) {
    update({ ...settings, [key]: value });
  }
</script>

<Stack gap={4}>
  <Disclosure summary={t('overlays.songCustomization')} size="sm">
    <ChatAppearance {settings} {update} />
  </Disclosure>
  <Disclosure summary={t('overlayEditor.ui.textSettings')} size="sm">
    <Stack gap={3}>
      {#each typography as field (field.key)}
        <SettingControl {field} value={font[field.key]} update={next => change('style', { ...font, [field.key]: next })} />
      {/each}
    </Stack>
  </Disclosure>
  {#each chatFields as field (field.key)}
    <SettingControl {field} value={settings[field.key]} update={next => change(field.key, next)} />
  {/each}
</Stack>
