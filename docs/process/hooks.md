# Hooks (change card `hooks`)

> status: current since OpenSpec removal stage 5 (2026-11-04): changecheck and `openspec/` are gone; the pre-push hook and `tools/install-hooks.sh` were deleted 2026-12-03 (see below). Current truth: docs/decisions.md.

Tags: V = run in the hooks branch (hook fed sample stdin, fake `go` shim for the failing case, `jq empty`, timing), S = Claude Code docs knowledge, U = not tested.

## pre-commit (card checks, current)
`tools/install-hooks.sh` now installs a single pre-commit hook (shared by all worktrees, `.git/hooks/pre-commit`) that runs `tools/precommit-cards.sh --staged` (card checks, ownscheck, leakcheck on the index; about 5 s). Skip once with `SKIP_CARD_CHECKS=1 git commit ...`; remove with `tools/install-hooks.sh --remove`. The paragraphs below about `core.hooksPath` and the pre-push hook are the older, removed behaviour.

## Historical (pre-push, removed 2026-12-03): install, bypass, remove
- Install: `tools/install-hooks.sh` sets `core.hooksPath=tools/hooks` in the shared `.git/config`, so the main clone and every worktree use it (relative path: each worktree runs its own checkout of the hooks). It does not touch `~/.gitconfig`.
- Bypass one push: `D2_SKIP_HOOKS=1` before the push command (prints a loud note). Agents never push; the merge queue worker pushes main (ops repo docs/merging.md). Do not use `--no-verify`.
- Remove: `tools/install-hooks.sh --remove` (unsets `core.hooksPath`).

## pre-push (dropped from the docs 2026-12-03)
The pre-push hook was warn-only and ran on a path agents never use (agents do not push). The merge queue runs the failing form of every check; agents run `tools/preflight-local.sh` (AGENTS.md). The hook files and `tools/install-hooks.sh` were deleted 2026-12-03 (owner decision); the install/bypass/remove notes above are historical.

## Session brief (`tools/session-brief.sh`)
POSIX sh, about 7 ms (V, `time`), no network, no go. Prints `needs you: N (now: ids)` from `docs/needs-you.md`. Wired in `.claude/settings.json` (private overlay, `tools/ops.sh link` links it from the ops repo) as the `SessionStart` command hook (`$CLAUDE_PROJECT_DIR`). SessionStart stdout is added to the session context (S); whether the user also sees it in the UI is U. Remove the hook by deleting the `hooks` key of `.claude/settings.json`.
