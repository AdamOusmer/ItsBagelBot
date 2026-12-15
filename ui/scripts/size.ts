
import { mkdirSync, rmSync, writeFileSync } from "node:fs";

const DIR = new URL("./.fixtures/", import.meta.url).pathname;

const ENTRIES: {
  name: string;
  budget: number;
  external: string[];
  source: string;
}[] = [
  {
    // Shared filtering/navigation: 364 B gzip measured 2026-09-27,
    // +150 B platform delta and ~10% room.
    name: "select",
    budget: 580,
    external: [],
    source: `import { filterSelectOptions, nextEnabledOption } from "../../lib/select";
             globalThis.x = { filterSelectOptions, nextEnabledOption };`,
  },
  {
    // Locale popover anchoring, keys and typeahead: 1460 B gzip measured 2026-12-13,
    // +150 B platform delta and ~10% room.
    name: "lang-switch",
    budget: 1780,
    external: [],
    source: `import { mountLangSwitch } from "../../lib/lang-switch";
             globalThis.x = mountLangSwitch;`,
  },
  {
    // Six circle flags (br de es fr gb ru): 1296 B gzip measured 2026-09-30,
    // +150 B platform delta and ~10% room.
    name: "flags",
    budget: 1600,
    external: [],
    source: `import { flagBody } from "../../lib/flags";
             globalThis.x = flagBody;`,
  },
  {
    // Astro's optional-search picker plus shared overlay/focus. Raised from 4540
    // (2026-09-28) for measured below-field placement and hover that follows
    // the pointer through scrolls: 4608 B gzip measured, +150 B platform delta
    // and ~4% room.
    name: "astro-select",
    budget: 4950,
    external: [],
    source: `import { enhanceAstroSelect } from "../../lib/astro-select";
             globalThis.x = enhanceAstroSelect;`,
  },
  {
    name: "light-field",
    budget: 1400,
    external: [],
    source: `import { field } from "../../lib/light-field";
             globalThis.x = field;`,
  },
  {
    // Raised from 1700 (2026-09-30) to keep the cursor above top-layer popovers:
    // 1760 B gzip measured, +150 B platform delta and ~10% room.
    name: "cursor-engine",
    budget: 2100,
    external: [],
    source: `import { mountCursor } from "../../lib/cursor-engine";
             globalThis.x = mountCursor;`,
  },
  {
    name: "reveal",
    budget: 900,
    external: [],
    source: `import { observeReveal } from "../../lib/reveal";
             globalThis.x = observeReveal;`,
  },
  {
    // 761 B gzip measured 2026-09-29: now bundles raf-loop and motion-query, room ~10%.
    name: "count-up",
    budget: 840,
    external: [],
    source: `import { countUp } from "../../lib/count-up";
             globalThis.x = countUp;`,
  },
  {
    name: "clipboard",
    budget: 700,
    external: [],
    source: `import { copyFlash } from "../../lib/clipboard";
             globalThis.x = copyFlash;`,
  },
  {
    name: "motion-query",
    budget: 420,
    external: [],
    source: `import { prefersReducedMotion, finePointer } from "../../lib/motion-query";
             globalThis.x = [prefersReducedMotion, finePointer];`,
  },
  {
    name: "raf-loop",
    budget: 550,
    external: [],
    source: `import { subscribe, wake } from "../../lib/raf-loop";
             globalThis.x = [subscribe, wake];`,
  },
  {
    // 1327 B gzip measured 2026-10-18 with idle sleep/wake, room ~10%.
    name: "lenis",
    budget: 1460,
    external: ["lenis"],
    source: `import { createPaneScroll, createSmoothScroll, getSmoothScroll } from "../../lib/lenis";
             globalThis.x = [createPaneScroll, createSmoothScroll, getSmoothScroll];`,
  },
  {
    // Mobile menu motion plus focus-in, Tab ring and focus return: 2388 B gzip
    // measured 2026-12-13, +150 B platform delta and ~10% room.
    name: "nav-menu",
    budget: 2800,
    external: ["lenis"],
    source: `import { mountTopDownMenu, mountHomeLogo } from "../../lib/nav-menu";
             globalThis.x = [mountTopDownMenu, mountHomeLogo];`,
  },
  {
    name: "tween",
    budget: 950,
    external: [],
    source: `import { tween, bezier } from "../../lib/tween";
             globalThis.x = [tween, bezier];`,
  },
  {
    // Astro slider drag, keys and label wiring: 1214 B gzip measured 2026-11-21,
    // +150 B platform delta and ~10% room.
    name: "slider",
    budget: 1500,
    external: [],
    source: `import { enhanceSliders } from "../../lib/slider";
             globalThis.x = enhanceSliders;`,
  },
  {
    name: "glide",
    budget: 560,
    external: [],
    source: `import { mountGlide } from "../../lib/glide";
             globalThis.x = mountGlide;`,
  },
  {
    name: "clock",
    budget: 480,
    external: [],
    source: `import { mountClock } from "../../lib/clock";
             globalThis.x = mountClock;`,
  },
  {
    name: "dock-groups",
    budget: 700,
    external: [],
    source: `import * as dock from "../../lib/dock-groups";
             globalThis.x = dock;`,
  },
  {
    // 3762 B gzip measured 2026-09-28 after 11 icons for audit call sites,
    // +150 B platform delta and ~10% room.
    name: "icons",
    budget: 4310,
    external: [],
    source: `import { icons } from "../../lib/icons";
             globalThis.x = icons;`,
  },
  {
    name: "decode",
    budget: 1260,
    external: [],
    source: `import { observeDecode } from "../../lib/decode";
             globalThis.x = observeDecode;`,
  },
  {
    // 850 B gzip measured 2026-10-28, ~10% room.
    name: "line-rise",
    budget: 940,
    external: [],
    source: `import { riseLines } from "../../lib/line-rise";
             globalThis.x = riseLines;`,
  },
  {
    // 828 B gzip measured 2026-11-01, ~10% room: the scroll-timeline opt-out and the ResizeObserver page height that
    // keeps address bar resizes from reading layout.
    name: "reading-progress",
    budget: 910,
    external: [],
    source: `import { mountReadingProgress } from "../../lib/reading-progress";
             globalThis.x = mountReadingProgress;`,
  },
  {
    name: "overlay-stack",
    budget: 1000,
    external: [],
    source: `import { pushOverlay, portal, trapFocus } from "../../lib/overlay-stack";
             globalThis.x = [pushOverlay, portal, trapFocus];`,
  },
  {
    // 358 B gzip measured 2026-09-28, +150 B platform delta and ~10% room.
    name: "hotkeys",
    budget: 560,
    external: [],
    source: `import * as m from "../../lib/hotkeys";
             globalThis.x = m;`,
  },
  {
    // 899 B gzip measured 2026-09-28, +150 B platform delta and ~10% room.
    name: "parallax",
    budget: 1160,
    external: [],
    source: `import * as m from "../../lib/parallax";
             globalThis.x = m;`,
  },
  {
    // 532 B gzip measured 2026-09-28, +150 B platform delta and ~10% room.
    name: "live-poll",
    budget: 760,
    external: [],
    source: `import * as m from "../../lib/live-poll";
             globalThis.x = m;`,
  },
  {
    // 1444 B gzip measured 2026-09-28, +150 B platform delta and ~10% room.
    name: "line-series",
    budget: 1760,
    external: [],
    source: `import * as m from "../../lib/line-series";
             globalThis.x = m;`,
  },
  {
    // 763 B gzip measured 2026-09-28, +150 B platform delta and ~10% room.
    name: "roving-focus",
    budget: 1010,
    external: [],
    source: `import * as m from "../../lib/roving-focus";
             globalThis.x = m;`,
  },
  {
    name: "i18n",
    // Lookup plus six bundled catalogs (en/fr/es/pt-br/de/ru): 3636 B gzip
    // measured in Linux CI 2026-09-30; +150 B platform variance and ~10% room.
    budget: 4200, // 564 B room for the four deliberately added language catalogs.
    external: [],
    source: `import { createUiI18n, uiText, resolveUiLocale } from "../../lib/i18n";
             globalThis.x = [createUiI18n, uiText, resolveUiLocale];`,
  },
];

