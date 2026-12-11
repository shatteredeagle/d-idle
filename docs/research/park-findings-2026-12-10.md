# Park findings: hint truncation and chores while parked, 2026-12-10

Card: parkfind. Follows `docs/probes/park-synthetic-2026-12-10.md` (branch agent/parksynth, not yet on main; the hint code `internal/questboard/parkhint.go` and `cmd/d2bot/playcapwire.go` quoted here are read from that branch with `git show`). Tags: V = read in code or computed from the data in this tree, U = not run live. Docs only, no code change.

## 1. Hint cut at 120 characters

Mechanism (V): `parkHint` returns `"Next: " + QuestTitle + ". " + blurb + " " + tail`, tail = "Tap Start on it, or give any order, to send the hero on." (56 characters). `cleanNeed` (`internal/watch/glance.go:429`) passes Sub through `safeText(s, 120)` (`internal/watch/orders.go:168`), which cuts at 120 runes with no word boundary and no ellipsis.

Computed over all 31 quests of `data/questboard/act1..5.json` (V, script over the JSON):
- 29 of 31 hints exceed 120. Only `golden_bird` (116) and `eve_of_destruction` (114) fit.
- The quest title never gets cut (longest title 29, so "Next: <title>. " is at most 37 characters). The blurb survives whole for every quest (the cut falls in the tail, except the longest blurb pairs).
- Den of Evil: 133 characters, ends "..., or give any order, to send" (the words "the hero on." are lost). Mid-word? No, it cuts after a whole word.
- The cut is mid-word for most others, and for 8 quests it lands inside or before the instruction: `khalims_will` (169) ends "Tap Sta", `prison_of_ice` (165) "Tap Start o", `horadric_staff` (164), `rescue_arreat` (163), `arcane_sanctuary` (156), `search_for_cain` (155), `blackened_temple` (153), `act4_done` (153) lose most of "Tap Start on it".
- Quests over 120 characters (hint length): khalims_will 169, prison_of_ice 165, horadric_staff 164, rescue_arreat 163, arcane_sanctuary 156, search_for_cain 155, blackened_temple 153, act4_done 153, hellforge 150, sisters_to_the_slaughter 149, forgotten_tower 149, tools_of_the_trade 146, sisters_burial_grounds 146, terrors_end 141, summoner 140, blade_old_religion 140, act3_done 140, guardian 138, lam_esen 137, seven_tombs 135, tainted_sun 134, den_of_evil 133, siege_harrogath 129, rite_of_passage 127, act1_done 127, izual 125, betrayal_harrogath 125, act2_done 125, radament 123.
- No quest title or blurb alone is over 120 (max blurb 91).

Verdict: cosmetic, but the hint is mostly truncated, and for roughly a quarter of the quests the tap instruction itself is cut. Suggested fix (not done): drop the tail from the per-quest text and keep the generic instruction in the row text, or raise `glanceTextMax` for Sub only to 200, or cut on a word boundary with an ellipsis. Owner of `glance.go` decides.

## 2. Chores trip while parked

Code path (V, `internal/bot/goal.go`, `internal/bot/playcap.go`):
- `runGoal` order: points, checkpoint, player pause, then `playCapStep` (goal.go:50). When parked it returns before `recallStep`, `playerActionStep`, `errandTripStep`, `vaultKeepStep`, the goal itself and combat. So no field work, no queued errand step, no quest runs while parked.
- `playCapStep` (playcap.go:57-62) calls only `rest`. Out of town it needs `safeMoment`, then `rest` takes the town portal home (`ToTown`). In town, `rest` (goal.go:823) starts a trip only if `needChores` says so and the resupply cooldown passed; the trip has `returnTo == 0`, so stage 3 (the leg back out) never runs: stage 2 ends it (`l.trip = nil`, goal.go:~778) and the hero stays in town. Nothing leaves town and nothing fights. Stages 0-1 are town vendors only (repair, potions, identify/sell, merc chores).
- Stage 2 (goal.go:763) runs `VaultKeep.Run` when `Pending() > 0`. This is the only way a parked hero touches a queued player errand (Keep, scroll Identify, old Sell, Equip), and only when a chores trip happens.

Contract text (V): ADR 0036 item 6 (`docs/adr/0036-idle-vs-play-balance.md:35`): at the cap "whatever runs pauses ... and the hero waits in town (Idle)". Agency contract (`docs/decisions.md:7`): "Always automatic: fights, potions, town chores, repair"; gear, quest Starts, vault actions are the player's. ADR does not say whether chores continue while parked. `docs/vault.md` line 269 (per the probe) already says queued errands wait "unless a chores trip happens to run"; the 0.1.6 notes and Neo checklist item 10 say they simply wait.

Verdict: ambiguous: owner decision.
- A chores trip while parked (potions, repair, identify) matches the contract: chores are always automatic, town-only here, and keep the hero ready for the next Start. Nothing dangerous runs.
- The queued vault errands inside that trip (stage 2) do not match the release notes and the spirit of "vault actions are the player's".
- Question for the owner: may a parked hero execute the player's already-queued vault orders (Keep, Identify, old Sell, Equip) when a chores trip runs, or must they wait for the next tap?
- Exact fix if "wait": goal.go:763 add `&& !r.capParked.Load()` to the stage-2 condition (`capParked` is `internal/bot/runner.go:123`). If "may run": change the release note and checklist item 10 text and keep code. Either way add a test with a hero that needs chores (the synth test used one that does not; U live).
