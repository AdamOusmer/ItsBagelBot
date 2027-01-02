// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

export interface GlideOptions {
  observe?: HTMLElement | null;
  selector?: string;
  // Follow selection changes made outside the caller (scroll-spy, a sibling
  // script toggling classes) by re-measuring when the items' state flips.
  watch?: boolean;
}

const WATCHED = ['class', 'aria-checked', 'aria-current'];

const DEFAULT_SELECTOR = '[aria-current]';

// The container must be the offset parent of the selected items.
export function mountGlide(
  container: HTMLElement,
  options: GlideOptions = {},
): (() => void) & { measure: () => void } {
  const selector = options.selector ?? DEFAULT_SELECTOR;
  const glide = container.querySelector<HTMLElement>(':scope > .bb-glide');

  const measure = () => {
    if (!glide) return;
    const active = container.querySelector<HTMLElement>(selector);
    const shown = glide.classList.contains('is-shown');
    if (!active && shown) glide.classList.remove('is-shown');
    if (!active) return;
    const { offsetTop, offsetLeft, offsetWidth, offsetHeight } = active;
    if (!shown) glide.classList.add('is-shown');
    glide.style.setProperty('--glide-top', `${offsetTop}px`);
    glide.style.setProperty('--glide-left', `${offsetLeft}px`);
    glide.style.setProperty('--glide-w', `${offsetWidth}px`);
    glide.style.setProperty('--glide-h', `${offsetHeight}px`);
  };

  if (glide) {
    glide.style.transition = 'none';
    measure();
    void glide.offsetWidth;
    glide.style.transition = '';
  }

  const observer =
    options.observe && typeof ResizeObserver !== 'undefined'
      ? new ResizeObserver(measure)
      : null;
  observer?.observe(options.observe as HTMLElement);

  const watcher =
    options.watch && typeof MutationObserver !== 'undefined' ? new MutationObserver(measure) : null;
  watcher?.observe(container, { subtree: true, childList: true, attributes: true, attributeFilter: WATCHED });

  const dispose = () => {
    observer?.disconnect();
    watcher?.disconnect();
  };
  return Object.assign(dispose, { measure });
}

// Astro pages have no component lifecycle: bind every tab strip that carries a
// glide once, and again after each client-side navigation.
const gliding = new WeakSet<Element>();

export function mountTabGlides(root: ParentNode = document): void {
  root.querySelectorAll<HTMLElement>('.bb-tabs').forEach((tabs) => {
    if (gliding.has(tabs) || !tabs.querySelector(':scope > .bb-glide')) return;
    gliding.add(tabs);
    mountGlide(tabs, { observe: tabs, selector: ':scope > .bb-tab.is-active', watch: true });
  });
}
