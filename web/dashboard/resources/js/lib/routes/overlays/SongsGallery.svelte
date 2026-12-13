<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.

  import { getI18n } from '@bagel/kit/i18n/context';
  import { SONG_STYLES, type SongStyle } from '@bagel/kit/overlays';
  import Button from '@bagel/ui/svelte/Button.svelte';
  import CardHead from '@bagel/ui/svelte/CardHead.svelte';
  import Icon from '@bagel/ui/svelte/Icon.svelte';
  import PickerPanel from '@bagel/ui/svelte/PickerPanel.svelte';
  import RadioGroup from '@bagel/ui/svelte/RadioGroup.svelte';

  let { value, onPick }: { value: SongStyle; onPick: (style: SongStyle) => void } = $props();
  const { t } = getI18n();
  const styles = $derived(SONG_STYLES.map(value => ({ value, label: t(`overlays.songStyleOption.${value}`) })));
  let open = $state(false);
  let pointing = false;
  let focusSelection = false;
  let anchor = $state<HTMLElement>();
  const label = $derived(t('overlays.songStyle'));
  const current = $derived(t(`overlays.songStyleOption.${value}`));
</script>

<CardHead title={label} headingLevel={2}>
  {#snippet actions()}
    <Button variant="secondary" aria-label={label + ' ' + current} aria-haspopup="dialog" aria-expanded={open}
      onclick={(event) => {
        anchor = event.currentTarget;
        focusSelection = true;
        open = !open;
      }}>
      {current}
      <Icon name="chevron" size={16} />
    </Button>
  {/snippet}
</CardHead>

<PickerPanel bind:open {anchor} {label} width={520} maxHeight={540} placement="below">
  <RadioGroup name="song-style" options={styles} {value} variant="cards" min="9.5rem" {label}
    onfocusin={(event) => {
      if (!focusSelection) return;
      focusSelection = false;
      event.currentTarget.querySelector<HTMLInputElement>('input:checked')?.focus();
    }}
    onpointerdown={() => pointing = true}
    onkeydown={(event) => {
      pointing = false;
      if (event.key === 'Enter') open = false;
    }}
    onSelect={(style) => {
      if (style !== value) onPick(style as SongStyle);
      if (pointing) open = false;
    }}>
    {#snippet leading(option)}
      <span class="sample" aria-hidden="true">
        <span class="mini" data-layout={option.value}>
          <span class="sleeve"></span>
          <span class="copy"></span>
          <span class="progress"></span>
        </span>
      </span>
    {/snippet}
  </RadioGroup>
</PickerPanel>

<style>
  .sample { display: flex; align-items: center; block-size: 2rem; min-inline-size: 0; }
  .mini {
    display: block;
    position: relative;
    inline-size: 5.5rem;
    block-size: 2rem;
    border-radius: var(--bb-radius-xs);
    background: linear-gradient(135deg, #565764, #32323c);
    box-shadow: 0 2px 6px #0003;
  }
  .sleeve {
    position: absolute;
    inset: 15% auto auto 6%;
    block-size: 60%;
    aspect-ratio: 1;
    border-radius: 12%;
    background: linear-gradient(145deg, #ffe0b2, #e8896b 45%, #693956 46%, #393059);
  }
  .copy {
    position: absolute;
    inset: 24% 12% auto 36%;
    height: 35%;
    background: linear-gradient(#fffe 0 0) top left / 100% 32% no-repeat,
      linear-gradient(#fff8 0 0) bottom left / 60% 22% no-repeat;
  }
  .progress {
    position: absolute;
    inset: auto 6% 10%;
    height: 6%;
    background: linear-gradient(to right, #86ead3 44%, #fff3 44%);
  }
  [data-layout="poster"] { width: 1.5rem; }
  [data-layout="poster"] .sleeve { top: 6%; left: 10%; }
  [data-layout="poster"] .copy { inset: 71% 10% auto; height: 8%; background: #fffc; }
  [data-layout="deck"] { box-shadow: 0 -4px 0 -1px #808091, 0 -8px 0 -2px #50505d; transform: translateY(3px); }
  [data-layout="strip"], [data-layout="line"] { height: 1.125rem; }
  [data-layout="strip"] .copy { left: 23%; background-size: 40% 32%, 24% 22%; box-shadow: 10px 0 0 -1px #fff4; }
  [data-layout="line"] .copy { left: 23%; height: 20%; top: 39%; background: #fffd; }
  [data-layout="line"] .progress { background: #86ead3; bottom: 0; }
  [data-layout="air"] { background: none; box-shadow: none; }
  [data-layout="air"] .copy { height: 48%; }
  [data-layout="pulse"] { background: #503734; }
  [data-layout="pulse"] .sleeve { top: -8%; height: 78%; }
  [data-layout="pulse"] .progress {
    height: 22%;
    left: 36%;
    background: repeating-linear-gradient(90deg, #ffd772 0 2px, transparent 2px 4px);
    clip-path: polygon(0 45%, 20% 0, 40% 40%, 75% 0, 100% 35%, 100% 65%, 75% 100%, 40% 60%, 20% 100%, 0 55%);
  }
  [data-layout="halo"] { background: linear-gradient(130deg, #217c77, #303745 58%, #76548c); }
  [data-layout="spectrum"] .progress { height: 10%; background: linear-gradient(90deg, #fd8399, #ffdf8b, #86ead3, #989bfa); }
</style>
