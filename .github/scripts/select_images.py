#!/usr/bin/env python3
# Copyright (c) 2026 Adam Ousmer. All rights reserved.
# Proprietary. No license granted. See LICENSE.md.
"""Select the production images a change can affect, for publish-images.yml."""

import argparse
import json
import os
import re
import subprocess
import sys
from fnmatch import fnmatchcase
from pathlib import Path, PurePosixPath

# Production services only: a load rig or benchmark listed here would be published and signed like one.
GO_SERVICES = {
    "admin": ("app/db/admin", "ItsBagelBot administration data service"),
    "commands": ("app/db/commands", "ItsBagelBot commands data service"),
    "loyalty": ("app/db/loyalty", "ItsBagelBot loyalty data service"),
    "modules": ("app/db/modules", "ItsBagelBot modules data service"),
    "notifications": ("app/db/notifications", "ItsBagelBot notifications data service"),
    "overlays": ("app/db/overlays", "ItsBagelBot overlays data service"),
    "outgress": ("app/twitch/outgress", "ItsBagelBot Twitch egress service"),
    "projector": ("app/projector", "ItsBagelBot settings projection service"),
    "transactions": ("app/db/transactions", "ItsBagelBot transactions data service"),
    "users": ("app/db/users", "ItsBagelBot users data service"),
    "sesame": ("app/twitch/sesame", "ItsBagelBot Twitch event worker (sesame)"),
    "gossip": ("app/gossip", "ItsBagelBot external API gossip service"),
}

STANDALONE = {
    "warp": {
        "containerfile": "app/warp/Containerfile",
        "description": "Cloudflare WARP client for the gossip untrusted-egress sidecar",
    },
    "twitch-ingress": {
        "containerfile": "app/twitch/ingress/Containerfile",
        "description": "ItsBagelBot Twitch ingress service",
    },
    "controls-gateway": {
        "containerfile": "app/controls/gateway/Containerfile",
        "description": "ItsBagelBot TTS overlay gateway",
    },
    "console-dashboard": {
        "containerfile": "web/dashboard/Containerfile",
        "ignorefile": "web/dashboard/Containerfile.ignore",
        "go_module": "web/dashboard",
        "description": "ItsBagelBot console dashboard (Go, Inertia)",
    },
    "console-admin": {
        "containerfile": "web/admin/Containerfile",
        "ignorefile": "web/admin/Containerfile.ignore",
        "go_module": "web/admin",
        "description": "ItsBagelBot console admin (Go, Inertia)",
    },
}

ALL = [*GO_SERVICES, *STANDALONE]
CONSOLES = ["console-dashboard", "console-admin"]
ELIXIR = ["twitch-ingress", "controls-gateway"]

# First match wins.
RULES = [
    (".github/workflows/publish-images.yml", ALL),
    (".github/scripts/select_images.py", ALL),
    (".github/actions/image-go-cache/*", [*GO_SERVICES, *CONSOLES]),
    ("pkg/elixir/nats/*", ELIXIR),
    ("pkg/elixir/new_relic/*", ELIXIR),
    ("pkg/elixir/cache/*", ELIXIR),
    ("pkg/elixir/cowboy/*", ELIXIR),
    ("pkg/elixir/startup/*", ELIXIR),
    ("pkg/elixir/valkey/*", ["twitch-ingress"]),
    ("pkg/elixir/websocket/*", ["twitch-ingress"]),
    ("pkg/elixir/sift/*", ["twitch-ingress"]),
    ("pkg/elixir/*", []),
    (".containerignore", list(GO_SERVICES)),
    ("app/Containerfile", list(GO_SERVICES)),
    ("go.mod", [*GO_SERVICES, *CONSOLES]),
    ("go.sum", [*GO_SERVICES, *CONSOLES]),
    # The consoles also read the locale catalogs from disk at run time.
    ("locales/manifest.json", CONSOLES),
    ("locales/*/chat/*", CONSOLES),
    ("locales/*/console/*", CONSOLES),
    ("app/twitch/ingress/*", ["twitch-ingress"]),
    ("app/controls/gateway/*", ["controls-gateway"]),
    ("app/warp/*", ["warp"]),
    ("overlays/*", ["controls-gateway", "console-dashboard"]),
    ("brand/motion/gif/symbol/*-256.gif", ["controls-gateway", "console-dashboard"]),
    ("brand/symbols.go", ["console-dashboard"]),
    ("ui/*", CONSOLES),
    ("web/console/*", CONSOLES),
    ("web/kit/*", CONSOLES),
    ("web/tsconfig.base.json", CONSOLES),
    ("web/sorted-readdir.mjs", CONSOLES),
    ("web/dashboard/*", ["console-dashboard"]),
    ("web/admin/*", ["console-admin"]),
]

