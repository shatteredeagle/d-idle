# Act 2 offline validation, results (2026-12-10)

> status: probe result (card act2off). Plan: docs/research/act2-validation-plan-2026-12-09.md section 4.2; earlier pass: docs/probes/act2-offline-2026-12-09.md (this one re-runs it on current main and adds what changed since). No game, no live run, no host load beyond per-package tests (the nav and bot tests ran on the worker host at nice 19). Classes: Paladin and Sorceress.

Tags: V run or read today (command named), S secondary, U unverified.

## Verdicts

| check | verdict | evidence |
|---|---|---|
| O1 scenario validity | V green | `go run ./cmd/d2scenario validate` printed `ok: 389 scenarios, 103 behaviours`. All Act 2 earned rows (`level.fresh-act2[-nostaffx|-sorc|-sorc-nostaffx]`, `arena.andariel.{sorceress,paladin}.from-earned-save`) label as best Earned |
| O2 questboard and knob | V green | `go test -p 1 -count=1 ./internal/questboard ./internal/env ./internal/plandata` ok |
| O3 reachcheck, Act 2 | V green for the default tables | `go run ./cmd/reachcheck`: 611 OK, 134 FAIL, exit 1 as before; 0 lines outside `internal/reach/known_flags.txt` (`-keys` diff empty). Every Act 2 row of `paladin_normal30_v2` and `sorceress_normal30_atk` is met (Paladin Duriel floor life 220 first met clvl 16, life 311 at clvl 24; Sorceress atk Duriel life 220 first met clvl 18, life 315 at clvl 26) |
| O4 nav, quest, questspec, talk, task | V green | `go test -p 1 -count=1 ./internal/nav ./internal/quest ./internal/questspec ./internal/talk ./internal/task` ok (nav 107 s). That the Canyon is reached only through the Summoner portal stays lab-V from card 5700, not re-proved here |
| O4b bot Act 2 step tests | V green | `labrun <worker host> -- nice -n 19 go test -p 1 -count=1 -run 'Act2\|Summoner\|Duriel\|Radament\|StepExec' ./internal/bot` ok (the filter hits the stepexec_act2 and act2chunks tests only: transmute, place staff, Cain talk, Radament talk and book, chest and altar, Summoner rows and thanks talk) |
| O5 Summoner word | V resolved offline, live U | the 12-09 finding is fixed on main by card summjournal: `touch_journal` post is `quest_bits(arcane_sanctuary,0x0001)|quest_state(arcane_sanctuary,done)` (record 12 bit 0) and a new step `thanks_atma` ends the chunk at record 13 bit 0 (data/questspec/act2.json; the drill asserts record 12 set 1 and record 13 set 1). U live: that Atma's talk triggers the thanks line, and that record 12 bit 0 is not already set on Sanctuary entry (card risk) |
| O6 floor homes | V conflicts pinned | see below |
| O7 order with the knob off | V | new committed test `internal/questboard/act2order_test.go`, see below |

## Findings that are new since 2026-12-09

1. Item 6 of the 12-09 fix list is answered: `seven_tombs` has `requiresCleared: [horadric_staff]` besides `requires: [summoner]` (V data/questboard/act2.json). That is the second lock; it holds in both knob arms, so the knob never frees the tombs from the Staff, only the Staff from Radament.
2. Paladin and Sorceress `legacyFloor` are internally odd: `summoner` 28 (melee and caster, summoner family 29) is higher than `seven_tombs` 24 / 26 although the tombs need the Summoner first (V `Board.Floor` through the new test log). It is board display only (docs the act2floors card), so it cannot block, but the margin shown for the Summoner is two to four levels more severe than admission (Arcane Sanctuary 20 / 22).
3. Teleport timing (open question 12-09, section 3.3): the earned Sorceress build `sorceress_leveling_vitfirst` buys Teleport at clvl 20 and the default `sorceress_normal30_atk` at clvl 24 (V plandata rows), after the Act 2 slices start (22). The bot walks; nothing in our Act 2 code needs Teleport, so this is only a difference from prior art, not a gate (S/U).
4. The `sololeveling_sorceress_start` and `_leveling` tables miss the Sewers (130 by clvl 16, first met 19) and Duriel (220 by clvl 26, first met 27) life rows in reachcheck (V `/reachcheck` run; both are in known_flags). If the earned Sorceress uses one of them, those two chunks are the first to be refused by admission. `paladin_normal30_v2` and `sololeveling_paladin_start` pass every Act 2 row; both Paladin tables flag only Act 1's Underground Passage (180 by clvl 7, known).

## O6 floors (re-read on main, unchanged from 12-09)

