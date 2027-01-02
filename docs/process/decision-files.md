# Decision files: which files carry which decision

> status: proposed (card TASK-76350, `dtcharter`). Source: decision-tree review of 2027-01-02, sections 4 and 5.4, owner decisions 2027-01-03 ("one lane per decision"). The tags themselves go into the third column of `tools/lanes/lanes.tsv` in card TASK-76356; this page is the list that card reads, and the lanes file is not edited here. Charter: `docs/process/architecture-owner.md`. Tags: V read in this repo now (lane from `python3 -I tools/lanes/check.py --lane-of <path>`, file existence by `ls`), S from the review, U not verified.

## Card keys

- `decision: <name>` with one of `survival`, `trip`, `merc`, `gear`, `next`, `build`, `facts`. A card that changes a file tagged with that decision carries it. The card names ONE decision; a change across two decisions is two cards.
- `arch-ok: true`. Set only by the architecture owner. Required, with `decision:`, on any card that changes a tagged file. Works like `allow-adr` in `tools/ci/ownscheck.py`. Enforcement is card `dtarchtags` (not yet merged: until then the coordinator checks by hand).

## Rules for a card in a decision file

1. It states either the one rule inside the owner function that it changes, or the one path it deletes.
2. Not allowed: a new emit site, a new latch or cooldown, a new threshold site, a new mode switch, a new dark knob. Logic changes ship on; a revert is the safety net.
3. The owner function and the deletion of the old path merge together. No shadow, no switch between old and new.
4. A behaviour card names its metric and the command that reads it from the log, and stays `Proposed` (not `Verify`) until a group is assigned to read it.
5. Proof by kind: dead stock needs a run-based proof, not grep (P-dead); a merge of duplicates needs an exhaustive differential or a replay of logged states (P-diff, P-replay); a new rule needs a before/after reading (P-arms). The proof names are the review's section 4.0.
6. No new knob, override or threshold unless the same change deletes one; the result gives the counts before and after (the freeze, until the count gate exists).
7. Cards already merged are untouched; cards in flight in a decision file pass through the architecture owner once.

## The lists

"Lane now" is the manifest today (V). "Lane after" is the one lane of that decision (owner 2027-01-03; S for the split, review 5.4). A file already in the target lane needs no move. File names marked (U) come from the review's maps and were not all opened for this card; card TASK-76356 confirms each when it writes the tags. Directories count as every file in them unless the row says otherwise.

### survival (verdict to drink, step away, portal, leave, chicken) - lane after: hero

