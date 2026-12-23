<script module lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  export type AttentionIssue = {
    id: string;
    text: string;
    cta: string;
    href: string;
    quiet?: boolean;
    reload?: boolean;
  };
</script>

<script lang="ts">
  import type { Snippet } from 'svelte';
  import type { SvelteHTMLElements } from 'svelte/elements';
  import '../styles/elements/attention-list.css';
  import AlertBanner from './AlertBanner.svelte';
  import ButtonLink from './ButtonLink.svelte';
  import Heading from './Heading.svelte';
  import TextLink from './TextLink.svelte';

  type Own = {
    heading: string;
    bare?: boolean;
    issues: readonly AttentionIssue[];
    first?: Snippet;
    class?: string;
  };

  let {
    heading,
    bare = false,
    issues,
    first,
    class: className = '',
    ...rest
  }: Own & Omit<SvelteHTMLElements['section'], keyof Own> = $props();
</script>

{#if first || issues.length}
  <section class={['bb-attention', className]} aria-label={heading} {...rest}>
    {#if !bare}<Heading level={6} as="h2" variant="title">{heading}</Heading>{/if}
    <ul class="bb-attention__list">
      {#if first}<li>{@render first()}</li>{/if}
      {#each issues as issue (issue.id)}
        <li>
          {#if issue.quiet}
            <TextLink href={issue.href} variant="inline">{issue.cta}</TextLink>
          {:else}
            <AlertBanner tone="warning" flush role="note" stack>
              {issue.text}
              {#snippet actions()}
                <ButtonLink href={issue.href} variant="secondary" data-sveltekit-reload={issue.reload ? '' : undefined}>{issue.cta}</ButtonLink>
              {/snippet}
            </AlertBanner>
          {/if}
        </li>
      {/each}
    </ul>
  </section>
{/if}
