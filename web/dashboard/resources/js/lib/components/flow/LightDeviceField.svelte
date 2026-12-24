<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import Cluster from '@bagel/ui/svelte/Cluster.svelte';
  import Collapse from '@bagel/ui/svelte/Collapse.svelte';
  import { invalidate } from '$app/navigation';
  import { page } from '$app/state';
  import { getI18n, type GoveeDevice } from '@bagel/kit';
  import { LIGHTS_PROVIDERS } from '@bagel/kit/automations';
  import { deferred } from '@bagel/kit/inertia';
  import AlertBanner from '@bagel/ui/svelte/AlertBanner.svelte';
  import Button from '@bagel/ui/svelte/Button.svelte';
  import Checkbox from '@bagel/ui/svelte/Checkbox.svelte';
  import Field from '@bagel/ui/svelte/Field.svelte';
  import Label from '@bagel/ui/svelte/Label.svelte';
  import Select from '@bagel/ui/svelte/Select.svelte';
  import Spinner from '@bagel/ui/svelte/Spinner.svelte';
  import Text from '@bagel/ui/svelte/Text.svelte';
  import TextLink from '@bagel/ui/svelte/TextLink.svelte';
  import type { FlowNode } from '#lib/flow/model';
  import HeldText from '#lib/components/shared/HeldText.svelte';
  import { LIGHT_COPY, lightDetail, type LightBrand } from '#lib/components/lights/lights';
  import { configText } from '#lib/flow/setup';
  import GoveeKeyForm from './GoveeKeyForm.svelte';

  const SCENE_KEYS = ['scene', 'sceneName', 'sceneType', 'sceneInstance', 'sceneValue'];
  const BRAND_NAMES: Readonly<Record<LightBrand, string>> = { govee: 'Govee', hue: 'Philips Hue' };

  type BrandLights = { keyPresent: boolean; devices: GoveeDevice[]; code?: 'key_rejected' | 'unreachable' };
  type Lists = Record<LightBrand, BrandLights>;
  type Mismatch = 'white' | 'color' | 'hueScene';

  let { node, id, tag, fieldError, onConfig }: { node: FlowNode; id: string; tag?: string; fieldError?: string; onConfig: (config: FlowNode['config']) => void } = $props();

  const { t } = getI18n();
  const goveeLights = $derived(deferred(page.data.govee as BrandLights));
  const hueLights = $derived(deferred(page.data.hue as BrandLights));

  let keySaved = $state(false);
  let keyUnchecked = $state(false);
  let refreshing = $state(false);

  const provider = $derived<LightBrand>(configText(node, 'provider') === 'hue' ? 'hue' : 'govee');
  const device = $derived(configText(node, 'device'));
  const mode = $derived(configText(node, 'mode') || 'color');
  const extras = $derived(new Set(configText(node, 'extraLights').split(',').filter(Boolean)));

  const optionValue = (brand: LightBrand, light: string) => `${brand}/${light}`;
  const refOf = (d: GoveeDevice) => `${d.device}/${d.sku}`;
  const hasWarmth = (light: GoveeDevice) => (light.kelvin_min ?? 0) > 0;
  const controllable = (light: GoveeDevice) => light.color || light.power || light.brightness || hasWarmth(light);
  const usable = (list: BrandLights) => list.keyPresent && list.code !== 'key_rejected';

  function needsKey(lists: Lists): boolean {
    if (device && provider === 'hue') return false;
    if (lists.govee.code === 'key_rejected') return !usable(lists.hue);
    return !keySaved && !LIGHTS_PROVIDERS.some((brand) => usable(lists[brand]));
  }

  function brandOptions(brand: LightBrand, list: BrandLights) {
    const options = list.devices.filter(controllable).map((d) => ({
      value: optionValue(brand, d.device),
      label: d.name || lightDetail(t, d.sku),
      description: brand === 'hue' ? lightDetail(t, d.sku) : undefined
    }));
    const saved = optionValue(brand, device);
    if (device && brand === provider && !options.some((o) => o.value === saved)) {
      options.push({ value: saved, label: String(node.config.deviceName || device), description: undefined });
    }
    return options;
  }

  function optionsFor(lists: Lists) {
    const groups = LIGHTS_PROVIDERS.map((brand) => ({ brand, options: brandOptions(brand, lists[brand]) })).filter(({ options }) => options.length);
    if (groups.length < 2) return groups.flatMap(({ options }) => options);
    return groups.flatMap(({ brand, options }) => options.map((option) => ({ ...option, group: BRAND_NAMES[brand] })));
  }

  function supportsLook(light: GoveeDevice): boolean {
    if (mode === 'white') return hasWarmth(light);
    if (mode === 'on' || mode === 'off') return light.power ?? light.color;
    if (mode === 'scene' && provider === 'hue') return light.sku !== 'light';
    return light.color;
  }

  function lookMismatch(light: GoveeDevice | undefined): Mismatch | undefined {
    if (!light || supportsLook(light)) return undefined;
    if (mode === 'white') return 'white';
    if (mode === 'scene' && provider === 'hue') return 'hueScene';
    if (mode === 'color' || mode === 'scene') return 'color';
  }

  function lookText(mismatch: Mismatch | undefined): string {
    if (mismatch === 'white') return t('flows.step.reply.lights.noWarmth');
    if (mismatch === 'hueScene') return t('flows.step.reply.lights.noHueScenes');
    return t('flows.step.reply.lights.noColors');
  }

  const cannotAdd = (light: GoveeDevice) => !supportsLook(light) || (mode === 'scene' && provider === 'hue');

  function withExtras(config: FlowNode['config'], refs: string[]) {
    if (refs.length) config.extraLights = refs.join(',');
    else delete config.extraLights;
    return config;
  }

  function choose(lists: Lists, value: string) {
    const brand = LIGHTS_PROVIDERS.find((name) => value.startsWith(`${name}/`));
    const light = brand && lists[brand].devices.find((d) => optionValue(brand, d.device) === value);
    if (!light) return;
    const config: FlowNode['config'] = { ...node.config, provider: brand };
    if (brand !== provider || device !== light.device) {
      for (const key of SCENE_KEYS) delete config[key];
    }
    const next = brand === provider ? [...extras].filter((ref) => ref.split('/')[0] !== light.device) : [];
    onConfig(withExtras({ ...config, device: light.device, sku: light.sku, deviceName: light.name || lightDetail(t, light.sku) }, next));
  }

  function toggleExtra(d: GoveeDevice, on: boolean) {
    const next = new Set(extras);
    if (on) next.add(refOf(d));
    else next.delete(refOf(d));
    onConfig(withExtras({ ...node.config }, [...next]));
  }

  const disconnected = (brand: LightBrand, list: BrandLights) =>
    list.code === 'key_rejected' || (!list.keyPresent && device !== '' && brand === provider);

  async function refresh() {
    refreshing = true;
    try {
      await invalidate('flows:lights');
    } finally {
      refreshing = false;
    }
  }

  function onSaved(unchecked: boolean) {
    keySaved = true;
    keyUnchecked = unchecked;
  }
