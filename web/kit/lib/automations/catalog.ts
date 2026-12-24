// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { COMPARE_OPS } from './compare';
import { eventKinds } from './event-kinds';
import {
  MAX_AGE_DAYS,
  MAX_COOLDOWN_SECONDS,
  MAX_LIGHTS_BRIGHTNESS,
  MAX_LIGHTS_HOLD_S,
  MAX_LIGHTS_KELVIN,
  MAX_LOGIN_TEMPLATE,
  MAX_MATH_EXPRESSION_RUNES,
  MAX_POINTS_AMOUNT,
  MAX_REWARD_COOLDOWN,
  MAX_TEMPLATE_LENGTH,
  MIN_LIGHTS_BRIGHTNESS,
  MIN_LIGHTS_KELVIN,
} from './limits';
import { CHAT_MODE_NAMES } from './stream-types';
import { LIGHTS_MODES, LIGHTS_PROVIDERS, TARGET_MODES, TEXT_OPS } from './types';
import { CMP_OPS, PERM_LEVELS, VAR_OPS } from './values';
export type FieldKind = 'text' | 'template' | 'login' | 'int' | 'number' | 'bool' | 'enum' | 'list' | 'actions' | 'condition' | 'branches' | 'map';

export interface FieldDef {
  name: string;
  kind: FieldKind;
  required?: boolean;
  min?: number;
  max?: number;
  step?: number;
  values?: readonly string[];
  labelKey: string;
}

export interface TypeDef {
  group: 'trigger' | 'condition' | 'action';
  type: string;
  supported: boolean;
  labelKey: string;
  fields: FieldDef[];
}

type FieldOpts = Partial<Omit<FieldDef, 'name' | 'kind' | 'labelKey'>>;

type FieldName = FieldDef['name'];

type TypeName = TypeDef['type'];

const f = (name: FieldName, kind: FieldKind, opts: FieldOpts = {}): FieldDef => ({
  name,
  kind,
  ...opts,
  labelKey: `automations.field.${name}`,
});

const def = (group: TypeDef['group'], type: TypeName, fields: FieldDef[] = [], supported = true): TypeDef => ({
  group,
  type,
  supported,
  labelKey: `automations.${group}.${type}`,
  fields,
});

const trigger = (type: TypeName, fields?: FieldDef[]) => def('trigger', type, fields);
const condition = (type: TypeName, fields?: FieldDef[]) => def('condition', type, fields);
const action = (type: TypeName, fields?: FieldDef[]) => def('action', type, fields);

const counterName = f('name', 'text', { required: true, min: 1, max: 64 });
const reasonOpt = f('reason', 'template', { max: 500 });
const loginReq = f('login', 'login', { required: true, min: 1, max: 100 });
const targetFields = [
  f('who', 'enum', { values: TARGET_MODES }),
  f('user_id', 'text'),
  f('login', 'login', { max: MAX_LOGIN_TEMPLATE }),
];
const textReq = f('text', 'template', { required: true, min: 1, max: 500 });
const op = f('op', 'enum', { required: true, values: CMP_OPS });
const listLogin = (name: FieldName) => f(name, 'list', { max: 100 });
const listUserId = (name: FieldName) => f(name, 'list', { max: 100 });
const listCategory = (name: FieldName) => f(name, 'list', { max: 50 });
const varScope = f('scope', 'enum', { required: true, values: ['channel', 'viewer'] });
const varName = f('name', 'text', { required: true, min: 1, max: 32 });
const saveAsReq = f('save_as', 'text', { required: true, min: 1, max: 32 });
const saveAsOpt = f('save_as', 'text', { max: 32 });

export const TRIGGER_TYPES: TypeDef[] = [
  trigger('command', [
    f('name', 'text', { required: true, min: 1, max: 200 }),
    f('aliases', 'list', { max: 10 }),
    f('match', 'enum', { values: ['start', 'exact', 'anywhere', 'regex'] }),
    f('case_sensitive', 'bool'),
    f('sources', 'list', { min: 1, max: 2, values: ['chat', 'sub_message'] }),
  ]),
  trigger('event', [
    f('kind', 'enum', { required: true, values: eventKinds().map((k) => k.kind) }),
    f('filters', 'map', { max: 10 }),
  ]),
  trigger('timer', [
    f('interval_s', 'int', { required: true, min: 60, max: 86400 }),
    f('random_jitter_s', 'int', { min: 0, max: 3600 }),
    f('min_chat_lines', 'int', { min: 0, max: 100 }),
    f('offline_ok', 'bool'),
  ]),
  trigger('countdown', [varName]),
  trigger('reward', [f('reward_id', 'text', { required: true, min: 1, max: 64 })]),
  trigger('manual'),
];

