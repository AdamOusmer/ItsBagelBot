// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

export function pageConfig<T>(): T | null {
  const json = document.getElementById('page-config')?.textContent;
  return json ? (JSON.parse(json) as T) : null;
}

export function fillText(template: string, params: Record<string, string>): string {
  return template.replace(/\{(\w+)\}/g, (match, key: string) => params[key] ?? match);
}

export function slot<T extends HTMLElement = HTMLElement>(root: ParentNode, name: string): T | null {
  return root.querySelector<T>(`[data-field="${name}"]`);
}

export function setText(root: ParentNode, name: string, text: string): void {
  const el = slot(root, name);
  if (el && el.textContent !== text) el.textContent = text;
}

export async function fetchJson(path: string): Promise<unknown> {
  const res = await fetch(path, { headers: { accept: 'application/json' }, signal: AbortSignal.timeout(5000) });
  if (!res.ok) throw new Error(`${path} ${res.status}`);
  return res.json();
}
