# Plan page "change plan": what the respec button needs (2026-12-08)

> status: scope doc, no code (card planrespec). Tags: V verified (source or doc read in this worktree, how said), S secondary, U unverified. Result: NOT built. The bot chore is not the thing the button needs.

## 1. What the button is today

- V (`internal/watch/web/points.js` `planReason`, `renderPlans`; `internal/watch/web/buildcards.js` line 129): every plan card has a Choose button that is disabled with a reason line whenever a plan is already locked (road.gold.button other than `none`, or Auto-spend off). The text it shows is the GOLD respec text: "Changing plan means a respec: N gold" (`internal/points/road.go` RoadGold).
- V (`internal/points/autoalloc.go` `RespecView`, `SetBuild`): `respec.available` is hard-false ("until the fork verb exists"), and `POST /api/hero/build` for a different build while locked answers 409 `locked` ("a respec ... is the only way to change it, and respec is not available yet").
- So the page already has its own, different respec story: the paid (gold) respec of decision D7 (`docs/design/respec-2026-11-30.md` section 8, `docs/decisions.md` ADR 0029 amended). The brief's confirm sentence ("This spends your free respec at Akara") is the free token, which is a different counter.

## 2. Two respecs, never merged (V, design D7 and 8.3)

| | Free Akara respec | Gold respec (what the button promises) |
|---|---|---|
| Counter | `freeRespecs{normal,nightmare,hell}` (the game's quest word 41, one per difficulty) | `respecs` (paid, escalating price) |
| Who starts it | the bot, automatically, at a plan-data step (`respec.at_clvl`, `to`) | the player's order; "the BOT never starts a gold respec by itself" (8.4) |
| Target | a table named in the SOURCE plan's `respec_steps[].to` | any plan; lock cleared (`ClearBuild`), `respecs+1`, "choose again" |
| Legal when | token open (word 0x2002), calm, in town, Act I to III, step enabled, knob `respec.driver` 1 | locked build, Auto-spend on, stash gold covers the price, not a measured run, not mid-fight |

In the game itself (V design section 1, `docs/respec-driver.md`): one free respec per difficulty, earned by Den of Evil, shown as Akara's fourth line "Reset Stat/Skill Points", costs no gold, resets all skill and stat points. It is not a "plan change" feature; spending it on a player switch burns the token the plan's own step wants.

## 3. What the bot already does and why it is not reachable from a button

V (read `internal/bot/respec.go`, `cmd/d2bot/respecwire.go`, `respecd2d.go`, `internal/leveler/respec_active.go`):
- The chore `respecStep` decides from the locked source table's `RespecSteps` (`NextRespec`); with no enabled step it returns at once. There is no input from the dashboard.
- It is wired only when knob `respec.driver` is 1 (default 0, dark) AND the locked build has an enabled respec row (`buildRespecDeps` returns nil otherwise), once at start.
- `leveler.ResolveActive` refuses a target `to` that is not a `respec_steps` entry of the source ("no respec step to X"). A player-chosen plan has no step, so the spend phase would fail even if an intent were written.
- Only the memory backend token path exists plus the d2d adapter `akaraD2D`; the first real hero run is U (the probe hero is CHEATED; `docs/respec-driver.md` "Not done").
- Fork side: V (`docs/respec-driver.md`, probe doc) `debug respec [skills|stats|both]` exists on the fork branch and is the typed fallback; the real Akara dialog needs no verb. No fork verb is missing.

A POST that only "queues the chore" therefore cannot change plan. Queuing would have to (a) write a `RespecIntent` with a player target, (b) teach `ResolveActive` a second kind of target (a whole plan, not a `respec_steps.to`), (c) switch the lock and the road's plan name, (d) mark word 41 and `freeRespecs` correctly, (e) choose between burning the free token and charging gold. That is design, not wiring, and (e) contradicts D7. Not built.

## 4. Smallest safe path (proposed cards, not created)

1. `planrespecgold` (Go, owner of internal/points + internal/watch): the gold respec verb the button already advertises. `POST /api/hero/respec` `{plan, rev, confirm}` on the answer listener (same gate and audit as `/api/hero/build/autospend`); desk `RespecToPlan`: refuse with a code and one plain sentence when no plan is locked, Auto-spend off, not in town, a fight is on, a measured run, gold short; pay from stash (ADR 0029 path), run the reset (Akara dialog when the free token is open and its step is for the same table, else the fork verb `debug respec both` through `d2dctl.RespecVerb` and the cheat ledger), `ClearBuild` (+1 paid), lock the new plan, re-spend through the points desk. Reuse `RespecIntent` for crash resume. Set `RespecView.Available` from "verb present or dialog wired".
2. `planrespecui`: enable Choose when locked and the response says legal; confirm sentence "This costs N gold and refunds every point" (gold) and, only when the player order would use the open token, "This spends your free respec at Akara". Page checks: `tools/uishots` fixtures for the locked, short and ready states, `tools/uishots/pagechecks.sh`, asset budget.
3. Live drill (U, needs one game instance, checklist): fresh hero past Den of Evil, Normal, town, Act I; lock plan A; click Choose on plan B; expect word 41 0x2002 to 0x2001 or gold debited, base skills zero then re-spent per B, hotkeys rebound, `writes after start: 0` for the dialog path.
4. Open question for the user: should a player switch use the free token when open and a paid respec after? D7 says separate counters and "the free one is first, same table"; a switch to a DIFFERENT plan is not covered.

## 5. Not done here

No code, no knob, no page change: the brief's own condition (chore exists, only HTTP and UI missing) does not hold.
