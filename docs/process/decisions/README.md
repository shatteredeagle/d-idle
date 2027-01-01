# Decision pages

> status: proposed (card dtdecpages, TASK-76351). Source: the systemic decision-tree review of 2027-01-02 (maps M1..M7 and the review text, kept on the worker host) and the owner decisions of 2027-01-03. These pages are not contracts: they use the contract form (owner function, data place, `## Numbers`) but live outside `docs/contracts/`, so the contracts check is not widened. No contract line with an owner source is changed by them.

One page per decision. The bot has no single owner for any of them today; each page names the owner function it is to have, the one data place for its thresholds, the paths and threshold sites that exist now, the proof that a change is safe, and a Numbers table (today against the Phase 2 target of review section 7).

| Page | Decision | Maps | Rank (review 4.1) |
|---|---|---|---|
| [survival](survival.md) | leave the field, fight or flee, drink | M1 + M3 (one decision, review 4.3) | 2 and 5 |
| [supply-trip](supply-trip.md) | go to town for supplies | M2 | 3 |
| [mercenary](mercenary.md) | hire, revive, hold, leave | M4 | 4 |
| [gear-and-shopping](gear-and-shopping.md) | what to wear, what to buy | M5 | 6 |
| [what-next](what-next.md) | goal, quest board, routes, gates, boss start | M6 | 1 |
| [character-building](character-building.md) | stat and skill points, which table | M7 | 7 |

That is six pages, not seven: the review names seven maps (M1..M7) but says M1 and M3 are one decision (section 4.3), and the card lists six decisions. M7 is character building, not a facts page. The shared facts of the review (one healing count, one wealth, one has-portal, one home-reach table, one merc state; Phase 2a) are listed as counters on the supply-trip page and referenced from the others; a separate facts page is not needed until that step starts.

## Tags and proofs

- **V**: the count or claim was re-run on the tree of this branch (origin/main at the commit named on each page) with the command given next to it. **U**: taken from the map only, not re-run; the map's own tag (V or U in the map) is not carried over, because the pin of the maps (d5f7aa5c7b, 2027-01-01) is older than this tree.
- A count that disagrees with its map is written as `recount / map` and marked **DIFF** in the page's disagreement list. Different measure (a grep that counts lines where the map counted sites) is said so.
- Proof kinds (review 4.0): **P-dead** (dead at default: effective-lines golden unchanged, commands-only pair identical, effcfg census shows the guarding knob never left default; not grep), **P-golden** (a value moves to one place: table of resolved value and winning layer per class, mode, difficulty), **P-diff** (two pure deciders merge: exhaustive old-against-new test over threshold neighbourhoods), **P-replay** (deciders with runtime state: the new function must return the logged verdict on logged inputs), **P-pair** (chain moves that must not change commands), **P-arms** (behaviour changes on purpose: before/after groups on rate metrics). A new rule needs a before/after reading only (review 5.5).

## Governance links

- `docs/process/decision-files.md` and `docs/process/architecture-owner.md`: once merged (branch dtcharter); they define the decision file tags, the `decision:` and `arch-ok:` card keys and the architect's veto. Until then the review text (5.3, 5.5) is the source.
- `tools/ci/decisionbudget.py`: once merged; it generates and checks `tools/ci/decision-budget.json` with the four counters K (knob rows), D (data leaves), S (decision sites) and L (dark and undecided rows). The counters of these pages are the S list and the per-decision counts; K, D and L are read from the script, not from here. The existing report-only check today is `tools/ci/knobbudget.py`.

## Weekly re-count (Phase 4)

Every page ends with a table `counter | command`. The weekly review runs the commands from the repo root at the current origin/main, appends the result to the page's table (new column, date in the header) and runs `python3 tools/ci/decisionbudget.py` once it exists. Four consecutive readings with no counter above baseline and no exemption line is the Phase 4 exit; a second exemption for one decision reopens that decision's page with the architecture owner. Commands that are greps count lines, not sites: the weekly reading compares the same command week to week; the site count in the Numbers table (`today`) is the map's reading and is the target's unit.

Shared commands used on several pages:

| counter | command | reading 2027-01-01 (origin/main 79e292651c) |
|---|---|---|
| K knob rows | `sed -n '/knobdump:begin/,/knobdump:end/p' docs/knobs.md \| grep -cE '^\|\s*[a-z][A-Za-z0-9]*\.[A-Za-z0-9_.]+\s*\|'` | 552 V (equal to `tools/ci/decision-budget.json` K; the map and review say 553 by their own count of the same table; the extra row was not located, and the budget number is the page number) |
| knobs by group | same, with `(combat\|resource\|bot\|town\|merc\|boss\|quests)\.` in place of the class | combat 78, resource 80, bot 117, town 68, merc 31, boss 18, quests 16 V |
| retired knob files | `ls internal/env \| grep -c '^retired_'` | 56 V (map 56) |
| dark-launch ledger rows | `ls data/darklaunch \| wc -l` | 88 V (map M6: 88) |
