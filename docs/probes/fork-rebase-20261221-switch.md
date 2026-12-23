# Switch plan: lab default binary to the fork rebase 20261221 (plan only, NOT switched)

> status: plan written 2026-12-23 (card rebaseswitch, TASK-75526). Nothing in `bin/` was changed, no link moved. The owner decides; no switch before his confirm. Test evidence: [fork-rebase-20261221-tests.md](fork-rebase-20261221-tests.md). Precedents: [fork-flip-2026-12-09.md](fork-flip-2026-12-09.md), [dx-labcut.md](dx-labcut.md). `<lab dir>` is the lab directory on the worker host, `<fork>` its `fork/` checkout.

## 1. What is being switched (V unless marked)

| Item | Value |
|---|---|
| Candidate line | `didle/rebase-20261221`, tip `1d6475e85` (upstream main plus the carried fork files; 19 commits ahead of upstream, private remote only) |
| Today's default | `bin/d2d.current` -> `d2d.cmdfeed-ff1c0d9c-clean-linuxbuild`, sha256 `a04d14a4dd95...` (flipped 2026-12-22 23:06, card dxlabcut) |
| Pinned rollback build | `bin/d2d.line20261209-e882f88b-linuxbuild`, sha256 `a176430d2527...`, stays beside it; the 2026-12-22 flip recorded it as the known-good link target |
| Is the candidate a superset of the default? | No (V, `git merge-base --is-ancestor`): `16d447f33`, `d743b4336` and `e882f88b` are NOT ancestors of the rebase tip. The rebase is a new line (a forksync carry onto upstream main), not a descendant of the line. |

What the candidate has been through:

- ctest on the tip: 1022 of 1026; the four failures (`test_mpq`, `test_outdoor`, `item_create_identified_d2d`, `coop_d2d`) are the known baseline (V, the tests doc).
- Proving Ground fast tier on `a29d5df66` (the tip differs only by a test file): GREEN 20 RED 14 BLOCKED 1, against the shipped binary GREEN 19 RED 15 BLOCKED 1; the candidate's red set is a subset of the baseline's. All rows Unverified or CHEATED-setup: mechanics evidence, not play evidence.
- `tools/d2ddet/wirecheck.sh` on the existing rebase-tree build: every checked block passes, exit 0 (V, 2026-12-23). The current default fails 17 blocks and the pinned one 18 (dx-labcut.md), so the candidate is better here.
- Real-d2d suite (`d2dctl`, `d2dinput`, `d2dsrc` TestRealD2D, `d2dworld` TestLive): rc 0 on `94f590c99` (V, earlier tests doc).

Open (U): the `quests_d2d.py` Baal nudge that the line has and the rebase lacks (test passes without it; coordinator: leave it, ask the fork owner only if the Baal step flakes). Other fork-only test edits lost in `fb5fa9817`: none found in the five files it touched.

## 2. A clean install first (needed, V)

The existing build in the rebase build directory is NOT installable: its banner reads `Git hash: 7d905572c`, not the tip (the version stamp is taken at configure time and the directory was configured earlier). Anything measured on it would be Unverified and the stamp would lie in every ledger row. So:

1. In a clean worktree of `didle/rebase-20261221` at `1d6475e85` (`git status` empty), configure a NEW build directory (`build-rebase-20261221-clean`): Release, `D2D_WERROR=OFF`, `D2D_CHECK_HEADERS=OFF` (GCC 16 stops on `ui.cpp` otherwise, as in the cmdfeed clean build), `nice -n 19 cmake --build . -j4`, only when the 1-minute load is below 35.
2. Check the banner: `<binary> --version` must print `Git hash: 1d6475e85` and no `-dirty`.
3. Install beside the others from `<fork>/bin`:

        cp <fork>/build-rebase-20261221-clean/apps/d2d/d2d <fork>/bin/d2d.rebase-20261221-1d6475e8-linuxbuild
        # sidecar .txt like its neighbours: sha256, tip, branch, "clean build, banner ... (no -dirty)", cmake flags

   Installing changes no link: `d2d.current` still points at the cmdfeed build.
