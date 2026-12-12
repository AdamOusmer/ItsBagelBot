// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { page, router } from '@inertiajs/svelte';
import { tick } from 'svelte';
import { reloadPage, trackPage } from './navigation';

type Data = Record<string, unknown>;

export type ActionResult<Success extends Data = Data, Failure extends Data = Data> =
  | { type: 'success'; status: number; data?: Success; location?: string }
  | { type: 'failure'; status: number; data?: Failure; location?: string }
  | { type: 'redirect'; status: number; location: string }
  | { type: 'error'; status?: number; error: { message: string }; location?: string };

type UpdateOptions = { reset?: boolean; refreshAll?: boolean; invalidateAll?: boolean; navigate?: boolean };

export type SubmitInput = {
  action: URL;
  formData: FormData;
  formElement: HTMLFormElement;
  controller: AbortController;
  submitter: HTMLElement | null;
  cancel: () => void;
};

export type SubmitResult<Success extends Data = Data, Failure extends Data = Data> = {
  action: URL;
  formData: FormData;
  formElement: HTMLFormElement;
  result: ActionResult<Success, Failure>;
  update: (options?: UpdateOptions) => Promise<void>;
};

type Callback<Success extends Data, Failure extends Data> = (
  outcome: SubmitResult<Success, Failure>
) => void | Promise<void>;

export type SubmitFunction<Success extends Data = Data, Failure extends Data = Data> = (
  input: SubmitInput
) => void | Callback<Success, Failure> | Promise<void | Callback<Success, Failure>>;

export const actionForm = $state<{ current: Data | null; status: number | null }>({ current: null, status: null });

let revision = 0;
const SERVER_ERROR = 500;
const RESULT_HEADER = 'x-action-result';

export function csrfHeaders(): Record<string, string> {
  const token = document.querySelector<HTMLMetaElement>('meta[name="csrf-token"]')?.content ?? '';
  const headers: Record<string, string> = { 'x-csrf-token': token, 'x-requested-with': 'XMLHttpRequest', accept: 'application/json' };
  if (typeof page.props.board === 'string') headers['x-dashboard-board'] = page.props.board;
  return headers;
}

function pathOf(url: URL): string {
  return url.pathname + url.search;
}

function actionLocation(action: URL): string {
  const url = new URL(action);
  const key = [...url.searchParams.keys()].find((name) => name.startsWith('/'));
  if (key !== undefined) url.searchParams.delete(key);
  return pathOf(url);
}

function isJSON(response: Response): boolean {
  return response.headers.get('content-type')?.includes('application/json') === true;
}

function messageOf(body: unknown, fallback: string): string {
  const message = typeof body === 'object' && body !== null ? (body as Data).message : undefined;
  return typeof message === 'string' ? message : fallback;
}

function errorResult(status: number, message: string, location: string): ActionResult {
  return { type: 'error', status, error: { message }, location };
}

async function jsonResult(response: Response, location: string): Promise<ActionResult> {
  const body: unknown = await response.json();
  const data = (body ?? undefined) as Data | undefined;
  if (response.headers.get(RESULT_HEADER) === 'failure') return { type: 'failure', status: response.status, data, location };
  if (response.ok) return { type: 'success', status: response.status, data, location };
  return errorResult(response.status, messageOf(body, response.statusText), location);
}

async function textResult(response: Response, location: string): Promise<ActionResult> {
  const text = await response.text();
  if (response.ok && text === '') return { type: 'success', status: response.status, location };
  const status = response.ok ? SERVER_ERROR : response.status;
  return errorResult(status, text || response.statusText, location);
}

async function resultOf(response: Response, action: URL): Promise<ActionResult> {
  if (response.redirected) return { type: 'redirect', status: 303, location: pathOf(new URL(response.url)) };
  const location = actionLocation(action);
  return isJSON(response) ? jsonResult(response, location) : textResult(response, location);
}

async function post(action: URL, body: BodyInit, signal?: AbortSignal): Promise<ActionResult> {
  const response = await fetch(action, { method: 'POST', body, headers: csrfHeaders(), cache: 'no-store', signal });
  router.flushAll();
  if (response.ok) revision++;
  return resultOf(response, action);
}

function actionURL(action: URL | string): URL {
  return new URL(action, new URL(page.url, location.origin));
}

export function actionFetch(action: URL | string, body: FormData, signal?: AbortSignal): Promise<ActionResult> {
  return post(actionURL(action), body, signal);
}

function visit(url: string, options: { replace?: boolean } = {}): Promise<void> {
  return new Promise((resolve) => router.visit(url, { ...options, onFinish: () => resolve() }));
}

function showError(result: Extract<ActionResult, { type: 'error' }>): void {
  const error = { status: result.status ?? SERVER_ERROR, message: result.error.message };
  router.push({ component: 'Error', props: (props) => ({ ...props, error }) });
}

