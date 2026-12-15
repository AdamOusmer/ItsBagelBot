<script lang="ts">
	// Copyright (c) 2026 Adam Ousmer. All rights reserved.
	// Proprietary. No license granted. See LICENSE.md.
  import ButtonLink from '@bagel/ui/svelte/ButtonLink.svelte';
  import { getI18n } from '@bagel/kit/i18n/context';

  const { t } = getI18n();
</script>

<nav aria-label={t('overview.quickHeading')}>
  <div class="ov-quick__row">
    <ButtonLink href="/commands" variant="primary"><bb-fit>{t('overview.quickNewCommand')}</bb-fit></ButtonLink>
    <ButtonLink href="/modules" variant="secondary"><bb-fit>{t('overview.quickModules')}</bb-fit></ButtonLink>
    <ButtonLink href="/songqueue" variant="secondary"><bb-fit>{t('nav.songqueue')}</bb-fit></ButtonLink>
  </div>
</nav>

<style>
  .ov-quick__row {
    --btn-min-h: 44px;
    --btn-w: 100%;
    --btn-justify: center;
    --btn-pad: 0 10px;
    display: grid;
    grid-template-columns: minmax(0, 1fr) minmax(0, 1.1fr) minmax(0, .9fr);
    max-width: 510px;
    gap: 8px;
  }
  @container (max-width: 450px) {
    .ov-quick__row {
      grid-template-columns: repeat(2, minmax(0, 1fr));
    }
    .ov-quick__row > :global(:first-child) {
      grid-column: 1 / -1;
    }
  }
</style>
