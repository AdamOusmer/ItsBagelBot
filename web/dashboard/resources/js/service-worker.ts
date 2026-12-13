// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

/// <reference lib="webworker" />
// The worker is served at /service-worker.js, so it must not import a shared chunk: relative chunk paths would miss /build/assets.
const version: string = import.meta.env.VITE_BUILD_VERSION ?? 'dev';

const sw = self as unknown as ServiceWorkerGlobalScope;

const CACHE = `bagel-dashboard-v2-${version}`;

const OFFLINE_URL = '/brand/v2/offline.html';
const ICON_PATH = '/android-chrome-192x192.png';
const ICON_URL = `/brand/v2${ICON_PATH}`;

const PRECACHE = [OFFLINE_URL, ICON_URL];
const PRECACHE_SET = new Set(PRECACHE);

async function precache(): Promise<void> {
  const cache = await caches.open(CACHE);
  await cache.addAll(PRECACHE);
}

sw.addEventListener('install', (event) => {
  event.waitUntil(precache().then(() => sw.skipWaiting()));
});

async function dropOldCaches(): Promise<void> {
  const keys = await caches.keys();
  await Promise.all(keys.filter((key) => key !== CACHE).map((key) => caches.delete(key)));
}

sw.addEventListener('activate', (event) => {
  event.waitUntil(dropOldCaches().then(() => sw.clients.claim()));
});

async function serveFromCache(path: string): Promise<Response> {
  const cached = await caches.match(path);
  return cached ?? fetch(path);
}

// Navigations always hit the network: pages carry private, no-store data that must never be cached.
async function handleNavigation(request: Request): Promise<Response> {
  try {
    return await fetch(request);
  } catch {
    const offline = await caches.match(OFFLINE_URL);
    return offline ?? Response.error();
  }
}

function isBypassed(request: Request, url: URL): boolean {
  if (request.method !== 'GET') return true;
  if (request.headers.has('range')) return true;
  return url.origin !== sw.location.origin;
}

function route(request: Request, url: URL): Promise<Response> | undefined {
  // Older workers precache the offline page's original icon URL during a rolling update.
  const asset = url.pathname === ICON_PATH ? ICON_URL : url.pathname;
  if (PRECACHE_SET.has(asset)) return serveFromCache(asset);
  if (request.mode === 'navigate') return handleNavigation(request);
  return undefined;
}

sw.addEventListener('fetch', (event) => {
  const { request } = event;
  const url = new URL(request.url);
  if (isBypassed(request, url)) return;

  const response = route(request, url);
  if (response) event.respondWith(response);
});
