# Stream pet engine

Draws and moves the stream pet (`docs/specs/stream-pet.md`) with three.js. The overlay page in
`overlays/kinds/pet/` loads the finished bundle, in OBS and in the dashboard preview.

| Path | What it is |
| --- | --- |
| `src/show.js` | bundle entry: `openShow({ frame, load, lively, instant })` |
| `src/director.js` | which act comes next: Bits snacks first, then clicks merged per act, then idle life |
| `src/species/` | one file per animal, all extend a plan from `src/body/` |
| `src/body/` | movement, feet, face, eating and the acts every animal knows |
| `src/clay/`, `src/skin/` | shapes that melt together, and the drawn look |
| `src/world/`, `src/stage/` | snacks, ball, hearts and confetti; canvas, camera, shadow and words |
| `bake/` | turns shapes into the packs in `overlays/assets/pets/*.pet` |

`show.min.js`, the packs and the pictures in `overlays/assets/pets/` are committed, so the gateway
and dashboard images need no JavaScript tools. The tests fail when the bundle or a pack is stale.

## Commands

Run from `web/pets`:

```sh
bun run build
bun run bake
bun run bake rex props
bun test
```

Build after every change in `src/`. Bake an animal after a change to its `body(clay)`, bake
`props` after a change in `src/world/props.js` or `snacks.js`, and bake everything after a
change in `src/clay/` or `bake/`.

## Adding an animal

Copy the closest one: `rex` (two feet), `cat` (four feet), `bunny` (hops), `clownfish` (swims),
`octopus` (floats) or `duckling` (bird). List it in `src/species/index.js` and bake it. It also
needs one 320 x 320 picture per color, its name in every locale, and an entry in
`internal/domain/overlays/testdata/widget-settings.json`, the list the overlays service accepts
and the tests here and in the dashboard compare with.

- y is up, the animal faces +z, `+x` is its left (`L`) and feet stand on y = 0. It is 1.5 to
  1.95 tall, about half of that is head, and it is at most 1.2 wide.
- `static bones` needs `hips` and `head`. Feet (`footL`, `footFL`, ...) hang from nothing.
- `static body(clay)` shapes it. Parts of one layer melt together. A new `clay.layer` starts a
  color with a crisp edge. `keep` holds that color when the streamer picks another one. Nothing
  is thinner than a radius of 0.035.
- `clay.swing` makes a rope with its own bones. Names that start with `tail`, `ear`, `fin` or
  `leg` already move the right way.
- `static marks(clay)` paints the skin, at most 26 marks.
- `static face` places eyes, mouth and cheeks by angle from the middle of the head. An animal
  with a beak leaves `mouth` out, hangs its lower half from a bone called `jaw` and gives `beak`.
- `static bow` is how it reaches a snack on the floor, `gait` or `swim` how it travels, `mood`
  how it rests and `tempo` how quick it is.
- `static sit` and `static hi` are how a four-legged animal sits back and where its paw goes when
  it waves. Arms, flippers and fins wave by the channels `hail` (up) and `swish` (side to side).
- Front and hind paws must not melt together in `body(clay)`, or a raised paw pulls the skin of
  the hind one along.
- `beans(clay, FEET, color)` paints the pads under the front paws. Paint them last.
- `nibble` lets an animal pick a snack up and eat it between its front paws. `grip` in
  `src/world/snacks.js` is how far the paws are from the middle of that snack.
- `*trick()` is its one joke, 1.5 to 4 seconds long, and ends with `this.relax()`.

Acts wish for a pose with `set` or `hold` and springs carry the body there. A species adds its
own channel with `static parts` and reads the smooth value from `this.now`. Keep no wish in a
plain field: a cut act resets only the channels.

## Adding an act or a snack

1. Teach it to the engine: an act in `src/director.js` and `src/body/`, a snack in
   `src/world/snacks.js`. Then build, and bake `props` for a new shape.
2. Add it to `overlays/pet-menu.json` in every language, with its picture
   `overlays/assets/pets/act-<id>.webp`.
3. Add its preview button: `petActs` in `web/dashboard/resources/js/lib/routes/overlays/pet.ts`
   and the same names under `acts` in `locales/<language>/console/overlays/pet.json`.
4. A snack for Bits also needs a product with its id as SKU in the Twitch console.

The Twitch extension draws it from the menu, so it needs no new version there.
