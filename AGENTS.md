<!-- Copyright (c) 2026 Adam Ousmer. All rights reserved.
     Proprietary. No license granted. See LICENSE.md. -->
# Agent instructions

This repository is public. Keep operator runbooks, host scripts, benchmark results and competitor product names out of every tracked file, commit message and branch name.

## Find the owner

- For questions, start with the named path or symbol. If ownership is unclear, search `rg -i 'topic' CONTEXT-MAP.md`. Use the matching guide's headings to find entry points, pitfalls and checks. Look up individual terms in `CONTEXT.md` as needed.
- Search within the owner first. Use `rg -l` for broad matches, then read the relevant lines and callers. Follow contracts across boundaries when behavior depends on them. Verify against source.
- Reuse findings while inputs are unchanged. Save noisy logs outside the tree, preserve exit codes and inspect failures. For handoffs record the revision, decisions, files, checks and remaining work.

## Working safely

- Start each task in its own worktree cut from a fresh `origin/main`: `git worktree add .claude/worktrees/<type>+<name> -b <type>/<name> origin/main`. Branch from an unmerged PR only when the work depends on it. A fresh worktree needs `bun install` in `web`, then in `ui`, and `npm ci` in `web/dashboard` and `web/admin`.
- Never edit in another session's worktree or PR branch, and never use `git stash`. The stash is shared across worktrees. For a baseline, add a throwaway worktree of `origin/main`.
- Back claims with the code on `origin/main` and with real runs. Cite `file:line`.
- Work from another model or agent gets a full diff review against this file before it merges, never a read of its summary and checks alone. Green CI and CodeScene prove the gates, not the design. Report only checks you ran, with the command.
- Stage explicit paths. A single-package `go build` writes a binary into the current directory, so compile-check with `go build -o /dev/null ./app/<svc>/` or `go vet`.
- Never create or rename a branch with the `codex/` prefix. Use a task-appropriate conventional prefix such as `fix/`, `feature/`, `chore/`, `refactor/`, `docs/`, `test/`, or `perf/`, unless the user explicitly requests a branch name.

## Required rules by task

Read each applicable guide before that step, including when scope expands. These rules have the same authority as this file. Check nested `AGENTS.md` files along affected paths, including when starting at the root.

- For code and tests use [implementation and tests](docs/agents/code.md). For UI, copy or translations also use [interface and locales](docs/agents/ui.md).
- For builds, new packages, build inputs, infrastructure or deployment use [builds and deployments](docs/agents/build.md).
- Before pushing, reviewing, opening or updating a PR, merging or cleaning up use [review and delivery](docs/agents/delivery.md). Fix every CodeScene finding and wait for all checks before merging.