The three homes still disagree and are now pinned by `internal/plandata/act2floors_test.go` (green): admission wins in the bot. Resolved floors, melee / caster (V `TestAct2AdmissionFloorsGolden`): Sewers 14/120, 16/130; Halls, Maggot, Palace Cellar 20/160, 22/90; Claw Viper 18/180, 20/100; Tunnels 19/200, 21/120; Arcane 20/220, 22/90 to 150; Tombs 24/220, 26/150; Duriel's Lair 24/220, 26/220 (caster life 220 in the lair row against 150 in act2plan and the tombs row). The act2plan entries (Claw Viper 21 / 23, Tunnels 22 / 24, Arcane 24 / 26) are 3 to 4 levels higher than admission; act2plan is read only by reachcheck and the sweep generator, so no run is affected. No fix made here.

## O7 order simulation (V, `go test -p 1 -count=1 -v -run Act2Order ./internal/questboard`)

- Default: round 1 offers `radament, tainted_sun, arcane_sanctuary`; full order `radament, tainted_sun, horadric_staff, arcane_sanctuary, summoner, seven_tombs, act2_done`.
- Knob `quests.staffNeedsRadament` 0 (`DropRequires horadric_staff: radament`): round 1 also offers `horadric_staff`; the full order is the same under the greedy pick.
- Seven Tombs follows the Summoner and the Staff in both arms; `act2_done` follows the tombs. The test asserts these, with Paladin and Sorceress `legacyFloor` logged (Paladin 14, 18, 20, 20, 28, 24; Sorceress 16, 20, 22, 22, 28, 26 for radament, tainted_sun, horadric_staff, arcane_sanctuary, summoner, seven_tombs).
- The Derive layer has no class term except readiness, so the order is class-independent; class differences are floors, readiness and combat, which only a run measures.

## Not checkable offline (U)

Act 1 to Act 2 hop on an earned hero, Greiz hire, Arcane Sanctuary movement, the Canyon approach, Tyrael and Jerhyn hand-ins after the tyrael fix, vendor visits in Lut Gholein, Act 3 arrival, and every Necromancer Act 2 row: no snapshot or Fake covers them.

## Live-only steps for the next worker-host night window (23:00 to 07:00 EST, hidden instances only, nice 19)

Precheck: `labrun <worker host> -- top -bn2 -d1` (idle plus nice at least 25 percent) and `tools/capacity.sh --add 1`-style check as the lab rules say; run from a clean worktree on a commit on origin/main so the label can read Verified or Earned (docs/process/run-labels.md). Every run is `tools/live.sh act2live d2scenario run -id ROW -seed N` (foreground under 3 minutes) or `tools/live.sh --bg --max 3600 act2live d2scenario run -id ROW -seed N` and `tools/jobs.sh list|tail JOB`. Row syntax is the one of docs/probes/earned-save-row-2026-12-08.md and lab-night-commands-2026-11-27.md (U that the flags are unchanged today).

| rank | row, seed | class | what it closes |
|---|---|---|---|
| 1 | `drill.act2.duriel.stepexec` seeds 11 (x3) | Paladin | Tyrael and Jerhyn hand-in after the tyrael fix (record 14 reaches 0x0021) |
| 2 | `drill.act2.summoner.stepexec` seeds 3, 7, 11 | Paladin and Sorceress | summjournal: expect record 12 set 1 and record 13 set 1 (0x2001), `writes after start: 0` |
| 3 | `drill.act2.assemble.stepexec`, `drill.act2.cube.stepexec` seeds 3, 7 | Sorceress | the two classes' first chunk results (only Paladin has any) |
| 4 | `level.fresh-act2` seed 2800 (worker host or the M4, `--bg --max 3600`) | Paladin, earned | first earned Act 2 reading; read with `tools/provingground/levelfresh.sh report` and the grep of docs/probes/act2-earned-2026-12-07.md |
| 5 | `level.fresh-act2-nostaffx` seeds 3800 and 3801 | Paladin, earned | pairs with row 4: does Radament block the staff |
| 6 | `level.fresh-act2-sorc` seed 3804, `-sorc-nostaffx` seed 3808 | Sorceress, earned | only after rows 4 and 5; 1,700 to 2,500 game minutes to clvl 17 first |
| 7 | `necro.drill.act2.*` once | Necromancer | mechanics only (CHEATED start), no earned path exists |

Before any run: seeds not in `data/seeds/heldout.d/act2earned.json` or `act2arm9.json` must be registered first. For the earned-save loop (new row `act2.<class>.from-earned-save` without `stop_on`) a card is needed first (plan section 4.3 row 6). Record per run: `d2cheat ledger --since-run RUN` for `writes after start`, milestones (Lut Gholein, Radament, cube, amulet, shaft, staff, Summoner, Canyon, tomb, Duriel, Tyrael, Jerhyn, Act 3), clvl at each, deaths. Stop your own instance with `tools/game.sh stop <id>` and leave the hero in town.
