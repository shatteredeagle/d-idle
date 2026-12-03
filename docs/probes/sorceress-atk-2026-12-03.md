# Sorceress atk table vs Andariel (card sorcatk)

> status: offline only; nothing here ran live. Table and plan: docs/research/sorceress-andariel-damage-plan-2026-12-04.md. Tags: V = checked by a test or command in this card, U = unverified until a live run.

## What shipped (all opt-in, the default is unchanged)
- `internal/plandata/build-sorceress_normal30_atk.json` (combat `fire`, mana_heavy false), catalogued as an experimental table in `build-catalog.json`. V: `buildfile.CheckTable` clean; `internal/buildfile/sorcatk_test.go`: Fire Ball first point at clvl 12, no Static Field, default table still cold with Static Field and no Fire Ball, a fresh Sorceress still selects `sorceress_normal30`.
- Fire Ball at clvl 20 to 22 is above the per-level skill cap (U on game.exe): three lines added to `data/build-cap-ratchet.json` (cap findings only, enforced only if game.exe enforces the cap).
- Rows (`tools/provingground/scenarios/loadout-atk.json`): `loadout.sorceress-atk-andariel-board` (mirror of `loadout.paladin-andariel-board`, `trigger.build` the atk table, `boss_killed` Andariel assert, 3000 virtual minutes) and the arena cell `arena.andariel.sorceress-atk.l18-t10-merc`. V: `d2scenario validate`, goldens regenerated (`setup-golden -write`), `go test -short` of internal/scenario and cmd/d2scenario.

## Commands for the host (do not run on the dev box)
Board row (nightly window, hidden instance, one seed first):
`tools/provingground/run.sh -dir tools/provingground/scenarios -id loadout.sorceress-atk-andariel-board -class Sorceress -seed 11 -parallel 1 -out provingground-out/sorcatk-board`

Arena cell (agent/arenarun owns host runs; needs agent/bossarena code merged for the boss goal and report):
`tools/provingground/run.sh -dir tools/provingground/scenarios -id arena.andariel.sorceress-atk.l18-t10-merc -class Sorceress -seed 11 -repeat 3 -parallel 1 -out provingground-out/sorcatk-arena`
then `go run ./cmd/d2scenario bossarena report provingground-out/sorcatk-arena`.
Comparison cell with the default table: `d2scenario bossarena plan -class Sorceress -axis level -values 18 -gear T10 -merc on -attempts 3 -out OUT` (same cell, no `trigger.build`).

U to read first: `bossarena plan` has no build flag, so the atk cell is hand-written; whether a field start at level 18 applies the table's skill rows (the setup may leave skills to the default table). Check the `class-aware start ... levelerBuild=` log line and the hero's Fire Ball level before trusting a kill rate. Every arena run is CHEATED/IMPOSSIBLE-setup, mechanics only.

## Go gaps the damage plan names (not done; Go is outside this card)
1. Encounter row for the Sorceress: `internal/boss/encounters.json` rows are keyed by boss only (`Encounter` has no class field, V `internal/boss/encounter.go`), so the Andariel row (portal retreat at 45 percent, chicken 10, 3 trips) is shared by both classes. Survival lines, pre-portal and "no script kite" cannot be class-specific as data today. Proposal: an optional `class` or `combat` key on `Encounter` (row lookup by boss then class, fallback to the boss-only row), plus `kite: none`, `meleeBackoff: false`, `openers: []`, `portalOutPct 40` fields (damage plan section 7). No change made.
2. The script kite (review G4) still runs for Andariel; it wastes the seconds that kill her with Fire Ball.
3. Profile playing Frost Nova: not needed, the atk table does not buy it.
4. `bossarena plan` needs a `-build` flag so a cell can name its table.
