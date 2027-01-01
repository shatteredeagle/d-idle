# Questions UI wave 1 (card questionsui, 2026-12-05)

> status: point-in-time (marked "current" when written; banner 2027-01-02, dated-name triage; not kept up to date, today's rules are in docs/decisions.md). Original:. Owner decisions of 2026-12-05 after docs/design/player-questions-review-2026-12-05.md (on agent/questionsreview). UI side only; the engine side is agent questionswave1.

## What changed (V: Go tests of internal/watch, goldens, headless screenshots)
- Equip sheet: the better-or-worse line is gone (`equipUpgradeWord`, `vt-eq-up` and the three copy keys removed). Equip shows what is worn and whether the item can be worn, nothing else.
- Return screen "Worth making": now the ladder rung `worthmaking` (data/unlocks/ladder.json, group ui; opens at hero level 30 or by tally spend 120). Level 30 is a late rung: the first Normal run clears Act 1 well before it. Until it opens the section is hidden, and without a ladder it stays hidden.
- Return screen "Questions I missed" is now "What I decided": per decision point and answer, the answer the hero took, the reason (danger words from the key when present, else the situation field that mattered) and up to three situations. The "answer once for all" and "make this a rule" buttons are gone. Feed: the existing decision log lines (journal kinds `question` and `missed`, answered thoughts excluded); no new feed was needed. The POST route /api/return/answer-kind stays in the server for now (engine agent may remove it with the cards-off switch).
- Policy sheet: six rows of at most three options and one risk dial, from internal/watch/policyvisible.json. Rows and options not listed are hidden from the page; stored values and their rules stay, and a hero that has a hidden option set still sees it as the current one.

## Visible sheet (for the proof rows)
| Row | Options shown | Hidden from the page |
|---|---|---|
| repair | manual, break, hour | half, always, pacts |
| town (when to go to town) | default, early, pack | never |
| potionmix | default, balanced, h3m1 | h1m1, allmana, allhealth, rejuv |
| whites | default, sellable, keepers | none |
| sell | default, keep | none |
| stash | default, drop | pause (a wait) |
| stance (risk dial, last) | cautious, default, aggressive | none |

Hidden rows: restock, return, tp, tpreserve, retreat, potiontier, belt, identify, questhints. Why these six: repair is the earned automation row; the other five are gear, loot and potion taste with no single right answer in the original game (town is the one allowed trigger row). Rows with one sensible answer left the page. `retreat` folds into the dial.
