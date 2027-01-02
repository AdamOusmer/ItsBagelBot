// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { PerspectiveCamera, WebGLRenderer } from 'three';
import { PI, clamp, min } from '../math.js';
import { Shade } from './shade.js';
import { Words } from './words.js';

const FOV = 18;
const EYE = [0, 3.9, 18.4];
const LOOK = [0, 2.5, 0];
const FAR = 18.8;
const MARGIN = 1.15;
const WIDEST = 2560;
const LONGEST_FRAME = 0.05;
const SHORTEST_FRAME_MS = 14;

export class Stage {
  constructor(frame, world) {
    this.frame = frame;
    this.world = world;
    this.pet = null;
    this.name = '';
    this.request = 0;
    this.last = 0;
    this.renderer = new WebGLRenderer({ alpha: true, antialias: true, powerPreference: 'low-power' });
    this.camera = new PerspectiveCamera(FOV, 16 / 9, 1, 60);
    this.camera.position.set(...EYE);
    this.camera.lookAt(...LOOK);
    this.shade = new Shade();
    this.world.scene.add(this.shade);
    this.words = new Words(frame, this.camera);
    frame.append(this.renderer.domElement);
    new ResizeObserver(() => this.fit()).observe(frame);
    this.fit();
  }

  fit() {
    const { clientWidth, clientHeight } = this.frame;
    if (!clientWidth || !clientHeight) return;
    this.renderer.setPixelRatio(min(devicePixelRatio, WIDEST / clientWidth));
    this.renderer.setSize(clientWidth, clientHeight, false);
    this.camera.aspect = clientWidth / clientHeight;
    this.camera.updateProjectionMatrix();
    this.world.reach = FAR * Math.tan((FOV * PI) / 360) * this.camera.aspect - MARGIN;
  }

  play() {
    if (this.request) return;
    this.last = performance.now();
    this.request = requestAnimationFrame(this.frameAt);
  }

  pause() {
    cancelAnimationFrame(this.request);
    this.request = 0;
  }

  frameAt = (now) => {
    this.request = requestAnimationFrame(this.frameAt);
    if (now - this.last < SHORTEST_FRAME_MS) return;
    this.world.tick(clamp((now - this.last) / 1000, 0, LONGEST_FRAME));
    this.last = now;
    this.draw();
  };

  draw() {
    this.shade.cast(this.world);
    this.words.sync(this.world, this.pet, this.name);
    this.renderer.render(this.world.scene, this.camera);
  }
}
