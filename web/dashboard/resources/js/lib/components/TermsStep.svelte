<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import type { ComponentProps } from 'svelte';
  import { translate } from '@bagel/kit/i18n';
  import SetupStep from '@bagel/ui/svelte/SetupStep.svelte';
  import ConsentForm from './ConsentForm.svelte';

  type Props = ComponentProps<typeof ConsentForm> & {
    kicker: string;
    dir?: number;
    instant?: boolean;
    heading?: HTMLHeadingElement | null;
  };

  let { kicker, dir = 1, instant = false, heading = $bindable(null), ...form }: Props = $props();
  const t = (key: string) => translate(form.locale, key);
</script>

<SetupStep {kicker} title={t('onboarding.consentTitle')} body={t('onboarding.consentBody')} {dir} {instant} bind:heading>
  <ConsentForm {...form} />
</SetupStep>
