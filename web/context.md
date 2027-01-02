# Web workspace context

`web/` contains two Go consoles and a Bun workspace for Kit, Marketing, Docs, AI and Pets. The reusable `@bagel/ui` design system lives outside this workspace at `ui/` and is linked by the workspace install script.

Start with the affected app below. Look up unfamiliar terms in the [glossary](../CONTEXT.md) and service owners in the [context map](../CONTEXT-MAP.md).

| Area | Responsibility | Guide |
| --- | --- | --- |
| Dashboard | Broadcaster-facing account onboarding, configuration, and public channel command pages. | [context](dashboard/AGENTS.md) |
| Admin | Staff-only fleet, account, operations, and promotion management. | [context](admin/AGENTS.md) |
| Marketing | Public product/marketing site. | [context](marketing/context.md) |
| Docs | Public guides, reference material, and architecture decisions. | [context](docs/context.md) |
| Kit | Product contracts, catalogs, validation, Inertia integration, and console composition. | [context](kit/context.md) |
| Pets | The animals of the stream pet overlay: shapes, movement and acts. | [context](pets/context.md) |
| UI | Shared visual components, styles, tokens, and interaction primitives. | [context](../ui/context.md) |

## Shared conventions

- Dashboard and Admin serve Inertia pages written in Svelte from Go. Marketing and Docs use Astro. Read each app's scripts instead of assuming all apps build or test the same way.
- Product vocabulary is shared across UI copy, validation, Go contracts, and bot behavior. Premium access, Tebex subscriptions, account VIP, Twitch VIP, and trial channels are different concepts.
- Kit carries ItsBagelBot-specific semantics; UI carries reusable presentation and interaction. Decide ownership before adding a component or catalog entry.
- [console/](console/) holds the Go server code both consoles share: sessions, RPC, forms, OAuth and caching. Code used by one console stays in that app.
- Web server handlers reach domain services through the established server/RPC helpers. Trace DTO changes to the Go owner rather than introducing another service's direct database reads.
- `package.json` is the command authority. The workspace `test` script runs isolated Bun suites, excludes browser specs and checks bundle and motion budgets. Each console has its own npm lockfile.
- Avoid exploring `node_modules`, `.astro`, `build`, or `dist` to learn source behavior. Generated catalogs have source generators documented in the package guides.

## Workspace commands

Run these from `web/`:

```sh
bun install --frozen-lockfile
bun run check
bun run test
```

The workspace postinstall links UI and installs its runtime dependencies. In each console directory, run `npm ci`, `npm run check` and `npm run build`. Admin also has `npm test`. Each console has a separate Go module.
