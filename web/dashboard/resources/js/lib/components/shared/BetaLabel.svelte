<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import Tag from '@bagel/ui/svelte/Tag.svelte';
  import { SITE_LOGO } from '@bagel/kit/site-links';
  import { getI18n } from '@bagel/kit/i18n/context';

  let { premium = false }: { premium?: boolean } = $props();
  const { t } = getI18n();
</script>

<Tag bare class="bb-tag--beta" logo={premium ? { src: SITE_LOGO.premium, alt: t('billing.premiumOnly') } : undefined}>{t('nav.beta')}</Tag>
