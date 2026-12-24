// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { readFileSync } from 'node:fs';
import { compile } from 'svelte/compiler';
import { render } from 'svelte/server';
import { stream } from '../drawings/stream';
import { panoramas } from '../drawings/panoramas';
import { lakeside, hideaway } from '../drawings/scenes';
import { paint } from '../drawings/style';
import { scopedSvg } from '../drawings/drawing';

Bun.plugin({
    name: 'drawing-gallery',
    setup(build) {
        build.onLoad({ filter: /\.svelte$/ }, ({ path }) => {
            const { js } = compile(readFileSync(path, 'utf8'), { filename: path, generate: 'server', css: 'injected' });
            return { contents: js.code, loader: 'ts' };
        });
        build.onLoad({ filter: /\.css$/ }, () => ({ contents: '', loader: 'js' }));
    },
});

const groups = {
    Drawing: [['Lakeside', { art: lakeside }, 'art={lakeside}'], ['Hideaway', { art: hideaway }, 'art={hideaway}']],
    Panorama: Object.keys(panoramas).map(scene => [scene, { scene }, `scene="${scene}"`]),
    StreamScene: Object.entries(stream).map(([name, art]) => [name, { art }, `art={stream.${name}}`]),
    CategoryArt: ['Moderation', 'Chat', 'Email', 'Channel', 'Points', 'Play', 'Gear', 'Stats']
        .map(category => [category, { category }, `category="${category}"`]),
    PlanArt: ['free', 'premium', 'feature', 'vip', 'gift'].map(scene => [scene, { scene }, `scene="${scene}"`]),
    LightArt: [['Lights', {}, '']],
    RecordArt: [['Record player', {}, '']],
    WidgetArt: [['Music', { music: true }, 'music'], ['Ranked', { music: false, ranked: true }, 'music={false} ranked'], ['Pet', { music: false, pet: true }, 'music={false} pet'], ['Flag', { music: false }, 'music={false}']],
};

const styles = new Set();
let count = 0;

function card(Component, name, [title, props, usage]) {
    const scope = `item${++count}`;
    const result = render(Component, { props, idPrefix: scope });
    for (const style of result.head.match(/<style[^>]*>[\s\S]*?<\/style>/g) ?? []) styles.add(style);
    const svg = scopedSvg({ inner: result.body }, scope);
    return `<article><div class="stage"><div class="frame">${svg}</div></div>
        <strong>${title}</strong><code>&lt;${name} ${usage} /&gt;</code></article>`;
}

let sections = '';
for (const [name, items] of Object.entries(groups)) {
    const Component = (await import(`../drawings/${name}.svelte`)).default;
    const wide = name === 'Drawing';
    const source = wide ? 'scenes.ts' : `${name}.svelte`;
    const layout = name === 'Panorama' ? 'panoramas' : wide ? 'wide' : '';
    const cards = items.map(item => card(Component, name, item)).join('');
    sections += `<section><h2>${wide ? 'Scenery' : name}</h2><code>@bagel/ui/drawings/${source}</code>
        <div class="row ${layout}">${cards}</div></section>`;
}

const swatches = Object.entries(paint).map(([name, color]) =>
    `<span style="--paint:${color}" title="${color}">${name}</span>`).join('');
const tokens = readFileSync('styles/brand.css', 'utf8').replace(/@import.*;/g, '');
const file = '.fixtures/drawings.html';
await Bun.write(file, `<!doctype html><html lang="en"><meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<meta http-equiv="Content-Security-Policy" content="default-src 'none'; style-src 'unsafe-inline'">
<title>Bagel drawings</title><style>
${tokens}
body { margin: 4vw auto; padding: 0 5vw; max-width: 1140px; background: var(--bb-black); color: var(--bb-white); font: 16px system-ui }
h1 { letter-spacing: -.045em; font-size: clamp(35px, 5vw, 60px); margin: 0 }
h2 { margin: 0 0 5px; font-size: 21px }
section { margin: 38px 0 }
code, .palette span { display: block; color: var(--bb-mint); font: 13px/1.5 monospace; overflow-wrap: anywhere }
.row { display: grid; grid-template-columns: repeat(auto-fill, minmax(min(260px, 100%), 1fr)); gap: 12px; margin-top: 16px }
.wide { grid-template-columns: repeat(auto-fit, minmax(min(420px, 100%), 1fr)) }
article { background: var(--bb-card-bg); padding: 18px; border-radius: 16px }
.stage, .frame { display: grid; place-items: center; min-height: 185px }
.frame, .frame > svg, .frame > .illustration { width: 100% }
.frame > .scene:not(:has(.actor)) { width: 145px }
.panoramas { grid-template-columns: minmax(0, 1fr) }
.panoramas .stage { container-type: inline-size; overflow: hidden }
.panoramas .frame { position: relative; isolation: isolate }
.wide .frame > svg { border-radius: 10px }
strong { display: block; margin: 12px 0 6px; text-transform: capitalize }
p { color: var(--bb-muted-light) }
details { margin: 20px 0 }
summary, label { cursor: pointer }
input { accent-color: var(--bb-green-glow) }
.palette { display: grid; grid-template-columns: repeat(auto-fit, minmax(80px, 1fr)); gap: 10px; margin-top: 16px }
.palette span::before { content: ''; display: block; background: var(--paint); height: 35px; border-radius: 6px }
#small:checked ~ section .frame { zoom: .5 }
#light:checked ~ section .stage { background: var(--bb-tan-pale); border-radius: 10px }
</style>${[...styles].join('')}<body>
<h1>Bagel drawings</h1><p>${count} illustrations · Local preview</p>
<details><summary>Palette</summary><div class="palette">${swatches}</div></details>
<input type="checkbox" id="small"><label for="small">Half size</label>
<input type="checkbox" id="light"><label for="light">Light background</label>
${sections}</body></html>`);
console.log(`Rendered ${count} examples in ${file}`);
