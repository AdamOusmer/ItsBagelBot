// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

(function (page) {
  const root = document.getElementById("mcsr");
  const card = root.querySelector("article");
  const model = card.querySelector("bb-bastion");
  const bastions = new Map([
    ["bastion", "bridge"], ["treasure", "treasure"],
    ["housing", "housing"], ["stables", "stables"],
  ]);
  const ranks = [
    [0, "Coal"],
    [600, "Iron"],
    [900, "Gold"],
    [1200, "Emerald"],
    [1500, "Diamond"],
    [2000, "Netherite"],
  ];
  const defaults = {
    layout: "detailed",
    font: "minecraft",
  };
  const base = {
    kind: "linear",
    angle: 125,
    opacity: 97,
    stops: [
      { color: "#131e27", position: 0 },
      { color: "#101217", position: 100 },
    ],
  };
  const items = {
    Coal: [
      "090a11 1c1c27 30313c 484955 717581 a6aab6",
      `
......11111
....11565441
...1544333351
..154333223341
..143332222231
.14332223332331
.13322334432221
143223332223321
15333222222231
.143222332221
.13332222211
..11222211
....1111`,
    ],
    Iron: [
      "20212b 474959 7e8596 afbac8 e0e7ed ffffff",
      `
.........1111
.......11665511
.....11665555561
...1166555556631
.116655555663331
1655555566334431
1455556633443321
134466334433221
13333444332211
.12233432211
...1222211
.....111`,
    ],
    Gold: [
      "471c07 963803 da6905 ffad08 ffe331 fffeb1",
      `
.........1111
.......11665511
.....11665555561
...1166555556631
.116655555663331
1655555566334431
1455556633443321
134466334433221
13333444332211
.12233432211
...1222211
.....111`,
    ],
    Emerald: [
      "032820 005833 009c4b 0ecc62 58f689 d4ffe7",
      `
.....11111
...11566551
..1565444311
..1653333431
.155345553231
.154356543221
.153355443221
.153354443231
.143344433251
.143333332251
..1433222251
..1332223511
...1134551
.....1111`,
    ],
    Diamond: [
      "032331 00586c 0099a6 18dadd 6bfff1 f1ffff",
      `
...1111111111
..166655554441
.16545666543441
1654436553443341
1566665555555541
.14533544533231
..145354453231
...1345445231
....13444321
.....134421
......1331
.......11`,
    ],
    Netherite: [
      "100e18 302733 564552 816872 bba0a2 f9dbbf",
      `
.........1111
.......11544511
.....11543445441
...1155443445431
.115434454433331
1554434466334431
1455544433443321
134466334433221
13333444332211
.12233432211
...1222211
.....111`,
    ],
    sword: [
      "111323 704123 d4994b 139495 50ebdb f0ffff",
      `
.........1111
........16541
.......165541
......165541
.....165541
..1.165541
.13165541
..135541
...1341
..12131
.121.131
131...1
.1`,
    ],
    skull: [
      "1c1220 824352 c37272 f49a8b ffccc0 fff6dd",
      `
..11111111
.1655555441
165544444431
154444444431
151114411131
141114411131
144441144431
.1333113331
..14444441
..14144141
..13133131
..11111111`,
    ],
    target: [
      "2b131b 9e2224 e84c39 e99776 ffe0b1 fff9dc",
      `
111111111111
166666665551
163333333351
163666665351
163633365351
163632365351
163632365351
163633365351
153555555351
153333333351
155555555551
111111111111`,
    ],
    timer: [
      "281b14 b36708 e49d14 ffda52 61b9ed fff8d1 365a99",
      `
....1111
..11444411
.1463333341
.1435555731
143556655731
143556655731
143777777731
123332222231
.1423332321
.1244444321
..11222211
....1111`,
    ],
  };
  function sprite([colors, art]) {
    const rows = art.trim().split("\n");
    const x = Math.floor((16 - Math.max(...rows.map((row) => row.length))) / 2);
    const y = Math.floor((16 - rows.length) / 2);
    return colors
      .split(" ")
      .map((color, i) => {
        let path = "";
        rows.forEach((row, r) =>
          [...row].forEach((p, c) => {
            if (+p === i + 1)
              path += "M" + (x + c) + " " + (y + r) + "h1v1h-1z";
          }),
        );
        return '<path fill="#' + color + '" d="' + path + '"/>';
      })
      .join("");
  }
  for (const icon of root.querySelectorAll(".stat .icon"))
    icon.innerHTML = sprite(items[icon.classList.item(1)]);
  function fit() {
    if (root.hidden) return;
    card.style.transform =
      "scale(" +
      Math.min(
        1,
        innerWidth / card.offsetWidth,
        innerHeight / card.offsetHeight,
      ) +
      ")";
    for (const span of card.querySelectorAll(".num span")) {
      const ratio = Math.min(
        1,
        span.parentElement.clientWidth / Math.max(1, span.offsetWidth),
      );
      span.style.transform = "scale(" + ratio + ")";
    }
  }
  function hasBackground(config) {
    return !config.tint && config.background?.stops?.length;
  }
  function background(config, rank) {
    const custom = hasBackground(config);
    const bg = custom ? config.background : base;
    const paint = window.overlayPaint.gradientPaint(bg);
    const tint = "#" + items[rank][0].split(" ")[2] + "88";
    root.style.setProperty(
      "--paint",
      config.tint
        ? "linear-gradient(125deg," + tint + ",transparent)," + paint
        : paint,
    );
    root.style.setProperty("--opacity", bg.opacity / 100);
    const transparent = config.layout === "minimal" && !custom && !config.tint;
    root.classList.toggle("clear", transparent || bg.opacity === 0);
  }
  function style(config, rank) {
    const scene = config.layout === "bastion" && Array.isArray(config.bastions)
      ? config.bastions.join(",") || "bridge"
      : bastions.get(config.layout);
    card.className = scene ? "bastion" : config.layout;
    if (scene && model.getAttribute("scene") !== scene) model.setAttribute("scene", scene);
    if (!scene) model.removeAttribute("scene");
    root.classList.toggle("pixel", config.font === "minecraft");
    background(config, rank);
  }
  function history(recent) {
    const line = [0];
    const tiles = recent.map((match) => {
      line.push(line.at(-1) + match.change);
      const tile = document.createElement("span");
      tile.className = "tile " + match.outcome;
      tile.textContent = match.outcome.charAt(0).toUpperCase();
      return tile;
    });
    card.querySelector(".history").replaceChildren(...tiles);
    const low = Math.min(...line);
    const range = Math.max(1, Math.max(...line) - low);
    const points = line.map((v, i) =>
      [
        2 + (i * 82) / Math.max(1, recent.length),
        38 - (34 * (v - low)) / range,
      ].join(","),
    );
    card.querySelector("polyline").setAttribute("points", points.join(" "));
  }
  function clock(ms) {
    return ms
      ? Math.floor(ms / 60000) +
          ":" +
          String(Math.floor(ms / 1000) % 60).padStart(2, "0")
      : "--:--";
  }
  function scoreValues({ elo, elo_change: change, wins, loses, played }, rank) {
    const rate = played ? Math.round((100 * wins) / played) + "%" : "0%";
    return [
      rank ? elo.toLocaleString("en-US") : "?",
      (change >= 0 ? "+" : "") + change,
      wins + "W",
      loses + "L",
      rate,
    ];
  }
  function pulse(delta) {
    if (root.hidden || page.reduced()) return;
    delta.animate([{ opacity: 0.35 }, { opacity: 1 }], { duration: 360 });
  }
  function render(settings, stats) {
    const { elo, elo_change: change } = stats;
    const rank = ranks.findLast(([min]) => elo >= min)?.[1];
    style({ ...defaults, ...settings }, rank || "Coal");
    card.querySelector(".badge").innerHTML = rank ? sprite(items[rank]) : "";
    card.querySelector(".best span").textContent = clock(stats.best_ms);
    const values = scoreValues(stats, rank);
    const delta = card.querySelector(".change");
    delta.classList.toggle("loss", change < 0);
    const changed = delta.textContent !== values[1];
    card
      .querySelectorAll(".num span")
      .forEach((span, i) => (span.textContent = values[i]));
    history(stats.recent || []);
    if (changed) pulse(delta);
    root.hidden = false;
    fit();
  }
  function sampleResult(sample, recent, result) {
    if (result === "win" || result === "loss") {
      const change = result === "win" ? 20 : -11;
      sample[result === "win" ? "wins" : "loses"]++;
      sample.played++;
      sample.elo += change;
      sample.elo_change += change;
      recent.push({ outcome: result, change });
    }
  }
  function preview() {
    model.toggleAttribute("still", page.params.get("catalog") === "1");
    let settings = JSON.parse(page.params.get("settings") || "{}");
    const sample = {
      elo: 1847,
      elo_change: 127,
      wins: 8,
      loses: 3,
      played: 11,
      best_ms: 754000,
    };
    const recent = [..."WWLWWWLWLWW"].map((outcome) =>
      outcome === "W"
        ? { outcome: "win", change: 20 }
        : { outcome: "loss", change: -11 },
    );
    function show() {
      render(settings, { ...sample, recent: recent.slice(-12) });
    }
    window.addEventListener("message", (event) => {
      if (!page.fromParent(event, "mcsr-config")) return;
      settings = event.data.settings;
      const rank = ranks.find(([_, name]) => name === event.data.rank);
      if (rank) sample.elo = rank[0] + 125;
      sampleResult(sample, recent, event.data.result);
      show();
    });
    show();
  }
  window.addEventListener("resize", fit);
  document.fonts.addEventListener("loadingdone", fit);
  let settings, current;
  page.register("mcsr", {
    previewKey: "mcsr",
    preview,
    visible(shown) {
      model.toggleAttribute("paused", !shown);
      if (shown) fit();
    },
    start(body) {
      settings = body.document.widget.settings;
      if (current) render(settings, current);
    },
    feed(type, stats) {
      if (type !== "mcsr") return;
      if (!stats.active) return this.stop();
      current = stats;
      render(settings, current);
    },
    stop() {
      current = undefined;
      root.hidden = true;
    },
  });
})(overlayPage);
