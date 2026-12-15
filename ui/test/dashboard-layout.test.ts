// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { expect, test } from 'bun:test';
import { bothHtml, svelteHtml } from './contract';
import Collapse from '../svelte/Collapse.svelte';
import SetupActions from '../svelte/SetupActions.svelte';
import SetupStep from '../svelte/SetupStep.svelte';
import SectionNav from '../svelte/SectionNav.svelte';
import AstroSectionNav from '../astro/SectionNav.astro';
import SegmentedControl from '../svelte/SegmentedControl.svelte';
import AstroSegmentedControl from '../astro/SegmentedControl.astro';
import VisuallyHidden from '../svelte/VisuallyHidden.svelte';
import AstroVisuallyHidden from '../astro/VisuallyHidden.astro';

const content = { default: '<div>Content</div>' };

test('collapse keeps the original direct child mounted and inert when closed', () => {
  const html = svelteHtml(Collapse, { open: false, class: 'nr-block', id: 'source' }, content);
  expect(html).toContain('class="bb-collapse nr-block"');
  expect(html).toContain('aria-hidden="true" inert');
  expect(html).toContain('id="source"><div>Content</div></div>');
});

test('open panels can remain locked and keep their gap', () => {
  const html = svelteHtml(Collapse, { open: true, inert: true, gap: '8px' }, content);
  expect(html).toContain('class="bb-collapse is-open"');
  expect(html).toContain('aria-hidden="false" inert');
  expect(html).toContain('--bb-collapse-gap: 8px');
});

test('setup steps retain compact and action layout classes', () => {
  const html = svelteHtml(SetupStep, { compact: true, title: 'Setup', kicker: 'Audio' });
  expect(html).toContain('class="bb-setup-step bb-setup-step--compact"');
  expect(svelteHtml(SetupActions, {}, content)).toBe('<div class="bb-setup-actions"><div>Content</div></div>');
});

test('plain tabs preserve the existing combinations of wrapping and equal sizing', async () => {
  const props = { options: ['One', 'Two'], value: 'One', plain: true, even: true, wrap: true };
  const tabs = await bothHtml(SegmentedControl, AstroSegmentedControl, props);
  expect(tabs).toContain('class="bb-tabs bb-tabs--wrap bb-tabs--even bb-tabs--plain"');
  const nav = await bothHtml(SectionNav, AstroSectionNav, { plain: true, orientation: 'vertical', label: 'Links', items: [] });
  expect(nav).toContain('class="bb-tabs bb-tabs--vertical bb-tabs--plain"');
});

test('visually hidden table captions and headings keep their semantic elements', async () => {
  for (const as of ['caption', 'h2']) {
    const html = await bothHtml(VisuallyHidden, AstroVisuallyHidden, { as }, { default: 'Title' });
    expect(html).toBe(`<${as} class="bb-sr-only">Title</${as}>`);
  }
});