| Path | Lane now | Note |
|---|---|---|
| `internal/combat/` (the fighter, `safety`, `decideBase`) | hero | stays |
| `internal/combat/bandhealth.json` | hero | a delete target (S) |
| `internal/combat/classdata/` | hero | the class survival row goes here |
| `internal/resource/` (`castguard.go`, `abort.go`, potion policy) | hero | stays |
| `internal/survival/`, `internal/survival/params.json` | bot | moves to hero |
| `internal/bot/loop.go` (the guard filters, leave emit sites) | bot | the filter part moves to hero as its own file (U: the file split is a card) |
| `internal/boss/` (the boss runner's life lines), `internal/boss/encounters.json` | bot | only the life lines move; the boss script stays with `next` |
| `internal/decide/` | bot | moves to hero (U: only if it holds the survival thresholds) |
| `data/modevars/` | bot | the survival overlay moves (U) |

### trip (the supply trip, belt low, kit, gold basis) - lane after: hero

| Path | Lane now | Note |
|---|---|---|
| `internal/town/`, `internal/town/supplypolicy.json` | hero | stays |
| `internal/resource/` (`tripBudget` family, belt plan) | hero | stays |
| `internal/supply/` | hero | stays |
| `internal/bot/goal.go`: `choresDue` and `tripState` | bot | move out into their own file first (takes the trip off the hot file `internal/bot/goal.go`, review 5.4), then that file goes to hero. A hot-file rule applies: the integrator applies it |
| `internal/bot/` trip wrappers: `repairtrip.go`, `tripreturn.go`, `townloop.go`, `townguard.go` (and their tests) | bot | move to hero (V: the files exist; U: which wrappers the decision keeps) |
| `internal/plandata/chores-defaults.json` (`town_trip` rows) | bot | a delete target (S); moves with the decision (U path) |

### merc (revive, hire, merc gear) - lane after: hero

| Path | Lane now | Note |
|---|---|---|
| `internal/merc/` | hero | stays |
| `internal/d2dmerc/` | hero | stays |
| `internal/env/tuning_merc.go` | hero | stays |
| `cmd/d2bot/mercwire.go` | bot | moves to hero (review 5.4; lane-of answers `bot`, so the manifest needs a line for this file) |
| `internal/bot/mercclaim.go`, `mercwait.go` and their tests | bot | move to hero |
| `docs/contracts/merc-policy.md` | hero | stays |
| `data/unlocks/automations.json` | bot | the unlock values live only here (S); stays, it is data of `next` too (two readers, one writer, see Notes) |

### gear (comparator, vendor upgrade buyer, reserve) - lane after: hero

| Path | Lane now | Note |
|---|---|---|
| `internal/gear/`, `internal/gearscore/`, `internal/loot/`, `internal/lootrules/`, `internal/itemreq/`, `internal/invdesk/` | hero | stays |
| `internal/leveler/` gear path (`ChooseGearFor`, `leveler.Shop`) | bot | the chosen buyer (S); moves to hero with the gear-path files (U: a file split from the leveler's spend path, which stays with `build`) |
| `internal/bot/gearadvice.go`, `geargate.go`, `gearplayer_test.go` | bot | move to hero (V: files exist) |
| `data/gearTiers/` | hero | stays |

### next (what to do next, boss start, readiness, routes, board) - lane after: bot

| Path | Lane now | Note |
|---|---|---|
| `internal/plandata/actgates.json`, `runs.json`, `admission.json` | bot | stays (the boss-start row, one per class) |
| `data/questboard/` (`readiness`, `resume`, `refusal`) | bot | stays |
| `internal/task/`, `internal/readiness/`, `internal/diffready/` | bot | stays (`readiness` is a delete target, S) |
| `internal/bot/goal.go` (the rest after `choresDue` leaves) | bot | stays; hot file |
| `internal/boss/` (the boss script, gate and start) | bot | stays |

### build (the hero's table, points, spend) - lane after: bot

| Path | Lane now | Note |
|---|---|---|
| `internal/build/`, `internal/skilltree/` | bot | stays |
| `internal/plandata/build-catalog.json` | bot | stays (the defaults data place) |
| `internal/leveler/` (spend path, `unlocks.go`) | bot | stays; the spend path merges into the desk |

### facts (the inputs every decision reads: healing count, gold basis, belt, merc state) - lane after: hero

Facts are read by all six other decisions, so they are tagged separately, with their own owner function each (one healing count, one wealth function).

| Path | Lane now | Note |
|---|---|---|
| `internal/supply/` (`CountOf` target, review 4.4) | hero | stays |
| `internal/resource/` (belt and wealth readers) | hero | stays |
| `internal/mem/` reads of belt, gold, merc state | bot | not tagged; facts are derived above the memory layer (U) |

## Notes

- A file read by two decisions carries one tag, the decision that writes the value; the reader follows through the owner function, not through a second tag. Where this page lists a file in two tables, the tag goes to the first table and the second row is a pointer (U, TASK-76356 settles each).
- Tag form in the third column of `tools/lanes/lanes.tsv` is an area: lowercase letters, digits, dashes (V: header of that file). Use the decision name as the area (`survival`, `trip`, `merc`, `gear`, `next`, `build`, `facts`). The lane checks ignore the area today.
- Counts of these files, and which of them are dead stock, are the review's inventory; this page lists where the tag goes, not what is deleted.
