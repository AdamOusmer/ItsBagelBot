# Stream pet: overlay, viewer clicks and Bits snacks

Date: 2026-12-23
Status: Alpha accounts only (`overlays.Allowed`). For every other channel the library hides the
pet and the extension API answers `no_pet`. Open it to everyone before the extension goes to
Twitch for review: a reviewer's channel has no alpha.

## Goal

A channel picks an animal that lives in an OBS overlay. Viewers play with it from a Twitch
extension or from chat. Bits throw a special snack. Every animal and every color is free,
and no action that only Bits can reach changes what a channel gets.

## Rules

- Decisions live in the gateway. Pages report signals and obey.
- Outgress alone holds the extension's secret and checks what Twitch signed. The gateway is the
  public door: it asks outgress about every token and receipt.
- No new service, table, stream, consumer or NATS identity.
- The extension shows Bits snacks only while its last card says a pet overlay is open, and asks
  for a new card before it opens Twitch's Bits window. A snack can still go unseen: a page that
  stops without a notice counts as open for up to 75 s, and a page can close while the viewer
  confirms.
- Words from viewers never reach the stream through the extension. A name shown on stream
  comes from Twitch, looked up by user id. A line under the Bits snacks tells viewers that their
  Twitch name shows on stream.
- Never write cheering, donation, support, purchase, buy or spend about Bits. Write
  "use Bits".
- The extension draws what the gateway sends and knows no animal, act or snack by name. Twitch
  reviews every new version of its files, so new content belongs in the gateway's answer.

## Settings

System template `pet`, one overlay per channel (`instance` is refused), stored as
`widget {"kind":"pet","settings":{...}}`. Go constant: `overlays.TemplatePet`.

| Key | Type | Values | Default |
| --- | --- | --- | --- |
| `animal` | select | `rex triceratops stegosaurus longneck dragon clownfish shark pufferfish octopus axolotl frog cat corgi bunny capybara redpanda duckling penguin` | `corgi` |
| `color` | select | `own pink mint blue purple` | `own` |
| `name` | text, at most 16 characters | | `Bagel` |
| `clicks` | boolean | viewers play from the extension | `true` |
| `bits` | boolean | Bits throw a snack, from the extension and from a cheer | `true` |
| `chat` | boolean | chat feeds and pets it with words | `true` |

A missing key means its default. Pictures live in `overlays/assets/pets/<animal>-<color>.webp`
(320 x 320, transparent) and are the only copy: the dashboard and the extension both load them
from the gateway.

## Acts

`overlays/pet-menu.json` lists what viewers can do, with every name and line in each language.
The gateway compiles it in and owns the waits and the prices. The picture of an entry is
`overlays/assets/pets/act-<id>.webp`.

| Id | Act | Source | Wait per viewer |
| --- | --- | --- | --- |
| `pat` | `pat` | extension, chat | 2 s |
| `ball` | `ball` | extension | 20 s |
| `trick` | `trick` | extension | 30 s |
| `bagel` | `snack` with `bagel` | extension, chat | 60 s |
| `cookie` 50, `cupcake` 100, `pizza` 300, `feast` 1000 Bits | `snack` with the id | extension product, cheer | none |

A product SKU in the Twitch console is the id of a Bits snack. A cheer throws the richest snack
its amount reaches, and `bagel` below 50.

One act looks like this everywhere:

```json
{"act": "snack", "snack": "cupcake", "by": "Moonbeam", "bits": 100, "count": 1}
```

`snack`, `by` and `bits` are left out when unknown. `count` is left out when it is 1.

## Page

`overlays/kinds/pet/` shows the pet with the engine from `web/pets/`, which needs WebGL. The
page plays Bits snacks one after the other and before anything else. Clicks of one act that
wait add up to a single act. With reduced motion the pet stands still between acts.

The dashboard preview is the same page with `?preview=pet&settings=<json>`. It listens to its
own dashboard and to nothing else:

| Message | Effect |
| --- | --- |
| `{"type":"pet-config","settings":{...}}` | wears these settings |
| `{"type":"pet-act","act":{...}}` | plays this act at once, in place of the one that runs |

## Extension API

Served by the controls gateway at `https://overlay.itsbagelbot.com/pet`. Every call carries
`Authorization: Bearer <token>` with the token from `Twitch.ext.onAuthorized`. A `POST` sends
JSON and says so with `Content-Type: application/json`.

| Call | Answer |
| --- | --- |
| `GET /pet?language=de` | `200` and the card |
| `POST /pet/act` `{"act":"<id from the card>"}` | `204`, or `429 {"wait":12}` in seconds |
| `POST /pet/bits` `{"receipt":"<transactionReceipt>"}` | `204`, also for a receipt already used |
| `OPTIONS` on each | `204` with the CORS headers |

