// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

type Route = { id: string; component: string; pattern: RegExp; dynamic: number };

const ERROR_COMPONENT = 'Error';

export type RouteIds = Record<string, string | readonly string[]>;

let routeIds: RouteIds = {};
let byPattern: Route[] = [];

function patternOf(id: string): RegExp {
  const path = id.replace(/\/\([a-z]+\)/g, '').replace(/\[\w+\]/g, '[^/]+') || '/';
  return new RegExp(`^${path}/?$`);
}

export function defineRoutes(ids: RouteIds): void {
  routeIds = ids;
  byPattern = Object.entries(ids)
    .flatMap(([component, paths]) => [paths].flat().map(id => ({
      id, component, pattern: patternOf(id), dynamic: (id.match(/\[/g) ?? []).length
    })))
    .sort((a, b) => a.dynamic - b.dynamic);
}

export function isPagePath(pathname: string): boolean {
  return byPattern.some((route) => route.pattern.test(pathname));
}

export function componentForPath(pathname: string): string | null {
  return byPattern.find((route) => route.pattern.test(pathname))?.component ?? null;
}

function routeIdForPath(pathname: string): string | null {
  return byPattern.find((route) => route.pattern.test(pathname))?.id ?? null;
}

export function routeIdOf(component: string, pathname = ''): string | null {
  if (component === ERROR_COMPONENT) return routeIdForPath(pathname);
  const ids = routeIds[component];
  if (typeof ids === 'string') return ids;
  return byPattern.find(route => route.component === component && route.pattern.test(pathname))?.id ?? ids?.[0] ?? null;
}

export function groupOf(component: string): string | null {
  return /^\/(\([a-z]+\))/.exec(routeIdOf(component) ?? '')?.[1] ?? null;
}

export function paramsOf(component: string, pathname: string): Record<string, string> {
  const segments = (routeIdOf(component, pathname) ?? '').split('/').filter((part) => part && !part.startsWith('('));
  const parts = pathname.split('/').filter(Boolean);
  if (segments.length !== parts.length) return {};
  const params: Record<string, string> = {};
  segments.forEach((segment, i) => {
    const name = /^\[(\w+)\]$/.exec(segment)?.[1];
    if (name) params[name] = decodeURIComponent(parts[i] ?? '');
  });
  return params;
}
