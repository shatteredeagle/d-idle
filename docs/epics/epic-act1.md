# epic-act1: Act I complete in Normal

> status: REFRESHED 2026-12-22 (card act1epicdoc). Blockers and Status below match `data/questboard/act1.json` and the earned Paladin data in `data/questboard/act1-earned.json`; the 2026-11-25 REDs are kept only as history. Plan: `docs/probes/act1-plan-2026-12-22.md` (branch agent/act1plan).

> status: OPEN epic, written 2026-11-25. Tags: V verified (named run or file), S secondary, U unverified. Lab setups are CHEATED (stand-in level, gear, words): mechanics only, never evidence for the live hero.

Card: `epic-act1` (backlog/tasks). Parent bar: ADR 0016 T4 Questor and the Done-means bullet in docs/decisions.md (Current truth). Numbers are not copied here; follow the links.

## Quests (V data/questboard/act1.json)

| id (data/questboard/act1.json) | quest | kind | chunks | boss |
|---|---|---|---|---|
| `den_of_evil` | Den of Evil | optional | clear_den | - |
| `sisters_burial_grounds` | Sisters' Burial Grounds | optional | blood_raven | blood_raven |
| `search_for_cain` | The Search for Cain | optional | scroll, read, stones, free_cain, report | - |
| `forgotten_tower` | The Forgotten Tower | optional | countess | countess |
| `tools_of_the_trade` | Tools of the Trade | optional | malus | the_smith |
| `sisters_to_the_slaughter` | Sisters to the Slaughter | story | andariel | andariel |
| `act1_done` | Sail east to Act 2 | unlock | sail_east | - |

## Status (V unless tagged)

- Acceptance 1 (quests defined with steps): V, `data/questboard/act1.json` lists the 7 quests above with chunks and steps.
- `act1_done` needs only `sisters_to_the_slaughter` (Andariel); Smith, Tools of the Trade, Countess, Cain, Den and Blood Raven are `kind: optional` in that file. So box 3 (Act I completed) does not wait for the Smith click or the Tools reward; they matter for box 2 (every chunk GREEN) only.
- Earned Paladin: six runs of `level.fresh-andariel-b-recert` (seeds 6120 to 6123, 6140, 6141, pin `cf5d8010d9`) all read GREEN, setup EARNED, `writes after start: 0`, Andariel killed (`data/questboard/act1-earned.json`, read from the lab run directories). The coordinator counts 9 of 10 Paladin kills (U, not read here). Two of the six also earned the Tools word 0x804e (seeds 6123, 6140: `milestone` log line).
- Act 2 entry is NOT yet recorded by any earned row: the row stops at `boss_killed + 90 s`, so word 7 and area 40 are never read. Box 3 ticks only after a lab row asserts them (needed assert in the data file).
- Sorceress: one earned kill (control seed 3007, outside the G1 register); not proven for box 7.
- Old lab verdicts (`data/stepgrounds/verdicts/`, CHEATED stand-ins, mechanics only): `step.act1.*` 22 of 23 GREEN, `drill.tools.merc17` RED; `drill.act1.sail` GREEN.

## Blockers (real, 2026-12-22)

1. Act 2 entry assert missing in the earned row (above): lab-lane scenario change, then one earned Paladin run. Offline half: card `act1endrow`.
2. The two old REDs, `step.act1.smith.stand_click_pickup` (Paladin row, run 20261125-205741) and `drill.tools.merc17`, are 27 days old, CHEATED stand-ins, and predate the smith fixes (`smithfix`, `smithbudget`); both are optional quests, not on the Andariel path. They need a lab re-run, 3 repeats each: card `act1rowrefresh` (lane-lab). The `0x204e` word in the old text was a stand-in reading; earned runs read 0x804e (V above).
3. Sorceress kill rate (box 7 and the 3 h floors of box 5): open, tracked outside this epic (sorcexp UNCLEAR, stall cards).
4. No longer blockers: the matrix note 69 "clvl 21 refused" (the Andariel gate row is `none` for 5 classes), and the Countess and Smith as epic gates.

## Evidence pages

- docs/probes/quest-drill-matrix-2026-11-23.md
- data/stepgrounds/verdicts/ (drill.act1*.json, step.act1.json)
- docs/act1check.md, docs/boss.md, docs/act-plan.md

## Not yet proven (U)

Earned Act 2 entry row; readiness floors per leg for the Sorceress; 3 h economy run; second class (Paladin is the candidate, owner call). Update this page when a card lands, do not hand-count here.
