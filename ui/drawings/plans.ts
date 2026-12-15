// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { paint, pen } from './style';
import type { Drawing } from './drawing';
import { parts } from '@luzir/bolota';
import { curious, happy } from '@luzir/bolota/expression';
import { bolotaPalette } from '../lib/bolota-box';

const free = parts('oven_fresh', { size: 124, palette: bolotaPalette('green'), background: false, expression: happy });
const premium = parts('kiki_bakes', { size: 124, palette: bolotaPalette('tan'), background: false, expression: curious });

const viewBox = '0 0 240 148';

export const planScene = {
    free: { viewBox, inner: `<g>
            <path d="M12 118H219M71 136H154M37 127H84M157 128H190" stroke="${paint.sea}" stroke-width="${pen.outline}" opacity=".48"/>
            <ellipse cx="115" cy="118" rx="69" ry="4" fill="${paint.pine}"/>
            <g transform="translate(7 -16) scale(.52)">
                <defs>
                    <linearGradient id="plan-fold" x2="0" y2="1">
                        <stop stop-color="var(--bb-green-glow)" />
                        <stop offset="1" stop-color="var(--bb-green)" stop-opacity=".22" />
                    </linearGradient>
                    <linearGradient id="plan-front" x2=".12" y2="1">
                        <stop stop-color="var(--bb-green-glow)" />
                        <stop offset=".54" stop-color="var(--bb-green)" />
                        <stop offset="1" stop-color="var(--bb-black)" />
                    </linearGradient>
                </defs>
                <path fill="url(#plan-fold)" d="M70 212C161 103 237 208 371 91Q251 280 70 212Z" />
            </g>
        </g>
        <g transform="rotate(-8 110 67)">
            <svg x="45" y="3" width="124" height="124" viewBox="0 0 100 100">${free.inner}</svg>
        </g>
        <g transform="translate(7 -16) scale(.52)">
            <path fill="url(#plan-front)" d="M70 212C170 189 246 239 371 91C337 247 186 307 70 212Z" />
            <g stroke="var(--bb-green-glow)" stroke-linecap="round">
                <path stroke-width="${pen.outline}" d="M26 239C103 155 205 288 371 91" />
                <path opacity=".62" d="M117 207Q144 235 181 246M181 207Q204 225 234 231M247 193Q266 201 284 200" />
            </g>
        </g>` },
    premium: { viewBox, inner: `<g>
            <path d="M56 23Q110 12 178 49Q134 20 56 23" fill="${paint.sun}" opacity=".65"/>
            <path d="M111 12Q146 18 162 31" stroke="${paint.linen}" stroke-width="${pen.fine}" opacity=".45"/>
            <path d="M181 27C182 41 188 47 202 49C189 51 183 56 181 72C178 56 173 51 159 49C174 47 178 41 181 27Z" fill="${paint.sun}"/>
            <path d="M207 19Q207 26 214 27Q207 28 207 35Q206 28 200 27Q206 26 207 19" fill="${paint.cream}"/>
            <path d="M30 123Q106 95 205 123Q118 136 30 123" fill="${paint.deep}"/>
            <ellipse cx="107" cy="117" rx="49" ry="5" fill="${paint.night}"/>
        </g>
        <g transform="rotate(-14 106 80)">
            <svg x="45" y="19" width="124" height="124" viewBox="0 0 100 100">${premium.inner}</svg>
        </g>
        <path d="M154 119Q155 102 169 97Q169 110 154 119M151 119Q140 111 143 104Q151 107 151 119" fill="${paint.sage}"/>` },
} satisfies Record<string, Drawing>;
