// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.
import { afterEach, describe, expect, test } from 'bun:test';
import { mountTopDownMenu } from '../lib/nav-menu';
import { eventTarget, snapshotGlobals } from './dom-fakes';

afterEach(snapshotGlobals(['window', 'document']));

interface Focusable {
  name: string;
  focus: () => void;
}

function openedMenu() {
  const doc = Object.assign(eventTarget(), { hidden: true, activeElement: undefined as unknown });
  const links: Focusable[] = ['first', 'second', 'third'].map((name) => ({
    name,
    ...eventTarget(),
    focus: () => void (doc.activeElement = links.find((link) => link.name === name)),
  }));
  const toggle = {
    ...eventTarget(),
    name: 'toggle',
    classList: { toggle: () => {} },
    setAttribute: () => {},
    focus: () => void (doc.activeElement = toggle),
  };
  const menu = {
    ...eventTarget(),
    style: {},
    classList: { toggle: () => {}, add: () => {}, remove: () => {} },
    setAttribute: () => {},
    toggleAttribute: () => {},
    contains: (node: unknown) => links.includes(node as Focusable),
    querySelector: () => links[0],
    querySelectorAll: (selector: string) => (selector.startsWith('a') ? links : []),
    getBoundingClientRect: () => ({ width: 100, height: 100 }),
  };
  globalThis.document = doc as never;
  globalThis.window = {
    ...eventTarget(),
    innerWidth: 800,
    innerHeight: 600,
    matchMedia: () => ({ ...eventTarget(), matches: true }),
  } as never;
  mountTopDownMenu({ toggle, menu, curvePath: { setAttribute: () => {} } } as never);
  toggle.dispatch('click');
  const press = (key: string, shiftKey = false) => {
    let prevented = false;
    doc.dispatch('keydown', { key, shiftKey, preventDefault: () => (prevented = true) });
    return prevented;
  };
  const named: Record<string, Focusable> = Object.fromEntries([toggle, ...links].map((el) => [el.name, el]));
  return { doc, named, press };
}

describe('top-down menu keyboard', () => {
  test('opening moves focus to the first link', () => {
    const { doc, named } = openedMenu();
    expect(doc.activeElement).toBe(named.first);
  });

  test.each([
    { name: 'Escape inside the menu returns focus to the toggle', from: 'second', want: 'toggle' },
    { name: 'Escape elsewhere leaves focus where it is', from: 'other', want: 'other' },
  ])('$name', ({ from, want }) => {
    const { doc, named, press } = openedMenu();
    named.other = { name: 'other', focus: () => void (doc.activeElement = named.other) };
    named[from].focus();
    press('Escape');
    expect(doc.activeElement).toBe(named[want]);
  });

  test.each([
    { name: 'Tab from the last link wraps to the toggle', from: 'third', shift: false, want: 'toggle', prevented: true },
    { name: 'Shift+Tab from the toggle wraps to the last link', from: 'toggle', shift: true, want: 'third', prevented: true },
    { name: 'Tab between links keeps the browser order', from: 'second', shift: false, want: 'second', prevented: false },
  ])('$name', ({ from, shift, want, prevented }) => {
    const { doc, named, press } = openedMenu();
    named[from].focus();
    expect(press('Tab', shift)).toBe(prevented);
    expect(doc.activeElement).toBe(named[want]);
  });
});