The card holds the pet and everything viewers can do with it, in the language asked for or in
English. Only the fixed lines around it, such as "Tap Toast to say hi.", come with the extension:

```json
{
  "name": "Toast", "awake": true, "clicks": true, "bits": true,
  "picture": "/powered/assets/pets/corgi-own.webp?v=1a2b3c",
  "touch": {"id": "pat", "wait": 2, "effect": "hearts", "line": "Toast liked that.", "picture": "..."},
  "acts": [
    {"id": "ball", "wait": 20, "effect": "drop", "label": "Ball", "line": "Toast is running after the ball.", "picture": "..."}
  ],
  "snacks": [{"id": "cookie", "label": "Cookie", "picture": "..."}]
}
```

`picture` is a path on the same host. `touch` is a tap on the pet itself. `effect` is `drop` (the
picture falls next to the pet) or `hearts`. The extension shows a snack only when Twitch also has
a product with its id, and takes the price from that product.

A released extension stays in use until Twitch approves the next one. The card therefore only
gains fields: none is renamed, removed or given another meaning.

| Status | Body | Meaning |
| --- | --- | --- |
| 401 | `{"error":"token"}` | missing, expired or forged token |
| 400 | `{"error":"request"}` | unknown act, unknown snack or a bad receipt |
| 403 | `{"error":"off"}` | the streamer turned clicks off (`/pet/act`) |
| 404 | `{"error":"no_pet"}` | the channel has no pet |
| 409 | `{"error":"asleep"}` | no pet overlay is open (`/pet/act`) |
| 503 | `{"error":"unavailable"}` | no answer or no secret in outgress, a lookup failed, or a snack was not stored |

CORS allows every origin. The token in the header is the only credential, and no cookie is read.

## Flow

1. Viewer. Every call sends its token to `rpc.outgress.extension.viewer`. Outgress checks the
   signature (HS256 and nothing else) and the expiry, and answers `channel_id` and `viewer_id`
   (Twitch's `opaque_user_id`).
2. Lookup. `rpc.internal.projector.overlays.resolve` also accepts
   `{"user_id":"<channel>","template":"pet"}`. The projector asks the overlays service through
   the owner lookup it already uses for tokens and caches the answer. An overlay change also
   invalidates the key `owner:<user_id>:<template>`.
3. Awake. The gateway follows `overlays.presence.*` and remembers open `pet` pages until 75 s
   after their last notice.
4. Clicks. The pod that takes the request checks the switch, awake and the wait of this viewer
   (`viewer_id`, in memory). It adds the act to a per-channel tally and publishes one state
   frame every 500 ms on `overlays.state.<channel>`:
   `{"type":"pet","data":{"acts":[{"act":"pat","count":12},{"act":"ball"}]}}`.
   These frames are at most once.
5. Bits. The gateway sends the receipt to `rpc.outgress.extension.receipt`. Outgress checks it
   (same secret, topic `bits_transaction_receipt`, transaction at most 5 minutes old), looks the
   giver up by id and answers `transaction_id`, `sku` and `display_name`. The gateway publishes
   the act on `overlays.<tier>.pet.<channel>` with the transaction id as message id and
   `event_id`. It answers 204 only after JetStream stored it. The page confirms it when shown. A
   failed name lookup never holds a snack back. The Bits are already used when a receipt
   arrives, so a closed page or a switch turned off meanwhile does not refuse it: the queue
   keeps the snack for 5 minutes. The extension repeats a call that failed for up to 3 minutes.
   Twitch's receipt names no channel, so viewers can show their own snack on another channel with
   a pet. One receipt shows at most once per tier, and this is accepted. Broadcast stays off for
   every Bits product, so Twitch gives a receipt only to the viewer who used the Bits.
6. Chat and cheers. An open pet page follows its channel the way the Chatbox does
   (`chat.presence.*`, `chat.<tier>.<channel>`). Ingress adds `bits` to the chat fact. The
   gateway turns a fact into a `pet` frame and never sends chat text to the page.

## Configuration

| Name | Where | Value |
| --- | --- | --- |
| `TWITCH_EXTENSION_SECRET` | outgress | extension secret, base64 as Twitch shows it |
| `TWITCH_EXTENSION_CLIENT_ID` | dashboard | client id of the extension |

Both are optional. Without the secret `/pet` answers 503. Without the client id the dashboard hides
the extension card, so set it only once Twitch has approved the extension: until then only testers
can open the page behind its link.

## NATS rights

`controls_gateway_rpc` gains: publish `overlays.state.*`, `overlays.premium.pet.*`,
`overlays.standard.pet.*`, `rpc.outgress.extension.viewer` and `rpc.outgress.extension.receipt`
(each with `.node.*`); subscribe `overlays.presence.*`. Its account imports both requests from
`OUTGRESS_RPC`. The signed account file has to be produced again before a release, and outgress
goes out before the gateway.
