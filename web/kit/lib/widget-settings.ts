// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

export type FontStyle = {
  family: string;
  size: number;
  weight: number;
  color: string;
  stroke: number;
  strokeColor: string;
  shadow: number;
  shadowColor: string;
};

export const fontStyle: FontStyle = {
  family: 'System sans',
  size: 36,
  weight: 700,
  color: '#ffffff',
  stroke: 0,
  strokeColor: '#000000',
  shadow: 4,
  shadowColor: '#000000'
};

export type FieldFormat = 'text' | 'color' | 'list' | 'boolean' | 'number' | 'select';

export type SettingField = {
  key: string;
  type: FieldFormat;
  label?: string;
  options?: readonly string[];
  raw?: boolean;
  min?: number;
  max?: number;
  step?: number;
};

export const field = (key: string, type: FieldFormat, label?: string): SettingField => ({ key, type, label });
export const num = (key: string, range: [number, number], step = 1, label?: string): SettingField => ({
  key,
  label,
  type: 'number',
  min: range[0],
  max: range[1],
  step
});
export const choice = (key: string, options: readonly string[], raw = false): SettingField => ({
  key,
  type: 'select',
  options,
  raw
});
export const seconds = (key: string, min = 0, max = 300): SettingField => num(key, [min, max], 0.1);
