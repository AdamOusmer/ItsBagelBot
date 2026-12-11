// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { mountLangSwitch } from '../lang-switch';

export function enhanceLanguageSwitcher(): void {
    const mounted = new WeakSet<Element>();

    function mountAll(): void {
        for (const root of document.querySelectorAll<HTMLElement>('.bb-lang-switch')) {
            if (mounted.has(root)) continue;
            mounted.add(root);
            mountLangSwitch(root);
        }
    }

    mountAll();
    document.addEventListener('astro:page-load', mountAll);
}
