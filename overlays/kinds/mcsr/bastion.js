// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

(() => {
  const scenes = new Set(["bridge", "treasure", "housing", "stables"]);
  const side = 224;
  const period = 84000;

  function frame(ctx, image, index, alpha) {
    ctx.globalAlpha = alpha;
    ctx.drawImage(image, (index % 8) * side, Math.floor(index / 8) * side,
      side, side, 0, 0, side, side);
  }

  function paint(ctx, image, time, weight = 1) {
    const position = 23.5 * (1 + Math.sin(time * 2 * Math.PI / period));
    const first = Math.min(46, Math.floor(position));
    const mix = position - first;
    frame(ctx, image, first, weight * (1 - mix));
    frame(ctx, image, first + 1, weight * mix);
  }

  const interval = 20000;
  const fade = 1600;

  function load(name, still) {
    const image = new Image();
    image.decoding = "async";
    image.src = "/powered/assets/bastion-" + name + (still ? "-still" : "") + ".webp";
    return { name, image, ready: image.decode() };
  }

  class Bastion extends HTMLElement {
    static observedAttributes = ["scene", "still", "paused"];
    motion = matchMedia("(prefers-reduced-motion: reduce)");
    observer = new IntersectionObserver(([entry]) => {
      this.shown = entry.isIntersecting;
      this.refresh();
    });
    shown = false;
    request = 0;
    current = null;
    next = null;
    elapsed = 0;
    last = null;
    due = 0;
    blend = null;
    tick = -1;

    connectedCallback() {
      this.observer.observe(this);
      this.motion.addEventListener("change", this.refresh);
      document.addEventListener("visibilitychange", this.refresh);
    }

    disconnectedCallback() {
      this.shown = false;
      this.observer.disconnect();
      this.motion.removeEventListener("change", this.refresh);
      document.removeEventListener("visibilitychange", this.refresh);
      this.refresh();
    }

    attributeChangedCallback() {
      this.refresh();
    }

    get inactive() {
      return !this.shown || document.hidden || this.hasAttribute("paused");
    }

    configure() {
      const names = (this.getAttribute("scene") || "").split(",");
      this.order = [...new Set(names.filter(name => scenes.has(name)))];
      const still = this.motion.matches || this.hasAttribute("still");
      if (this.still !== still || !this.order.length) {
        this.current = this.next = this.blend = null;
        this.still = still;
      }
    }

    refresh = () => {
      cancelAnimationFrame(this.request);
      this.last = null;
      if (this.inactive) return;
      this.configure();
      if (!this.order.length) return;
      this.ctx = this.querySelector("canvas").getContext("2d");
      if (this.still || !this.current) return this.start(this.order[0]);
      if (this.blend === null) this.next = null;
      if (!this.order.includes(this.current.name)) this.due = this.elapsed;
      this.request = requestAnimationFrame(this.draw);
    };

    async start(name) {
      const item = this.next = load(name, this.still);
      try {
        await item.ready;
      } catch {
        if (this.next === item && !this.still) this.setAttribute("still", "");
        return;
      }
      if (this.next !== item || this.inactive) return;
      this.current = item;
      this.next = null;
      this.due = this.elapsed + interval;
      if (this.still) {
        this.ctx.globalAlpha = 1;
        this.ctx.globalCompositeOperation = "copy";
        this.ctx.drawImage(item.image, 0, 0);
        return;
      }
      this.request = requestAnimationFrame(this.draw);
    }

    prepare() {
      const index = this.order.indexOf(this.current.name);
      const name = this.order[(index + 1) % this.order.length];
      if (name === this.current.name) return;
      const item = this.next = load(name, false);
      item.ready.then(() => {
        item.decoded = true;
      }, () => {
        if (this.next !== item) return;
        this.next = null;
        this.order = this.order.filter(value => value !== name);
        if (!this.order.length) this.setAttribute("still", "");
      });
    }

    transition() {
      if (!this.next && this.elapsed >= this.due - 3000) this.prepare();
      if (!this.next?.decoded || this.elapsed < this.due) return 0;
      this.blend ??= this.elapsed;
      const progress = (this.elapsed - this.blend) / fade;
      if (progress < 1) return progress * progress * (3 - 2 * progress);
      this.current = this.next;
      this.next = this.blend = null;
      this.due = this.elapsed + (this.order.includes(this.current.name) ? interval - fade : 0);
      return 0;
    }

    draw = time => {
      this.request = requestAnimationFrame(this.draw);
      this.elapsed += time - (this.last ?? time);
      this.last = time;
      const tick = Math.floor(time * 0.03);
      if (this.tick === tick) return;
      this.tick = tick;
      const mix = this.transition();
      this.ctx.clearRect(0, 0, side, side);
      this.ctx.globalCompositeOperation = "lighter";
      paint(this.ctx, this.current.image, this.elapsed, 1 - mix);
      if (mix) paint(this.ctx, this.next.image, this.elapsed, mix);
    };
  }

  customElements.define("bb-bastion", Bastion);
})();
