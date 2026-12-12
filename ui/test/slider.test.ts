// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { expect, test } from 'bun:test';
import { keyValue, mountSlider, pointerValue, snapValue } from '../lib/slider';

const RANGE = { min: 1, max: 60, step: 1 };
const TENTHS = { min: 0, max: 1, step: 0.1 };
const RAIL = { left: 100, width: 200 };

test.each([
  ['snaps to the nearest step', snapValue(7.6, RANGE), 8],
  ['clamps below min', snapValue(-4, RANGE), 1],
  ['clamps above max', snapValue(99, RANGE), 60],
  ['keeps decimal steps exact', snapValue(0.30000000000000004, TENTHS), 0.3],
  ['pointer at the left edge is min', pointerValue(100, RAIL, RANGE), 1],
  ['pointer past the right edge is max', pointerValue(400, RAIL, RANGE), 60],
  ['pointer in the middle lands on a step', pointerValue(200, RAIL, RANGE), 31],
  ['arrow right adds one step', keyValue('ArrowRight', 5, RANGE), 6],
  ['arrow down removes one step', keyValue('ArrowDown', 5, RANGE), 4],
  ['page up adds ten steps', keyValue('PageUp', 5, RANGE), 15],
  ['page down stops at min', keyValue('PageDown', 5, RANGE), 1],
  ['home jumps to min', keyValue('Home', 30, RANGE), 1],
  ['end jumps to max', keyValue('End', 30, RANGE), 60],
  ['other keys are ignored', keyValue('a', 30, RANGE), null],
])('%s', (_name, actual, expected) => {
  expect(actual).toBe(expected);
});

const PRESS = { type: 'pointerdown', clientX: 134 };
const DRAG = { type: 'pointermove', clientX: 200 };

test.each([
  { title: 'retry after a rollback', events: ['ArrowRight', 'keyup', 10, 'ArrowRight', 'keyup'], changes: [11, 11] },
  { title: 'blur after a server refresh', events: [14, 'blur'], changes: [] },
  { title: 'a held key then blur and release', events: ['ArrowRight', 'ArrowRight', 'blur', 'keyup'], changes: [12] },
  { title: 'returning to the starting value', events: ['ArrowRight', 'ArrowLeft', 'keyup'], changes: [] },
  { title: 'blur during a drag', events: [PRESS, 'blur', DRAG, 'lostpointercapture'], changes: [31] },
  { title: 'press at the same value as a held key', events: ['ArrowRight', PRESS, 'keyup', 'lostpointercapture'], changes: [11] },
  { title: 'press past a held key', events: ['ArrowRight', { ...PRESS, clientX: 150 }, 'keyup', 'lostpointercapture'], changes: [16] },
  { title: 'drag while holding a key', events: ['ArrowRight', PRESS, 'keyup', DRAG, 'lostpointercapture'], changes: [31] },
])('slider commits only user changes on $title', ({ events, changes }) => {
  const thumb = Object.assign(new EventTarget(), {
    setPointerCapture() {}, hasPointerCapture: () => true, focus() {},
  });
  const classes = new Set<string>();
  const rail = Object.assign(new EventTarget(), {
    querySelector: () => thumb,
    getBoundingClientRect: () => RAIL,
    classList: {
      add: (name: string) => classes.add(name),
      remove: (name: string) => classes.delete(name),
      contains: (name: string) => classes.has(name),
    },
  });
  let value = 10;
  const saved: number[] = [];
  const unmount = mountSlider(rail as unknown as HTMLElement, {
    range: () => RANGE,
    value: () => value,
    input: (next) => { value = next; },
    change: (next) => saved.push(next),
  });

  for (const action of events) {
    if (typeof action === 'number') value = action;
    else if (typeof action === 'object') {
      rail.dispatchEvent(Object.assign(new Event(action.type), { pointerId: 1, button: 0, clientX: action.clientX }));
    } else if (action.startsWith('Arrow')) thumb.dispatchEvent(Object.assign(new Event('keydown'), { key: action }));
    else thumb.dispatchEvent(new Event(action));
  }
  unmount();
  expect(saved).toEqual([...changes]);
});
