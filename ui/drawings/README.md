<!-- Copyright (c) 2026 Adam Ousmer. All rights reserved.
     Proprietary. No license granted. See ../../LICENSE.md. -->
# Bagel drawings

Keep the artwork in this directory. Import the drawing you need from the private
`@bagel/ui` package. The page owns the layout, copy, navigation and interaction.
Bolota owns the shape, expressions, shading and animation of each mascot.

## Use an existing drawing

For a landscape without mascots, use `<Panorama scene="valley" />`, `alpine` or `coast` in a positioned, isolated header inside an inline-size container. The artwork scales around a focal point at 77% of the canvas. Keep the heading on the left.

For the dashboard panorama, place `<DashboardSunset />` inside a positioned, isolated header. Its width follows the nearest inline-size container. It shares the hills asset with onboarding and overlays and uses the original StudioScene cast.

```svelte
<script lang="ts">
  import StreamScene from '@bagel/ui/drawings/StreamScene.svelte';
  import { stream } from '@bagel/ui/drawings/stream.ts';
</script>

<StreamScene art={stream.gift} />
```

Give the scene a square space. The homepage uses the same scene data with
`StreamObject.astro` to attach its live expressions. The Svelte scene is static.

| File | Available artwork |
| --- | --- |
| stream.ts | lamp, keys, queue, gift |
| plans.ts | free, premium |
| PlanArt.svelte | free, premium, feature, vip, gift |
| CategoryArt.svelte | Moderation, Chat, Channel, Points, Play, Gear, Email, Stats |
| WidgetArt.svelte | music, ranked Chalice Bolota, stream pet, or flag with an optional logo URL |
| RecordArt.svelte and LightArt.svelte | record player and light strip, each 184 × 156 |

Wrap the record player or lights in `SetupIllustration.svelte` for responsive sizing and optional hover motion.

## Add independent artwork

Save a module next to the others. Any SVG view box works. A drawing can contain
just a shape, with no dependency on Bolota or an application. No central list
or component switch needs editing.

```ts
import type { Drawing } from './drawing';

export const spark = {
    viewBox: '0 0 32 24',
    inner: '<path fill="currentColor" d="M16 0Q17 11 28 12Q17 13 16 24Q15 13 4 12Q15 11 16 0Z"/>',
} satisfies Drawing;
```

Pass it to `<Drawing art={spark} />` using `@bagel/ui/drawings/Drawing.astro` or
`@bagel/ui/drawings/Drawing.svelte`. Both render decorative SVGs. Put accessible
text in the surrounding UI. Use only trusted, source-controlled SVG markup.
The renderers insert it directly. Use double-quoted IDs and `url(#name)` for
local paint references so each copy gets independent gradients.

For a layered square scene, supply a background drawing, a cast array and an
optional foreground. Actor x, y and size are percentages. For example,
`{ ...stream.gift, cast: stream.queue.cast }` places the queue characters
behind the gift box. Keep page-specific behavior outside the drawing.

Run `bun test test/drawings.test.ts` from `ui` to check both renderers.

## Art direction and review

Start with a clear silhouette. Use broad curves, rounded corners, one focal
point and a quiet outline. Keep the darkest shade under the subject, lift the
lit edge with a lighter tone, and leave some empty space around faces. Use
small glints sparingly. Check the drawing at the size where people will see it.

- Pick colors from `style.ts` or the brand tokens. Use pine and jade for foliage,
  sand and linen for warm light, and slate and silver for metal. Use opacity
  for depth before adding another shade.
- Start with `pen.fine` for details, `pen.outline` for contours and `pen.accent`
  for emphasis. Treat thick bands as solid forms. Scale the whole prop when
  moving between coordinate systems. Keep line ends and joins round.
- Keep decorative elements behind the main subject. Use foreground shapes
  to ground it without hiding the eyes. Avoid gradients on small details.
- Run `bun run check` in `ui`. The drawing style test scans new files automatically
  for literal colors, unsupported SVG paints, line weights and cap or join
  overrides. Template expressions still need visual review.
- Run `bun run drawings` and open `.fixtures/drawings.html`. Compare the new
  piece with its neighbors on dark and light surfaces and at half size.
  Check for muddy contrast, clipping, awkward overlaps and a clear silhouette.
  Add examples to the groups in `scripts/drawings.mjs` when introducing a new
  family. The gallery is local and never needs a server.

## Compose a landscape

Render `lakeside` or `hideaway` from `@bagel/ui/drawings/scenes.ts` as ordinary
drawings. Build a variation from the same pieces or supply your own.

```ts
import { cabin, fir, lake, reeds, sky } from '@bagel/ui/drawings/landscape.ts';
import { scenery } from '@bagel/ui/drawings/scenery.ts';

const hillside = scenery({
    width: 320, height: 180,
    background: [
        { art: sky('dawn'), x: 0, y: 0, width: 320 },
        { art: lake, x: 0, y: 0, width: 320 },
        { art: fir, x: 16, y: 51, width: 44 },
    ],
    subjects: [{ art: cabin, x: 52, y: 70, width: 84 }],
    foreground: [{ art: reeds, x: 16, y: 133, width: 44 }],
});
```

Positions use the scene's own units from the top left. Width determines height
from the source view box. An explicit height fits the art inside that box.
Rotation is in degrees about the center. Opacity ranges from zero to one.
Layers paint in array order, from background through subjects to foreground.
A scene is itself a drawing, so you can place it inside another scene and
reuse gradients safely. For live mascot behavior keep actors in the framework
adapter between composed scenery layers, as in `StreamScene.svelte`.
