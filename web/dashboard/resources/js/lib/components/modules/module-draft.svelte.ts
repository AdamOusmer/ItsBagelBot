// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { untrack } from 'svelte';
import { toast } from '@bagel/ui/svelte/toast';
import type { SaveState } from '@bagel/ui/svelte/SaveStatus.svelte';
import { getI18n, type ActionOk, type ModuleField, type ModuleReply } from '@bagel/kit';
import { postAction } from '#lib/client-actions.svelte';

export interface ModuleSettings {
  enabled: boolean;
  config: Record<string, string>;
  revision: number;
}

type PatchReply = ActionOk & { rev?: number; conflict?: boolean };

interface Options {
  id: string;
  action: string;
  settings: () => ModuleSettings;
  allowed?: () => boolean;
  refresh: () => Promise<void>;
}

export class ModuleDraft {
  config = $state<Record<string, string>>({});
  enabled = $state(false);
  activeSave = $state<string | null>(null);
  statuses = $state<Record<string, SaveState>>({});
  private rev = 0;
  private readonly t = getI18n().t;

  constructor(private readonly options: Options) {
    this.sync(untrack(options.settings));
    $effect(() => {
      const incoming = options.settings();
      if (!this.activeSave && incoming.revision > this.rev) this.sync(incoming);
    });
  }

  get on(): boolean {
    return this.enabled && (this.options.allowed?.() ?? true);
  }

  get busy(): boolean {
    return this.activeSave !== null;
  }

  private sync(incoming: ModuleSettings) {
    this.config = { ...incoming.config };
    this.rev = incoming.revision;
    this.enabled = incoming.enabled;
  }

  async save(key: string, partial: Record<string, string>, enabled = this.on): Promise<boolean> {
    if (this.busy) return false;
    this.activeSave = key;
    this.statuses[key] = 'saving';
    try {
      const saved = await this.send(partial, enabled);
      this.statuses[key] = saved ? 'saved' : 'error';
      return saved;
    } finally {
      this.activeSave = null;
    }
  }

  private async send(partial: Record<string, string>, enabled: boolean): Promise<boolean> {
    const form = new FormData();
    form.set('name', this.options.id);
    form.set('expected_rev', String(this.rev));
    form.set('is_enabled', enabled ? 'on' : '');
    form.set('partial', JSON.stringify(partial));
    const result = await postAction<PatchReply>(this.options.action, form);
    if (result?.ok) {
      this.sync({ enabled, config: { ...this.config, ...partial }, revision: result.rev ?? this.rev });
      return true;
    }
    if (result?.conflict) {
      await this.options.refresh();
      this.sync(this.options.settings());
    }
    toast('danger', this.t(result?.conflict ? 'modules.patchConflict' : 'modules.saveFailed'));
    return false;
  }

  saveSetting = (field: ModuleField, raw: string) => {
    const value = raw.trim();
    if (value !== (this.config[field.key] ?? '')) void this.save(`setting:${field.key}`, { [field.key]: value });
  };

  replyOn = (reply: ModuleReply): boolean => {
    const value = this.config[reply.enableKey ?? ''];
    if (value === 'on') return true;
    if (value === 'off') return false;
    return !reply.defaultOff;
  };
}
