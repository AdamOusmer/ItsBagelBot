<!-- Copyright (c) 2026 Adam Ousmer. All rights reserved.
     Proprietary. No license granted. See ../../LICENSE.md. -->
# Builds and deployments

- Use podman, never Docker. Say ARM and Intel, never amd64, and never cross-build under emulation.
- Go service Containerfiles copy `internal/` directories one by one. A new internal package needs a `COPY` line in every importing service's Containerfile.
- `web/dashboard/Containerfile.ignore` and `web/admin/Containerfile.ignore` are allowlists. A new root-level directory the web build reads needs its own `!dir` line in both.
- First-party images in `deploy/k8s` are pinned as `tag@sha256:<index digest>` (`deploy/k8s/image_pins_test.go`).
- Every live change is merged on git before it is applied, and images come only from git-built artifacts. Deploy only the requested service; never apply a whole directory or bump an unrelated pin from `main`.
