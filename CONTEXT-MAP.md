# ItsBagelBot context map

Search the tables by feature, service or path. Each row links to the owning guide. Use the [product glossary](CONTEXT.md) for unfamiliar domain terms.

Verify entry points in the current source. A placeholder has no runtime. Update a guide when ownership, vocabulary, entry points or checks change.

## Apps and owners

### Twitch processing

| App | Owns / answers | Context |
| --- | --- | --- |
| Ingress (Elixir/OTP) | Twitch EventSub connection/conduit management, admission, normalization, duplicate squashing, bus publication. | [app/twitch/ingress](app/twitch/ingress/context.md) |
| Sesame (Go) | Chat/module/command processing, variable resolution, reply generation, outgoing reply and speech checks, timers and activity reporting. | [app/twitch/sesame](app/twitch/sesame/context.md) |
| AutoMod | Documentation placeholder with no implementation on main. Ingress can hand admitted trial chat to external moderation. | [app/twitch/automod](app/twitch/automod/context.md) |
| Outgress (Go) | Twitch API effects, chat sends, token lifecycle, authorization, and rate-limited action execution. | [app/twitch/outgress](app/twitch/outgress/context.md) |

### Persistent data services (Go + Ent/MySQL)

Each service owns its schema. Its repository, RPC handlers, and `ent/schema` are the places to start; most other `ent` files are generated.

| App | Owns / answers | Context |
| --- | --- | --- |
| Users | Registered accounts, preferences, Twitch credentials, status/access, delegations, and giveaway eligibility inputs. | [app/db/users](app/db/users/context.md) |
| Admin | Staff membership and permissions, audit history, aggregate analytics rollups, and annual snapshots. | [app/db/admin](app/db/admin/context.md) |
| Commands | Custom commands/aliases, command-use totals, and custom-fetch definitions/keys. | [app/db/commands](app/db/commands/context.md) |
| Modules | Per-channel module configuration, feature integrations/credentials, quotes, and personality/feed state. | [app/db/modules](app/db/modules/context.md) |
| Loyalty | Viewer loyalty balances, watchtime, and channel counters/entries. | [app/db/loyalty](app/db/loyalty/context.md) |
| Transactions | Billing/Tebex integration and webhook audits, giveaway orchestration, winners and award delivery. | [app/db/transactions](app/db/transactions/context.md) |
| Notifications | Account-facing notification records and their cleanup. | [app/db/notifications](app/db/notifications/context.md) |
| Overlays | Overlay documents, settings and rotatable links (Powered by Bagel, song queue, Chatbox, stream pet), account TTS settings and viewer blocks, and overlay usage counts. | [app/db/overlays](app/db/overlays/context.md) |

### Shared runtime and scaffolds

| App / directory | Owns / answers | Context |
| --- | --- | --- |
| Gossip (Go) | External API providers, typed replies, HTTP egress, caches, upstream budgets, and just-in-time credential resolution. | [app/gossip](app/gossip/context.md) |
| Projector (Go) | Shared Valkey read models, owner-event folds, hydration, status/live/dashboard reads, live counters and leaderboard seeding. | [app/projector](app/projector/context.md) |
| WARP sidecar image | Vendor client image used by Gossip's untrusted HTTP route; bootstrap lives in the deployment. | [app/warp](app/warp/context.md) |
| Flux | Source and kustomize controllers syncing the `deploy` branch tier by tier. No local guide. | [deploy/flux](deploy/flux) |
| Plain | Unfinished Go scaffold; not a wired chat engine. | [app/plain](app/plain/context.md) |
| YouTube ingress directory | Documentation placeholder with no tracked application implementation. | [app/yt-ingress](app/yt-ingress/context.md) |

### Overlay delivery and desktop controls

