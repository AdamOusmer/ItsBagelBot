// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { untrack } from 'svelte';
import { invalidateAll } from '$app/navigation';
import { getI18n } from '@bagel/kit/i18n/context';
import { defaultPoweredConfig, poweredPreviewUrl } from '@bagel/kit/overlays';
import { Autosave } from '#lib/autosave.svelte';
import type { OverlaysPageData, SystemSettings } from '#lib/wire/overlays';
import { poweredFields } from './powered-form';

type Options<T> = {
  settings: () => SystemSettings | null | undefined;
  read: () => T;
  fields: (config: T) => Record<string, string>;
  action?: string;
};

export class OverlayEditor<T> {
  #saved = $state.raw<T>() as T;
  #config = $state.raw<T>() as T;
  #id?: number;
  #writer: Autosave;
  #options: Options<T>;

  constructor(options: Options<T>) {
    const { t } = getI18n();
    this.#options = options;
    this.#saved = this.#config = untrack(options.read);
    this.#id = untrack(() => options.settings()?.id);
    this.#writer = new Autosave({
      action: options.action,
      revision: untrack(() => options.settings()?.revision ?? 0),
      onConflict: async () => {
        await invalidateAll();
        this.#reset();
      },
      text: { failed: () => t('overlays.saveFailed'), conflict: () => t('overlays.conflict') }
    });
    $effect(() => {
      const settings = options.settings();
      untrack(() => {
        const updated = !this.dirty && settings?.revision !== this.revision;
        if (settings?.id !== this.#id || updated) this.#reset();
      });
    });
  }

  #reset() {
    const settings = this.#options.settings();
    this.#id = settings?.id;
    this.#saved = this.#config = this.#options.read();
    this.#writer.reset(settings?.revision ?? 0);
  }

  get config() { return this.#config; }
  get revision() { return this.#writer.revision; }
  get dirty() {
    const { fields } = this.#options;
    return JSON.stringify(fields(this.#config)) !== JSON.stringify(fields(this.#saved));
  }
  get status() {
    const state = this.#writer.status.overlay ?? 'idle';
    if (state === 'live') return 'idle';
    return this.dirty && state === 'saved' ? 'idle' : state;
  }

  change = (next: T) => { this.#config = next; };
  cancel = () => { if (this.status !== 'saving') this.#config = this.#saved; };

  async save() {
    if (!this.dirty || this.status === 'saving') return;
    const snapshot = this.#config;
    const result = await this.#writer.save('overlay', { ...this.#options.fields(snapshot), id: String(this.#id ?? 0) });
    if (result === 'saved') this.#saved = snapshot;
  }
}

export function createPoweredEditor(data: () => Pick<OverlaysPageData, 'powered' | 'isPremium' | 'previewOrigin'>) {
  const editor = new OverlayEditor({
    settings: () => data().powered,
    read: () => data().powered?.config ?? defaultPoweredConfig(),
    fields: poweredFields
  });
  const previewSrc = $derived(poweredPreviewUrl(editor.config, data().isPremium === true, data().previewOrigin));
  return { editor, get previewSrc() { return previewSrc; } };
}
