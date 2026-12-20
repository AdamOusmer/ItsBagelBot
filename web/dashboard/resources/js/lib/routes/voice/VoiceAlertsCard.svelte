<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.

  import Collapse from '@bagel/ui/svelte/Collapse.svelte';
  import { getI18n } from '@bagel/kit/i18n/context';
  import { MAX_CLIP_SECONDS, MIN_CLIP_SECONDS, VOICE_CHARS_PER_SECOND, alertVoiceKeys, VOICE_ALERT_KINDS, type VoiceAlertKind } from '@bagel/kit/voice-plan';
  import type { SelectOption } from '@bagel/ui/lib/select';
  import Section from '@bagel/ui/svelte/Section.svelte';
  import Divider from '@bagel/ui/svelte/Divider.svelte';
  import Disclosure from '@bagel/ui/svelte/Disclosure.svelte';
  import Input from '@bagel/ui/svelte/Input.svelte';
  import Field from '@bagel/ui/svelte/Field.svelte';
  import Heading from '@bagel/ui/svelte/Heading.svelte';
  import SaveStatus, { type SaveState } from '@bagel/ui/svelte/SaveStatus.svelte';
  import Select from '@bagel/ui/svelte/Select.svelte';
  import Switch from '@bagel/ui/svelte/Switch.svelte';
  import Text from '@bagel/ui/svelte/Text.svelte';
  import { styleOptions } from '#lib/components/voice/voice-options';

  let { values, options, status, statusOf, onChange }: {
    values: Record<string, string>;
    options: SelectOption[];
    status: Record<string, SaveState>;
    statusOf: (kind: VoiceAlertKind) => SaveState;
    onChange: (key: string, value: string) => void;
  } = $props();

  const { t, locale } = getI18n();
  const numbers = new Intl.NumberFormat(locale);
  const approxChars = $derived(numbers.format((Number(values.max_seconds) || 0) * VOICE_CHARS_PER_SECOND));
  const styles = styleOptions(t);

  const summary = (kind: VoiceAlertKind) => kind === 'cheer'
    ? t('voice.cheerThreshold', { n: numbers.format(Number(values.ttsMinBits ?? 0)) })
    : t('voice.subMessageOnly');
  const numberFields = $derived([
    { key: 'ttsMinBits', label: t('voice.minBits'), hint: undefined, min: 0, max: Number.MAX_SAFE_INTEGER },
    { key: 'max_seconds', label: t('voice.maxLength'), hint: t('voice.maxLengthHint', { chars: approxChars }), min: MIN_CLIP_SECONDS, max: MAX_CLIP_SECONDS }
  ]);
  const stateOf = (key: string) => status[key] ?? 'idle';

  function blurOnEnter(event: KeyboardEvent & { currentTarget: HTMLInputElement }) {
    if (event.key === 'Enter') event.currentTarget.blur();
  }
</script>

<Section class="voice-section" size="flush" aria-labelledby="voice-alerts">
  <div class="section-head">
    <Heading level={5} as="h2" id="voice-alerts">
      <bb-fit><span data-fit="">{t('voice.alertsTitle')}</span></bb-fit>
    </Heading>
    <Text as="p" size="xs" tone="muted">{t('voice.alertsHint')}</Text>
  </div>
  <ul class="list" aria-labelledby="voice-alerts">
    {#each VOICE_ALERT_KINDS as kind (kind)}
      {@const keys = alertVoiceKeys(kind)}
      {@const on = values[keys.enabled] === 'true'}
      {@const label = t(`voice.kind.${kind}`)}
      <li>
        <Divider flush />
        <div class="alert-row">
          <span class="alert-copy">
            <Heading level={6} as="span" id="voice-kind-{kind}">{label}</Heading>
            <Text as="span" size="xs" tone="muted">{summary(kind)}</Text>
          </span>
          <SaveStatus state={statusOf(kind)} />
          <Switch checked={on} label={t('modules.toggleAria', { label })}
            onCheckedChange={(checked) => onChange(keys.enabled, String(checked))} />
        </div>
        <Collapse open={on}>
          <div>
            <div class="pickers">
              <Field label={t('voice.styleLabel')} fitCopy>
                <Select name={keys.style} label={t('voice.styleLabel')} options={styles} value={values[keys.style]} fill
                  onchange={(event) => onChange(keys.style, event.currentTarget.value)} />
              </Field>
              <Field label={t('voice.voiceOverride')} fitCopy>
                <Select name={keys.voice} label={t('voice.voiceOverride')} value={values[keys.voice]} {options} searchable fill
                  onchange={(event) => onChange(keys.voice, event.currentTarget.value)} />
              </Field>
            </div>
          </div>
        </Collapse>
      </li>
    {/each}
  </ul>
  <Divider flush />
  <Disclosure size="sm" summary={t('voice.sections.limits')}>
    {#each numberFields as field (field.key)}
      <Divider flush />
      <div class="setting-row">
        <label class="tr-text" for="voice-{field.key}">
          <Text as="span" size="sm">{field.label}</Text>
          {#if field.hint}<Text as="span" size="xs" tone="muted">{field.hint}</Text>{/if}
        </label>
        <SaveStatus state={stateOf(field.key)} />
        <Input id="voice-{field.key}" name={field.key} type="number" min={field.min} max={field.max} step={1} required
          value={values[field.key]} onchange={(event: Event & { currentTarget: HTMLInputElement }) => onChange(field.key, event.currentTarget.value)}
          onkeydown={blurOnEnter} />
      </div>
    {/each}
  </Disclosure>
</Section>

<style>
  .section-head { display: flex; flex-direction: column; gap: var(--bb-space-1); padding-bottom: var(--bb-space-3); }
  .list { list-style: none; margin: 0; padding: 0; }
  .alert-row { display: flex; align-items: center; gap: 12px; padding-block: var(--bb-space-4); }
  .alert-copy { display: flex; flex-direction: column; gap: 3px; min-width: 0; margin-right: auto; }
  .tr-text { display: flex; flex-direction: column; gap: 3px; margin-right: auto; min-width: 0; }
  .setting-row {
    --input-w: 8rem;
    display: flex;
    align-items: center;
    gap: 12px;
    padding-block: var(--bb-space-4);
  }
  .pickers {
    position: relative;
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: var(--bb-space-3);
    padding-bottom: var(--bb-space-5);
  }
  @media (max-width: 600px) {
    .pickers { grid-template-columns: minmax(0, 1fr); }
  }
  @media (max-width: 560px) {
    .setting-row { --input-w: 100%; flex-wrap: wrap; }
  }
</style>
