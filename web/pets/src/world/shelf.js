// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { Mesh } from 'three';
import { applyPaint, outline, skin } from '../skin/skin.js';
import { PROPS } from './props.js';

export class Shelf {
  constructor(shapes) {
    this.shapes = shapes;
    this.made = new Map();
  }

  make(name) {
    const geometry = this.shapes.get(name);
    const material = skin();
    applyPaint(material, PROPS[name].sculpt(), geometry.userData.layers);
    return new Mesh(geometry, material).add(new Mesh(geometry, outline(material)));
  }

  take(name) {
    if (!this.made.has(name)) this.made.set(name, this.make(name));
    return this.made.get(name).clone();
  }
}