export const CONDITION_TYPES: TypeDef[] = [
  condition('perm', [f('level', 'enum', { required: true, values: PERM_LEVELS })]),
  condition('users', [listLogin('allow'), listLogin('deny'), listUserId('allow_ids'), listUserId('deny_ids')]),
  condition('live', [f('state', 'enum', { required: true, values: ['live', 'offline'] })]),
  condition('cooldown', [
    f('global_s', 'int', { min: 0, max: MAX_COOLDOWN_SECONDS }),
    f('user_s', 'int', { min: 0, max: MAX_COOLDOWN_SECONDS }),
    f('name', 'text', { max: 32 }),
    f('left_command', 'text', { max: 64 }),
    f('left_reply', 'template', { max: 500 }),
    f('ready_reply', 'template', { max: 500 }),
  ]),
  condition('chance', [f('percent', 'int', { required: true, min: 1, max: 100 })]),
  condition('counter', [counterName, op, f('value', 'int', { required: true })]),
  condition('points', [op, f('value', 'int', { required: true })]),
  condition('arg_regex', [f('pattern', 'text', { required: true, min: 1, max: 200 })]),
  condition('category', [listCategory('allow'), listCategory('deny')]),
  condition('compare', [
    f('left', 'template', { required: true, min: 1, max: 500 }),
    f('op', 'enum', { required: true, values: COMPARE_OPS }),
    f('right', 'template', { max: 500 }),
    f('ignore_case', 'bool'),
  ]),
  condition('var', [
    varScope,
    varName,
    f('op', 'enum', { required: true, values: VAR_OPS }),
    f('value', 'template', { max: 500 }),
  ]),
  condition('follow', [f('min_days', 'int', { min: 0, max: MAX_AGE_DAYS })]),
  condition('account_age', [f('min_days', 'int', { required: true, min: 1, max: MAX_AGE_DAYS })]),
];

