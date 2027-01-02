# Stream pet Twitch extension

The viewer side of the stream pet (`docs/specs/stream-pet.md`, "Extension API"). Plain
HTML, CSS and JavaScript with no build step and no dependencies.

The package only draws a card. The gateway fills it: the picture of the pet, the games and the
snacks, with their names and lines in the viewer's language. A tap sends back the `id` from the
card. The list itself is `overlays/pet-menu.json`.

| Path | What it is |
| --- | --- |
| `src/panel.html` | panel and phone view |
| `src/component.html` | video component, 300 x 220 |
| `src/config.html` | broadcaster setup page |
| `src/pet.js`, `src/config.js`, `src/pet.css` | behavior and look |
| `src/locales.json` | fixed lines in en, de, es, fr, it, pt-br, ru, English fallback per key |
| `dev/` | local preview with a stand-in Twitch helper, never packaged |
| `listing/` | pictures to upload with the version, never packaged: `logo.png` 100 x 100, `taskbar.png` 24 x 24, `discovery.png` 300 x 200, and both originals in large |

Fonts and the picture for a channel without a pet come from `overlays/assets/`; the packer
copies them. All other pictures load from the gateway and stay `.webp`: Cloudflare refuses our
`.png`, `.jpg` and `.gif` files on pages of other sites, and an extension is one.

## What Twitch reviews

Twitch reviews every new version of the package. Keep this table true: a test fails when the
package names an animal, an act or a snack.

| Change | New version |
| --- | --- |
| movement or look of the pet on stream | no, that is the overlay page |
| new animal, color, game or snack, a picture, a wait, a name or a line of the menu | no, the gateway sends it |
| Bits product or its amount | no, products belong to every version |
| anything in `src/`, a font, a new kind of `effect` | yes |
| allowed domain, description, logo, discovery image or screenshot | yes |

Twitch does not promise this in writing, and its rules want a description that covers all that
viewers see. So only add things of the same kind, end the description with "New animals, games
and snacks appear over time.", and tell the reviewers in one sentence of the walkthrough that
they come from our server, are drawn by us and hold no text from viewers.

## Pack and check

    node --test web/twitch-extension/
    node web/twitch-extension/pack.mjs

The second command writes `dist/` and `stream-pet.zip` (upload this one).

## Preview

Pack, then from the repository root run `python3 -m http.server 4188 --bind 127.0.0.1` and
open `http://127.0.0.1:4188/web/twitch-extension/dev/index.html`. The state `crowded` shows a
longer menu than today's.

## Twitch developer console

Views and paths:

| View | Path | Size |
| --- | --- | --- |
| Panel | `panel.html` | height 500 |
| Mobile | `panel.html` | full tab, compact below a height of 400 |
| Video component | `component.html` | aspect ratio 15 : 11, autoscale on, scale pixels 300, target height 35 |
| Config | `config.html` | default |

- Allowlist for URL fetching domains: `https://overlay.itsbagelbot.com`
- Allowlist for image domains: `https://overlay.itsbagelbot.com`
- The privacy policy URL is required because of the mobile view.
- Turn on Bits and add one product per snack in `overlays/pet-menu.json`. The SKU is the `id`
  and the amount is `bits`:

| SKU | Name | Bits |
| --- | --- | --- |
| `cookie` | Cookie | 50 |
| `cupcake` | Cupcake | 100 |
| `pizza` | Pizza | 300 |
| `feast` | Feast | 1000 |

- Keep Broadcast off for every Bits product. A receipt names no channel, so any viewer who
  receives one could use it on another channel. With Broadcast off only the viewer who used the
  Bits receives it, and other viewers see the snack on stream but not in the extension.
- The extension secret goes to outgress as `TWITCH_EXTENSION_SECRET`. The client id goes to the
  dashboard as `TWITCH_EXTENSION_CLIENT_ID`, but only once Twitch has approved the extension.
