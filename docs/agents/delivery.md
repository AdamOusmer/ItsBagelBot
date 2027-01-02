<!-- Copyright (c) 2026 Adam Ousmer. All rights reserved.
     Proprietary. No license granted. See ../../LICENSE.md. -->
# Review and delivery

- Ship only the task's own changes. Before merging, check `git rev-list --count origin/main..<branch>` and `git diff --stat origin/main...<branch>`, and report anything not written for the task.
- When opening or updating a PR, resolve CodeScene findings introduced or exposed by the change. Before merging, check the latest CodeScene results, fix outstanding findings, and rerun the check until it passes. If the check is unavailable, report that limitation; do not claim it passed.
- CodeScene is the only required check, so a green CodeScene alone does not make a PR safe to merge. Wait for every check (`gh pr checks <n> --watch`). Before enabling auto-merge on a PR that touches shared UI or adds a `main.go`, run `npm run build` in `web/dashboard` and `web/admin`, plus `go test ./deploy/...`.
- Stacked PRs merge one at a time from the bottom. CodeScene runs only on PRs based on `main`, so an atomic stack merge fails. After each merge, confirm `origin/main` moved, retarget the next PR to `main`, wait for its checks, then merge it. Never chain ref moves after a rebase in one command.
- After confirming a PR has merged, delete its remote and local feature branches and clean up its task worktree. Preserve uncommitted or unrelated work; never force-delete it. Use the worktree management tools to archive tool-managed worktrees. Never delete the primary checkout or default branch.

## CodeScene

- Fix every finding, including advisory and test-file ones. Never use the suppress links.
- Reproduce locally before pushing: `git fetch`, then `zsh -lic 'CS_DISABLE_VERSION_CHECK=1 cs delta origin/main'` until it reports no issues. Local runs can miss findings, so also grep touched files for conditionals with two or more logical operators.
- Limits that bite: cyclomatic complexity 9 is flagged, so aim for 8 or less; at most 2 branches in a conditional inside `if`/`for` (extract a named predicate); no nested conditional blocks (Bumpy Road); at most 4 function parameters; at most 39% of a file's function arguments may be `string` (use named string types or methods); 4 or more consecutive assertions form a Large Assertion Block.
- Code Duplication flags sibling functions with the same shape. Merge them into one body or one table-driven test; a shared helper with parallel callers still fails.
- Findings surface one at a time per file. Fix the whole touched file in one push. Touching a file rescores all of it, so an old violation becomes your finding.