| App | Owns / answers | Context |
| --- | --- | --- |
| Controls gateway (Elixir) | OBS browser sources: TTS and visual overlay pages, their event streams, page acknowledgements, clip downloads and live Chatbox delivery, plus the API behind the Twitch extension. Overlays owns link tokens. The desktop WebSocket handler (`/v1/connect`) is in the tree but unmounted; Users owns device grants and signing. | [app/controls/gateway](app/controls/gateway/context.md) |

### Web apps and shared packages

The [web workspace guide](web/context.md) explains app/package boundaries and workspace commands.

| App / package | Owns / answers | Context |
| --- | --- | --- |
| Dashboard (Go, Inertia, Svelte) | Broadcaster onboarding, bot configuration, account management, and public commands pages. | [web/dashboard](web/dashboard/AGENTS.md) |
| Admin (Go, Inertia, Svelte) | Staff operations, fleet/channel views, account management, trials, and promotions. | [web/admin](web/admin/AGENTS.md) |
| Marketing (Astro) | Public product site, localized marketing content, and marketing interactions. | [web/marketing](web/marketing/context.md) |
| Docs (Astro) | Guides, variable references, and architecture decisions. | [web/docs](web/docs/context.md) |
| Kit (`@bagel/kit`) | Shared product catalogs, variable manifests, validation, Inertia integration, and console composition. | [web/kit](web/kit/context.md) |
| UI (`@bagel/ui`) | Shared design tokens, styles, Astro/Svelte components, and interaction primitives; outside the Bun web workspace. | [ui](ui/context.md) |
| Pets (`@bagel/pets`) | The stream pet's animals: shapes, movement, acts, and the bundle and packs the overlay page loads. | [web/pets](web/pets/context.md) |
| Twitch extension | The stream pet's panel, video component and setup page on Twitch: plain HTML, CSS and JavaScript, packed as a zip. | [web/twitch-extension](web/twitch-extension/context.md) |
| Mail templates | Static templates for human email replies. Automated transactional email is in Transactions. | [mail](mail/context.md) |

## Relationships and vocabulary traps

- **Twitch Ingress → Sesame / Projector**: normalized events use the shared lane envelope. Premium/standard are routing tiers; stream lifecycle has additional consumers. See Ingress for current dual-publication. Sesame does not score incoming chat.
- **Twitch Ingress → Controls gateway**: while a Chatbox or stream pet overlay is open, Ingress copies that channel's chat to core `chat.*` subjects. The gateway's `chat.presence.*` lease selects the channels. Chat removal events travel only on this path.
- **Sesame → Twitch Outgress**: the engine generates action messages after its outgoing reply check; Outgress owns platform effects and delivery limits.
- **Controls gateway → Twitch Outgress**: the gateway receives the calls of the Twitch extension; Outgress holds its secret and checks each viewer token and Bits receipt.
- **DB owners → Projector → consumers**: owner events update shared read models, then invalidations evict process caches. A cache miss may fall back to owner RPC; no service should read another owner's MySQL schema directly.
- **Commands / Modules → Gossip**: owners retain definitions and secrets; Gossip resolves them when performing upstream requests. Projected configuration must not expose decrypted credentials.
- **Users ↔ Transactions**: Users owns account eligibility and access state; Transactions owns giveaway draws, winner records, billing, and award orchestration. A promotional Premium award is not a Tebex subscription.
- **Twitch Ingress → external moderation**: an optional handoff copies admitted trial chat to a configured subject. It returns no decision to the bot, and no moderation consumer exists in this repository.
- **Web apps → Kit / UI**: Kit contains product semantics and server helpers; UI contains shared visual and interaction behavior. A variable is the product concept, a token is its literal spelling, a form is its accepted shape, and a chip is only presentation. Timers distinguish cadence, per-tick gates and per-stream stops; use the root glossary.
- **Broadcaster / chatter / bot account**: don't replace stable numeric IDs or logins with mutable display names. Account VIP, channel Twitch VIP, Premium, staff membership, trial channel, and test account are distinct.
- **Outgress** is the repository's established name for outbound action services; use the actual paths/subjects rather than searching for an `egress` app.

## Shared code navigation

