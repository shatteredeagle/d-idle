# Pack buffer, Mac lab before/after (cards packbuffer 1901 and roadmanasupply 1792), 2026-12-05

> status: RESULT IN. The buffer works as designed (spares are bought, the trip fires before the guard) but the criteria of card 1792 are NOT met: blocks fall about 20 percent, they do not vanish, and deaths at the Monastery Gate rose in both seed sets (small n, U). Design: `docs/research/pack-buffer-2026-12-05.md`. Tags: V = read from the run files, U = unverified or judgment.

## Setup (V)
- Row `route.manakitfit-sorc` (banked Sorceress clvl 16, 0 gold, 4 healing in the belt, 1 mana potion in the pack, 120 virtual minutes, CHEATED setup, writes after start 0 on all 40 runs). Same bot tree (this branch) in both arms; the arms differ only in `D2SCEN_KNOBS=resource.packBufferPct=0` (before: no pack buffer, everything else as main) versus 100 (after, the shipped default).
- Seeds 930-937 (same-map comparison with the dlmana2 probe) and fresh seeds 1600-1607 (registered under `packbuffer` in `data/seeds/heldout.json` before any run; the row was a copy of the manakitfit row with those seeds, kept outside the repo).
- Hosts: M4 for arm 0 (both sets) and arm 100 (930-937); M1 for arm 100 on 1600-1607 and as a replicate of arm 100 on 930-937. The replicate matches M4 on 5 of 8 seeds line for line and differs on 3 (931, 936, 937), so one run's numbers carry a noise of a few blocks or trips (V).
- `blocks` = `route guard: blocked monastery (N mana potions` lines; `trips` = `town trip` lines; `buys` = `town: pack buffer bought` lines; `low` = trips whose reason is `pack buffer low`.

## Sorceress, seeds 930-937 (M4)
| | blocks | deaths | town trips | mana-reason trips | buffer buys | low-water trips |
|---|---|---|---|---|---|---|
| before (pct 0) | 37 | 1 | 168 | 107 | 0 | 0 |
| after (pct 100), M4 | 30 | 3 | 174 | 102 | 66 | 5 |
| after, M1 replicate | 33 | 3 | 176 | 101 | 61 | n/a |

## Sorceress, fresh seeds 1600-1607
| | blocks | deaths | town trips | mana-reason trips | buffer buys | low-water trips |
|---|---|---|---|---|---|---|
| before (pct 0), M4 | 50 | 2 | 170 | 115 | 0 | 0 |
| after (pct 100), M1 | 41 | 5 | 172 | 114 | 71 | 5 |

## Paladin, row `town.plan.guard-blocked-restock` (clvl 22, 1220 gold, seeds 11 and 3)
Both arms are RED on the same assertion (`ran but is still needed`, a quest step line; present before the change). No deaths in either arm. Town trips: before 10 and 6, after 5 and 7; the buffer bought healing in both after runs (3 and 1 buys) and one low-water trip each. Potions used were not measured by this row (U). The engage pack row was not run: it is an 8 minute arena fight with no town visit, so a pack buffer cannot act in it.

## Reading (U where marked)
- Blocks drop (37 to 30, 50 to 41) but stay: most remaining lines are before the first buffer purchase (the fixture hero has 0 gold and one potion, and the first visits are broke) and a few after a run of fights that drank the whole buffer (the 35 mana pool burns a potion per fight or two). The buffer cannot cure a broke start.
- Deaths rose from 1 to 3 and from 2 to 5, all at the Monastery Gate area. Hypothesis (U): a hero with mana now walks the road it was kept off before, and the road kills a clvl 16 Sorceress with a thin kit; the earlier dlmana2 probe saw the same order of deaths with the guard open. 8 seeds do not separate this from noise (the M1 and M4 replicate differs by a few counts), and the fresh arm 100 ran on another host.
- Trips are unchanged (168 to 174, 170 to 172): the extra low-water trips replace mana trips that would have come later.
- Not verified live: a live equipment readback (the row carries no gear check beyond the bot log), the Paladin potions used, a rich hero (gold above the floor from the start), and max mana 65.

## Decision for the owner
The knob `resource.packBufferPct` ships at 100. If the death rise is judged real, set it to 0 (the old behaviour) while the Gate kit gets its own card.
