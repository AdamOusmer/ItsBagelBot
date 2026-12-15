<!-- Copyright (c) 2026 Adam Ousmer. All rights reserved.
     Proprietary. No license granted. See ../../LICENSE.md. -->
# Builds and deployments

- Use podman, never Docker. Say ARM and Intel, never amd64, and never cross-build under emulation.
- Root-module Go services build from one `app/Containerfile`, one target per service. A new service needs its package in `SERVICES`, its own target there, and an entry in `.github/scripts/select_images.py`; `.github/scripts/test_select_images.py` fails when they disagree.
- PRs skip image builds unless they change a Containerfile, an ignore file or the publish tooling (the `paths` list in `publish-images.yml`). Otherwise the first image build happens on `main`, so build locally when a console starts reading a new root-level path.
- Committed Ent clients are compiled as they are. Regenerate them after a schema change; the Go Test Pipeline fails when they are stale.
- `web/dashboard/Containerfile.ignore` and `web/admin/Containerfile.ignore` are allowlists. A new root-level directory the web build reads needs its own `!dir` line in both.
- First-party images in `deploy/k8s` are pinned as `tag@sha256:<index digest>` (`deploy/k8s/image_pins_test.go`).
- Every live change is merged on git before it is applied, and images come only from git-built artifacts. Deploy only the requested service; never apply a whole directory or bump an unrelated pin from `main`.