const CSS_ENTRIES: { name: string; budget: number }[] = [
  { name: "elements/typography", budget: 2080 }, // 1893 B: text tones, truncate, heading title/label, code wrap, shared .bb-prose markdown style (2026-10-29)
  { name: "elements/layout", budget: 1310 }, // 1035 B: grid stackAt md (2026-09-29)
  { name: "elements/input", budget: 1530 }, // 1361 B: borderless checkbox with off/hover/light vars, press scale (2026-10-29)
  // Custom select styling: 811 B gzip, +150 B platform variance and ~10% room.
  { name: "elements/select", budget: 1060 },
  { name: "elements/tooltip", budget: 730 },
  { name: "elements/table", budget: 830 }, // 596 B: min width hook (2026-09-29)
  { name: "elements/tag", budget: 1000 }, // 760 B: split from tags.css (2026-09-29)
  { name: "elements/mark", budget: 890 }, // 652 B: mark, sweep, drawline, split from tags.css (2026-09-29)
  { name: "elements/tabs", budget: 1440 }, // 1169 B: split from tags.css (2026-09-29)
  { name: "elements/page", budget: 830 }, // 604 B: page head, toolbar, scroller, split from shell.css (2026-09-29)
  { name: "reveal", budget: 520 },
  { name: "orbs", budget: 1400 }, // 1130 B: filter-free halo, baked gaussian stops for green and tan (2026-10-31), room ~10% over variance
  { name: "a11y", budget: 560 },
  { name: "elements/nav-link", budget: 1350 },
  { name: "elements/button", budget: 2000 }, // 1919 B: tonal depth on primary, twitch and go-solid (2026-10-29)
  { name: "elements/card", budget: 1760 }, // 1470 B: halo surface and light-theme shadow in the base card (2026-10-28)
  { name: "elements/canvas-card", budget: 480 }, // 419 B: shared background + selection ring for flows nodes and overlay layers (2026-11-06)
  { name: "elements/icon", budget: 280 },
  { name: "elements/brand-mark", budget: 900 },
  { name: "elements/nav", budget: 3640 }, // 3511 B: tonal depth on the field trigger and locale menu (2026-10-28)
  { name: "elements/footer", budget: 2460 }, // 2284 B: full-height frame with built-in aurora sky, grain tile and peeking bolota crew; footer no longer loads light-field.css; ~7% room (2026-10-29)
  { name: "elements/shell", budget: 4550 }, // 3500 -> 4550: integrated delegated/admin topbar context bar, badges, scopes and responsive actions; 4284 B gzip measured, ~6% room (2026-11-21)
  { name: "elements/badge", budget: 580 }, // 390 B: status shape for test run outcomes (2026-11-19)
  { name: "elements/chip", budget: 1450 }, // 1230 -> 1450: inline text-toggle tone for alias lines; 1349 B gzip measured, ~7% room (2026-11-22)
  { name: "elements/empty-state", budget: 500 },
  { name: "elements/field", budget: 880 },
  { name: "elements/field-sheet", budget: 1100 }, // 871 B: label and value rows for step settings, stacked on phones (2026-11-19)
  { name: "elements/search-input", budget: 520 },
  { name: "elements/skeleton", budget: 700 },
  { name: "elements/stat-tile", budget: 980 },
  { name: "elements/toggle", budget: 1150 }, // 1000 B: borderless switch, shadowed knob, press stretch, light theme (2026-10-29)
  { name: "elements/alert", budget: 1100 }, // 847 B: tip/note callouts, exit action, phone stack and second row (2026-09-29)
  { name: "elements/area-series", budget: 690 }, // 643 B: hover readout, guide and round overlay dots replace svg-drawn dot (2026-11-10)
  { name: "elements/aurora", budget: 450 },
  { name: "elements/bg-orbs", budget: 370 },
  { name: "elements/brackets", budget: 660 },
  { name: "elements/deck-list", budget: 340 }, // 157 B: list reset (2026-09-29)
  { name: "elements/editor-footer", budget: 640 },
  { name: "elements/error-scene", budget: 1910 },
  { name: "elements/management-row", budget: 1040 }, // 788 B: link, static, title/meta, wrap and stacked actions (2026-09-29)
  { name: "elements/modal", budget: 1690 }, // 1380 B: viewer variant and static preview
  { name: "elements/overview-grid", budget: 420 },
  { name: "elements/page-hero", budget: 1240 }, // 1121 B: title line-rise layer, lines and keyframe (2026-10-28)
  { name: "elements/reading-progress", budget: 450 },
  { name: "elements/section-heading", budget: 560 },
  { name: "elements/surface", budget: 980 },
  { name: "elements/text-link", budget: 1910 }, // 1583 B: arrow, inline and quiet variants
  { name: "elements/toast", budget: 960 },
  { name: "elements/progress-bar", budget: 1000 }, // 760 B: target marker and segments (2026-09-29)
  { name: "elements/step-list", budget: 2050 }, // 1712 B: navigable checklist form
  { name: "elements/log-tail", budget: 440 },
  // Stats contracts, macOS/arm64: measured gzip bytes +150 B platform variance and ~10% room.
  { name: "elements/ambient-sky", budget: 1400 }, // 1144 B: orb gradient stops moved to orbs.css (2026-10-31)
  { name: "elements/counter-card", budget: 1180 }, // 917 B
  { name: "elements/community-card", budget: 1020 }, // 773 B
  { name: "elements/ranking-card", budget: 1350 }, // 1227 B: tonal row divider, room ~10%
  // Blocks added 2026-09-28, macOS/arm64: measured gzip +150 B platform variance and ~10% room.
  { name: "elements/deck-layout", budget: 400 }, // 206 B
  { name: "elements/fact-list", budget: 1100 }, // 868 B: list layout (2026-10-28)
  { name: "elements/step-card", budget: 400 }, // 195 B (2026-10-28)
  { name: "elements/link-row", budget: 400 }, // 206 B (2026-10-28)
  { name: "elements/pager", budget: 370 }, // 184 B
  { name: "elements/disclosure", budget: 1260 }, // 989 B
  { name: "elements/feed", budget: 740 }, // 516 B
  { name: "elements/var-card", budget: 1060 }, // 807 B: script-built variable cards
  { name: "elements/row-body", budget: 1000 }, // 858 B: shared list-row body, device and module variants (2026-10-29)
  { name: "elements/swatch", budget: 350 }, // 194 B: recessed colour chip (2026-10-29)
  { name: "elements/color-picker", budget: 1560 }, // 1375 B: trigger, plane, hue rail, hex field, swatches, light theme (2026-10-30)
  { name: "elements/well", budget: 230 }, // 151 B: inset surface
  { name: "elements/json-tree", budget: 470 }, // 360 B: tree rails and neutral picked row
  { name: "elements/window", budget: 420 }, // 314 B: window frame with title bar
  { name: "elements/chat-preview", budget: 1620 }, // 1325 B: shared chat rehearsal window
  { name: "elements/collapse", budget: 380 }, // 302 B: smooth reveal for conditional notes, gap-neutral when closed (2026-11-21)
  { name: "elements/icon-tile", budget: 590 }, // 385 B
  { name: "elements/action-bar", budget: 540 }, // 337 B
  { name: "elements/mark-badge", budget: 530 }, // 330 B
  { name: "elements/round-badge", budget: 630 }, // 418 B: shared circle badge and var-card plus (2026-10-28)
  { name: "elements/avatar-plate", budget: 500 }, // 295 B: aurora circle behind small bolotas (2026-11-03)
  { name: "elements/timeline", budget: 960 }, // 720 B: rail, drawn rail and marker dot (2026-10-28)
  { name: "elements/radio-group", budget: 1700 }, // 1395 B: fixed columns, rails and card height hook (2026-09-29)
  { name: "elements/slider", budget: 700 }, // 634 B: colour-picker rail on the inset well, green fill and gradient thumb (2026-11-21)
  { name: "elements/file-drop", budget: 740 }, // 514 B
  { name: "elements/picker-panel", budget: 1360 }, // 1081 B
  { name: "elements/stepper", budget: 1860 }, // 1668 B: compact pill track with label slot and phone count (2026-11-23)
  { name: "elements/setup-stage", budget: 1330 }, // 1029 B: shared onboarding/setup shell, viewport-fit sizing (2026-10-28)
  { name: "elements/setup-step", budget: 1330 }, // 1157 B: setup step copy, lifted note and recessed rows (2026-10-28)
  { name: "elements/spinner", budget: 500 }, // 303 B
  { name: "elements/line-series", budget: 940 }, // 704 B
  { name: "elements/skip-link", budget: 480 }, // 283 B
  { name: "elements/popover", budget: 1230 }, // 964 B: bottom placement, touch areas (2026-09-29)
  { name: "elements/copy-surface", budget: 1620 }, // 1319 B
  { name: "elements/profile-menu", budget: 2300 }, // 2010 -> 2300: rail footer folds with a collapsible rail (2026-11-07)
  { name: "elements/nav-progress", budget: 510 }, // 310 B: nav progress bar (2026-09-29)
  { name: "elements/dot-canvas", budget: 230 }, // 176 B: shared pannable/static dot backdrop (2026-11-06)
  { name: "elements/editor-stage", budget: 2000 }, // 1845 B: +toolbar input sizing and focus look (2026-12-10)
];

