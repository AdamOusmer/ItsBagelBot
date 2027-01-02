// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { expect, test } from 'bun:test';
import { MAX_REWARD_COOLDOWN, MAX_REWARD_COST, MAX_REWARD_PROMPT, MAX_REWARD_TITLE } from './automations/limits';
import { COMMAND_ALIASES_MAX } from './engine/commands-validate';
import { COUNTER_NAME_MAX, QUOTE_TEXT_MAX } from './validation';

const PINS = [
  { file: 'pkg/importer/validate.go', name: 'maxCommandAliases', value: COMMAND_ALIASES_MAX },
  { file: 'pkg/importer/validate.go', name: 'maxQuoteTextLen', value: QUOTE_TEXT_MAX },
  { file: 'app/db/modules/repository/quotes.go', name: 'QuoteTextMaxLen', value: QUOTE_TEXT_MAX },
  { file: 'web/dashboard/services/channelpoints_fields.go', name: 'RewardTitleMax', value: MAX_REWARD_TITLE },
  { file: 'web/dashboard/services/channelpoints_fields.go', name: 'RewardCostMax', value: MAX_REWARD_COST },
  { file: 'web/dashboard/services/channelpoints_fields.go', name: 'RewardCooldownMax', value: MAX_REWARD_COOLDOWN },
  { file: 'web/console/kit/jstext.go', name: 'counterNameUnits', value: COUNTER_NAME_MAX },
  { file: 'web/dashboard/handlers/channelpoints/form.go', name: 'promptMax', value: MAX_REWARD_PROMPT }
];

test.each(PINS)('$name in $file matches the TS limit', async ({ file, name, value }) => {
  const source = await Bun.file(new URL(`../../../${file}`, import.meta.url)).text();
  const declared = source.match(new RegExp(`^\\s*(?:const )?${name}\\s*=\\s*([0-9_]+)$`, 'm'))?.[1];
  expect(Number(declared?.replaceAll('_', ''))).toBe(value);
});
