// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { untrack } from 'svelte';
import { invalidateAll } from '$app/navigation';
import { getI18n } from '@bagel/kit/i18n/context';
import { getOverlayDraft } from './links';
import { Autosave } from '#lib/autosave.svelte';
import { getStudioActions } from './links';
import type { SystemSettings } from '#lib/wire/overlays';

type Options<T> = {
  settings: () => Pick<SystemSettings, 'id' | 'revision'> | null | undefined;
  read: () => T;
  fields: (config: T) => Record<string, string>;
  action?: string;
};

export class OverlayEditor<T> {
  #saved = $state.raw<T>() as T;
  #config = $state.raw<T>() as T;
  #id?: number;
  #writer: Autosave;
  #draft = getOverlayDraft();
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
    this.#watchRotation();
    $effect(() => {
      const settings = options.settings();
      untrack(() => {
        const updated = !this.dirty && settings?.revision !== this.revision;
        if (settings?.id !== this.#id || updated) this.#reset();
      });
    });
  }

  #watchRotation() {
    const { rotationLocks } = getStudioActions();
    $effect(() => {
      const id = this.#options.settings()?.id;
      const locked = this.dirty || this.status === 'saving';
      if (id === undefined || !locked) return;
      rotationLocks.add(id);
      return () => { rotationLocks.delete(id); };
    });
  }

  #reset() {
    const settings = this.#options.settings();
    this.#id = settings?.id;
    this.#saved = this.#config = this.#options.read();
    this.#writer.reset(settings?.revision ?? 0);
  }

  get saved() { return this.#saved; }
  get config() { return this.#config; }
  get revision() { return this.#writer.revision; }
  get dirty() {
    const { fields } = this.#options;
    return JSON.stringify(fields(this.#config)) !== JSON.stringify(fields(this.#saved));
  }
  get canSave() {
    const id = this.#options.settings()?.id;
    return this.dirty || (id !== undefined && id === this.#draft.createdId);
  }
  get status() {
    const state = this.#writer.status.overlay ?? 'idle';
    if (state === 'live') return 'idle';
    return this.dirty && state === 'saved' ? 'idle' : state;
  }

  change = (next: T) => { this.#config = next; };
  cancel = () => { if (this.status !== 'saving') this.#config = this.#saved; };

  async save() {
    if (!this.canSave || this.status === 'saving') return;
    const snapshot = this.#config;
    const result = await this.#writer.save('overlay', { ...this.#options.fields(snapshot), id: String(this.#id ?? 0) });
    if (result !== 'saved') return;
    this.#saved = snapshot;
    if (this.#draft.createdId === this.#id) this.#draft.createdId = undefined;
  }
}
