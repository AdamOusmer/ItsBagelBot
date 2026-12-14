<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.

  import Button from '@bagel/ui/svelte/Button.svelte';
  import Stack from '@bagel/ui/svelte/Stack.svelte';
  import { getI18n } from '../../lib/i18n/context';
  import { chatBackground } from '../../lib/overlay-background';
  import { chatAppearance, resetChatAppearance, type Settings } from '../../lib/chatbox';
  import BackgroundControls from '../BackgroundControls.svelte';
  import SettingControl from './SettingControl.svelte';

  let { settings, update }: { settings: Settings; update: (next: Settings) => void } = $props();
  const { t } = getI18n();

  function change(key: string, value: unknown) {
    update({ ...settings, [key]: value });
  }
</script>

<Stack gap={3}>
  {#each chatAppearance as field (field.key)}
    <SettingControl {field} value={settings[field.key]} update={next => change(field.key, next)} />
  {/each}
  <BackgroundControls background={chatBackground(settings.background)} onChange={next => change('background', next)} />
  <Button variant="secondary" size="sm" block onclick={() => update(resetChatAppearance(settings))}>
    <bb-fit><span data-fit="">{t('overlays.songReset')}</span></bb-fit>
  </Button>
</Stack>