SHARED_GO = re.compile(r"^(pkg/(?!elixir/)|internal/|locales/(embed\.go|manifest\.json|[^/]+/chat/))")
NEVER_SHIPPED = re.compile(r"(_test\.go|(^|/)(context|README)\.md)$")

GO_LIST = (
    "{{if .Module}}{{$d := .Dir}}{{$d}}/\n"
    "{{range .GoFiles}}{{$d}}/{{.}}\n{{end}}"
    "{{range .CgoFiles}}{{$d}}/{{.}}\n{{end}}"
    "{{range .EmbedFiles}}{{$d}}/{{.}}\n{{end}}{{end}}"
)


def images_for(path):
    if NEVER_SHIPPED.search(path):
        return []
    for name, (package, _) in GO_SERVICES.items():
        if path.startswith(package + "/"):
            return [name]
    return next((images for pattern, images in RULES if fnmatchcase(path, pattern)), [])


def shared_go(paths):
    return [p for p in paths if SHARED_GO.match(p) and not NEVER_SHIPPED.search(p)]


def go_sources(module_dir, package):
    """Files and package directories (with a trailing slash) the binary is built from."""
    out = subprocess.run(
        ["go", "list", "-deps", "-f", GO_LIST, package],
        cwd=module_dir, check=True, stdout=subprocess.PIPE, text=True,
        env={**os.environ, "GOOS": "linux", "CGO_ENABLED": "1" if module_dir == "web/dashboard" else "0"},
    ).stdout
    root = f"{Path.cwd()}/"
    return {line.removeprefix(root) for line in out.splitlines() if line.startswith(root)}


def importers(paths, sources=go_sources):
    """Images whose binary compiles or embeds a shared file.

    A .go file also matches by directory, so a file added to or deleted from an
    imported package counts.
    """
    keys = set(paths) | {f"{PurePosixPath(p).parent}/" for p in paths if p.endswith(".go")}
    targets = {name: (".", f"./{package}") for name, (package, _) in GO_SERVICES.items()}
    targets |= {name: (STANDALONE[name]["go_module"], ".") for name in CONSOLES}
    return [name for name, target in targets.items() if keys & sources(*target)]


def select(paths, sources=go_sources):
    chosen = {image for path in paths for image in images_for(path)}
    shared = shared_go(paths)
    if shared:
        chosen.update(importers(shared, sources))
    return [image for image in ALL if image in chosen]


def plan(images):
    go = [i for i in images if i in GO_SERVICES]
    return {
        "has-changes": json.dumps(bool(images)),
        "has-go": json.dumps(bool(go)),
        "has-standalone": json.dumps(len(go) < len(images)),
        "go-packages": " ".join(f"./{GO_SERVICES[i][0]}" for i in go),
        "go-images": "\n".join(f"{i}\t{GO_SERVICES[i][1]}" for i in go),
        "standalone": json.dumps([{"image": i, **STANDALONE[i]} for i in images if i in STANDALONE]),
        "images": json.dumps(images),
    }


def write_outputs(values, stream):
    for key, value in values.items():
        stream.write(f"{key}<<PLAN_EOF\n{value}\nPLAN_EOF\n")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    source = parser.add_mutually_exclusive_group(required=True)
    source.add_argument("--changed", type=Path, help="file listing one changed path per line")
    source.add_argument("--image", choices=["all", *ALL])
    parser.add_argument("--needs-go", action="store_true", help="only report whether go list will be needed")
    args = parser.parse_args()

    paths = args.changed.read_text().splitlines() if args.changed else []
    if args.needs_go:
        print(json.dumps(bool(shared_go(paths))))
        return
    if args.image:
        images = ALL if args.image == "all" else [args.image]
    else:
        images = select(paths)
    print(f"Selected images: {', '.join(images) or 'none'}", file=sys.stderr)
    write_outputs(plan(images), sys.stdout)


if __name__ == "__main__":
    main()
