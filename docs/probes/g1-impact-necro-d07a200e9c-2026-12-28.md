# G1 impact note: Necromancer carry-forward from pin d07a200e9c, 2026-12-28

> status: re-run at origin/main `e4843819f3` (card g1necro2, TASK-76090). Verdict: stays valid (behaviour-neutral retirement of the default-off knob `combat.missileDodge`); the row hash MOVED (2a03d1f7653c to c5ee7b16c7f8) only because that knob row left the dump. Read-only analysis, not a played run; confirmed in writing by lane-hero and lane-bot on 2026-12-28 (see Confirmation). Modelled on [g1-impact-druid-d07a200e9c-2026-12-28.md](g1-impact-druid-d07a200e9c-2026-12-28.md).

Card g1necro (TASK-76078). The owner's principle: earlier evidence carries forward unless there are signs it may be cleared. Tags: V = measured (git, `go run ./cmd/effcfg`), J = reasoned from reading code, U = unverified. Read-only work; nothing was run on the game.

Evidence: 8 GREEN Earned Necromancer Andariel kills of 8 judged arms, 0 RED, seeds 129408 to 129415 (two more arms, 129416 and 129417, pending at drafting), row `level.fresh-andariel-necro-b` (build `sololeveling_necromancer_start`), pin `d07a200e9caccd29d2bb523a622718a85327d305`, row effective-config hash `2a03d1f7653c`; arm dumps carry `d9b54f41dfe4` (the row plus the arm knob `bot.deathPauseResumeMin=30`), writes after start 0 on every arm (V: [g1-necro-2026-12-28.md](g1-necro-2026-12-28.md)).

## Touched paths since the pin

Range `d07a200e9c..origin/main`, main at `e4843819f3` (re-run 2026-12-28; the first draft was at `c08f41aef7`). V: `git diff --stat`, `git log --no-merges`.

