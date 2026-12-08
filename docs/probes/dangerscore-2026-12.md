# Danger score probe notes (card dangerscore, 2026-12-05 to 12-08)

> status: current. Result and table: docs/research/danger-score-fight-decisions-2026-12-08.md; design: docs/research/danger-score-2026-12-05.md. Tags V/S/U as in AGENTS.md.

- Seeds 2100-2107 registered first (data/seeds/heldout.d/dangerscore.json, commit before any run). Rows: dangerscore-2026-12.rows.json (4 rows: Paladin and Sorceress, clvl 14 and 18). Arms through `D2SCEN_KNOBS=combat.dangerScore=0|1`; A/A = a second `0` arm at clvl 14.
- Host: the desktop worker at nice 19 (the Mac minis and the builder were full; the Windows lab came online after the rows were running, and mixing hosts inside a cell would confound the arms, so every cell stayed on one host and one engine build, a 2026-12-04 fork engine build). Two jobs at a time, one per class.
- Metrics (agg.py of the run dir, from the bot log): kills = `combat kill` lines; deaths and potions = last `minute` line; retreats = `crowd: stepping away` plus `abandoning`; town portals = `safety decision` town-portal; pinned seconds = per fight record, the time before the first attack (or the whole fight when it never attacked) when over 5 s; score decisions = `danger score` lines (added by this card, logged whenever the score is known, at or above the early line and Decide chose an action).
- Dead ends: a first row with 12 Fallen was cleared in 15 s with minlife 34 (no pressure); a first row without mana potions made the bot walk to town at the start and return at full life (so the start life must be read in the field, not assumed): the life read-back and the potion set fix both.
- Honest limits: CHEATED/IMPOSSIBLE setup, never evidence about balance; 0 deaths everywhere, so the death metric is empty.
