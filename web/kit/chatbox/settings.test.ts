// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { expect, test } from 'bun:test';
import { readFileSync } from 'node:fs';
import { chatAppearance, chatFields, completeSettings, resetChatAppearance, typography } from '../lib/chatbox';
import type { SettingField } from '../lib/widget-settings';

type Rule = SettingField & { fields?: Rule[] };
const table = new URL('../../../internal/domain/overlays/testdata/widget-settings.json', import.meta.url);
const rules: Rule[] = JSON.parse(readFileSync(table, 'utf8')).kinds.chatbox.fields;
const fontRules = rules.find((rule) => rule.key === 'style')!.fields!;

test.each([
  { group: 'messages', controls: [...chatFields, ...chatAppearance], rules },
  { group: 'typography', controls: typography, rules: fontRules }
])('matches the saved chatbox $group contract', ({ controls, rules }) => {
  for (const control of controls) {
    const rule = rules.find((item) => item.key === control.key)!;
    const type = control.key === 'family' ? 'family' : control.type;
    expect(rule.type).toBe(type);
    if (type === 'select') expect(rule.options).toEqual(control.options);
    if (type === 'number') expect([rule.min ?? 0, rule.max]).toEqual([control.min, control.max]);
  }
});

test('resetting chat appearance preserves moderation and the saved settings', () => {
  const saved = { theme: 'studio', moderationDelay: 2.5, style: { size: 28 } };
  const draft = resetChatAppearance(completeSettings(saved));
  expect(draft).toMatchObject({ theme: 'clean', moderationDelay: 2.5, style: { size: 28 } });
  expect(saved.theme).toBe('studio');
});
