// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { Bone, Group, Matrix4, Skeleton, SkinnedMesh, Sphere, Vector3 } from 'three';
import { applyFace, applyPaint, outline, skin } from '../skin/skin.js';

const BOUNDS = new Sphere(new Vector3(0, 1, 0), 4);

function hang(clay, holder, root) {
  const bone = {};
  for (const { name, parent, at } of clay.bones) {
    const own = new Bone();
    const top = name.startsWith('foot') ? holder : root;
    own.name = name;
    own.rest = new Vector3(...at);
    if (parent) own.rest.sub(new Vector3(...clay.at(parent)));
    own.position.copy(own.rest);
    (parent ? bone[parent] : top).add(own);
    bone[name] = own;
  }
  return bone;
}

function dressed(geometry, material, skeleton) {
  const mesh = new SkinnedMesh(geometry, material);
  mesh.frustumCulled = false;
  mesh.boundingSphere = BOUNDS;
  mesh.bind(skeleton, new Matrix4());
  return mesh;
}

export function buildRig({ clay, face, geometry, seats }) {
  const holder = new Group();
  const root = new Group();
  holder.add(root);
  const bone = hang(clay, holder, root);
  holder.updateMatrixWorld(true);
  const skeleton = new Skeleton(clay.bones.map(({ name }) => bone[name]));
  const material = skin();
  applyPaint(material, clay, geometry.userData.layers);
  applyFace(material, face, seats);
  const mesh = dressed(geometry, material, skeleton);
  const line = dressed(geometry, outline(material), skeleton);
  line.renderOrder = 1;
  holder.add(mesh, line);
  return { holder, root, bone, mesh, line };
}
