# Mode-keyed variables: hardcore values for the existing safety lines (2026-12-07)

> status: design note, docs only (card `hcmodevars`, TASK-11800). No code or data value changed. Rule: [ADR 0035](../adr/0035-one-system-mode-keyed-variables.md). All numbers proposed for hardcore below are S (inferred) until a hardcore arena cell measures them.

## 1. The rule in one paragraph

One routing, plan, executor and decision system for both modes. Hardcore may change the VALUES of existing variables (chicken, retreat, potion floors, portal versus leave, boss risk lines), never the code path that reads them. The mode is a key into data, resolved once at character load; the only code that reads the hardcore flag is the death consequence branch (no corpse run, no gold sweep).

## 2. Where the bot reads these variables today (V, read from the code at origin/main 2026-12-07)

| Variable | Where it lives | Read by |
|---|---|---|
| Chicken line `combat.chickenPct` (25), `combat.chickenHellPct` (30) | knob, `internal/env/tuning_combat.go` | `internal/combat/safety.go` (picks the Hell knob with `if in.Diff == d2.Hell`), `internal/resource/potion.go`, `internal/resource/hell.go` (floor), `internal/combat/hard.go` |
| Drink lines `combat.drinkLifePct` (55), `combat.drinkRejuvPct` (35), `combat.drinkRejuvBossPct` (50), `combat.packDrinkPct` (55), `combat.potionEmergencyPct` (30) | knobs, same file | `internal/combat`, `internal/resource/tuning.go` |
| Crowd and retreat lines `combat.crowdN` (8), `combat.crowdPortalPct` (70), `combat.crowdDrinkPct` (65), `combat.crowdFarPct` (55), `combat.curseRetreatPct` (60), `combat.kiteLifePct` (60) | knobs | `internal/combat/safety.go`; per-class overrides in the `safety` block of `internal/combat/classdata/profiles.json` (Barbarian `crowdN` 4, `crowdPortalPct` 45) |
| Engage and flee lines `resource.engageLifePct` (65), `resource.minEngageLifePct` (40), `resource.fleeLifePct` (50), `resource.retreatBelt` (0), `resource.hpReserve` (1) | knobs, `internal/env/tuning_resource.go` | `internal/resource` |
| Town-trip potion minimums `combat.townPotionMin` (2), `bot.resupplyPotions` (2), `town.tripMinHPPotions` (2), `resource.tripHPMin` (1), `resource.kitMinHP` (4), `resource.minFieldBeltPct` (0) | knobs | `internal/bot`, `internal/town`, `internal/resource` |
| Portal versus leave `bot.portalLifePct` (50, the guard that blocks a portal cast and leaves the game instead), `bot.noPortalWaitSec` (20), `bot.checkpointRetreatPct` (40, checkpoint off) | knobs, `internal/env/tuning_bot.go` | `internal/bot` guard |
| Death spiral `bot.spiralDeaths` (4), `bot.corpseReachLvl` (2) | knobs | `internal/bot/death.go`, `docs/deathspiral.md` |
| Boss rows `retreatPct`, `chickenPct`, `crowdN`, `crowdRetreatPct`, `pullMinPct`, `pullMinPotions` | data, `internal/boss/encounters.json` (Andariel rows: chicken 10 or 12, retreat 40 to 50, crowd 65 or 60, pullMinPotions 6) | `internal/boss/encounter.go` |
| Boss script lines `ChickenPct: 12`, `EscapePct: 30`, `DrinkPct: 50` | Go literals in `internal/boss/act1.go` to `act5.go` (not data) | `internal/boss` scripts |
| Boss knobs `boss.drinkPct` (0 = row), `boss.brPotions` (4), `boss.brMaxRetreats` (2) | knobs, `internal/env/tuning_boss.go` | `internal/boss` |
| Risk dial `bot.zoneDial` (1 balanced) | knob | quest board readiness margin |

Knob defaults, ranges and descriptions are generated in [docs/knobs.md](../knobs.md); the numbers above are copied for orientation only and the table there owns them.

Precedent: the Hell chicken line is already a per-condition value, done as a second knob plus a code branch (`safety.go`). The mode should not copy that shape (it would add `chickenHcPct`, `chickenHcHellPct`, ...); the mechanism below keys the value instead.