4. Re-run on the installed file: `tools/d2ddet/wirecheck.sh <installed>` (expect exit 0) and `ctest -R '^pad_use_d2d$'` (expect pass).

## 3. The paired comparison I want first (before any flip)

Same scenarios, same seeds, same host, one engine at a time, nice 19, both through `tools/agentrun.sh rebaseswitch --ttl N --`, night window (23:00 to 07:00 EST), load below 35, serial:

- **A. Proving Ground, fast tier, then full tier.** `PG_D2D_BIN=<fork>/bin/d2d.rebase-20261221-1d6475e8-linuxbuild` against `PG_D2D_BIN=<fork>/bin/d2d.cmdfeed-ff1c0d9c-clean-linuxbuild`, each `tools/provingground/run.sh -tier fast -parallel 1` with its own `PG_DIR`, then `-tier full`. Compare the red sets row by row (the fast tier already shows no new red on `a29d5df66`; this repeats it on the clean installed file and adds the full tier). Label: every row keeps its runner label (Unverified or CHEATED setup); this comparison is mechanics evidence and says so.
- **B. Same-seed determinism pairs.** `tools/d2ddet/pair.sh` as in dx-labcut.md section 2 (AC2): per seed, `D2D_BIN=<old> ./pair.sh old-$S d2bot.det $S 12000 20m 1`, the same with `<new>`, then `./pair.sh --compare old-$S-A.jnl new-$S-A.jnl` (0 same, 1 differs, 3 refused; `FULL=1` to classify). Seeds: take them from the EXPLORATORY seeds, never from `data/seeds/heldout.json` (those are spent per claim: a fail spends them). Known floor: the record-73 tick-15 divergence between same-binary pairs (card detfloor73) can make a pair differ without an engine difference; classify with `FULL=1` before calling a difference real.
- **C. One long arm on the candidate** (an andy slot, hidden instance, `PG_D2D_BIN` naming the candidate) to see start-up and a full run, because ctest and PG do not cover a multi-hour game. Allowed only in the night window and only with lane-lab's "lab idle".

Pass bar I propose (the owner may change it): no new red row in A; B differences are zero or each one classified as the floor or as an upstream rule change with the commit named; C starts, plays and ends without a new error class. A failed bar means no switch and a card for the cause.

## 4. How the paired-batch boundary works (V, from the 2026-12-22 flip)

Every arm names its binary explicitly through `PG_D2D_BIN` (54 of 54 arms did when checked after the last flip). So changing `d2d.current` affects only arms that START after the change and that read the link. An arm in flight keeps the binary it named. The boundary is therefore:

- no new arm starts during the flip (lane-lab holds new arms for 5 minutes at an agreed exact minute),
- one grep of the running arms' environment or argv confirms every running arm names `PG_D2D_BIN` (put the line in the report),
- arms that read `d2d.current` at start are the ones that change: from the flip on, "new" arms are on the rebase, "old" arms finish on the old binary. A paired batch (an old/new comparison that must share one binary) must not straddle the flip: it finishes first, or restarts after.

## 5. Exact commands and rollback

All from the worker host, night window, owner's confirm in hand, lane-lab's hold in place. `night.sh` is `tools/night.sh` of the bot repo.

    # 1. dry run (prints the rollback, changes nothing); show the output to the coordinator first
    NIGHT_ENGINE=d2d.rebase-20261221-1d6475e8-linuxbuild tools/night.sh flip --dry
    # 2. the flip, only after the owner confirms
    NIGHT_ENGINE=d2d.rebase-20261221-1d6475e8-linuxbuild tools/night.sh flip --go
    # 3. check
    readlink <fork>/bin/d2d.current                      # -> d2d.rebase-20261221-1d6475e8-linuxbuild
    tools/d2ddet/wirecheck.sh                            # default link, expect exit 0
    # one grep of running arms for PG_D2D_BIN (all must still name one)

    # ROLLBACK (one line, from <fork>/bin; both older builds stay in place):
    ln -sfn d2d.cmdfeed-ff1c0d9c-clean-linuxbuild d2d.current        # back to today's default
    #   or, to the pinned build: ln -sfn d2d.line20261209-e882f88b-linuxbuild d2d.current

