# Shared web kit context

For unfamiliar terms see [shared terminology](../../CONTEXT.md). For ownership see the [context map](../../CONTEXT-MAP.md).
`@bagel/kit` is a source-exported Bun workspace package shared by the four front ends.

## Responsibility and boundaries

- Owns bot-aware Svelte shells, catalogs, navigation, localization and validation.
- Owns the [Inertia integration](inertia/) for navigation, forms and page state.
- Owns pure TypeScript mirrors of Go template behavior and shared variable metadata.
- Owns browser import parsing, input validation, caps and source selection.
- [UI](../../ui/context.md) owns domain-independent primitives; dependency direction is kit → ui.
- Static Astro sites use pure engine/variables subpaths without pulling in server dependencies.

## Nomenclature

| Term | Meaning here |
| --- | --- |
| Catalog / ModuleDef | Metadata describing a bot module's fields, command/reply capabilities and UX. |
| Variable manifest | Public shared inventory describing variable identities, aliases, forms and surfaces. |
| Palette | Set of variables permitted by a particular reply field/surface. |
| Rehearsal | Pure template/command preview using sample context; does not execute the live bot. |
| Import adapter | Converts one source bot's exported data into the canonical import model. |
| Wire shape | Service payload format, often snake_case; app-facing views can be camelCase. |

Use root terminology for variable/token/form/surface and all Premium/giveaway concepts.
Catalog metadata, preview samples, and running service behavior are related but not interchangeable.

## Code navigation

- [package.json](package.json): explicit public export map; adding a private file does not publish a subpath.
- [lib/index.ts](lib/index.ts): bot-aware components and shared domain helpers; generic UI stays separate.
- `components/`: RootShell, ConsoleShell, OperatorMenu, notification/permission wrappers and toggles.
  Web code imports generic UI components directly, not through UI or kit barrels.
- [lib/catalog/index.ts](lib/catalog/index.ts) and [module-def.ts](lib/catalog/module-def.ts): module registry/types;
  individual files describe time, alerts, games, moderation, queues, integrations and other modules.
- [lib/module-index.ts](lib/module-index.ts): filter/query/category grouping and route selection for modules.
- [lib/module-copy.ts](lib/module-copy.ts): catalog localization keys and display helpers.
- `lib/nav-core.ts`, `lib/nav-dashboard.ts`, `lib/nav-admin.ts`, `lib/nav.ts`: section registries,
  role-aware navigation and delegate path checks; do not hand-maintain a second route-permission list.
- [lib/variables/index.ts](lib/variables/index.ts): `variableById` and alias-aware `variableByHead` lookups.
- `lib/variables/variables.ts`, `surfaces.ts`, `module-variables.ts`: variable inventory/surface palettes.
- `lib/engine/tmpl.ts`, `pure.ts`, `rehearsal.ts`: token grammar, pure evaluation and preview.
- `lib/engine/commands-validate.ts`, `fetch-validate.ts`, `fetch-tokens.ts`: command/data-source validation.
- `lib/importer/`: browser parser, caps, strategies and canonical import types.
- `chatbox/` builds the chat renderer and shared background paint with `bun run overlays:build`.
- `lib/i18n/`: runtime/context, tree/flat catalog readers and generated keys. Catalog data lives in
  root `locales/<lang>/{chat,console,website,docs}/`. The console Vite configs use
  [i18n-catalogs.ts](scripts/i18n-catalogs.ts) for English fallback and
  [locale-chunks.mjs](scripts/locale-chunks.mjs) to group console messages by locale.
- Static sites use `i18n/flat` or `i18n/fs`; keep server filesystem readers out of browser bundles.
- `styles/`: console-specific theme glue; shared element contracts live in ui.

## Console data flow

- The Go handlers in [Dashboard](../dashboard/handlers/) and [Admin](../admin/handlers/) load page props through each app's services.
- [Console packages](../console/) provide shared RPC, cache, session and OAuth infrastructure; [Dashboard platform](../dashboard/platform/) keeps the dashboard-only pieces.
- Every page of both consoles sends the signed-in user id as `accountId`, empty when signed out; the [Inertia shim](inertia/index.ts) starts a new page history when it changes.
- [Import flow](../dashboard/handlers/settings/importflow/) selects the [Go adapters](../../pkg/importer/) and coordinates persistence.

## Invariants and generation

- Keep generic components/framework-free browser engines in ui; `verify:ui-only` enforces the boundary.
- Mirror engine grammar and palette availability faithfully; parity tests cross-check Go/shared contracts.
- Do not advertise a variable globally because one surface supports it; surfaces have distinct semantics.
- `catalog/template-namespaces.ts` canonicalizes module reply fields/defaults and samples;
  use its lexer-based migration helpers rather than blindly prefixing every brace token.
- Keep catalog/module localization and generated contracts in step when adding capabilities.
- `variables:generate` writes `internal/domain/modulevars/catalog.json` from module variable specs.
- `lib/timers.ts` supplies shared timer defaults/conditions; preserve recent-chat window and per-stream
  semantics instead of treating timers as unconditional fixed-period messages.
- `i18n:keys` regenerates localization key types; inspect outputs rather than hand-editing them.
- Keep shared element CSS in UI. The console stylesheets live in [styles](styles/).

## Focused commands

From `web/kit`: `bun run variables:generate`, `bun run i18n:keys`, `bun run verify:ui-only`.
From `web`: `bun test kit/lib/variables` or `bun test kit/lib/catalog` for those contracts.
`bun run test` runs UI ownership checks, isolated Bun tests for Kit, Marketing, Docs and AI,
bundle budgets and compositor-motion checks. It excludes Playwright `.spec.js`.
From `web/kit`: `bun run check` verifies generated English console key types are current.
From `web`: `bun run check` runs workspace package check scripts.
