# Decision: mercenary (hire, revive, hold, leave)

> status: proposed (card dtdecpages). Not in force; Numbers are the review's Phase 2e targets (section 7). Map M4. Index: [README](README.md). The merc policy contract (`docs/contracts/merc-policy.md`) is not changed by this page.

## Owner function

- **Target:** `merc.ShouldRevive` (`internal/merc/policy.go`) with one context builder (`mercCtx`), returning decision and need. The field guard (`combat/mercfield.go`), the gold farm, the trip request and the player button call it.
- **Today (U, M4):** the question "may the bot pay gold for the merc now" is answered by 9 bars with different inputs, prices and purses (`ShouldRevive` plus 7 lookalikes, 9 entry points R1..R9). One arm showed 434 merc-down town-portal leaves in 3.4 h (median gap 6.5 s), 17 followed by a revive. The guard `mercbroke` (1c5dd3bb0f) is the 9th bar, not a merge.

## Data place

- **Target:** `e.Tune.Merc` read live (delete the `w.knobs` snapshot and the hand-kept re-read list in `cmd/d2bot/mercwire.go`); unlock values only in `data/unlocks/automations.json`.
- **Today (U):** values differ by context rather than by hero: `merc.auto` (lab 1, packaged app 0 until the Andariel unlock), `merc.revivePursePct` (lab 0, unlock 50); three places hold the unlock value (`automations.json`, `release/features.json`, `tools/provingground/scenarios/apppreset.json`) plus the preset. Measured lab rows therefore do not run the product's revive rule (owner question 7: lab equals product).

## Paths and threshold sites today

| What | Count | Tag | Re-count command |
|---|---|---|---|
| Revive bars | 9 (`ShouldRevive` + B2..B8) | U (M4 4) | none |
| Hire paths, all inert | 7 (H1..H7) | U | `git grep -n 'w\.hirer\s*=' cmd \| wc -l` = 0 V (nothing assigns the hire-window reader, so no paid hire can run; the map's claim) |
| `merc.*` knobs | 31 | V | `grep -c '{Key:' internal/env/tuning_merc.go` = 31; README group command = 31. Measure: registered knob rows with the `merc.` prefix (`{Key:` entries of `tuning_merc.go`, rows of `docs/knobs.md`). The map's 32 (its own tally from `tuning_merc.go:6-37`) could not be reproduced; the extra one was not located, and the page number is 31 |
| Adjacent knobs / retired merc knobs / reason codes / switches | 11 / 6 / 24 / 5 | U | none |
| Knobs with no effect on the shipped path | 11 of 32 (+5 adjacent) | U | P-dead first |
| Claim paths / predicate copies | 5 / 5 | U | none |
| Aura sources (disagree for 3 of 7 classes at Nightmare) | 5 | U | none |

## Proof kind

Dead stock (paid-hire stack, `MercDied`, `MercAliveGate`, `Ctx.HaveTP`, `Knobs.Auto`, display-only `survival.Ledger.Revive`, the gold farm for a merc never owned): **P-dead**. Merging the 5 live bars: **P-diff** over gold x price x kit x back-off x purse share, listed intended difference: the field guard now also sees the cap, the back-off and the purse share. Behaviour: **P-arms** on merc-down leaves per game minute (0.022, must not rise).

## Numbers

| counter | today | target | tag |
|---|---|---|---|
| Revive bars | 9 | 1 | U |
| `merc.*` knobs | 32 (map), 31 (recount) | about 15 | U / V |
| Switches | 5 | 2 | U |
| Hire paths | 7 (all inert) | 0 until a window reader exists | U |
| Claim predicate copies | 5 | 1 (`mercClaimable`) | U |
| Merc-down leaves per game minute | 0.022 | not above 0.022 | U |

## Disagreements between map and recount

- `merc.*` knobs: 31 registered rows (measure of the K counter) against 32 (map's own tally, not reproduced); the K-counter one is the page number.
- Everything else is U from the map.
