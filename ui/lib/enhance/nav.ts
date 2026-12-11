// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { mountGlide } from '../glide';
import { mountHomeLogo, mountTopDownMenu } from '../nav-menu';

const NAV_CURRENT = '.bb-nav__links .bb-nav-link[aria-current="page"]';

export function enhanceNav(): void {
    let disposers: (() => void)[] = [];
    const bound = new WeakSet<Element>();

    function unmount(): void {
        for (const dispose of disposers) dispose();
        disposers = [];
    }

    function menuParts(): { toggle: HTMLElement; menu: HTMLElement; curvePath: SVGPathElement } | null {
        const toggle = document.querySelector<HTMLElement>('.bb-nav .bb-hamburger');
        const menu = document.getElementById(toggle?.getAttribute('aria-controls') ?? '');
        const curvePath = menu?.querySelector<SVGPathElement>('.bb-mobile-menu__curve-path');
        return toggle && menu && curvePath ? { toggle, menu, curvePath } : null;
    }

    function claim(el: Element | null): boolean {
        if (!el) return false;
        if (bound.has(el)) return false;
        bound.add(el);
        return true;
    }

    function mountMenu(): void {
        const parts = menuParts();
        if (!parts) return;
        if (!claim(parts.toggle)) return;

        const open = parts.toggle.getAttribute('aria-label') ?? '';
        const payload = parts.toggle.nextElementSibling?.textContent;
        const close = (payload ? JSON.parse(payload).closeLabel : undefined) ?? open;
        disposers.push(mountTopDownMenu(parts, { labels: { open, close } }));
    }

    function mountLogo(): void {
        const logo = document.querySelector<HTMLAnchorElement>('.bb-nav .bb-nav__brand');
        if (!logo) return;
        if (!claim(logo)) return;
        disposers.push(mountHomeLogo(logo));
    }

    function mountSelection(): void {
        const inner = document.querySelector<HTMLElement>('.bb-nav__inner');
        if (!inner) return;
        disposers.push(mountGlide(inner, { observe: inner, selector: NAV_CURRENT }));
    }

    function mount(): void {
        mountMenu();
        mountLogo();
        mountSelection();
    }

    mount();
    document.addEventListener('astro:page-load', mount);
    document.addEventListener('astro:before-swap', unmount);
    window.addEventListener('pagehide', unmount);
}