| Location | Start here when changing |
| --- | --- |
| [internal/domain/event/lane/lane.go](internal/domain/event/lane/lane.go) | Elixir → Go Twitch wire envelope, sender cohorts, emote spans, trial origin, and event versions. |
| [internal/domain/event/data/](internal/domain/event/data/) | Data-owner change events and activity/loyalty contracts. |
| [internal/domain/rpc/](internal/domain/rpc/) | Cross-service Go request/reply DTOs, refusals, guards, subject conventions. |
| [internal/domain/outgress/](internal/domain/outgress/) | Twitch outbound action and job contracts. |
| [web/console/](web/console/) | Go server code shared by Dashboard and Admin: sessions, RPC, OAuth, forms and caching. |
| [internal/projection/](internal/projection/) | Shared Valkey key layout, revision/incarnation protection, settings views, and client read caches. |
| [internal/domain/modulevars/](internal/domain/modulevars/) and [Kit variable source](web/kit/lib/variables/) | Module-template variable catalog and shared generated representation. |
| [locales/](locales/) / [internal/domain/i18n/](internal/domain/i18n/) | Canonical locale manifest and `<language>/<surface>` catalogs (`chat`, `console`, `website`, `docs`); Go bot formatting/lookup loads the chat surface. |
| [internal/moderation/](internal/moderation/) / [Sesame output](app/twitch/sesame/engine/pipeline_output.go) | Shared banned-word matching/normalization, speech screening rules and the completed outgoing reply floor guard. |
| [internal/watchtime/](internal/watchtime/) / [internal/activity/](internal/activity/) | Viewer watchtime/activity storage and reporting infrastructure. |
| [pkg/bus/streams.go](pkg/bus/streams.go) / [pkg/bus/](pkg/bus/) | JetStream catalog, provisioning, publication, consumption, retry/failback, RPC pools and transport conventions. |
| [pkg/svcboot/](pkg/svcboot/) / [pkg/svcboot/databoot/](pkg/svcboot/databoot/) | Shared Go lifecycle and database-service boot. |
| [pkg/db/](pkg/db/) / [pkg/valkey/](pkg/valkey/) | Infrastructure connectors, pool/health behavior, and primary/replica routing. |
| [pkg/tmpl/](pkg/tmpl/) / [pkg/tzname/](pkg/tzname/) | Template expansion and Local Time place/timezone lookup. |
| [pkg/policy/](pkg/policy/) | Reference ranking and weighted-lane policy packages. |
| [deploy/k8s/](deploy/k8s/) / [deploy/messaging/](deploy/messaging/) | Deployment wiring, service ACLs, subjects, credentials, and NATS topology. |
| [.github/workflows/](.github/workflows/) | Actual CI commands and generation steps. |
| [web/docs/src/content/docs/adr/](web/docs/src/content/docs/adr/) | Recorded architectural decisions; check current code before treating a proposal as implemented. |

## Efficient change workflow

1. If the owner is known, jump directly to the relevant symbol or guide section. For example, use `rg -n '^## ' app/twitch/sesame/context.md` to locate focused checks.
2. Follow a cross-service change through owner → contract → transport/projection → consumer. Keep ownership, authentication, invalidation, and retry behavior intact.
3. Edit handwritten Ent schemas rather than generated clients. If generation is needed, retain both `sql/upsert` and `sql/lock`; the Go CI workflow documents the invocation.
4. Run focused checks in the directory specified by the owner. The dashboard and admin have separate Go modules. For documentation-only edits, check links and rule coverage.
5. Update the relevant context when its facts change. Keep guides selective: no dependency dumps, generated-file inventories, secrets, transient deployment measurements, or duplicated shared glossaries.

Source/runtime build artifacts under `node_modules`, `target`, `_build`, `deps`, `.svelte-kit`, `.astro`, `build`, and `dist` are not app boundaries. `output`, `brag-output`, and `ad_production` contain generated/design/media work rather than production application owners in this map.
