<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.

  import { getI18n } from '@bagel/kit/i18n/context';
  import ButtonLink from '@bagel/ui/svelte/ButtonLink.svelte';
  import Card from '@bagel/ui/svelte/Card.svelte';
  import Field from '@bagel/ui/svelte/Field.svelte';
  import Heading from '@bagel/ui/svelte/Heading.svelte';
  import Input from '@bagel/ui/svelte/Input.svelte';
  import RadioGroup from '@bagel/ui/svelte/RadioGroup.svelte';
  import Stack from '@bagel/ui/svelte/Stack.svelte';
  import SwitchRow from '@bagel/ui/svelte/SwitchRow.svelte';
  import Text from '@bagel/ui/svelte/Text.svelte';
  import type { PetSettings } from '#lib/wire/overlays';
  import CustomizationHead from './CustomizationHead.svelte';
  import PetPicture from './PetPicture.svelte';
  import { petAnimals, petColors, petDefaults, petNameLimit, petPicture, petSwitches } from './pet';

  let { config, previewOrigin, extensionId, onChange }: {
    config: PetSettings;
    previewOrigin: string;
    extensionId: string;
    onChange: (settings: PetSettings) => void;
  } = $props();
  const { t } = getI18n();
  const animals = $derived(petAnimals.map(value => ({ value, label: t(`overlays.pet.animals.${value}`) })));
  const colors = $derived(petColors.map(value => ({ value, label: t(`overlays.pet.colors.${value}`) })));
  const changed = $derived(Object.entries(petDefaults).some(([key, value]) => config[key as keyof PetSettings] !== value));
</script>

<Stack gap={4}>
  <CustomizationHead {changed} onReset={() => onChange(petDefaults)} />
  <Stack gap={2}>
    <Heading level={6} as="h3">{t('overlays.pet.animal')}</Heading>
    <RadioGroup name="pet-animal" variant="cards" tiles cols={3} label={t('overlays.pet.animal')} options={animals}
      value={config.animal} onValueChange={value => onChange({ ...config, animal: value as PetSettings['animal'] })}>
      {#snippet leading(option)}
        <PetPicture src={petPicture(previewOrigin, option.value as PetSettings['animal'], config.color)} size="56px" />
      {/snippet}
    </RadioGroup>
  </Stack>
  <Stack gap={2}>
    <Heading level={6} as="h3">{t('overlays.pet.color')}</Heading>
    <RadioGroup name="pet-color" variant="cards" tiles cols={5} label={t('overlays.pet.color')} options={colors}
      value={config.color} onValueChange={value => onChange({ ...config, color: value as PetSettings['color'] })}>
      {#snippet leading(option)}
        {#if option.value === 'own'}
          <PetPicture src={petPicture(previewOrigin, config.animal, 'own')} size="28px" />
        {:else}
          <span class="dot" data-color={option.value}></span>
        {/if}
      {/snippet}
    </RadioGroup>
  </Stack>
  <Field label={t('overlays.pet.name')} fit>
    <Input fill maxlength={petNameLimit} placeholder={petDefaults.name} value={config.name}
      oninput={event => onChange({ ...config, name: event.currentTarget.value })} />
  </Field>
  <Stack gap={3}>
    {#each petSwitches as key (key)}
      <SwitchRow control="end" fitCopy checked={config[key]} label={t(`overlays.pet.${key}`)}
        hint={t(`overlays.pet.${key}Hint`)} hintId={`pet-${key}-hint`}
        onCheckedChange={checked => onChange({ ...config, [key]: checked })} />
    {/each}
  </Stack>
  {#if extensionId}
    <Card>
      <Stack gap={3}>
        <Heading level={6} as="h3">{t('overlays.pet.extensionTitle')}</Heading>
        <Text size="sm" tone="muted">{t('overlays.pet.extensionBody')}</Text>
        <ButtonLink block variant="secondary" href={`https://dashboard.twitch.tv/extensions/${extensionId}`}
          target="_blank" rel="noopener noreferrer">
          <bb-fit>{t('overlays.pet.extensionOpen')}</bb-fit>
        </ButtonLink>
        <Text size="xs" tone="muted">{t('overlays.pet.extensionShare')}</Text>
      </Stack>
    </Card>
  {/if}
</Stack>

<style>
  .dot {
    inline-size: 28px;
    block-size: 28px;
    border-radius: var(--bb-radius-pill);
    box-shadow: var(--bb-depth-0);
  }
  .dot[data-color='pink'] { background: #f278bd; }
  .dot[data-color='mint'] { background: #5fd3b0; }
  .dot[data-color='blue'] { background: #5cabf8; }
  .dot[data-color='purple'] { background: #9c8cf5; }
</style>