Then, from the flip: the first night run is the live smoke; if it does not start, roll back at once. After the flip a small docs branch records the flip (as dxlabcut5 did), including the marker line for `dx-wirelive.md` if the marker set changed.

Not touched by this plan: `release/fork-pins.json` (the product pin), any earned or gated run, the fork's private line (`didle/line-20261219`, which keeps its tip).

## 6. What I need from the owner

1. A go or no-go on the plan, after the paired comparison (section 3) has a result. I will bring the A/B/C numbers; the flip waits for them.
2. The pass bar in section 3, or his own.
3. Agreement that "same-seed" B pairs use exploratory seeds only (held-out seeds stay unspent).
4. His confirm at the flip itself (section 5 step 2); the coordinator relays it.
5. Whether the line `didle/line-20261219` stays alive as a parallel line after the switch (my default: yes, untouched, as the rollback source) or is retired later by its own card.

Estimated lab time: clean build 25 to 40 minutes, A (fast then full) about 3 to 5 hours serial, B depends on the seed count (about 10 minutes per pair), C an overnight arm. One night for build plus A, a second for B and C, flip on the third at the earliest.

## 7. Record: clean install and Proving Ground A (2026-12-23, V)

Installed build (nothing switched, `d2d.current` unchanged at `d2d.cmdfeed-ff1c0d9c-clean-linuxbuild`): `bin/d2d.rebase-20261221-1d6475e8-linuxbuild`, sha256 `f7a05bffcea5fcc35b3986e999b7c19d74e43190492e9c9403b261dfe58725c7`, banner `d2d v0.18.0-g1d6475e85`, `Git hash: 1d6475e85`, branch `didle/rebase-20261221`, no `-dirty`; clean configure and build in a new directory, 8 minutes. On the installed file: `tools/d2ddet/wirecheck.sh` exit 0 (every checked block passes); `pad_use_d2d.py` ok (it needs `D2_BUILD` set to the build directory, else it skips).

Proving Ground A, fast tier, same scenarios and tree, serial, nice 19: the installed rebase build GREEN 19, RED 15, BLOCKED 1; the current default (the earlier run `pg-base`, same scenarios) GREEN 19, RED 15, BLOCKED 1. All rows Unverified or CHEATED setup: mechanics evidence only. Red-set diff: 14 rows identical (belt.refill-after-fight, board.prereq-not-accepted, board.stop-parked-chunk, flail.areachanges, manage.recall-now, points.autoalloc-follows-build-sorc-fire, points.autoalloc-follows-build (blocked), points.autoalloc-handoff, points.bank-by-default, vault.equip-one-tap, -ring-left, -ring-right, -set10, -swap, -unid-one). Two rows differ:

- `vault.equip-v2-swap`: RED on current, GREEN on the rebase (the direction in the rebase's favour).
- `manage.equip-immediate`: RED on the rebase tier run, GREEN on the current tier run. Classified as a scenario-versus-bot-policy flake, not an engine difference (V, bot logs): the same current binary was GREEN in the 02:10 tier run and RED when run alone (2 of 2), the installed rebase build RED alone 4 of 4, the old rebase binary RED alone 2 of 2. In every run the equip works (`player equip Cap -> head done`). The verdict is decided by the bot's first town visit after the hero falls to about 20 percent life: where the sell step runs the log reads `sell: sold` (poor-gear rule `g-poor-gear`) and the swapped-out cap leaves the pack, so `item_in_pack cap where pack min 1` fails; where the repair and shop chores failed first (`repair not confirmed`, `panels still open`) nothing is sold and the row is green. The scenario's `log_line` regex does not match `sell: sold` either. Excluded from the comparison as flaky; card `pgequipfix` (TASK-75540) files the scenario fix. Result: no new red row on `1d6475e85` apart from this flake.

Not run: the full tier (A2, next night window), the same-seed pairs (B) and the overnight arm (C) wait for the full tier and the owner's pass bar (section 3).
