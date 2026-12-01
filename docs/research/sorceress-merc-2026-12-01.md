# Why the Sorceress proof runs never had a mercenary (F8)

> status: finding plus a small fix on branch agent/sorcmerc (card sorcmerc). Follows docs/research/sorceress-stall-clvl16-2026-12-01.md sections 7 and 8.

Tags: V verified (read in code or in the proof log), S secondary, U unverified.

## Verdict: BUG (a rule says take the free Rogue, the leveling loop never reaches it)

Not a missing gate and not an intended unlock. ADR 0006 (accepted, user) says: free Rogue after Blood Raven, a paid Kashya hire only when Blood Raven is skipped for good. Taking Kashya's reward costs no gold and needs no unlock, so the friction-free principle (convenience is earned) does not apply: it is the quest reward the user already decided to take.

## Evidence

- V proof log (`sorcnew/fresh`, seed 12, goal `reach_level`): Blood Raven killed at least 20 times across 13 games, quest word `sisters_burial_grounds=0x2012` (cleared) first seen 00:01:32; no line `merc: claim`, `merc: claimed free rogue` or `merc chore` anywhere. The 62 periodic lines read `merc: none at clvl N: act 1 rogue hire free rogue pending` (Rogue hire verdict is "free rogue pending", correct: no paid hire is allowed once the free one is the plan). `mercReserve` 0 in the town budget is just "no merc to revive".
- V code: the claim exists only as a campaign step (`internal/task/claim.go`, `WithRogueClaim`, wired in `cmd/d2bot/d2dwire.go` as `TaskDeps.ClaimMerc`) and runs only under the `campaign` goal. The leveling loop (`reach_level`) turns Burial Grounds into a `RunBoss` run (`internal/bot/leveling.go runFor`); only `RunQuest` (Den of Evil) sets `questPending`, so `claimStep` never talks to Kashya. The paid hire (`mercLegacy`) is Lut Gholein only (Act 2), so Normal Act 1 heroes in this loop have no other way to a merc.
- V `merc.enabled=1` (default `internal/env/tuning_merc.go`); the policy and wire are fine, they were never asked.

## Fix (implemented)

`rogueClaimStep` in `internal/bot/leveling.go`, called first in `claimStep` (town, loop goals without a campaign). It calls the existing `TaskDeps.ClaimMerc` (the same `claimDep` as the campaign step, which re-checks `ShouldClaimFreeRogue` and reads the merc back) when: merc backend wired and `merc.enabled` on, Normal, standing in the Rogue Encampment, the live quest word of `sisters_burial` is Cleared or better, and no merc was ever seen this run (`r.merc.known`, so a dead Rogue is revived, never re-claimed). One try per `claimBackoff` (5 min). No data to move: it is class independent; test `internal/bot/roguclaim_test.go` runs Sorceress and Paladin over five cases (cleared, Blood Raven alive, Nightmare, in the field, merc known) plus the backoff.

## Not verified (needs the game)

- U Kashya's menu response in a proof run: the `d2dmerc.Claimer` is the same one the campaign uses (live-proven there per the claimDep comments, S). Checklist: scenario `loadout.sorceress-example-fresh`, expect `merc: claiming the free rogue`, then `merc: claimed free rogue` and `merc: claim verified`, and `merc` not `none` in later `zone entry` lines.
- U effect on the stall: a Rogue archer helps survival, not mana; F1 to F4 of the stall doc still stand.
