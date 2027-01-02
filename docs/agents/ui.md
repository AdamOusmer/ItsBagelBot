<!-- Copyright (c) 2026 Adam Ousmer. All rights reserved.
     Proprietary. No license granted. See ../../LICENSE.md. -->
# Interface, copy and localization

- Never rebuild what exists. Find the shared `ui` block, wire it the way the real dashboard does, and add an opt-in prop only when it truly lacks something.
- App stylesheets in `web/*/src` never target `.bb-*` classes or bare elements; `:root` token overrides are allowed. Element looks belong in `ui/styles/elements/*.css`. The library has one style, with no surface scopes.
- A new look for every site changes the token values in `ui/styles/brand.css` and `ui/styles/semantic.css`. Never ship it as a sheet each site has to import: a site that forgets the import keeps the old look and no check fails.
- Radius scale (`--bb-radius-*` in `ui/styles/brand.css`): xs 4, sm 12, md 20, lg 24, pill. Controls use sm, containers md, hero surfaces lg. Nested corners are concentric.
- State colors: free green, paid gold, VIP silver (never purple), banned red, inactive steel blue.
- No emoji, grid or checker patterns, or colored accent borders. Reuse the site background (motes, ring, orbs). Texture belongs on chosen sections only.
- No layout shift. Conditional controls stay in the tree and fade, and a language switch never reloads a stepped flow. Keep no step state in the URL. No magnetic buttons.
- Onboarding and setup stages fit the viewport without scrolling on desktop and phone.
- Frame limiters skip whole refreshes, never a time accumulator. Use native browser cursors on every site.

## Locales and copy

- Every translated key falls back to English; a raw key on screen is a bug. Never split catalogs with hand-kept route tables.
- Layout is identical in every locale. Boxes keep a fixed size and text scales down inside `data-fit` spans (`ui/lib/text-fit.ts`). Never grow a container per language. Check every locale at desktop, tablet and phone sizes before merging.
- Every English change is mirrored in the other locales and passes `web/kit/scripts/check-i18n.mjs`.
- Every added key has a caller in the same change, and a change removes the keys it stops using.
- When data gains a field such as aliases, triggers or limits, rewrite the copy that restates it so the two cannot drift.
- Brand lines such as "Baked late, served fresh." are never rewritten.
- No em dashes anywhere in `web/` or `ui/`. Avoid "no X, no Y, no Z" lists, "Not X. Y." pivots and numeric parallel headlines. Each card carries one concrete fact and stays short.
