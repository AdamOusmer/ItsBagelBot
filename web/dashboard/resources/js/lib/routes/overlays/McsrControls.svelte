<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.

  import { getI18n } from '@bagel/kit/i18n/context';
  import Checkbox from '@bagel/ui/svelte/Checkbox.svelte';
  import Grid from '@bagel/ui/svelte/Grid.svelte';
  import Text from '@bagel/ui/svelte/Text.svelte';
  import type { Bastion, McsrSettings } from '#lib/wire/overlays';
  import BackgroundControls from '@bagel/kit/components/BackgroundControls.svelte';
  import Field from '@bagel/ui/svelte/Field.svelte';
  import Select from '@bagel/ui/svelte/Select.svelte';
  import Stack from '@bagel/ui/svelte/Stack.svelte';
  import CustomizationHead from './CustomizationHead.svelte';
  import { bastions, mcsrConfig } from './mcsr';

  let { config, onChange }: { config: McsrSettings; onChange: (settings: McsrSettings) => void } = $props();
  const { t } = getI18n();
  const fonts = [{ value: 'minecraft', label: 'Monocraft' }, { value: 'modern', label: 'DM Sans' }];
  const defaults = $derived(mcsrConfig({ layout: config.layout }).settings);
  const selected = $derived(config.bastions ?? []);
  const changed = $derived(config.tint || !!config.background || config.font !== defaults.font ||
    selected.join() !== (defaults.bastions ?? []).join());

  function toggle(name: Bastion) {
    const next = selected.includes(name) ? selected.filter(item => item !== name) : [...selected, name];
    if (next.length) onChange({ ...config, bastions: next });
  }
</script>

<Stack gap={4}>
  <Stack gap={3}>
    <CustomizationHead {changed} onReset={() => onChange(defaults)} />
    {#if config.layout === 'bastion'}
      <Stack gap={2}>
        <Grid min="138px" gap={2} style="--bb-check-align: center; --bb-check-label-min-width: 0; --bb-check-label-flex: 1" role="group" aria-label={t('overlays.mcsr.bastion')}>
          {#each bastions as name (name)}
            {@const active = selected.includes(name)}
            <Checkbox checked={active} disabled={active && selected.length === 1} onchange={() => toggle(name)}>
              <span class="model">
                <img src={`/powered/assets/bastion-${name}-still.webp`} width="42" height="42" alt="" />
                <bb-fit><span data-fit="">{t('overlays.mcsr.' + name)}</span></bb-fit>
                {#if active && selected.length > 1}
                  <Text as="span" size="xs" tone="muted">{selected.indexOf(name) + 1}</Text>
                {/if}
              </span>
            </Checkbox>
          {/each}
        </Grid>
        <Text size="xs" tone="muted">{t('overlays.mcsr.rotationHint')}</Text>
      </Stack>
    {/if}
    <BackgroundControls background={config.background} rank={config.tint}
      onChange={(background, tint = false) => onChange({ ...config, background, tint })} />
  </Stack>
  <Field label={t('overlays.mcsr.font')} fit>
    <Select fill options={fonts} value={config.font}
      onchange={event => onChange({ ...config, font: event.currentTarget.value as McsrSettings['font'] })} />
  </Field>
</Stack>

<style>
  .model {
    display: flex;
    align-items: center;
    gap: 6px;
    min-width: 0;
  }
</style>
