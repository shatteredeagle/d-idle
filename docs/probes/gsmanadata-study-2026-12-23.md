# gsmanadata: where mana regeneration and mana potion amounts live

> status: STUDY, doc only (card gsmanadata, TASK-75535), 2026-12-23. Not verified live; no code or data changed. Target: classic 1.14d (no D2R facts used). Tags: V = read by this agent at the file:line or row given, S = secondary (a doc of ours that cites a trace), U = not checked. The consumer is `ManaModel` in `internal/gearscore/derive_mana.go` (interface lines 27-39, use at 156-163).

## Answer in one table

| Quantity (ManaModel method) | Verdict | Where |
|---|---|---|
| Natural regen per second (`RegenPerSec(class, pool)`) | EXISTS as code, DERIVABLE as data | rule in `internal/resource/manamodel.go:8-32` (`ManaPerSec`); constant is the CharStats `ManaRegen` column, not loaded by `internal/data` |
| Potion restore (`PotionMana(class)`) | DERIVABLE | misc.txt `mp1`..`mp5` `calc1` and `len` are parsed by `internal/data/items.go`; class factor is a documented table, not in a data file |
| Mana per energy (`PerEnergy`, not asked, same gap family) | EXISTS | `data.CharClass.ManaPerEnergy`, `internal/data/skills.go:191,236` |

Nothing is "unavailable" in the game: every number is in the game tables or in a disassembly-backed doc. What is missing is a shipped, class-keyed data file that `internal/gearscore` can read without importing `internal/data` or `internal/resource`.

## 1. Natural mana regeneration per second

- The rule (V `internal/resource/manamodel.go:8-32`, S `docs/research/sk-mana-trace.md:13,64` which cites game.exe FUN_005806f0 as a disassembly read): each frame the game adds `max(maxMana*256 / (CharStats.ManaRegen * 25), 1)` 256ths of mana, then multiplies by `(100 + stat 27 manarecoverybonus)/100` (integer, on the truncated base), then adds flat stat 26 `manarecovery`. CharStats `ManaRegen` is 120 for every class (S `sk-mana-trace.md:64`, "D" there = read from the patched table with mpq-cat; so 3000 frames, `ManaRegenFrames = 3000`, `internal/resource/manamodel.go:11`). 25 frames a second (`FramesPerSec`, same file:14).
- So per second at 0 percent bonus, `ManaPerSec(maxMana, 0)` = `max(maxMana*256/3000,1) * 25 / 256`. Examples already documented: 45 max = 0.29/s, 100 max = 0.78/s, 250 max = 2.05/s (V `manamodel.go:26-27`, S `docs/fixmanamodel.md:9`). It depends on the pool (max mana), NOT on energy or level directly, and there is no difficulty term (S `sk-mana-trace.md:64`: no difficulty factor in the disassembly summary; U beyond that doc). Class enters only through `ManaRegen`, equal for all classes.
- Measured: V-d2d 45 max mana, 750 ticks = +2250/256 (S `fixmanamodel.md:9`, `sk-mana-trace.md:118`); not measured on game.exe offline here.
- `ManaModel.RegenPerSec(class, pool)` therefore needs no per-class table at all if the adapter is allowed the two constants (3000 frames, 25 fps). `mw.Regen` (`derive_mana.go:156`) is scaled by `(1+HaveRecovery/100)` at line 163, which matches the game's percent-on-truncated-base rule up to integer truncation (U: the truncation at small pools, `fixmanamodel.md:9`, is not modelled in the derivation).
- The table itself: CharStats.txt column `ManaRegen`. `internal/data` does not read it (V: `grep ManaRegen internal/data/*.go` has no hit; charstats columns loaded at `internal/data/schema.go:18` and `skills.go:236` are ManaPerMagic etc., no ManaRegen). The prior-art checkouts carry no CharStats.txt (V: the only excel folder in the Kolbot-family checkout, `kolbot-autoplay/d2bs/kolbot/sdk/data/global/excel/`, holds states.txt only; its states.txt line 87 `nomanaregen 85` and line 137 `shrine_mana_regen 135` are state ids, not rates). Kolbot-SoloPlay has no regen number (only stat ids 26/27 in sdk.js). The private fork: only to name it, the table is CharStats.txt (U: not opened).
- Where game tables come from: `data.LoadInstall(installDir)` reads straight from the MPQs of the game directory (V `internal/data/extract.go:378`), so they exist on the worker host only, never in this repo.

Adding it as data: a one-row-per-class json is nearly pointless (all 120). Recommended: no data file; two named constants in the adapter, tagged V read with the doc line above. If the owner wants it "as data", `internal/gearscore/testdata`-style is wrong (testdata is not shipped); use a new `internal/gearscore/manadata.json` (go:embed, as `weights.json` at `score.go:20`). Hash: `internal/gearscore` is NOT in `plandata.FS` so it is outside `tables_hash` (V `docs/probes/hash-classdata-2026-12-22.md:7`: `tablesHash` walks `plandata.FS` only; classdata is listed as unhashed at line 26). Only putting it under `internal/plandata` would hash it, which is the wrong place for a game constant.

## 2. Mana potion restore amounts

