// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { Vector3 } from 'three';

function captions({ bubble, things }) {
  const tags = things.filter(({ by }) => by).map((snack) => ({
    key: snack,
    kind: 'tag',
    text: snack.by,
    gone: snack.taken,
    at: [snack.x, snack.y + 0.55, snack.z]
  }));
  if (!bubble) return tags;
  const { x, y, z } = bubble.pet.top();
  return [...tags, { key: bubble, kind: 'bubble', text: bubble.text, gone: bubble.leaving, at: [x, y + 0.26, z] }];
}

export class Words {
  constructor(frame, camera) {
    this.frame = frame;
    this.camera = camera;
    this.shown = new Map();
    this.spot = new Vector3();
  }

  sync(world, pet, name) {
    const list = captions(world);
    if (pet) list.push({ key: 'name', kind: 'name', text: name, gone: !name, at: [pet.x, 0, pet.z + 1.05] });
    this.tidy(list);
    for (const caption of list) this.pin(caption);
  }

  tidy(list) {
    for (const [key, element] of this.shown) {
      if (list.some((caption) => caption.key === key)) continue;
      element.remove();
      this.shown.delete(key);
    }
  }

  element({ key, kind }) {
    if (!this.shown.has(key)) {
      const box = document.createElement('div');
      box.className = `pet-${kind}`;
      box.append(document.createElement('span'));
      this.shown.set(key, this.frame.appendChild(box));
    }
    return this.shown.get(key);
  }

  pin(caption) {
    const box = this.element(caption);
    const { clientWidth, clientHeight } = this.frame;
    const { x, y } = this.spot.set(...caption.at).project(this.camera);
    const left = ((x + 1) / 2) * clientWidth;
    const top = ((1 - y) / 2) * clientHeight;
    if (box.firstChild.textContent !== caption.text) box.firstChild.textContent = caption.text;
    box.classList.toggle('gone', caption.gone);
    box.style.setProperty('--x', `${left.toFixed(1)}px`);
    box.style.setProperty('--y', `${top.toFixed(1)}px`);
  }
}
