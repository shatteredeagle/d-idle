# Act hop review (offline), 2026-12-10

> status: offline review (card hopreview). No game was run. Tags: V = read in code or run as a unit test today, S = another doc, U = unverified live.

## How the hop works (V code)

- Handlers: `hopNodes` (act1.go, Warriv "go east"), `act2HopNodes` (act2.go, Jerhyn "act2" then Meshif "sail east"), `act3HopNodes` (act3.go, Mephisto kill then Interact "red portal"), `act4HopNodes` (act4.go, Tyrael "harrogath").
- Dialog row choice is by LABEL through the row table, then by INDEX for the click: `talk.talkOnce` -> `quest.PickPath` -> `RowIndex` finds "Go East" among the rows visible for the quest state and clicks that line of N (bottom-anchored). The text on screen is never read (U: row texts are table values, tagged U in `internal/quest`). For the two boat rows the status function forces the gating word to Done (`hopRows`), so the line count includes the travel row whatever the quest word reads (V `TestHopRowDoesNotWaitForTheActWord`, `TestWarrivGoEastRow`).
- A dialog that differs (more or fewer lines than the table) clicks a wrong line; nothing in `talkOnce` reads the result. The only proof is the next world read.
- Warriv absent or the dialog not opening: `townDialog.Talk` errors, `talkOnce` returns "open Warriv: ..." and the executor counts a failure.
- Not in town: `StepTalk.Ready` inserts `StepGoHome` first (V new test `TestAct1HopGoesHomeThenSails`). Arrival by portal or Encampment makes no difference: the hop only needs `w.InTown` and Andariel stage Cleared or Done.
- Done means `w.Act >= next` from a live memory read (`EvMemory`), never the dialogue (`Evidence = done`; board: `questboard.go` zeroes `handed` for unlock quests). V `TestSailEastNeedsTheTripAfterAndarielToo`.
- Failure: an error or a clean talk that did not sail both end as "ran but is still needed", retried to `Policy.MaxFails`, then the group is blocked with the reason (the planner skips a blocked group and the board shows it parked). V new tests `TestAct1HopMissingBoatmanBlocksTheGroup`, `TestHopTalkThatDoesNotSailIsNotDone` (Act 1 and Act 2 hops, Paladin and Sorceress worlds). No hop talks before its quest (V `TestHopsDoNotTalkBeforeTheirQuest`; Meshif also waits for Jerhyn's and Tyrael's bits, `act2handin_test.go`).

## Findings

1. No bug fixed; effective config unchanged (`go run ./cmd/effcfg --app --check`: bfaf8094fdc6).
2. Act 3 hop gap (U, offline only): if Mephisto is dead (`Killed`) and the hero is in town (chores trip after the kill), the portal step is not ready and the kill step is done, so the group idles with no step (fixed on agent/act3town, test `TestAct3HopKilledInTownReturnsToDurance3`). A new game respawns him (U), so it recovers by re-killing; whether it stalls live depends on the town-portal return, not tested here. Left unchanged: a fix needs a decision on walking back to Durance 3.
3. The Warriv drill is GREEN for both classes (V `docs/probes/quest-drill-matrix-2026-11-23.md` row `drill.act1.sail`), but it starts from a written kill word, not a real kill.

## Night-window live checks

New data-only row `drill.act1.kill-to-sail` (tools/provingground/scenarios/questdrill.json, T3 in tiers.json; sibling of `drill.andariel.live21` with taps for `andariel` and `sail_east`; asserts the kill bit, `Entered Lut Gholein`, no writes after start). CHEATED start (stand-in hero): mechanics only. Run inside the night window (23:00 to 07:00 EST, ADR 0037), after a load check on the worker host (`top -bn2 -d1`, idle plus nice at least 25 percent):

    go run ./cmd/d2scenario run -repeat 3 drill.act1.kill-to-sail

(flag shape as in the quest drill matrix doc, note 71; both classes come from the row matrix: Paladin seed 11, Sorceress seed 3). Pass: log shows `quest board: starting chunk` for andariel, then Warriv talk, `Entered Lut Gholein`, `writes after start: 0`. Compare the Warriv click line (`npc: talk ... pick go east`) with the screenshot of the dialog.

Earned alternative (zero setup, long): `loadout.paladin-act1-andariel` (3000 virtual min, asserts `Entered Lut Gholein`).
For Act 2 to 3 reuse `drill.act2.*` rows plus `level.fresh-act2`; the Meshif and portal hops have no dedicated drill (GAP).
