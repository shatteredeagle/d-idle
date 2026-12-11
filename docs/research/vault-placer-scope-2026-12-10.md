# Vault placer wiring: scope (2026-12-10)

> status: scope note (docs only). Consumer: the three proposed cards in section 6 (not created). Tags: V = read in this tree on `origin/main` (79d2811f4), U = not run or not checked live.

## 1. The finding that changes the brief

There are two placers and only one is unwired. V (grep of `cmd/` and `internal/`):

| Field | Set in production? | Used by |
|---|---|---|
| `vaultkeep.Keeper.TidyPlacer`, `TidySize` | YES, `wireTidy` (`cmd/d2bot/vaulttidy.go:18`, called at `cmd/d2bot/vaultkeep.go:162`) | automatic Tidy (`internal/vaultkeep/tidy.go`) |
| `watch.VaultDesk.Placer`, `Footprint` | YES, `wireDeskTidy` (`vaulttidy.go:33`, called `vaultpage.go:139`) | `POST /api/vault/tidy` (`internal/watch/vaultapi_tidy.go`), tab-label drop, affinity grid |
| `vaultkeep.Keeper.Placer`, `Footprint` | NO. Assigned only in `internal/vaultkeep/place_test.go:29`; no non-test assignment anywhere | `Keeper.addPlayer` (`internal/vaultkeep/place.go:14`) |

So the manual previewed Tidy is already wired and the auto Tidy is already wired to the knob `loot.vaultTidyAuto`. What is missing is the PLAYER CHAIN for items that enter the vault by the player's own action.

## 2. What `Keeper.Placer` is for

`keep.go:119-123` (V): "Placer and Footprint place what the player's own action brings in (the displaced piece of an Equip, a stowed charm, an item sent back) by the player chain when loot.vaultTabs is on ... Either nil: such items go to the shelf." `addPlayer` calls `vaulttabs.AddPlayer(k.Placer, size, st, it)` (`internal/vaulttabs/vaulttabs.go:83`): claimer tabs in the player's order, main, plain tabs, any grid tab with room, then the shelf; never filtered, never refused for want of room. With `p == nil || size == nil` it degrades to `st.Add(it)` (shelf, no position). Callers: `equip.go:723` (displaced piece of an order Equip), `equipdirect.go:555` (direct Equip). Stow uses the same call through the carry code (V by the comment in keep.go; the exact call site was not traced, U).

Effect today in a real run (U, not run live): every displaced item lands on the shelf ("Old vault"), unpositioned, although the tab store is on for non-measured runs (`tabsEnabled`, `vaultkeep.go:738`). The shelf can only be drained into a tab by hand (audit section 5.2, V), which is exactly the chore the Tidy exists for, so the manual Tidy hides the gap and the gap makes Tidy do the work of the chain.

## 3. What is missing to wire it

1. Production assignment: in `wireTidy` (or a sibling `wirePlayerChain`) set `k.Placer, k.Footprint = vaultplace.New(c), vault.DataFootprint(e.Data)`. One config, same guards (`err == nil && e.Data != nil`). Reuse the placer value: `vaultplace.New(c)` is cheap and stateless-looking (U: confirm it holds no per-hero state; `loot.vaultPlacer()` already caches one process-wide, `internal/loot/vaulttabs.go:74`).
2. Decide the knob gate. The comment says "when loot.vaultTabs is on"; that knob graduated to always-on outside measured runs (`tabsEnabled`), and `AddPlayer` already checks `st.TabsOn()`. No new knob is needed; ship ON per AGENTS.md "new work ships on" (V). The measured-run rule is satisfied because the store has tabs off under `D2BOT_RUN` (V, `tabsEnabled`).
3. The merge behaviour with the Tidy: a Tidy after wiring finds fewer shelf items; `PlanTidy` must keep treating a correctly placed item as `Same` (no move). Existing tests cover this for the planner; add one that runs the chain then the plan and expects zero moves (U, to write).
4. Remove the stale "Either nil" wording from the `keep.go` comment after wiring, or keep it as the degrade rule.