</script>

{#snippet loading()}
  <Cluster gap={2} nowrap><Spinner /><Text size="sm" tone="muted">{t('flows.lightField')}</Text></Cluster>
{/snippet}

{#snippet refreshButton()}
  <Button variant="ghost" busy={refreshing} onclick={refresh}>{t('govee.noLightsCta')}</Button>
{/snippet}

{#snippet setup(lists: Lists)}
  <GoveeKeyForm {id} rejected={lists.govee.code === 'key_rejected'} {onSaved} />
  <Text size="sm" tone="muted">{t(lists.hue.code === 'key_rejected' ? 'hue.devicesKeyRejected' : 'flows.lightHueBody')}</Text>
  <TextLink variant="inline" external href="/hue" label={t('flows.lightOpenBrand', { brand: BRAND_NAMES.hue })} />
  {@render refreshButton()}
{/snippet}

{#snippet picker(lists: Lists)}
  {@const options = optionsFor(lists)}
  {@const own = lists[provider].devices}
  {#if keyUnchecked}<AlertBanner tone="warning">{t('govee.keyUnchecked')}</AlertBanner>{/if}
  {#if options.length}
    {@const mismatch = lookMismatch(own.find((light) => light.device === device))}
    {@const others = own.filter((light) => controllable(light) && light.device !== device)}
    <Field fit label={t('flows.lightField')} {tag} error={fieldError} errorId="{id}-error" for={id}>
      <Select
        {id}
        {options}
        aria-invalid={Boolean(fieldError)}
        aria-describedby={[fieldError && `${id}-error`, mismatch && `${id}-look`].filter(Boolean).join(' ') || undefined}
        value={device && optionValue(provider, device)}
        placeholder={t('flows.lightChoose')}
        onchange={(e) => choose(lists, e.currentTarget.value)}
      />
    </Field>
    <Collapse open={Boolean(mismatch)} id="{id}-look">
      <div><div class="look-text"><Text as="small" size="xs" tone="muted"><HeldText text={mismatch && lookText(mismatch)} /></Text></div></div>
    </Collapse>
    {#if device && others.length}
      <fieldset class="more">
        <Label as="legend">{t('govee.groupLightsLabel')}</Label>
        {#each others as light (light.device)}
          <Checkbox class="light-option" disabled={cannotAdd(light)} bind:checked={() => extras.has(refOf(light)), (on) => toggleExtra(light, on)}>
            <Text as="span" size="sm" truncate>{light.name || light.device}</Text>
          </Checkbox>
        {/each}
      </fieldset>
    {/if}
  {/if}
  {@const troubled = LIGHTS_PROVIDERS.filter((brand) => lists[brand].code === 'unreachable' || disconnected(brand, lists[brand]))}
  {#each troubled as brand (brand)}
    {#if lists[brand].code === 'unreachable'}
      <Text size="sm" tone="muted">{t(LIGHT_COPY[brand].unreachable)}</Text>
    {:else if brand === 'govee' && provider === 'govee'}
      <GoveeKeyForm {id} rejected={lists.govee.code === 'key_rejected'} {onSaved} />
    {:else}
      <Text size="sm" tone="muted">{t('flows.lightReconnect', { brand: BRAND_NAMES[brand] })}</Text>
      <TextLink variant="inline" external href="/{brand}" label={t('flows.lightOpenBrand', { brand: BRAND_NAMES[brand] })} />
    {/if}
  {/each}
  {#if !options.length && !troubled.length}
    <Text size="sm" tone="muted">{t('flows.step.reply.lights.noLights')}</Text>
    <Text size="sm" tone="muted">{t('flows.step.reply.lights.noLightsBody')}</Text>
  {/if}
  {#if !options.length || troubled.length}{@render refreshButton()}{/if}
{/snippet}

{#await goveeLights}
  {@render loading()}
{:then govee}
  {#await hueLights}
    {@render loading()}
  {:then hue}
    {#if needsKey({ govee, hue })}{@render setup({ govee, hue })}{:else}{@render picker({ govee, hue })}{/if}
  {/await}
{/await}

<style>
  .look-text { padding-block-start: var(--bb-space-1); }
  .more :global(.light-option) { transition: opacity 0.15s ease; }
  @media (prefers-reduced-motion: reduce) {
    .more :global(.light-option) { transition: none; }
  }
  .more {
    border: none;
    margin: 0;
    padding: 0;
    min-width: 0;
    display: grid;
    gap: 8px;
  }
</style>
