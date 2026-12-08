# The free Akara respec: verb, refund scope and live driver (card respecdriver)

> status: current (2026-12-04). Implements the owner decision of 2026-12-04 (plans may depend on the free Akara respec; a respec verb that is functionally the Akara respec but lets skill points and stat points be refunded separately later). Design and slices 1 to 5: docs/design/respec-2026-11-30.md. Live results and tags: docs/probes/respec-verb-2026-12-04.md. Tags: **V** verified live (how said), **S** source read or offline test, **U** not run.

## What exists

| Part | Where | State |
|---|---|---|
| Fork verb `debug respec [skills\|stats\|both]` | private fork branch `didle/respec-verb` (commit on the private remote, see the probe doc), `apps/d2d/devctl/debug_hero.cpp`, `rules::respec(..., RespecScope)` in `components/rules` | built, unit test `test_rules` green (S), reply shape and both readbacks V live (probe doc) |
| Verb client and fake | `internal/d2dctl/respec.go` (`RespecVerb`, `RespecFake`, typed errors `ErrRespecNoToken`, `ErrRespecOff`, `ErrRespecMeasured`, `ErrRespecScope`), recorded reply `internal/d2dctl/testdata/respec_stats_reply.txt` | offline tests green |
| Plan data `refund` | `respec.refund` in a build file: `both` (default, the game), `skills`, `stats`; validated by `leveler.ParseBuild` (`RespecStep.Refund`, `GameBehaviour()`) | offline tests, two classes |
| Chore changes | `internal/bot/respec.go`: scope from the step, dialog or verb, typed refusals, read-back check per scope, typed fallback | offline tests with a fake Respecer for a Sorceress and a Paladin |
| Live adapter | `cmd/d2bot/respecd2d.go` (`akaraD2D`): the real Akara dialog (product default), the verb (lab, tests, typed fallback), the points desk's allocator for the re-spend, the read-back model | dialog line and confirm menu: see the probe doc |
| Dark knob | `respec.driver` (default 0), ledger row `data/darklaunch/respec.driver.json` | ships dark |

## How a respec runs (product default)

1. The chore (`respecStep`, after `claimStep`) decides: locked build, Auto-spend on, enabled step, token open, calm, Act I to III, knob `respec.driver` 1. Nothing else changed from the design.
2. Scope `both` (the default and the only game behaviour): `GoToAkara` (npcs, approach), `PickRespecLine` (the line that contains "reset"), `Confirm` (the confirm menu, the line that contains "yes"), `ReadBack` (base skill levels, unspent points, quest word 41). No verb is used.
3. If a dialog stage fails (not "no line", not "not in town") the chore reads the token again; only when it still reads open does it send `debug respec both` as the typed fallback. A used token never reaches the verb.
4. Scope `skills` or `stats` has no dialog: it needs the verb (`caps` lists `hero.respec`), is written to the cheat ledger before it is sent, and refuses in a measured run. It is NOT game behaviour: the game refunds both, always. Such a step stays disabled in shipped data and the doc of the table says why.
5. Typed refusals: no token (`ErrRespecNoToken`), not in town (`ErrRespecNotInTown`), wrong difficulty (`ErrRespecWrongDifficulty`), no verb wired for a split (`ErrRespecNeedsVerb`). The chore clears the intent, never marks the step missed because of them, and waits one backoff. Other failures keep the three-backoff rule (design 3.4).
6. After the read-back: persistence, spend (the points desk's allocator, one uninterrupted pass, cap 400 actions or 8 minutes), `Rebind` (the d2d `Prepare`: class setup, skill binds, hotkeys), completion. All unchanged from slices 4 and 5.

## Token semantics (V live, probe doc)

`respec` consumes the token for ANY scope (one token per difficulty, like the game). Used state: bit 0 on, bit 1 off, bit 13 kept: word `0x2002` becomes `0x2001` (S source `commands.cpp`; V live in the probe doc). The reader treats bit 0 or bit 15 as used.

## Refund scope: what it is for and what it is not

`skills` returns every skill level to the unspent skill points and leaves attributes alone; `stats` returns every attribute above the class base to the unspent stat points and leaves skills alone; `both` is the game. The split exists so a later plan can respec one half; today no shipped plan uses it. A plan that asks for a split cannot be done by the dialog and is refused with a Needs-you note when the verb is not available.

## The player's plan switch (card planrespecgo, user decision 2026-12-08 "free token first"; dark knob `respec.planSwitch`)

The Plan page can change a locked plan by a respec the player orders: `POST /api/respec {build, confirm, spend}` on the answer listener. Spend rule, decided by the desk (`internal/points/switch.go`) at the moment of the order and shown on the page before it: the open free Akara token of the hero's difficulty when there is one, else a paid gold respec (price from `respec.*`, stash gold only). A token that is open but not usable now (Act IV or V, or its word unreadable) never falls through to gold. Refusals are 409 `not_now` with one plain sentence: no plan locked, Auto-spend off, a respec already running, a measured run, a fight, not in town, free token only reachable in Acts I to III, token unreadable, paid respec not wired, stash gold short. A stale answer (the page showed the free sentence, the token was spent meanwhile) is 409 `changed` with the new sentence and spends nothing.

- V (code and tests, two classes): the desk writes a `RespecIntent` with `Kind` free or gold, the new build in `To`, an `Order` id and the gold `Price`; the town chore (`internal/bot/respec.go`) runs it with the existing Akara dialog (free) or the `PayGold` and `GoldReset` hooks (gold). When the reset is read back, `ResetDone` books the counters (free: `FreeRespecs[difficulty]` done; gold: `Respecs` +1, never both) and moves the lock to the new build, whose first table the spend pass loads directly. `ResolveActive` and the plan-driven path are untouched: a chore with `NoPlanSteps` (only the switch knob on) never looks at `respec_steps`; a failed order never marks a difficulty missed.
- U (no live run): the free path reuses the live Akara adapter of `respec.driver` and is as unverified as it. The memory backend has no live adapter, so the switch is wired on the d2d backend only.
- PAID RESPEC (card planrespecgold, wired, U live): the fork verb `debug respecgold <orderid>` (private fork branch `didle/respec-gold-20261208`, commit bd4dcbf6f, flag `--respec-gold`, not implied by `--lab-verbs`, needs `--vault-pay` too) resets like the game's respec WITHOUT the free token and without touching quest 41; it refuses unless `debug paygold` took that order id in the same d2d process, once per order id, never in a measured run. The bot pays (`d2dctl.Pay`, reason "player paid respec order <id>") then calls `d2dctl.RespecGoldVerb`; both are written to the cheat ledger before they are sent. The desk's `GoldReady` is true only when `caps` lists BOTH `vault.paygold` and `hero.respecgold`; any other d2d gets the plain "paid respec is not available" refusal and nothing is paid (the order for the free-first rule, user decision 2026-12-08, is in internal/points/switch.go). Price and escalation: `points.RespecPrice` (stash gold only). Tests: fakes only (`d2dctl.RespecGoldFake`, `PayFake`); the live drill is a later card (fresh hero past Den of Evil, token used, lock plan A, switch to B with gold, stash down by the price, `writes after start` counted for the ledger rows).

## Not done

- A Hell-only line the menu draws without the open bit (design section 1): not exercised.
- The first real hero on a played clone: the lab hero of the probe is CHEATED, so its numbers test mechanics only; the knob stays 0 until that run (ledger row `enable_criteria`).
- Whether game.exe's confirm menu matches d2d's (the product plays d2d, so it is the fork's menu that was driven).
