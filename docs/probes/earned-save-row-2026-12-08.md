# Row from the earned before_andariel save (card earnedsave, 2026-12-08)

Tags: V verified today (how named), S another doc, U unverified. Offline only; no game ran.

## Done
- Promoted the Sorceress earned run 2730 `before_andariel` snapshot (V `d2splits promote`: "Sorceress, clvl 18, EARNED, writes after start 0", exit 0) into the lab hero corpus as `sorc-earned-before-andariel-2730`. The corpus is the lab's `hero-corpus` directory next to the other lab dirs on the worker host (it holds `pal-canary-clvl20`, `sorc-earned-clvl20`, `sorc-earned-clvl21` and now this set; V listed, writable by the agent user). `PG_HERO_CORPUS` is not exported in the shell: pass it on the run line. Nothing else was added to the corpus. Set sha256 prefix `4152668bcee7`, hero `Pglevelfres2730`, clvl 18, game minute 1242, bot commit `tree-3d498fa43f1a`, fork pin `d2d.lab` (V manifest.json).
- Row `arena.andariel.sorceress.from-earned-save` in `tools/provingground/scenarios/earnedsave.json`: `pre {hero_profile banked, from_save}`, no setup verb, no `gear_tier`, default difficulty, class Sorceress, `expect_label` Earned. V `d2scenario validate`: "best Earned, expect Earned" (RunLabelOf: setup tag EARNED from the lab-played provenance, knobs `resource.gearDecisions` and `leveler.gearScore` on, as in the row that played the save). Seeds 3600 to 3607 are free (V grep of data and tools) and registered in `data/seeds/heldout.d/earned16.json`. tiers.json row (T4, map) and `setup-banked.tsv` regenerated (`d2scenario setup-golden -write`).
- Not an official row: the three official Andariel rows keep their kits until this row has a judged run (E4 proper).
- Paladin: no `before_andariel` snapshot exists (runs 2620 to 2627 ran before splitbandy merged), so no Paladin twin; needs one earned Paladin rerun first. Necromancer has no earned run at all.

## Run command (coordinator, worker host, hidden lab slots; not run here)
```
PG_HERO_CORPUS=<lab dir>/hero-corpus PG_DIR=<lab dir>/earnedsave PG_D2D_BIN=<lab d2d binary> PG_DATA=<lab dir>/data D2D_AGENT=earnedsave \
  tools/agentrun.sh earnedsave -- nice -n 10 tools/provingground/run.sh -id arena.andariel.sorceress.from-earned-save -class Sorceress -seed 3600 -parallel 1 -out <lab dir>/earnedsave/out1
```
For a certification-grade reading use `d2scenario run -id ... -seed N` from a clean tree at a commit on origin/main (S docs/process/run-labels.md).

## What must hold for the run to count (Earned)
1. Corpus key present, files match the `set.json` hashes (the runner checks; else BLOCKED).
2. `writes after start: 0` in the ledger; the ledger line carries `from_save`, `save_provenance lab-played`, setup tag EARNED, no gear-tag.
3. Seed registered (3600 to 3607), clean tree, commit on origin/main, runner judgment GREEN or RED.
4. Knobs as in the row (the label basis needs gear decisions and gear score on) and the same bot build table as the earned run; a bot older than the one that played the save can still run it, but say the commit in the record.
5. The d2d loads the hero (see below); a save the d2d refuses is BLOCKED, not a RED.
6. Caveat to print with any result: one hero, so seeds vary only the post-load RNG (S earned-snapshots doc, section 6).

## Portability to the lab d2d (U until the check runs)
The save was written by the lab d2d with pin `d2d.lab` (V manifest). Whether the d2d build of the run loads it is U (docs say so). Cheap test, about 2 game minutes, no gate seed: run the same row on an unregistered exploratory seed (for example `-seed 13`) and stop the slot after the first prep line (no budget flag is assumed) and read the prep line for `hero level 18` and the area (Act 1 town) in the slot log; label will read Unverified (seed not registered), which is fine for a load check. Do not spend 3600 to 3607 on it.

## Proposed test-characters.md row
Added to `docs/probes/test-characters.md` (below).
