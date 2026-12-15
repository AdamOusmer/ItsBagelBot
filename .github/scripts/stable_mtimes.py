#!/usr/bin/env python3
# Copyright (c) 2026 Adam Ousmer. All rights reserved.
# Proprietary. No license granted. See LICENSE.md.
"""Derive every checked-out path's mtime from its git object id.

Go's test cache identifies the files a test reads by size and mtime. A checkout
stamps them all with the current time, so those tests re-ran on every commit.
"""

import os
import subprocess

BASE_NS = 1_000_000_000 * 10**9


def mtime_ns(object_id):
    return BASE_NS + int(object_id[:14], 16)


def main():
    listing = subprocess.run(
        ["git", "ls-tree", "-r", "-t", "-z", "HEAD"], check=True, stdout=subprocess.PIPE
    ).stdout
    entries = [entry.split(b"\t", 1) for entry in listing.split(b"\0") if entry]
    for meta, path in entries:
        stamp = mtime_ns(meta.split()[2].decode())
        os.utime(path, ns=(stamp, stamp), follow_symlinks=False)
    print(f"Stamped {len(entries)} paths")


if __name__ == "__main__":
    main()
