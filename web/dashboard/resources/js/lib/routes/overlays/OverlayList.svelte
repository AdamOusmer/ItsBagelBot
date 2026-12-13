<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.

  import { enhance, type SubmitFunction } from '$app/forms';
  import { getI18n } from '@bagel/kit/i18n/context';
  import Badge from '@bagel/ui/svelte/Badge.svelte';
  import Button from '@bagel/ui/svelte/Button.svelte';
  import Card from '@bagel/ui/svelte/Card.svelte';
  import CopySurface from '@bagel/ui/svelte/CopySurface.svelte';
  import Heading from '@bagel/ui/svelte/Heading.svelte';
  import Text from '@bagel/ui/svelte/Text.svelte';
  import type { OverlayView } from '#lib/wire/overlays';

  let { overlays, beforeChange }: {
    overlays: OverlayView[];
    beforeChange: () => Promise<void>;
  } = $props();

  const { t } = getI18n();
  const NEW_OVERLAY = 0;

  let links = $state<Record<number, string>>({});
  let busyId = $state<number | null>(null);
  let error = $state('');
  let copyFailedId = $state<number | null>(null);

  let addingTemplate = $state('');

  const addable = $derived([
    { template: 'powered', label: t('overlays.addPowered') },
    { template: 'songqueue', label: t('overlays.addSongs') }
  ].map((option) => ({ ...option, added: overlays.some((overlay) => overlay.template === option.template) })));
  const busy = $derived(busyId !== null);
  const status = $derived(error || (copyFailedId === null ? '' : t('overlays.copyFailed')));

  function record(result: { type: string; data?: Record<string, unknown> }) {
    if (result.type === 'success' && typeof result.data?.url === 'string') {
      links = { ...links, [Number(result.data.id)]: result.data.url };
    }
    if (result.type === 'failure' && typeof result.data?.listError === 'string') error = result.data.listError;
  }

  const submitLink: SubmitFunction = async ({ cancel, formData }) => {
    if (busy) return cancel();
    busyId = Number(formData.get('id')) || NEW_OVERLAY;
    addingTemplate = String(formData.get('template') ?? '');
    error = '';
    await beforeChange();
    return async ({ update, result }) => {
      try {
        record(result);
        await update({ reset: false });
      } finally {
        busyId = null;
      }
    };
  };

</script>

<section class="list" aria-labelledby="overlays-title">
  <div class="list-head">
    <Heading level={6} as="h2" id="overlays-title">
      <bb-fit><span data-fit="">{t('overlays.listTitle')}</span></bb-fit>
    </Heading>
    <div class="list-actions">
      {#each addable as option (option.template)}
        <form method="POST" action="?/add" use:enhance={submitLink}>
          <input type="hidden" name="template" value={option.template} />
          <Button variant="secondary" type="submit" busy={busyId === NEW_OVERLAY && addingTemplate === option.template}
            disabled={option.added || busy}>
            <bb-fit class="action-label"><span data-fit="">{option.label}</span></bb-fit>
          </Button>
        </form>
      {/each}
    </div>
  </div>
  <div class="feedback bb-fit-box" class:visible={!!status} role="status">
    <Text as="div" size="xs" tone="danger"><bb-fit mode="block">{status}</bb-fit></Text>
  </div>
  <ul class="cards">
    {#each overlays as overlay (overlay.id)}
      {@const url = links[overlay.id]}
      <li>
        <Card as="section" class="item" aria-labelledby="overlay-{overlay.id}">
          <div class="name">
            <Heading level={6} as="h3" id="overlay-{overlay.id}">
              <bb-fit><span data-fit="">{overlay.name}</span></bb-fit>
            </Heading>
            <Badge tone="free">{t('overlays.kind.system')}</Badge>
          </div>
          <div class="link">
            <div class="layer" class:visible={!url} aria-hidden={!!url}>
              <Text as="div" size="xs" tone="muted"><bb-fit mode="block">{t('overlays.linkHidden')}</bb-fit></Text>
            </div>
            <div class="layer nr-block" class:visible={!!url} inert={!url}>
              {#if url}
                <CopySurface variant="well" text={url} aria-label={t('overlays.link')} legacyFallback
                  onCopy={(copied) => (copyFailedId = copied ? null : overlay.id)} />
              {/if}
            </div>
          </div>
          <div class="item-actions">
            <form method="POST" action="?/rotate" use:enhance={submitLink}>
              <input type="hidden" name="id" value={overlay.id} />
              <Button variant="secondary" type="submit" busy={busyId === overlay.id} disabled={busy}>
                <bb-fit class="action-label"><span data-fit="">{t('overlays.replace')}</span></bb-fit>
              </Button>
            </form>
          </div>
        </Card>
      </li>
    {:else}
      <li class="empty"><Text as="p" size="sm" tone="muted">{t('overlays.listEmpty')}</Text></li>
    {/each}
  </ul>
</section>

<style>
  .list { display: grid; gap: var(--bb-space-3); margin-block-end: var(--bb-space-5); }
  .list-head {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    justify-content: space-between;
    gap: var(--bb-space-3);
  }
  .list-actions { display: flex; flex-wrap: wrap; gap: var(--bb-space-3); }
  .action-label { line-height: 1.4; }
  .feedback {
    block-size: 1.25rem;
    min-inline-size: 0;
    align-content: center;
    white-space: nowrap;
    opacity: 0;
  }
  .feedback.visible { opacity: 1; }
  .cards { display: grid; gap: var(--bb-space-3); margin: 0; padding: 0; list-style: none; }
  .list :global(.item) {
    display: grid;
    grid-template-columns: minmax(0, 1fr) minmax(0, 27.5rem) auto;
    align-items: center;
    gap: var(--bb-space-4);
  }
  .name { display: flex; align-items: center; gap: var(--bb-space-3); min-inline-size: 0; }
  .link { display: grid; min-inline-size: 0; }
  .layer { grid-area: 1 / 1; align-content: center; min-inline-size: 0; opacity: 0; }
  .layer.visible { opacity: 1; }
  .item-actions { display: flex; gap: var(--bb-space-3); }
  .item-actions form { display: contents; }
  @media (prefers-reduced-motion: no-preference) {
    .feedback, .layer { transition: opacity var(--bb-dur-fast) var(--bb-ease-out-expo); }
  }
  @media (max-width: 760px) {
    .list :global(.item) { grid-template-columns: minmax(0, 1fr); }
  }
</style>