Wiring to the unlock (later): nothing more for Placer. The unlock row `auto_vault_tidy` (`data/unlocks/automations.json:24`, knob `loot.vaultTidyAuto` 1, V) is already present as a LOCKED placeholder: feat `boss_killed baal difficulty 0`, note "TBD: PLACEHOLDER rung (owner decision 2026-12-09)". The chain `unlock -> knob -> k.TidyAuto -> tidyDue -> runTidy` already exists (V, `tidy.go`). What is TBD is only the rung (the feat), which the owner parked for a later grill; ADR 0036 says the vault auto-sort and auto-sell are off in player runs until unlocked (V per the audit). Do not change the feat in any card here.

## 4. Files and functions to touch

- `cmd/d2bot/vaulttidy.go`: add the assignment (about 5 lines). `cmd/d2bot/vaultkeep.go` already calls `wireTidy`.
- `internal/vaultkeep/keep.go`: comment only.
- `internal/vaultkeep/place_test.go`, `equip_test.go`/`carry_test.go`: tests below.
- Optional S: an Orders-strip or ledger note when an item falls to the shelf because no tab had room (not needed to wire).
No change to `vaulttabs`, `vaultplace`, `watch`, the contract, ADRs or data.

## 5. Tests (two classes)

The existing `TestDirectEquipDisplacedTakesThePlayerChain` already loops `classes` (V, `place_test.go:34`) but sets `d.k.Placer` by hand, so it proves the chain, not the wiring. Needed:
1. A `cmd/d2bot` test that builds the keeper the way production does (the same wire function) and asserts `Placer != nil && Footprint != nil` when `e.Data` is present, and both nil when it is not (no panic). Run for a Sorceress and a Paladin hero name (the wire is class-agnostic, so the test proves it stays so, AGENTS.md "Build flexibility").
2. Equip displaced (order flow `equip.go:723` and direct `equipdirect.go:555`) and Stow with the wired keeper, for Sorceress and Paladin fixtures: a class-bound item (orb versus auric shield) goes to the claimer tab if one exists, else main, else a plain tab, else shelf; never refused.
3. Chain then `PlanTidy`: zero moves, `Same` true.
4. Measured run (`D2BOT_RUN` set): tabs off, `AddPlayer` is `st.Add`; assert no positioned record.
Tools: per package `go test ./internal/vaultkeep/ ./internal/vaulttabs/ ./cmd/d2bot/ -p 1` on the worker host for cmd/d2bot (big). U: not run here.

## 6. Risk

- Low: behaviour change is only where a displaced item lands (position instead of shelf); nothing is sold or dropped; `AddPlayer` falls back to `st.Add` on any planner miss and retries once on a stale version.
- A full vault: the shelf still takes the item; the Equip is not refused (V comment in `AddPlayer`).
- Ledger/golden churn: vault page fixtures that show shelf items after an Equip (`tools/uishots`, `vault.js` goldens) may change (U, check `tools/uishots/fixtures_vault.go`).
- Live proof: not possible offline; a live drill (equip an item that displaces another, read the position in `vault.json`) is `i`-instance work and is not part of the cheap card. U.
- Do not let this card touch the unlock row: the owner parked the ladder.

## 7. Card proposal (not created)

| # | Card | Size | Owns | Done when |
|---|---|---|---|---|
| 1 | `placerwire`: set `Keeper.Placer`/`Footprint` in production, tests for two classes (section 5 items 1 to 4) | S (about 60 lines plus tests) | `cmd/d2bot/vaulttidy.go`, `cmd/d2bot/*_test.go`, `internal/vaultkeep/{keep,place}*.go` | tests pass on the worker host; result says "not verified live" |
| 2 | `placerlive`: live drill for displaced-item placement on a throwaway Paladin and Sorceress (instance named by the coordinator) | S, T3 | docs/probes only | positions in the vault file, writes after start 0 |
| 3 | `tidyunlock` (BLOCKED on the owner's ladder grill): replace the placeholder feat of `auto_vault_tidy`, add the player-facing unlock text and a live check that the knob arrives at the next town visit | S | `data/unlocks/automations.json`, `docs/automation-unlocks.md` | owner picks the feat |
Card 1 is the only one to start now; 2 follows it; 3 waits.

## 8. Open questions for the coordinator

1. Is `Keeper.Placer` intentionally left nil until a later wave (the "tabapi" card, commit fd9cb2964, wrote the code but no wiring)? U: no ADR or doc states a reason; the git log of `place.go` has one commit.
2. Should the player chain also run for items "sent back" (the Keep reversal)? The comment lists it; the call sites found are Equip, direct Equip and Stow only.
