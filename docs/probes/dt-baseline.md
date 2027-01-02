# Decision-tree baseline (card dtbaseline, the "before" side of every Phase 2 and 3 behaviour card)

Source: `python3 -I tools/churn/churn.py --group NAME <bot.log.zst>...` over the finished G1 attempt 4 Barbarian group and the two control groups of the 2027-01-02 decision-tree review. The scanner is the review's R4 waste scanner promoted into the repo; it replaces `internal/churnmetric` (which sees about 5% of town entries). Tags: V = counted by this scan from the stored logs; U = reading or inference. Offline scan of archived logs; nothing here was run live.

Logs read (extracted from the verified archive tars, streamed with zstdcat, scratch deleted afterwards):
- att4 Barbarian: `exp-g1-bar-att4-2027-01-01` seeds 129561-129565. 129562 is the observation arm that finished at the cap; 129563 to 129565 were stopped by the coordinator for host load, not RED; 129561 ran to 3973 game minutes. Game minutes per arm therefore differ 2126 to 3973.
- Sorceress control: `exp-fable-sorcb-2027-01-01` seeds 129557-129559 (Fire Ball sorc-b row).
- Paladin control: `exp-b3-pal-act1-2026-12-29` seeds 129448-129450 (act1 row, 617 gm in all, the weakest control; the review names it).

Definitions. Game minute (gm) = one `minute` log line. Entry = `town entry` line. "Followed" = the next entry comes before the next `combat kill`. Zero-spend = shop + repair + merc revive gold in the visit is 0. Belt = `heal` on the guard `safety decision` line within 15 s before the entry. Entry to first kill = gm from the entry to the first kill after the town was left (the review's 24.1% / 21.7% / 25.5% metric). Death gate = the `early portal skipped gate=X` line in the 40 s before `character died`, else `none`.

## Group table (pooled over the arms, V)

| metric | Barbarian att4 (5 arms) | Sorceress (3) | Paladin (3) |
|---|---|---|---|
| game minutes | 14494 | 4803 | 617 |
| town entries | 4351 | 1649 | 181 |
| entries per gm | 0.300 | 0.343 | 0.293 |
| gm in town (area) | 2739 (18.9%) | 791 (16.5%) | 96 (15.6%) |
| gm in town, guard / plan / boss / world / none | 1326 / 1245 / 87 / 67 / 15 | 248 / 362 / 13 / 71 / 97 | 44 / 47 / 2 / 4 / 0 |
| entry to first kill, share of gm | 24.0% | 21.7% | 25.5% |
| entries followed by an entry before a kill, all | 719/4351 = 16.5% | 293/1649 = 17.8% | 27/181 = 14.9% |
| same, guard entries | 338/1709 = 19.8% | 169/714 = 23.7% | 13/81 = 16.0% |
| zero-spend entries, all | 1276/4351 = 29.3% | 391/1649 = 23.7% | 30/181 = 16.6% |
| zero-spend, guard entries | 496/1709 = 29.0% | 135/714 = 18.9% | 4/81 = 4.9% |
| guard decision with belt 0 | 1043/1560 = 66.9% | 216/642 = 33.6% | 8/79 = 10.1% |
| guard decision with belt >= 8 | 160 | 9 | 7 |
| deaths per 100 gm | 0.62 (90) | 2.10 (101) | 0.65 (4) |
| deaths by gate | staged 41, cast-blocked 25, none 20, no-portal-scroll 4 | cast-blocked 39, staged 34, none 23, portal-backoff 3, no-portal-scroll 2 | cast-blocked 3, none 1 |

## Per-arm spread (V)

| arm | gm | entries/gm | gm in town | entry to first kill | guard followed | zero-spend all | belt 0 at guard | deaths/100 gm |
|---|---|---|---|---|---|---|---|---|
| Bar 129561 | 3973 | 0.318 | 16.6% | 21.4% | 130/529 (24.6%) | 29.9% | 59% | 0.48 |
| Bar 129562 | 3969 | 0.283 | 18.4% | 24.0% | 67/401 (16.7%) | 31.1% | 70% | 0.86 |
| Bar 129563 | 2280 | 0.269 | 26.8% | 30.6% | 51/262 (19.5%) | 30.6% | 66% | 0.39 |
| Bar 129564 | 2126 | 0.290 | 14.8% | 20.6% | 42/241 (17.4%) | 28.4% | 71% | 0.47 |
| Bar 129565 | 2146 | 0.341 | 19.7% | 25.0% | 48/276 (17.4%) | 25.3% | 76% | 0.84 |
| Sorc 129557 | 1685 | 0.379 | 15.7% | 21.7% | 68/280 (24.3%) | 22.6% | 35% | 2.37 |
| Sorc 129558 | 1615 | 0.330 | 13.2% | 18.1% | 64/244 (26.2%) | 24.2% | 34% | 2.23 |
| Sorc 129559 | 1503 | 0.318 | 20.8% | 25.5% | 37/190 (19.5%) | 24.7% | 32% | 1.66 |
| Pal 129448 | 175 | 0.314 | 13.1% | 24.7% | 2/26 | 10.9% | 4% | 1.71 |
| Pal 129449 | 166 | 0.271 | 11.1% | 19.4% | 3/17 | 17.8% | 6% | 0.00 |
| Pal 129450 | 276 | 0.293 | 19.7% | 29.7% | 8/38 | 19.8% | 16% | 0.36 |

Spread, the noise floor a before/after comparison must clear: entries per gm 0.269 to 0.341 (Barbarian), 0.318 to 0.379 (Sorceress), 0.271 to 0.314 (Paladin). Entry to first kill 20.6% to 30.6% across Barbarian arms alone.

## Reproduction of the review numbers (section 1.1)

- Entries per gm 0.31 / 0.34 / 0.29: Sorceress 0.343 and Paladin 0.293 reproduce exactly (finished logs). Barbarian att4 is 0.300 on the finished group; the review's 0.31 was a snapshot of arms that were still running (1775 entries). Per arm, the cross-check counts `town entry` over `minute` lines: 129561 0.318 (brief 0.32), 129562 0.283 (0.28), 129563 0.269 (0.27), 129565 0.341 (0.33) agree; 129564 is 0.290 here (617/2126, counted again with grep) against 0.27 in the cross-check. Not resolved; U which file state the cross-check read.
- Entry to first kill 24.1% / 21.7% / 25.5%: Sorceress and Paladin reproduce exactly, Barbarian att4 24.0% (finished).
- "Guard entries followed by an entry before a kill, 27%" (168 of 613 in the review snapshot) does NOT reproduce on the finished group: 338/1709 = 19.8% (per arm 16.7% to 24.6%). The counting rule here is the scanner's own `no kill after` rule; the drop from 27% is U (snapshot of early-run arms versus the finished ones; the review's denominator 613 is not a count this scan produces).
- Zero-spend 26.4% in the review snapshot; 29.3% finished. Belt 0 at the guard decision 55% in the review (lines, repeats included); 66.9% here (entries only).
- Deaths are counted from `character died` lines: 90 in att4 against 43 in the review snapshot.

## Caveats (U unless stated)

- The Paladin control is 617 gm at low load on 12-29 and a different row; do not read a difference to it as a finding.
- Group sizes are unequal and the att4 arms stopped at different times, so pooled rates weight the long arms; compare per-arm spread.
- The scanner unwraps midnight (log time carries no date in the parse). Area class TOWN is `{1, 40, 75, 103, 109}`.
- Death gate `none` means no early-portal-skip line in the 40 s before; it is not a claim that no gate applied.
- Kills, not rates, stay an observation; they cannot decide at affordable n.
