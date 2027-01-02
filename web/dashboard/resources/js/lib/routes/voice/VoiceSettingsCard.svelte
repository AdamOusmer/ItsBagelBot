<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.

  import { getI18n } from '@bagel/kit/i18n/context';
  import Section from '@bagel/ui/svelte/Section.svelte';
  import Divider from '@bagel/ui/svelte/Divider.svelte';
  import Heading from '@bagel/ui/svelte/Heading.svelte';
  import SaveStatus, { type SaveState } from '@bagel/ui/svelte/SaveStatus.svelte';
  import SwitchRow from '@bagel/ui/svelte/SwitchRow.svelte';
  import Text from '@bagel/ui/svelte/Text.svelte';

  let { values, status, onChange }: {
    values: Record<string, string>;
    status: Record<string, SaveState>;
    onChange: (key: string, value: string) => void;
  } = $props();

  const { t } = getI18n();
  const stateOf = (key: string) => status[key] ?? 'idle';
  const liveStatus = $derived(status.ttsLiveOnly ?? 'idle');
</script>

<Section class="voice-section" size="flush" aria-labelledby="voice-settings">
  <div class="section-head">
    <Heading level={5} as="h2" id="voice-settings">
      <bb-fit><span data-fit="">{t('voice.settingsTitle')}</span></bb-fit>
    </Heading>
    <span class="autosave"><Text as="span" size="xs" tone="muted">{t('modules.autoSaveNote')}</Text></span>
  </div>
  <Divider flush />
  <div class="setting-row">
    <SwitchRow control="end" fitCopy label={t('voice.liveOnly')}
      checked={values.ttsLiveOnly === 'true'} busy={liveStatus === 'saving'}
      onCheckedChange={(checked) => onChange('ttsLiveOnly', String(checked))}>
      {#snippet status()}<SaveStatus state={liveStatus} />{/snippet}
    </SwitchRow>
  </div>
</Section>

<style>
  .section-head {
    display: flex;
    align-items: center;
    gap: 12px;
    padding-bottom: var(--bb-space-3);
  }
  .autosave { margin-left: auto; }
  .setting-row { padding-block: var(--bb-space-4); }
</style>
