<!-- Copyright (c) 2026 Adam Ousmer. All rights reserved. Proprietary. No license granted. See LICENSE.md. -->
<script lang="ts">
	// Copyright (c) 2026 Adam Ousmer. All rights reserved.
	// Proprietary. No license granted. See LICENSE.md.
  import '@bagel/kit/styles/ui-console.css';
  import { goto } from '$app/navigation';
  import { page } from '$app/state';
  import { ErrorView } from '@bagel/kit';
  import { errorTarget } from '#lib/error-routes';

  $effect(() => {
    const target = errorTarget(page.url, page.status);
    if (target) void goto(target, { replaceState: true });
  });
</script>

<ErrorView --error-scene-light="var(--bb-aurora-light)" --error-scene-orbs="none" appName="Dashboard" loginHref="/login" />
