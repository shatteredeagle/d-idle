# GitHub cleanup of open PRs and issues (2026-12-09)

> status: record of a user-authorized cleanup of the public repo (decision: close stale items, merge what can be merged). Tags: V = checked this run (how stated).

## Pull requests (both by one community contributor, docs plus a Python oracle script each)

| Item | Decision | Evidence |
|---|---|---|
| #27 TICKMVM run (`docs/research/tickcpp-mvm-run.md`, `tools/emu/tickcpp_mvm.py`) | NOT MERGED, held for the maintainer | V: CI green (checks, crossbuild, test); `git merge-tree` against main clean; `go run ./cmd/leakcheck -mode fail` 0 hits; `tools/ci/check.sh --hygiene-only` ok (gamecode guard ok); commits carry the contributor's own identity and an `Agent:` trailer; doc header has an Author line. Delivers what issue #26 asks. It also adds a Python script (code), so the "docs-only merge" rule of this cleanup stopped the merge. |
| #28 PLAYERDIFF D4/D5/D6 (`docs/research/playerdef-diff-resist-dr.md`, `tools/emu/playerdef_resist_dr.py`) | NOT MERGED, held for the maintainer | V: same checks, same result. Extends `docs/research/playerdef-diff-20261104.md` (D1, D7 run there; D4 to D6 were listed open); D2 block recovery stays open per the PR. Does not duplicate or contradict existing traces. |

Not verified: the reported differentials were not re-run (needs the contributor's game install); the reproduce commands are in each doc.

## Issues

| Issue | Decision | Evidence and posted comment |
|---|---|---|
| #18 SKIAS | CLOSED as resolved | `docs/research/skiasgame2-trace.md` runs game.exe's attack rate against d2d (198,988 plus 81 cases, 0 mismatches). https://github.com/shatteredeagle/d-idle/issues/18 closing comment: "Closing as resolved: game.exe's attack rate was run natively against d2d's attack_speed and attack_ticks (198,988 plus 81 cases, 0 mismatches) in docs/research/skiasgame2-trace.md ... Reopen if you need the class-generic breakpoint tables written up as docs/research/sk-attack-speed-trace.md." |
| #20 SKZEROHIT | OPEN, status comment | static answer exists; the native run (`sk-zero-hit-run-trace.md`) does not. https://github.com/shatteredeagle/d-idle/issues/20#issuecomment-7562513357 |
| #25 SHIELDD2 | OPEN, status comment | `shield-d2-diff.md` absent, unclaimed. https://github.com/shatteredeagle/d-idle/issues/25#issuecomment-7562513751 |
| #24 PLAYERDIFF | OPEN, pointer to PR #28 (D2 still open) | https://github.com/shatteredeagle/d-idle/issues/24#issuecomment-7562514219 |
| #26 TICKMVM | OPEN, pointer to PR #27 | https://github.com/shatteredeagle/d-idle/issues/26#issuecomment-7562514971 |
| #4 SKGROUND | OPEN, no new comment | already carries a maintainer status comment; Hydra, Frozen Orb, Thunder Storm still unrun. |
