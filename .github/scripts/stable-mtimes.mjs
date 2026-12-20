// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { spawnSync } from 'node:child_process'
import { lutimesSync } from 'node:fs'

const { stdout, status, error } = spawnSync('git', ['ls-tree', '-rtz', 'HEAD'], {
  maxBuffer: Infinity,
  stdio: ['ignore', 'pipe', 'inherit'],
})
if (error) throw error
if (status !== 0) process.exit(status ?? 1)

let start = 0
while (start < stdout.length) {
  const tab = stdout.indexOf(9, start)
  const end = stdout.indexOf(0, tab)
  const hash = stdout.toString('ascii', start, tab).split(' ')[2]
  const stamp = 1_000_000_000 + Number.parseInt(hash.slice(0, 12), 16) / 1_000_000
  lutimesSync(stdout.subarray(tab + 1, end), stamp, stamp)
  start = end + 1
}