## 3. The mode flag today (V)

- `bot.Config.Hardcore` (`internal/bot/config.go`) is an operator config field, not read from the game. It is read only in `internal/bot/death.go` (no corpse run) and `internal/bot/goldsweep.go` (no sweep): the consequence branches ADR 0035 keeps.
- The character's own hardcore bit is parsed from the save header (`internal/charsel/header.go` flag 0x04, `internal/saves/progress.go` `d2s.FlagHardcore`) for the character list and progress, not passed into the bot's tuning. No runtime memory read of the bit exists in `internal/mem`.
- The decision key carries `hc`, forced to the constant `normal` (`internal/decide/context.go`, TASK-2341). It stays a constant (ADR 0035 item 5).
- Hardcore heroes cannot be created by the product: `charsel.HardcoreBuilt = false`. `cmd/pactprobe hc` and `launch.CharSpec{Hardcore: true}` can create one through the OOG flow for a probe.

## 4. Minimal mechanism (proposed)

1. **Mode overlay rows.** A data file per mode, `data/modevars/hardcore.json`, maps knob keys to values: `{"combat.chickenPct": 45, ...}`, each with a `source` and a tag (S until measured). Softcore has no file: the knob default is the softcore row. The file is validated against the knob registry (unknown key, value outside the knob range: error, not a warning).
2. **One resolution point.** `Config.BuildTuning` applies, in order: defaults, profile, mode overlay, explicit `tuning` overrides. The mode comes from the character at load: the save header bit, cross-checked with `Config.Hardcore`; a mismatch is a start error, never a silent pick. After that the code holds one `env.Tuning` and never asks the mode again.
3. **Data rows outside the knobs.** Rows that are data, not knobs (boss encounter rows, class `safety` blocks) take an optional `modes: {"hardcore": {field: value}}` object merged over the row when it is loaded, with the same validation. The boss script lines that are Go literals today move into data first (card 4 below), otherwise they cannot carry a mode row.
4. **Guard test.** A test lists every read of `Config.Hardcore` (and of the save bit) in `internal/` and fails on any file outside the consequence allowlist (`death.go`, `goldsweep.go`, the resolution point). That is how "the mode is a key, not a branch" stays true.
5. **Visible.** The resolved overlay is logged once at start (`mode hardcore: 6 rows`) and shown with the knobs in `GET /knobs`, so a run record says which values it used. Measured run records carry the mode.

Difficulty (Hell) keeps its knob for now; folding `chickenHellPct` into a `diff` dimension of the same overlay is possible later and is not proposed here.

## 5. First hardcore rows (proposed starting values, S)

Ordered by how directly a wrong value ends a hardcore run. Prior art is ideas only (GPL, nothing copied): Kolbot SoloPlay uses a chicken line of 45 in hardcore against 10 in softcore, and 25 against 10 in the Ancients fight (V in the earlier deep read, cited in [corpse-retrieval-prior-art](../research/priorart/corpse-retrieval-prior-art-2026-12-07.md)). The ratio, not the number, is what carries over: our softcore line is already higher than theirs.

| # | Variable | Softcore (today) | Hardcore start (S) | Why |
|---|---|---|---|---|
| 1 | `combat.chickenPct` | 25 | 45 (top of the knob range) | SoloPlay raises its line 4.5x in hardcore; ours starts at 25, so the range cap is the nearest sane value |
| 2 | `combat.chickenHellPct` | 30 | 50 (range cap) | same reasoning, Hell hits harder |
| 3 | Boss rows `chickenPct` (encounters.json) and boss script `ChickenPct` | 10 to 12 | 25 | SoloPlay's Ancients line 25 vs 10 |
| 4 | Boss rows `retreatPct` / `crowdRetreatPct` | 40 to 50 / 60 to 65 | +15 each (55 to 65 / 75 to 80) | keeps the gap above the raised chicken line; inferred |
| 5 | `combat.crowdPortalPct`, `combat.crowdFarPct` | 70, 55 | 80, 70 | leave a crowd earlier; inferred |
| 6 | `combat.townPotionMin`, `town.tripMinHPPotions`, `bot.resupplyPotions` | 2, 2, 2 | 4, 4, 4 (within each range) | a town trip before the belt is thin; inferred from the SME potion policy, not measured |
| 7 | `resource.minEngageLifePct`, `resource.retreatBelt` | 40, 0 | 55, 2 | do not start a pack hurt; leave instead of drinking the last potions; inferred |
| 8 | Portal versus leave: `bot.portalLifePct` | 50 | 30 (lower blocks more casts, so the guard leaves the game more often) | a 2 to 3 s cast surrounded is the classic hardcore death; inferred |
| 9 | `boss.brPotions`, encounter `pullMinPotions`, `pullMinPct` | 4, 6, 80 | 6, 8, 90 | a boss pull with a full kit only; inferred |
| 10 | `bot.zoneDial` default | 1 balanced | 0 cautious | the player can still move the dial; inferred |

