# Legit hero audit (internal/legit)

> status: current (cards legitfacts, legitcore, legitcli; Phase 1 of docs/design/legit-hero-generator-2026-11-28.md).

Tags: V = verified (how is named), S = secondary, U = unverified.

## What it is

`internal/legit` audits the END STATE of a hero (a `.d2s`) against rules built from our extracted tables (`internal/data`: charstats, skills, experience) plus the constants in `data/legit/facts.json`. It never writes a save, and nothing in the save path (`internal/savesafe`) calls it: legitimacy is about evidence, validity is about corruption. A clean audit never raises a hero's evidence class.

Severities: `impossible` (only rules whose status is V), `suspicious` (reachable but odd, or a V-rule check that depends on a U reading), `unchecked` (the rule could not run or its own status is S or U and it failed), `unsupported` (hardcore, classic: not judged), `info`.

## Facts (card legitfacts)

`data/legit/facts.json`, each fact tagged. Read in the d2d fork source (commit bf7671a78) and summarised in our own words; the owner accepted fork source plus own summary as V (2026-11-28). No fork code is copied.

- Every quest reward is earned once PER DIFFICULTY (V): the save has one quest block per difficulty and the fork pays each reward from the active difficulty's block. Den of Evil +1 skill, Radament +1 skill (only when the Book of Skill is read), Lam Esen +5 stat, Izual +2 skill, Golden Bird +20 max life (Potion of Life), Anya +10 all resist (S, not read).
- Purse cap: character level x 10000 (V fork loot pickup). Stash cap: flat 2,500,000 (V fork stash deposit).
- Rite of Passage gate: level 20, 40, 60 by difficulty (V fork).
- Which quest-word bit means "reward paid" stays U (internal/saves/progress.go). The skill and stat budgets therefore bound `impossible` by every quest whose word is non-zero (the most generous reading) and report the bit-0 reading only as `suspicious`.

Reconciled (V): `docs/plan/data/quest-points.json` (and its embedded copy `internal/plandata/quest-points.json`) said `difficulty: normal` for Den of Evil, Lam Esen and Golden Bird; the fork pays all three in every difficulty, as `data/heroes/rules.json` said. The JSON rows now say `all`.

## Dead ends and limits

- P6 (life and mana formula) is not built: what the saved max values include is U.
- Items are not audited: `internal/cheat/d2s` keeps the item section raw.
- The fork is d2d, not game.exe: a V here is "d2d does this", which the owner accepts; a disagreement with game.exe is a fork issue.

## Engine and tools (cards legitcore, legitcli)

- `legit.Budget(tables, BudgetIn{Class, Level, Quests [3][]id, Difficulty})` returns stat, skill (and book), purse, stash, experience range, Rite gate and per-skill rules (maxlvl, reqlevel, prerequisites). An unknown class, level or quest id is an error naming it.
- `legit.Validate(tables, hero)` / `ValidateSave(tables, bytes)` run H2 (hardcore, classic, ladder, unknown class: `unsupported`), H3 (S), H4, P1, P2, P3, P4, G1 (V: `impossible`), Q1, Q2 (S) and Q3 (U bit: `unchecked`). P6 and Q4 are not built.
- `d2bot ops save check --legit [--tables DIR]` prints `legit` and `legit-finding` lines after each valid live file's validity line; the exit code stays the validity verdict. Tables: `--tables`, `$D2BOT_TABLES`, else `<data>/cache/tables`; without them the line says `unchecked (no tables ...)`.
- `tools/hero-kit/herokit.py validate` counts quest rewards per quest taken and per difficulty from facts.json: `hero.quests_taken` (`{"normal": [ids], ...}`) when the template has it, else every reward of earlier difficulties and of acts up to the hero's act (the generous bound, so a legit hero is never tagged IMPOSSIBLE). The Python path still uses data/heroes/rules.json for class bases; calling the Go engine from it is not done.

## Findings

- Reward bit (V on three played sandbox saves, 2026-11-28): the Sorceress and the Necromancer (clvl 8) hold 8 skill points, so Den of Evil was paid, yet their Den word has no bit 0 (values 0x0014 and 0x2016); the Paladin's is 0x2001. So "bit 0 = reward paid" is wrong for d2d at least for Den; the audit reports that reading as `suspicious` only. Whether game.exe sets bit 0 there is U (a fork question if it does). Since legitbit the audit treats Den of Evil bit 0 as U in both directions: a non-zero Den word counts the quest and the skill point is accepted paid or unpaid (`facts.json` `reward_bit: U`, test `TestDenOfEvilBitZeroIsUnchecked`).
- Golden tests: `sorc.d2s`, `necro.d2s`, `paladin.d2s` are copies of sandbox backups kept in a lab corpus dir named by `$D2LEGIT_CORPUS` (on the worker host); `tools/ci/check.sh` forbids `.d2s` files in the tree, so they are not committed. The golden and `ops save check --legit` tests run when the corpus and the extracted tables are present and skip otherwise.
