# dx-fkverbfiles: the fork's verbs live in fork-only files

> status: written 2026-12-22 (card fkverbfiles, TASK-75130; plan item 13 of [../research/devctl-exit-plan-2026-12-19.md](../research/devctl-exit-plan-2026-12-19.md), card text in [../research/devctl-exit-cards-2026-12-19.md](../research/devctl-exit-cards-2026-12-19.md)). Tags: V verified by the command named, U unverified. Fork code is not in this repo (GPL, docs/decisions.md); this file is the record. Follows [dx-fkline.md](dx-fkline.md).

## The commit (V)

Private fork remote, branch `dx-verbfiles`, tip `b4e94518a` on `d743b4336`'s successor `16d447f33` (the fkline tip). V: `git ls-remote` of the private remote printed `b4e94518a3b76e06105f8fab861b80468985aa59 refs/heads/dx-verbfiles` (pushed the same day, 2026-12-22). Diffstat of the commit (V, `git show --stat`): 15 files, 987 insertions, 789 deletions.

## What moved to fork-only files (V, read from the commit stat and file list)

| Family | Defined in (not in upstream) | Registered by one call |
|---|---|---|
| debug sub-verbs doors, levelmap, levelmonsters, object, objectlist, pads, position, rooms, warptriggers | `devctl/debug_level_lab.cpp` (new, 406 lines; 371 lines left `debug_level.cpp`) | `add_fork_verbs()` in `debug_fork.cpp` |
| debug sub-verbs paygold, creditgold | `devctl/debug_vault_pay.cpp` (new) | same call |
| debug switches, gate, class members | `devctl/debug_fork.cpp`, `devctl/debug_fork.inc` (included once in `debug.hpp`) | `add_fork_verbs();` at `debug.cpp:22` |
| top-level cube, labels, caps, item, gold, buy, sell, waypoint, portal, pickup, vault, and cmd verbs skillhold, repair, tobelt, belt put, body, merc, drop, idwith, stashgold | `devctl/fork_verbs.hpp` (new) | `register_fork_verbs(channel, screen, character, session, scene);` at `verbs.hpp:276` |
| framefeed, cursor | `devctl/frame_verbs.hpp` (new) | `d2d::client::register_frame_verbs(channel, framebuffer, g_cursor_off);` at `main.cpp:2486` |
| click modifiers, held skill | `devctl/click_hold.hpp` (new) | one include at `verbs.hpp:12` |
| fork sources and scenario library | `apps/d2d/fork_sources.cmake` (new) | one include line in `CMakeLists.txt` |

## Hunks in upstream-owned files (AC1, V by script)

Command, run in the fork worktree: for the parent and for the commit, `git diff --diff-filter=M -U0 <merge base> <rev> | grep -c '^@@'` (merge base with upstream main `564b44792`; `--diff-filter=M` keeps only files upstream has, fork-only added files are not counted).

| Scope | before (`16d447f33`) | after (`b4e94518a`) |
|---|---|---|
| `apps/d2d` modified files | 85 | 61 |
| whole tree, modified files | 209 | 185 |

Per file, before to after: `CMakeLists.txt` 7 to 1, `debug.cpp` 7 to 3, `debug.hpp` 5 to 1, `debug_hero.cpp` 4 to 2, `debug_level.cpp` 12 to 6, `verbs.hpp` 14 to 12, `debug_fight.cpp` 1 to 1, `main.cpp` 23 to 23 (the frame feed and cursor verbs left but the registration call and unrelated hunks remain). The 24 hunks removed are all in the verb files named. Counting by hunks, not lines: some files still carry hunks that are not verbs (build wiring, session hooks); those are the next cards' subject, not this one's.

## Tests (AC2)

- V: `ctest` in the fork build dir (`build-verbfiles`), first run and rerun: `100% tests passed out of 19`; the 19 are smoke, sr_sessiontick, sr_p4_scenario, lab_verbs, overlay, cursor_verb, item_verbs, vault_verbs, paygold, creditgold, itemprice, item_colour, item_create_identified, levelmap, input_verbs, combat_reads, item_pic, labels, merc_verbs (all `_d2d`). The build log ends with the d2d link step, no error.
- U: dxwirelive was NOT run on this commit by the card's writer; the commit message says the `d2d --scenario` digests and the wirecheck result are unchanged, but no log of that comparison was in the build logs read. The wire-unchanged claim therefore rests on the verb tests only. To close: run the dxwirelive command (docs/probes/dx-wirelive.md) against the `dx-verbfiles` binary and compare with `16d447f33`.
- Not live: all of the above is the emulator-free ctest of the d2d build, no game run.

## Push (AC3, V)

`git ls-remote` printed the tip above before this file cites it.