Rows 1 to 3 and 8 are the first to build: they decide whether the hero leaves the game before the hit that would end the run. The rest follow once the first cell shows the price in kill time.

## 6. Evidence each row needs, and its cost

- **Cell.** A hardcore arena cell: a character created hardcore through the OOG flow (flag read back from the save header into the run record), uncheated (`writes after start: 0`), registered seeds (`data/seeds/heldout.d/`), 8 seeds per arm as in [arena-gates](../probes/arena-gates-2026-12-04.md), run on the worker host in the night window (ADR 0027).
- **A/A first.** Two arms with the SOFTCORE values on hardcore characters measure the noise (deaths per seed, chickens per seed, kill time). Then the softcore-value arm against the hardcore-row arm. A row is measured when its arm lowers deaths per seed beyond the A/A spread and the kill-time cost is stated.
- **Metric.** Hardcore success is survival: deaths per seed (each death ends that seed's character), then chickens per kill and minutes per kill as the cost. A row that trades every death for a chicken loop is not a win; the record says both.
- **Character cost.** A hardcore death consumes the character, so every seed needs a fresh character; the provenance rule applies (record each one in `docs/probes/test-characters.md`).
- **Machine cost.** About 2 x 8 seeds per row pair for A/A plus 8 per treatment arm; at the Andariel arena's run length that is about one night window per two rows (S, from the arena-gates timings).

## 7. Follow-up cards (proposals; ids assigned by the coordinator)

| Card | What | Owns (proposed) | Size |
|---|---|---|---|
| modeflag | Read the hardcore bit from the save header at character load into the bot config; mismatch with `Config.Hardcore` is a start error; carry the mode in run records | `internal/bot/config.go`, `internal/saves` reader call site, tests | 2 agent-hours |
| modevars | Overlay file `data/modevars/hardcore.json` (empty rows at first), loader and validation against the knob registry, applied in `BuildTuning` between profile and overrides, start log and `GET /knobs` mode field; tests on two classes | `internal/bot/config.go`, new `internal/modevars/`, `data/modevars/` | 4 agent-hours |
| modeguard | Test that fails on any read of the hardcore flag outside the consequence allowlist | new test under `internal/bot` or `tools/ci` | 1 agent-hour |
| bossliterals | Move boss script `ChickenPct`, `EscapePct`, `DrinkPct` literals from `internal/boss/act*.go` into data (a script table next to `encounters.json`), today's values unchanged | `internal/boss/` | 3 agent-hours |
| bossmoderows | Optional `modes.hardcore` object on encounter rows and class `safety` blocks, merged at load, validated | `internal/boss/encounter.go`, `internal/combat/classdata` loader | 2 agent-hours |
| hcarena | Arena scenario field for a hardcore fresh character per seed (OOG create, flag read back, provenance line), A/A cell with softcore values | arena tooling, `data/seeds/heldout.d/` | 4 agent-hours plus one night window |
| hcrows1 | First rows 1 to 3 and 8 of section 5 into `data/modevars/hardcore.json` with their arm against the A/A; values become measured or are revised | `data/modevars/`, a probe doc | 3 agent-hours plus one or two night windows |
| hcrows2 | Rows 4 to 7, 9, 10 the same way | same | 3 agent-hours plus two night windows |

Order: modeflag, modevars and modeguard first (no values, safe while hardcore is unbuilt); bossliterals and bossmoderows next; the arena cards only when a hardcore hero can be built and run (hardcore stays unbuilt until the T4 acceptance, docs/decisions.md Current truth).