- 372 non-merge commits, 541 files, +19741/-2443 lines (whole repo).
- Hot paths with changes (V: `git diff --stat d07a200e9c..origin/main -- <paths>`; 13 files, +86/-325): `internal/combat/{castfirst,dodge,dodge_test,evidence_test,fight}.go`, `internal/env/{tuning_combat,retired_combat_missileDodge}.go` (new), `internal/bot/questauto_test.go` (test only), `data/heroes/k2-act2-sorc.json`, `data/heroes/k2l-act2-sorc-labplayed.json`, `release/{features,gates,release}.json`.
- Zero changed files under `internal/town`, `internal/resource`, `internal/mem`, `internal/input`, `internal/plandata`, `internal/nav`, `internal/hero`, `internal/scenario`, `internal/leveler` (V: empty diff stat). `tools/provingground/arms.txt` and `golden/setup-played.tsv` also changed (arm lines for other rows and the retired knob, J).
- The cause: the missile-dodge retirement chain (#4578, #4582, #4583; commit `02a81f0191` "missiledodgehero 76080") deletes the knob `combat.missileDodge` (default 0, off) and the sidestep code that it gated. The knob was "off: U until verified live" in its own comment. The data/heroes files are Sorceress act 2 hero fixtures, not the Necromancer row (J).
- The rest of the range is the packaged-app unlock and spend layer, UI, docs and backlog as in the first draft (`internal/automation`, `internal/savingspot`, `internal/playcap`, `internal/unlock`, `internal/watch`, `cmd/d2bot`, `cmd/didlebundle`, `internal/quest/baaldone.go`); none of it is combat, town, resource, plan or a Necromancer change (J, from file names; not re-read in this re-run).

## Effective-config diff of the Necromancer row

Method (V): `go run ./cmd/effcfg --scenario level.fresh-andariel-necro-b --class Necromancer` in a detached worktree at the pin and one at `e4843819f3`; dumps compared with `diff`. Both worktrees removed afterwards.

| section | pin `d07a200e9c` | main `e4843819f3` |
|---|---|---|
| Necromancer row hash | `2a03d1f7653c` | `c5ee7b16c7f8` (MOVED) |
| plan `tables_hash` | `8cefe080d1c6` | `8cefe080d1c6` |
| dump size | 46082 bytes | 46002 bytes |
| `combat.missileDodge` in row | present, value 0, source default | absent |

The whole dump diff is two hunks (V): the removed 4-line entry `combat.missileDodge` (value 0, source default) and the hash line. No other knob changed value, none was added. So the hash moved because a knob of value 0 left the dump, not because any value on the Necromancer row changed. The arm hash `d9b54f41dfe4` (row plus `bot.deathPauseResumeMin=30`) moves the same way and was not recomputed (U). App hash: `release/gates.json` `config_hash` went `54e671621ef6` to `b4620a12c2b4` at main (V: git diff of that file); the earlier `c2b1ba0fd83f` was an intermediate main. Not re-derived here whether the app change is only the retired knob plus the unlock layer (U).

## Behaviour-neutrality read (read-only, not a played run)

J: read of `git diff d07a200e9c..origin/main` for `internal/combat/dodge.go`, `fight.go`, `castfirst.go`, `internal/env/tuning_combat.go`, `internal/env/retired_combat_missileDodge.go`.

- `fight.go` `engage`: the removed block ran `sidestepMissiles` only inside `if f.evadeOK(st)` and otherwise `noteMissilesUnmet`. `evadeOK` is a pure time compare (same at pin and main). At the pin `sidestepMissiles` returned `false, nil` first thing when `t.MissileDodge == 0 || f.mv == nil`, and `noteMissilesUnmet` returned first thing when `MissileDodge == 0`; so with the knob at 0 neither moved the hero, wrote a decision or emitted evidence (J).
- `dodge.go`: removes `missileKinds`, `dangerousMissiles`, `sidestepMissiles`, `noteMissilesUnmet` and their wiring in `SetTables`; `curseIDs`, `threatTable` and `setDangerTables` stay. The threat-table dodge (`combat.threatDodge`, `dodgeReactMs`) is not in the diff (J).
- `fight.go` and `castfirst.go`: `mdodges` was only incremented by `sidestepMissiles`, so it stayed 0 at default; `moves`, `dodges` and `ft.Dodges` are unchanged in value (J).
- `tuning_combat.go`: field `MissileDodge` and knob row removed; the default was 0. `retired_combat_missileDodge.go` registers the key as retired so an old override is rejected cleanly instead of silently ignored (J, name-based; the retire mechanism was not read).
- `dodge_test.go` and `evidence_test.go` lose only tests of the removed code (V: stat, -76 and -113).
- The Necromancer arms ran with the knob at its default 0 (V: the pin dump), so they never took this path.

## Verdict

VERDICT: stays valid. The change in the range that touches combat is a behaviour-neutral retirement of the default-off knob `combat.missileDodge` (`internal/combat/{castfirst,dodge,fight}.go`, `internal/env/{tuning_combat,retired_combat_missileDodge}.go`). The Necromancer row hash moved from `2a03d1f7653c` to `c5ee7b16c7f8` solely because the value-0 knob row left the effective-config dump (V: two-hunk diff); plan tables hash is unchanged (V). Neutrality of the code is J (read-only analysis); lane-hero and lane-bot say the same, and lane-bot reports only `internal/bot/questauto_test.go` changed in `internal/bot`, which matches V. Earlier evidence therefore carries forward, with the new row hash `c5ee7b16c7f8` as the current identity of the row. No run was made.

## Caveat

The note says the code on the Andariel path behaves the same, not that the gate is met beyond the reading in the source doc. Two arms (129416, 129417) were pending at drafting and the potion and invariant findings of the logs were not read (U). The Necromancer arms show 5 to 19 deaths before the kill; the range does not touch the code that decides that. A played run on main would be the only proof of neutrality (U, not done).

## Confirmation

Confirmed in writing on 2026-12-28 by both lanes. lane-hero (combat and hero paths): the path list, the cause (#4578/#4582/#4583, commit 02a81f0191) and the behaviour-neutrality read match its own change; checked at 02a81f0191^: sidestepMissiles returns (false, nil) first when MissileDodge == 0 or the mover is nil, and noteMissilesUnmet returns first when MissileDodge == 0, so at the default 0 neither moved the hero nor wrote evidence; the data/heroes edits are Sorceress act 2 fixtures, not the Necromancer row. This is a J read from the diff, not a played run; lane-hero did not recompute the arm hash d9b54f41dfe4 or the effcfg dumps (those are the lab lane results above). lane-bot (internal/bot): d07a200e9c..origin/main changes only internal/bot/questauto_test.go, a test.
