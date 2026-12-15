#!/usr/bin/env python3
# Copyright (c) 2026 Adam Ousmer. All rights reserved.
# Proprietary. No license granted. See LICENSE.md.

import re
import unittest
from pathlib import Path

import select_images

ROOT = Path(__file__).resolve().parents[2]


def fake_sources(module_dir, package):
    built_from = {
        "./app/db/users": {"internal/utils/", "internal/utils/id.go", "locales/en/chat/main.json"},
        "./app/projector": {"internal/projection/", "internal/projection/feed.go"},
    }
    if module_dir == "web/admin":
        return {"internal/utils/", "internal/utils/id.go"}
    return built_from.get(package, set())


class Selection(unittest.TestCase):
    CASES = {
        "service source": (["app/db/users/main.go"], ["users"]),
        "service embed": (["app/db/transactions/mail/assets/premium-256.png"], ["transactions"]),
        "service tests and notes": (["app/db/users/main_test.go", "app/db/users/context.md"], []),
        "shared file reaches importers only": (["internal/utils/id.go"], ["users", "console-admin"]),
        "deleted shared file matches by package": (["internal/projection/gone.go"], ["projector"]),
        "shared test": (["internal/utils/id_test.go"], []),
        "chat catalog": (["locales/en/chat/main.json"], ["users", "console-dashboard", "console-admin"]),
        "website catalog": (["locales/en/website/home.json"], []),
        "shared Elixir": (["pkg/elixir/nats/lib/nats.ex"], ["twitch-ingress", "controls-gateway"]),
        "ingress-only Elixir": (["pkg/elixir/sift/lib/sift.ex"], ["twitch-ingress"]),
        "overlay page": (["overlays/kinds/chatbox/page.js"], ["controls-gateway", "console-dashboard"]),
        "deploy and docs": (["deploy/k8s/users.yaml", "docs/agents/build.md"], []),
        "unrelated app": (["app/release/main.go"], []),
        "workflow": ([".github/workflows/publish-images.yml"], select_images.ALL),
    }

    def test_cases(self):
        for name, (paths, want) in self.CASES.items():
            with self.subTest(name):
                self.assertEqual(select_images.select(paths, fake_sources), want)

    def test_shared_go_needs_the_toolchain(self):
        self.assertTrue(select_images.shared_go(["pkg/bus/bus.go"]))
        self.assertFalse(select_images.shared_go(["pkg/elixir/nats/mix.exs", "pkg/bus/bus_test.go"]))


class Containerfiles(unittest.TestCase):
    def test_go_targets_match_the_service_table(self):
        text = (ROOT / "app/Containerfile").read_text()
        targets = set(re.findall(r"^FROM runtime AS (\S+)$", text, re.M))
        packages = set(re.search(r'^ARG SERVICES="([^"]+)"$', text, re.M)[1].split())
        self.assertEqual(targets, set(select_images.GO_SERVICES))
        self.assertEqual(packages, {f"./{package}" for package, _ in select_images.GO_SERVICES.values()})

    def test_standalone_files_exist(self):
        for name, image in select_images.STANDALONE.items():
            for key in ("containerfile", "ignorefile"):
                if key in image:
                    with self.subTest(f"{name} {key}"):
                        self.assertTrue((ROOT / image[key]).is_file())


if __name__ == "__main__":
    unittest.main()