- Table: misc.txt rows `mp1`..`mp5` (Minor, Light, regular, Greater, Super Mana Potion in the usual 1.14d naming; the names are U here, the codes are V in `fid-potions.md:11-26`). The loader already parses `pSpell`, `state`, `len`, `stat1`, `calc1` for misc rows (V `internal/data/items.go:126` column list, `:151` fields `Spell/Len/Stat1/Calc1`). So amount and duration are DERIVABLE from `db.ItemByCode("mp1")` etc. when a DB is open.
- Values (S `docs/probes/fid/fid-potions.md:14-20` and `sk-mana-trace.md:14,67`, from misc.txt read with mpq-cat plus a disassembly of FUN_005be3f0): mp1..mp5 = 20 / 40 / 80 / 150 / 250 mana, flat (no percent form for mana potions; percent is for rejuvenation only, 35 percent mana, `fid-potions.md:39`), delivered over `len` = 128 frames (5.12 s) as stat manarecovery in 256ths per tick; a re-drink joins what is left (`potioneffect.go:8-10` is the healing twin, V).
- Class factor on the amount (V run per `fid-potions.md:24-33`, FUN_0062a620): Amazon, Paladin, Assassin x1.5; Sorceress, Necromancer, Druid x2; Barbarian x1. Not in any data file (only in docs; the life twin is hard-coded at `internal/combat/potioneffect.go:20-27`, V). Extra: energy above 0 gives a double-fill roll, about (energy-1)/4 percent (S `fid-potions.md:35`); an expected-value term of that size is derivable from the energy total if the model wants it (the derivation does not use it today).
- Per-tick amounts: potion = amount / 128 frames per frame; in the ManaModel the supply is `ManaPotions * PotionMana` over a window (`derive_mana.go:163`), so `PotionMana(class)` is the total of one drink = base * factor. Given tier choice: the belt tier is the caller's; the interface has no tier parameter, so the adapter needs the tier from the build or the hero's belt (open question, section 5).
- Prior art: SoloLeveling and the other Kolbot checkouts hold no restore amounts (grep for `manarecovery` in the prior-art checkouts finds only stat-id aliases in `NTItemAlias.dbl`, `sdk.js`, `stats.txt`; no potion amounts). So prior art cannot be a source.

## 3. Can they be added as data files

Proposed file: `internal/gearscore/manadata.json`, embedded like `weights.json`, loaded and validated by a small constructor (a new `ManaModel` implementation lives in whatever lane owns the adapter; this hero package must not import `internal/data`, `internal/power`, `internal/reach`, see `derive_mana.go:19-21` comment). Schema (all V-tagged in the file by a `source` string per row):

```json
{
  "schema": "gearscore-manadata/1",
  "regen": {"frames_per_regen_unit": 120, "fps": 25, "source": "CharStats.ManaRegen 120 all classes, FUN_005806f0"},
  "potions": {"mp1": {"mana": 20, "frames": 128}, "mp2": {"mana": 40, "frames": 128},
              "mp3": {"mana": 80, "frames": 128}, "mp4": {"mana": 150, "frames": 128},
              "mp5": {"mana": 250, "frames": 128}},
  "class_potion_x100": {"Amazon": 150, "Paladin": 150, "Assassin": 150, "Sorceress": 200,
                        "Necromancer": 200, "Druid": 200, "Barbarian": 100}
}
```

- Hashed? No: outside `plandata.FS`, so outside `tables_hash`; it moves the ship digest only if the digest covers embedded `internal/gearscore` data (U: not checked; `hash-classdata-2026-12-22.md:38` says the digest covers the embedded data above and extras). Gear score is report-only until a run uses it, so unhashed is acceptable now; revisit when the bot's play depends on it (the doc `hash-classdata-2026-12-22.md` proposes options A/B/C, owner's call).
- Provenance risk: these are copied from a table that lives only on the worker host; a test should recompute them from `data.LoadInstall` when a game directory exists (skip otherwise), so a patched table cannot drift silently. Not written here.
- Alternative (no file): the adapter reads `data.DB` (misc `Calc1`/`Len`, charstats) in a bot-lane package and hands numbers to the interface; the class factors and the 3000-frame constant would still be code constants. This keeps one source (the MPQs) but only works where a game directory is present, which tests on a small box lack.

## 4. If the adapter cannot get the data

Error text for a class not in the table or a missing row: `gearscore: derived mana: unknown class %q in mana data (manadata.json class_potion_x100)` and `... no potion row %q (misc.txt mp1..mp5)`; for a DB-backed adapter without game tables: `gearscore: derived mana: charstats.txt ManaRegen not loaded (internal/data does not read it)` and `misc.txt row %q has no calc1/len`. Never fall back to a default class (AGENTS.md build-flexibility rule).

## 5. Open questions

1. Potion tier: `PotionMana(class)` has no tier argument; pick from the belt spec (`internal/resource/beltspec.json`, U) or add a parameter.
2. The Sorceress and Paladin energy rate (`PerEnergy`) comes from CharStats ManaPerMagic (quarter points, 4 = 1 per point, V `skills.go:188-189`): the adapter needs the same /4 scaling.
3. Integer truncation of regen at small pools (S `fixmanamodel.md:9`) is not in the float derivation; the difference matters only below about 47 max mana.
4. Difficulty and the mercenary or shrine "mana regen" state (state 135, `shrine_mana_regen`) are not modelled; U whether state 135 changes the rate.
5. Two sources of truth: `internal/agency/caps.go:70-76` `ManaCfg` holds a separate U sustain budget (`RegenFracPerSec`), which disagrees with the game rule above (all U there); they should not be merged without a card.
