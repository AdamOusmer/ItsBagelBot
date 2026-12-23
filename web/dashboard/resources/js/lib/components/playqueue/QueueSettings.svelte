<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import { getI18n, tModuleFieldOption, tModuleFieldPart, type ModuleDef, type ModuleField } from '@bagel/kit';
  import Field from '@bagel/ui/svelte/Field.svelte';
  import Input from '@bagel/ui/svelte/Input.svelte';
  import Select from '@bagel/ui/svelte/Select.svelte';
  import { toast } from '@bagel/ui/svelte/toast';
  import SaveBar from '#lib/components/modules/SaveBar.svelte';
  import SettingsRow from '#lib/components/modules/SettingsRow.svelte';
  import type { ModuleDraft } from '#lib/components/modules/module-draft.svelte';
  import type { FlowIconName } from '#lib/flow/icons';

  let { def, draft, saveKey, groups, locked }: {
    def: ModuleDef;
    draft: ModuleDraft;
    saveKey: string;
    groups: { icon: FlowIconName; title: string; help: string; fields: string[] }[];
    locked: boolean;
  } = $props();

  const { t } = getI18n();
  let edits = $state<Record<string, string>>({});

  const fieldsOf = (keys: string[]) => (def.settings ?? []).filter((field) => keys.includes(field.key));
  const stored = (field: ModuleField) => draft.config[field.key] || (field.type === 'select' ? field.placeholder ?? '' : '');
  const valueOf = (field: ModuleField) => edits[field.key] ?? stored(field);
  const changed = $derived(groups.flatMap((group) => fieldsOf(group.fields)).filter((field) => valueOf(field).trim() !== stored(field)));

  async function save(event: SubmitEvent) {
    event.preventDefault();
    const partial = Object.fromEntries(changed.map((field) => [field.key, valueOf(field).trim()]));
    if (!(await draft.save(saveKey, partial))) return;
    edits = Object.fromEntries(Object.entries(edits).filter(([key, value]) => value.trim() !== partial[key]));
    toast('success', t('playQueue.settingsSaved'));
  }
</script>

<form onsubmit={save}>
  {#each groups as group (group.title)}
    <SettingsRow icon={group.icon} title={group.title} help={group.help}>
      <div class="fields">
        {#each fieldsOf(group.fields) as field (field.key)}
          <div class:wide={field.type === 'select'}>
            <Field fitCopy label={tModuleFieldPart(t, def.id, field, 'label')} hint={tModuleFieldPart(t, def.id, field, 'help') || undefined}>
              {#if field.type === 'select'}
                <Select
                  fill
                  disabled={locked}
                  options={(field.options ?? []).map((option) => ({ value: option.value, label: tModuleFieldOption(t, def.id, field.key, option) }))}
                  bind:value={() => valueOf(field), (value) => (edits[field.key] = value)}
                />
              {:else}
                <Input
                  fill
                  disabled={locked}
                  type={field.type === 'number' ? 'number' : 'text'}
                  min={field.type === 'number' ? 1 : undefined}
                  step={field.type === 'number' ? 1 : undefined}
                  placeholder={tModuleFieldPart(t, def.id, field, 'placeholder') || t('playQueue.off')}
                  bind:value={() => valueOf(field), (value) => (edits[field.key] = String(value ?? ''))}
                />
              {/if}
            </Field>
          </div>
        {/each}
      </div>
    </SettingsRow>
  {/each}
  <SaveBar label={t('modules.saveChanges')} dirty={changed.length > 0} busy={draft.activeSave === saveKey} disabled={locked || draft.busy} />
</form>

<style>
  form { --field-mb: 0; }
  .fields { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 20px 16px; align-items: start; }
  .wide { grid-column: 1 / -1; }
  @container (max-width: 560px) {
    .fields { grid-template-columns: minmax(0, 1fr); }
  }
</style>
