// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.
import { afterEach, beforeEach, describe, expect, test } from 'bun:test';
import { enhanceModal } from '../lib/enhance/modal';
import { hasOpenOverlay, pushOverlay, removeOverlay } from '../lib/overlay-stack';
import { eventTarget, snapshotGlobals } from './dom-fakes';

const restoreGlobals = snapshotGlobals(['document', 'window', 'MutationObserver', 'requestAnimationFrame', 'cancelAnimationFrame']);

let observers: Array<() => void> = [];
let doc: ReturnType<typeof fakeDocument>;
let root: ReturnType<typeof fakeRoot>;
let opener: ReturnType<typeof fakeOpener>;

function fakeOpener() {
  return {
    focused: false,
    focus() {
      this.focused = true;
    },
  };
}

function fakeRoot() {
  const target = eventTarget();
  const card = { ...eventTarget(), querySelectorAll: () => [], focus() {} };
  const attrs = new Map<string, string>();
  return {
    ...target,
    card,
    hidden: true,
    parentElement: null as unknown,
    style: { zIndex: '' },
    getAttribute: (name: string) => attrs.get(name) ?? null,
    setAttribute: (name: string, value: string) => attrs.set(name, value),
    querySelector: () => card,
    dispatchEvent(event: Event) {
      target.dispatch(event.type, event);
    },
  };
}

function fakeDocument() {
  const target = eventTarget();
  return {
    ...target,
    activeElement: null as unknown,
    body: { style: { overflow: '' }, children: [] as unknown[], appendChild: () => {} },
    contains: () => true,
    querySelectorAll: () => [root],
  };
}

function reveal() {
  root.hidden = false;
  for (const notify of observers) notify();
}

function backdropClick() {
  root.dispatch('click', { target: { closest: (selector: string) => (selector === '.bb-modal__backdrop' ? {} : null) } });
}

function escape() {
  const event = { key: 'Escape', preventDefault() {} };
  doc.dispatch('keydown', event);
}

function hide() {
  for (const notify of observers) notify();
}

beforeEach(() => {
  observers = [];
  root = fakeRoot();
  doc = fakeDocument();
  opener = fakeOpener();
  doc.activeElement = opener;
  root.parentElement = doc.body;
  globalThis.document = doc as unknown as Document;
  globalThis.window = {} as unknown as Window & typeof globalThis;
  globalThis.requestAnimationFrame = (() => 0) as never;
  globalThis.cancelAnimationFrame = (() => {}) as never;
  globalThis.MutationObserver = class {
    constructor(private readonly callback: () => void) {
      observers.push(callback);
    }
    observe() {}
  } as never;
  enhanceModal();
});

afterEach(() => {
  restoreGlobals();
});

describe('Astro modal enhancer', () => {
  test('revealing a hidden modal takes an overlay slot and stacks it', () => {
    reveal();
    expect(hasOpenOverlay()).toBe(true);
    expect(root.style.zIndex).toBe('200');
    root.hidden = true;
    hide();
    expect(hasOpenOverlay()).toBe(false);
  });

  test.each([
    ['Escape', escape],
    ['a backdrop click', backdropClick],
  ])('%s closes the modal, fires close and returns focus to the opener', (_name, trigger) => {
    let closed = 0;
    root.addEventListener('close', () => closed++);
    reveal();
    trigger();
    expect(root.hidden).toBe(true);
    hide();
    expect([hasOpenOverlay(), closed, opener.focused]).toEqual([false, 1, true]);
  });

  test.each([
    ['Escape', escape],
    ['a backdrop click', backdropClick],
  ])('a busy modal ignores %s', (_name, trigger) => {
    root.setAttribute('aria-busy', 'true');
    reveal();
    trigger();
    expect(root.hidden).toBe(false);
    expect(hasOpenOverlay()).toBe(true);
    root.setAttribute('aria-busy', 'false');
    trigger();
    expect(root.hidden).toBe(true);
    hide();
  });

  test('Escape leaves the modal open while another overlay is on top', () => {
    reveal();
    const above = pushOverlay();
    escape();
    expect(root.hidden).toBe(false);
    removeOverlay(above);
    escape();
    expect(root.hidden).toBe(true);
    hide();
  });

  test('leaving the page closes an open modal', () => {
    reveal();
    doc.dispatch('astro:before-swap');
    expect([root.hidden, hasOpenOverlay()]).toEqual([true, false]);
  });
});
