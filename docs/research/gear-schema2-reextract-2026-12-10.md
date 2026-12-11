# Gear tables schema 2: what the re-extraction is and what it changes (2026-12-10)

> status: research note for held branch agent/w-dualwield (tip 8ba36c40e, TASK-48601). Docs only. Tags: V = run or read by the author this session (how given), U = inferred.

## 1. What the tables are and what schema 2 adds
- V (read `internal/gear/tables.go`): the gear tables are NOT in the repo and NOT embedded. `gear.ExtractTables` reads `itemtypes`, `weapons`, `misc`, `armor`, `skills`, `charstats` from the user's MPQs (Patch_D2 over d2exp over d2data) and writes `gear.json`, `armor.json`, `stamp.json` to `$D2_TABLES_DIR` or `~/.cache/d2lod/tables`. The only generator is `cmd/d2tables` (Go; `internal/gear/gen_builds.py` is a separate build-table script).
- V: `main` has `tablesSchema = 1`. The branch sets `tablesSchema = 2` and adds `ItypeB`/`EtypeB` (JSON `itypeb`/`etypeb`) to `skillRow`, filled from skills.txt columns `itypeb1..3` / `etypeb1..2`. Nothing else in the extractor changes.
- V (scratch extraction, section 3): only 5 of 210 skill rows have a non-empty itypeb: Barbarian Double Swing (mele), Double Throw (thro), Frenzy (mele); Assassin Dragon Claw (h2h), Weapon Block (h2h). All etypeb are empty. The Assassin rows are a side effect: the branch's pair rule applies to them too (claws in both hands), which the card does not mention.

## 2. Hashing and shipping
- V: `effcfg` `tables_hash` covers only the embedded `internal/plandata` FS (`tablesHash()` in `internal/effcfg/effcfg.go`), not the gear cache. `go run ./cmd/effcfg --app` printed hash `bfaf8094fdc6` (tables_hash `013b1325d246`) identically with `D2_TABLES_DIR` pointing at the schema-1 and the schema-2 extraction. So re-extraction is hash-neutral; the schema constant and the code that reads itypeb are code, not config. Hashed gear-like files: none from the gear package (plandata only).
- V: the packaged app sets `D2_DATA_DIR` from the d2d data dir (`cmd/d2bot/main.go` ~l.267), and `loadTables` re-extracts when `dataDir != ""` and `TablesCurrent` is false; `TablesCurrent` returns false on a schema mismatch. So with a data dir configured a schema bump re-extracts automatically at first start (about 1 MB, seconds). Where `D2_DATA_DIR` is unset the old cache is read as is.

## 3. Scratch re-extraction (V, run 2026-12-10)
- Command: `d2tables --data ~/d2d-lab/data --out <scratch> --force`, built from main (schema 1) and from the branch (schema 2), outputs in the session scratchpad only; no repo worktree touched. Inputs: `d2data.mpq`, `d2exp.mpq`, `Patch_D2.mpq` in `~/d2d-lab/data` on this host (stamp sizes 269191615 / 250156780 / 5727413 as in the existing cache).
- Diff: `armor.json` byte-identical; `gear.json` 102371 -> 107439 bytes (+5 KB, +5%); `types`, `bases`, `classes` equal; `skills`: every one of the 210 rows gains `itypeb` and `etypeb` (empty lists on 205), and with those two keys dropped all rows equal schema 1. So: new fields only, no value changes, no other behaviour moves.
- Side note (V): this host's live cache `~/.cache/d2lod/tables/gear.json` (modified 2026-12-10 19:45) already contains `itypeb` on skills but its `stamp.json` still says schema 1 (Nov 30) and the file differs from a clean schema-2 extraction (207 skill rows differ, e.g. Battle Cry lacks the empty `etypeb`/`itypeb` keys). Someone patched it by hand or with another build; treat that cache as untrusted and re-run `d2tables --force` on the worker hosts.

## 4. Effect of the rule off vs on (V from the branch diff, U where marked)
- Main today: `combat.dualWieldOK` has a hard-coded map `{"Frenzy"}` (off hand must be melee); Double Swing and Double Throw have no pair check.
- Branch: the map is removed and `gear.SkillHandsOK` applies the pair rule from itypeb. With a schema-1 cache (rule "off") itypeb is empty, so the pair check never fires and the branch would be a REGRESSION against main: Frenzy would be allowed again with a lone weapon or a shield. The validator `scenario.CheckTierMainAttack` and its allowlist (4 Barbarian rows) read the same tables, so on an old cache U it passes tier kits that cannot cast (or skips them); the card's red-before tests use fixture tables and are unaffected.
- On (schema-2 cache): Frenzy, Double Swing, Double Throw (and Dragon Claw, Weapon Block) drop out of `gearFilter` unless both hands hold a matching item type; Barbarian tier kits with an axe + shield (T10/T18/T24 Double Swing, T30 Frenzy) are exactly the allowlisted rows.
- So "leave the rule off in 0.1.8" is not neutral if the branch merges: the old Frenzy gate disappears. Options: (a) do not merge the branch into 0.1.8; main keeps its Frenzy-only map; (b) merge it, and require `d2tables --force` on every host before any Barbarian run (the app self-heals when `D2_DATA_DIR` is set).

## 5. Plan (recommendation)
1. 0.1.8: keep main as is (Frenzy map), or merge the branch only with a startup guard that treats a schema-1 cache as stale even without a data dir (not in the branch today).
2. 0.1.9 Barbarian card: merge w-dualwield with the kit fixes; run `go run ./cmd/d2tables --data <mpq dir> --force` on the worker hosts and CI cache, then re-run the Barbarian tier validator and the 4 allowlist rows (they should empty out as kits are fixed).
3. Correction to the premise "hash-changing": the re-extraction itself does not change the config hash (section 2); only the behaviour change in play does, and that is by design.