export const ACTION_TYPES: TypeDef[] = [
  action('poll', [
    f('title', 'text', { required: true, min: 1, max: 60 }),
    f('choices', 'list', { required: true, min: 2, max: 5 }),
    f('seconds', 'int', { required: true, min: 15, max: 1800 }),
    f('points_per_vote', 'int', { min: 0, max: 1000000 }),
  ]),
  action('poll_end', [f('status', 'enum', { required: true, values: ['terminate', 'archive'] })]),
  action('prediction', [
    f('title', 'text', { required: true, min: 1, max: 45 }),
    f('outcomes', 'list', { required: true, min: 2, max: 10 }),
    f('seconds', 'int', { required: true, min: 1, max: 1800 }),
  ]),
  action('prediction_end', [
    f('status', 'enum', { required: true, values: ['lock', 'cancel', 'resolve'] }),
    f('winner', 'int', { min: 1, max: 10 }),
    f('outcome', 'template', { max: 100 }),
  ]),
  action('raid', [loginReq]),
  action('raid_cancel'),
  action('mod', [...targetFields, f('on', 'bool')]),
  action('vip', [...targetFields, f('on', 'bool')]),
  action('chat_mode', [
    f('mode', 'enum', { required: true, values: CHAT_MODE_NAMES }),
    f('on', 'bool'),
    f('value', 'int'),
  ]),
  action('clear_chat'),
  action('ad_snooze'),
  action('whisper', [loginReq, textReq]),
  action('unban_resolve', [
    f('status', 'enum', { required: true, values: ['approve', 'deny'] }),
    f('resolution', 'template', { max: 500 }),
  ]),
  action('branded_content', [f('on', 'bool')]),

  action('chat', [textReq]),
  action('pin', [textReq]),
  action('announce', [textReq, f('color', 'enum', { values: ['', 'primary', 'blue', 'green', 'orange', 'purple'] })]),
  action('speak', [textReq, f('voice', 'text', { max: 32 }), f('style', 'text', { max: 16 })]),
  action('reply', [textReq, f('thread', 'bool')]),
  action('timeout', [...targetFields, f('seconds', 'int', { required: true, min: 1, max: 1209600 }), reasonOpt]),
  action('ban', [...targetFields, reasonOpt]),
  action('unban', [...targetFields]),
  action('delete_message'),
  action('warn', [loginReq, f('reason', 'template', { required: true, min: 1, max: 500 })]),
  action('shield', [f('on', 'bool')]),
  action('shoutout', [loginReq]),
  action('clip', [
    f('title', 'template', { max: 100 }),
    f('seconds', 'number', { min: 5, max: 60, step: 0.1 }),
    f('reply', 'template', { max: MAX_TEMPLATE_LENGTH }),
    f('quiet', 'bool'),
  ]),
  action('marker', [f('description', 'template', { max: 140 }), f('quiet', 'bool')]),
  action('set_title', [f('title', 'template', { required: true, min: 1, max: 140 })]),
  action('set_game', [f('game', 'template', { required: true, min: 1, max: 100 })]),
  action('set_tags', [f('tags', 'template', { required: true, min: 1, max: 500 })]),
  action('commercial', [f('seconds', 'enum', { required: true, values: ['30', '60', '90', '120', '150', '180'] }), f('quiet', 'bool')]),
  action('points_add', [...targetFields, f('amount', 'int', { required: true, min: -MAX_POINTS_AMOUNT, max: MAX_POINTS_AMOUNT })]),
  action('points_set', [...targetFields, f('amount', 'int', { required: true, min: 0, max: 1000000000 })]),
  action('counter_add', [counterName, f('amount', 'int', { required: true, min: -1000000, max: 1000000 })]),
  action('counter_set', [counterName, f('value', 'int', { required: true })]),
  action('redemption', [f('status', 'enum', { required: true, values: ['fulfill', 'cancel'] })]),
  action('delay', [f('ms', 'int', { required: true, min: 1, max: 60000 })]),
  action('random_pick', [f('branches', 'branches', { required: true, min: 2, max: 5 })]),
  action('parallel', [f('branches', 'branches', { required: true, min: 2, max: 10 })]),
  action('run', [f('automation_id', 'text', { required: true, min: 1, max: 64 })]),
  action('if', [
    f('condition', 'condition', { required: true }),
    f('then', 'actions'),
    f('else', 'actions'),
  ]),
  action('http_post', [
    f('url', 'template', { required: true, min: 1, max: 512 }),
    f('body', 'template', { max: 2000 }),
    saveAsOpt,
    f('on_ok', 'actions'),
    f('on_failure', 'actions'),
  ]),
  action('http_get', [
    f('url', 'template', { required: true, min: 1, max: 512 }),
    f('json_path', 'list', { max: 8 }),
    saveAsOpt,
    f('on_ok', 'actions'),
    f('on_failure', 'actions'),
  ]),
  action('var_set', [varScope, varName, f('value', 'template', { max: 500 })]),
  action('var_add', [varScope, varName, f('amount', 'int', { required: true })]),
  action('var_delete', [varScope, varName]),
  action('text', [
    f('op', 'enum', { required: true, values: TEXT_OPS }),
    f('input', 'template', { max: 500 }),
    f('arg1', 'template', { max: 500 }),
    f('arg2', 'template', { max: 500 }),
    saveAsReq,
  ]),
  action('math', [f('expression', 'template', { required: true, min: 1, max: MAX_MATH_EXPRESSION_RUNES }), saveAsReq]),
  action('loop', [f('times', 'template', { required: true, min: 1, max: 500 }), f('actions', 'actions')]),
  action('reward_update', [
    f('reward_id', 'text', { required: true, min: 1, max: 64 }),
    f('enabled', 'bool'),
    f('cost', 'int', { min: 1, max: 10000000 }),
    f('reset_on_stream_end', 'bool'),
    f('paused', 'bool'),
    f('cooldown_s', 'int', { min: 0, max: MAX_REWARD_COOLDOWN }),
  ]),
  action('lights', [
    f('provider', 'enum', { values: LIGHTS_PROVIDERS }),
    f('device', 'text', { required: true, min: 1, max: 64 }),
    f('sku', 'text', { required: true, min: 1, max: 32 }),
    f('device_name', 'text', { max: 100 }),
    f('extra_lights', 'list', { max: 31 }),
    f('mode', 'enum', { values: LIGHTS_MODES }),
    f('color', 'text', { min: 7, max: 7 }),
    f('scene_id', 'text', { max: 100 }),
    f('scene_name', 'text', { max: 100 }),
    f('scene_type', 'text', { min: 1, max: 64 }),
    f('scene_instance', 'text', { min: 1, max: 64 }),
    f('scene_value', 'text', { min: 1, max: 200 }),
    f('any_time', 'bool'),
    f('kelvin', 'int', { min: MIN_LIGHTS_KELVIN, max: MAX_LIGHTS_KELVIN }),
    f('brightness', 'int', { min: MIN_LIGHTS_BRIGHTNESS, max: MAX_LIGHTS_BRIGHTNESS }),
    f('hold_s', 'int', { min: 0, max: MAX_LIGHTS_HOLD_S }),
  ]),
  action('stop'),
  action('countdown_start', [varName, f('seconds', 'int', { required: true, min: 1, max: MAX_COOLDOWN_SECONDS }), f('left_command', 'text', { max: 64 }), f('left_reply', 'text', { max: MAX_TEMPLATE_LENGTH }), f('ready_reply', 'text', { max: MAX_TEMPLATE_LENGTH })]),
  action('countdown_add', [varName, f('seconds', 'int', { required: true, min: 1, max: MAX_COOLDOWN_SECONDS }), f('per', 'int', { min: 0 })]),
  action('cooldown_add', [
    f('name', 'text', { required: true, min: 1, max: 32 }),
    f('seconds', 'int', { required: true, min: 1, max: MAX_COOLDOWN_SECONDS }),
    f('per', 'int', { min: 0 }),
  ]),
  action('points_spend', [
    f('amount', 'int', { required: true, min: 1, max: MAX_POINTS_AMOUNT }),
    f('on_ok', 'actions'),
    f('on_failure', 'actions'),
  ]),
  action('countdown_stop', [varName]),
  action('cooldown_reset', [varName]),
];
