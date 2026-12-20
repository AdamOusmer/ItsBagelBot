<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.

  import { getI18n } from '@bagel/kit/i18n/context';
  import type { McsrSettings } from '#lib/wire/overlays';
  import BackgroundControls from '@bagel/kit/components/BackgroundControls.svelte';
  import Field from '@bagel/ui/svelte/Field.svelte';
  import Select from '@bagel/ui/svelte/Select.svelte';
  import Stack from '@bagel/ui/svelte/Stack.svelte';
  import CustomizationHead from './CustomizationHead.svelte';
  import { mcsrConfig } from './mcsr';

  let { config, onChange }: { config: McsrSettings; onChange: (settings: McsrSettings) => void } = $props();
  const { t } = getI18n();
  const fonts = [{ value: 'minecraft', label: 'Monocraft' }, { value: 'modern', label: 'DM Sans' }];
  const defaults = $derived(mcsrConfig({ layout: config.layout }).settings);
  const changed = $derived(config.tint || !!config.background || config.font !== defaults.font);
</script>

<Stack gap={4}>
  <Stack gap={3}>
    <CustomizationHead {changed} onReset={() => onChange(defaults)} />
    <BackgroundControls background={config.background} rank={config.tint}
      onChange={(background, tint = false) => onChange({ ...config, background, tint })} />
  </Stack>
  <Field label={t('overlays.mcsr.font')} fit>
    <Select fill options={fonts} value={config.font}
      onchange={event => onChange({ ...config, font: event.currentTarget.value as McsrSettings['font'] })} />
  </Field>
</Stack>