export async function applyAction(result: ActionResult): Promise<void> {
  if (result.type === 'redirect') return visit(result.location);
  if (result.type === 'error') return showError(result);
  actionForm.current = null;
  await tick();
  actionForm.current = result.data ?? null;
  actionForm.status = result.status;
}

function isCurrentLocation(destination: string): boolean {
  const target = new URL(destination, location.href);
  const current = new URL(location.href);
  target.searchParams.sort();
  current.searchParams.sort();
  return target.origin === current.origin && pathOf(target) === pathOf(current);
}

function destinationOf(result: ActionResult, navigate: boolean): string | undefined {
  return navigate && result.type !== 'redirect' ? result.location : undefined;
}

async function fallback(outcome: SubmitResult, options: UpdateOptions = {}): Promise<void> {
  const { result, formElement } = outcome;
  const refresh = options.refreshAll ?? options.invalidateAll ?? result.type === 'success';
  if (result.type === 'success' && options.reset !== false) HTMLFormElement.prototype.reset.call(formElement);
  const destination = destinationOf(result, options.navigate !== false);
  if (destination === undefined || isCurrentLocation(destination)) {
    if (refresh && result.type !== 'redirect') await reloadPage();
    return applyAction(result);
  }
  await visit(destination);
  await applyAction(result);
}

type Submitter = HTMLButtonElement | HTMLInputElement;

function submitterOf(event: SubmitEvent): Submitter | null {
  const submitter = event.submitter;
  return submitter instanceof HTMLButtonElement || submitter instanceof HTMLInputElement ? submitter : null;
}

const OVERRIDES = { method: 'formMethod', enctype: 'formEnctype' } as const;

function attribute(form: HTMLFormElement, submitter: Submitter | null, name: keyof typeof OVERRIDES): string {
  if (submitter?.hasAttribute(`form${name}`)) return submitter[OVERRIDES[name]];
  return (HTMLElement.prototype.cloneNode.call(form) as HTMLFormElement)[name];
}

function bodyOf(formData: FormData, enctype: string): BodyInit {
  return enctype === 'multipart/form-data' ? formData : new URLSearchParams(formData as unknown as Record<string, string>);
}

async function submitResult(action: URL, body: BodyInit, controller: AbortController): Promise<ActionResult | null> {
  try {
    return await post(action, body, controller.signal);
  } catch (error) {
    if ((error as { name?: string })?.name === 'AbortError') return null;
    return errorResult(SERVER_ERROR, error instanceof Error ? error.message : 'Internal Error', actionLocation(action));
  }
}

export function enhance<Success extends Data = Data, Failure extends Data = Data>(
  form: HTMLFormElement,
  submit: SubmitFunction<Success, Failure> = () => {}
) {
  async function deliver(
    input: SubmitInput,
    result: ActionResult,
    callback: Callback<Success, Failure> | void,
    active: ReturnType<typeof trackPage>
  ) {
    if (!(await active()) && !form.isConnected) return;
    const outcome: SubmitResult<Success, Failure> = {
      action: input.action,
      formData: input.formData,
      formElement: form,
      result: result as ActionResult<Success, Failure>,
      update: async (options) => {
        if (await active()) await fallback(outcome as SubmitResult, options);
      }
    };
    await (callback ? callback(outcome) : outcome.update());
  }

  async function onSubmit(event: SubmitEvent) {
    const submitter = submitterOf(event);
    if (attribute(form, submitter, 'method').toLowerCase() !== 'post') return;
    event.preventDefault();
    const action = actionURL(submitter?.getAttribute('formaction') ?? form.getAttribute('action') ?? '');
    const active = trackPage();
    const formData = new FormData(form, submitter);
    const controller = new AbortController();
    let cancelled = false;
    const input = { action, formData, formElement: form, controller, submitter, cancel: () => (cancelled = true) };
    const callback = await submit(input);
    if (cancelled) return;
    const result = await submitResult(action, bodyOf(formData, attribute(form, submitter, 'enctype')), controller);
    if (result) await deliver(input, result, callback, active);
  }

  form.addEventListener('submit', onSubmit);
  return {
    update(next: SubmitFunction<Success, Failure> = () => {}) { submit = next; },
    destroy: () => form.removeEventListener('submit', onSubmit)
  };
}

export function resetActionFormOnNavigate(): void {
  let previous = typeof location === 'undefined' ? '' : location.href;
  router.on('beforeUpdate', ({ detail: { page } }) => {
    page.rememberedState = { ...page.rememberedState, revision };
  });
  router.on('navigate', ({ detail }) => {
    if (detail.type === 'history' && (detail.page.rememberedState?.revision ?? 0) !== revision) router.reload({ fresh: true });
    if (location.href === previous) return;
    previous = location.href;
    actionForm.current = null;
    actionForm.status = null;
  });
}