let failed = false;
rmSync(DIR, { recursive: true, force: true });
mkdirSync(DIR, { recursive: true });

for (const entry of ENTRIES) {
  const file = `${DIR}${entry.name.replace(/[^a-z0-9]+/gi, "-")}.ts`;
  writeFileSync(file, entry.source);

  const build = await Bun.build({
    entrypoints: [file],
    external: entry.external,
    minify: true,
    target: "browser",
  });
  if (!build.success) {
    console.error(`✗ ${entry.name}: build failed`);
    for (const log of build.logs) console.error(String(log));
    failed = true;
    continue;
  }

  const js = await build.outputs[0].arrayBuffer();
  const gz = Bun.gzipSync(new Uint8Array(js)).byteLength;
  const ok = gz <= entry.budget;
  const room = entry.budget - gz;
  console.log(
    `${ok ? "✓" : "✗"} ${entry.name}: ${gz} B gzip (budget ${entry.budget}, ${room >= 0 ? `${room} B room` : `${-room} B OVER`})`,
  );
  if (!ok) failed = true;
}

for (const entry of CSS_ENTRIES) {
  const build = await Bun.build({
    entrypoints: [new URL(`../styles/${entry.name}.css`, import.meta.url).pathname],
    minify: true,
  });
  if (!build.success) {
    console.error(`✗ ${entry.name}.css: build failed`);
    for (const log of build.logs) console.error(String(log));
    failed = true;
    continue;
  }

  const css = await build.outputs[0].arrayBuffer();
  const gz = Bun.gzipSync(new Uint8Array(css)).byteLength;
  const ok = gz <= entry.budget;
  const room = entry.budget - gz;
  console.log(
    `${ok ? "✓" : "✗"} ${entry.name}.css: ${gz} B gzip (budget ${entry.budget}, ${room >= 0 ? `${room} B room` : `${-room} B OVER`})`,
  );
  if (!ok) failed = true;
}

rmSync(DIR, { recursive: true, force: true });
if (failed) {
  console.error(
    "\nsize gate failed. If the growth is deliberate, raise the budget in ui/scripts/size.ts with what grew, the measured figure, and the room left, in the same commit.",
  );
  process.exit(1);
}
