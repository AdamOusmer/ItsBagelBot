// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

export const CMP_OPS: readonly string[] = ['eq', 'ne', 'gt', 'gte', 'lt', 'lte'];
export const VAR_OPS_WITH_VALUE: readonly string[] = [...CMP_OPS, 'contains', 'starts'];
export const VAR_OPS: readonly string[] = [...VAR_OPS_WITH_VALUE, 'exists', 'not_exists'];
