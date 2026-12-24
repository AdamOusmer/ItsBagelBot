// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

// The server keeps only the last value of a repeated multipart name unless the name ends in [].
export function listedFields(body: FormData): FormData {
  const listed = new FormData();
  for (const key of new Set(body.keys())) {
    const values = body.getAll(key);
    const name = values.length > 1 && !key.endsWith(']') ? `${key}[]` : key;
    for (const value of values) listed.append(name, value);
  }
  return listed;
}
