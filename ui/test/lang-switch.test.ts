// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.
import { afterEach, describe, expect, test } from 'bun:test';
import { mountLangSwitch } from '../lib/lang-switch';
import { eventTarget, snapshotGlobals } from './dom-fakes';

afterEach(snapshotGlobals(['window', 'document']));

interface Box {
  width: number;
  height: number;
}

interface Scene {
  field: boolean;
  trigger: { top: number; left: number } & Box;
  menu: Box;
  viewport?: Box;
}

const roomy = { field: false, trigger: { top: 20, left: 1000, width: 60, height: 32 }, menu: { width: 208, height: 240 } };

const languages = ['English', 'Deutsch', 'Dansk', 'Espanol'];

function mountedSwitch({ field, trigger, menu, viewport = { width: 1280, height: 800 } }: Scene) {
  let open = false;
  const attributes: Record<string, string> = {};
  const fake = { activeElement: undefined as unknown };
  const options = languages.map((name) => ({
    textContent: name,
    getAttribute: () => null,
    focus: () => void (fake.activeElement = options.find((option) => option.textContent === name)),
  }));
  const triggerEl = {
    ...eventTarget(),
    setAttribute: (name: string, value: string) => void (attributes[name] = value),
    getBoundingClientRect: () => ({ ...trigger, bottom: trigger.top + trigger.height, right: trigger.left + trigger.width }),
  };
  const classes = new Set<string>();
  const menuEl = {
    ...eventTarget(),
    style: {} as Record<string, string>,
    classList: {
      add: (name: string) => classes.add(name),
      toggle: (name: string, on: boolean) => (on ? classes.add(name) : classes.delete(name)),
    },
    showPopover: () => {
      open = true;
    },
    matches: () => open,
    querySelectorAll: () => options,
    getBoundingClientRect: () => menu,
  };
  const root = {
    ...eventTarget(),
    classList: { contains: (name: string) => field && name === 'bb-lang-switch--field' },
    querySelector: (selector: string) => (selector.endsWith('trigger') ? triggerEl : menuEl),
  };
  globalThis.window = { ...eventTarget(), innerHeight: viewport.height } as never;
  globalThis.document = Object.assign(fake, { documentElement: { clientWidth: viewport.width } }) as never;
  mountLangSwitch(root as never);
  return { triggerEl, menuEl, classes, attributes, options, fake };
}

function openedMenu(scene: Scene) {
  const { triggerEl, menuEl, classes } = mountedSwitch(scene);
  triggerEl.dispatch('click', { preventDefault: () => {} });
  return { left: menuEl.style.left, top: menuEl.style.top, maxHeight: menuEl.style.maxHeight, side: classes.has('bb-lang-switch__menu--top') ? 'top' : 'bottom' };
}

describe('language switch menu placement', () => {
  test.each([
    { name: 'opens below, right edges aligned, when there is room', scene: roomy, want: { left: '852px', top: '60px', side: 'bottom', maxHeight: '732px' } },
    { name: 'field trigger aligns left edges', scene: { ...roomy, field: true, trigger: { top: 20, left: 100, width: 220, height: 40 } }, want: { left: '100px' } },
    { name: 'flips above a trigger near the bottom of the viewport', scene: { ...roomy, field: true, trigger: { top: 700, left: 100, width: 60, height: 32 } }, want: { side: 'top', top: `${700 - 8 - 240}px` } },
    { name: 'stays below when neither side fits and below has more room, capped to it', scene: { ...roomy, field: true, trigger: { top: 60, left: 100, width: 60, height: 32 }, menu: { width: 208, height: 900 } }, want: { side: 'bottom', maxHeight: `${800 - 92 - 16}px` } },
    { name: 'clamps inside the left viewport edge', scene: { ...roomy, trigger: { top: 20, left: 10, width: 60, height: 32 } }, want: { left: '8px' } },
    { name: 'clamps inside the right viewport edge', scene: { ...roomy, field: true, trigger: { top: 20, left: 1250, width: 60, height: 32 } }, want: { left: `${1280 - 8 - 208}px` } },
  ])('$name', ({ scene, want }) => {
    expect(openedMenu(scene)).toMatchObject(want);
  });
});

describe('language switch keyboard', () => {
  function press(key: string, focused: number) {
    const m = mountedSwitch(roomy);
    m.options[focused].focus();
    let prevented = false;
    m.menuEl.dispatch('keydown', { key, preventDefault: () => (prevented = true) });
    return { ...m, prevented };
  }

  test.each([
    { key: 'D', focused: 0, want: 1 },
    { key: 'd', focused: 1, want: 2 },
    { key: 'e', focused: 1, want: 3 },
    { key: 'End', focused: 0, want: 3 },
    { key: 'ArrowUp', focused: 0, want: 3 },
    { key: 'z', focused: 0, want: 0 },
  ])('$key from option $focused lands on option $want', ({ key, focused, want }) => {
    const result = press(key, focused);
    expect(result.fake.activeElement).toBe(result.options[want]);
  });

  test('a typed letter is consumed only when it matches', () => {
    expect(press('d', 0).prevented).toBe(true);
    expect(press('z', 0).prevented).toBe(false);
  });

  test('the trigger reports its expanded state', () => {
    const m = mountedSwitch(roomy);
    expect(m.attributes['aria-expanded']).toBe('false');
    m.menuEl.dispatch('toggle', { newState: 'open' });
    expect(m.attributes['aria-expanded']).toBe('true');
    m.menuEl.dispatch('toggle', { newState: 'closed' });
    expect(m.attributes['aria-expanded']).toBe('false');
  });
});
