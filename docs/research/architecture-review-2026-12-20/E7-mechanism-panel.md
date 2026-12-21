# E7 mechanism panel (round 2 architecture review)

Reader: Sonnet agent E7. Read-only; nothing run in the game, nothing committed. Tags: V = computed by me from the saved logs by `e7_parse.py` / `e7_meta.py` / `e7_report.py` (all in this folder); S = read in a doc; U = not checked. Units: every rate divides by VIRTUAL game hours = the `age` field (virtual minutes) of the last `"msg":"minute"` line of the bot.log, as `sum.py` does (the bot.log wall timestamps are never used for rates). I did not join the journal `vtMs` (the .jnl.zst files are 0.1 to 1.2 GB each): the `minute` line is itself emitted once per virtual minute and carries `age`, so the denominator is virtual by construction (V, same as `sum.py`; `elapsed` of boss runs is virtual too). Event counts (scrolls, back-offs, potions, shop visits, boss runs) are line counts in the whole bot.log.

## 0. Method and what was parsed (V)

- Logs found under `~/.cache/andyrecert/` (all `*.bot.log` and `*.bot.log.zst`, `scratch/` skipped): 186. Parsed with at least one `minute` line: 183. Streamed with `zstdcat` through a pipe (no decompressed copy was written; the scratch dir holds only my own scripts and was cleaned of my temp file).
- Not parseable: `night-2026-12-12.void-armorjson-race/level.fresh-andariel-sorc-b-recert-6110` (no minute lines); `night-2026-12-12.void-armorjson-race/level.fresh-andariel-sorc-b-recert-6112` (no minute lines); `night-2026-12-18-L/GC6189.old1/level.fresh-andariel-sorc-b-recert-6189` (no minute lines). These are the void/aborted restarts whose log is a few hundred bytes (no minute line = the run died before the first game minute).
- LIVE or unfinished (no `results.json` yet; parsed read-only from the uncompressed bot.log, excluded from every mean and correlation): `RG3-6196`, `RG3-6197`, `RT6186`, `RT6187`, `RT6188`. Also excluded from groups: the two `act2hop` logs (a different scenario, act-2 entry from an earned save, no Andariel attempts) and the `evidence/GS-6130-stall` copy.
- Result label = `status` from the arm's `results.json` plus the ledger `run_label` (Earned or Unverified). Kills and attempts are Andariel `boss run` lines in the log (`killed:true` counts a kill); first-kill attempt = index of the first killed run. The run ends itself 90 s after the first Andariel kill, so a killing arm has exactly one kill.
- Definitions: game h to clvl16 = `age` of the first minute line with clvl>=16; life@16 = `maxLife` on that line; median purse = median of `gold` over all minute lines (carried gold, not stash); gold sold/vh = sum of `byChore.sell` over `town budget` lines; scrolls/vh = `shop: bought` lines whose item is "Town Portal" scroll (not the Tome); potions/shop visit = healing+mana `shop: bought` lines divided by `shop: visit` lines (R1 used the same ratio: 1,774 potions / 809 visits in RN6180 = 2.2); backoffs = `combat out of mana: backing off`.
- Cross-check against R1 section 1.7 (V): RN6180 scrolls 829 (R1 829), backoffs 7,699 (R1 7,699), life@16 115, hours to 16 12.5 (R1 12.5); Paladin 6140 purse median 950, scrolls 34, h16 5.4. My numbers reproduce R1's.
- One caveat on RN6180 "attempts": R1 wrote 22 Andariel runs, my count is 19 (kill at attempt 19, matching R1's own "kill at attempt 19"); I count `boss run` lines with `"boss":"Andariel"`; the 22 in R1 may include another line type (U).
- Sets: EARNED = status GREEN or RED with run_label Earned (the arms that carry weight); EXT = also the BLOCKED (stalled/unverified) and non-void arms that reached clvl 16 and ran at least 15 virtual hours of the Andariel scenario (mechanism metrics are valid up to the stall, the kill verdict is censored). Void restarts, `.old1` copies, the `sum/` duplicate folder and `evidence/` are listed but excluded from all groups.
- Status quirk (V): RN6181, RG3-6198 and DMG dmgfix-3005 are status RED yet have a kill line; I use the log (kill = yes). RED here comes from the scenario verdict (cap or other assert), not from a missing kill (U which assert; not read).

## 1. Group means (mean +/- sd [min..max], n arms) (V)

### 1a. EARNED arms only (GREEN/RED with Earned label)

| group | arms | kills/arms | game h to clvl16 | deaths/vh | life@clvl16 | median purse | gold sold/vh | scrolls/vh | potions/shop visit | backoffs/vh |
|---|---|---|---|---|---|---|---|---|---|---|
| Pal-DMG (Pal) | 12 | 12/12 | 5.32 +/-0.36 [4.73..5.9] n=11 | 0.353 +/-0.14 [0.123..0.588] n=12 | 250 +/-0 [250..250] n=11 | 868 +/-2e+02 [400..1.17e+03] n=12 | 4.83e+03 +/-1e+03 [3.55e+03..6.79e+03] n=12 | 7.57 +/-2.7 [4.63..14.2] n=12 | 2.88 +/-0.51 [2.19..4.09] n=12 | 0 +/-0 [0..0] n=12 |
| Pal-F (Pal) | 4 | 4/4 | 5.25 +/-0.17 [5.05..5.42] n=4 | 0.314 +/-0.32 [0..0.741] n=4 | 250 +/-0 [250..250] n=4 | 952 +/-1.1e+02 [818..1.1e+03] n=4 | 4.96e+03 +/-5.7e+02 [4.42e+03..5.7e+03] n=4 | 5.27 +/-0.58 [4.64..5.84] n=4 | 3.06 +/-0.7 [2.23..3.79] n=4 | 0 +/-0 [0..0] n=4 |
| Pal-G/H/Q (Pal) | 11 | 11/11 | 5.74 +/-1.5 [4.65..10.1] n=11 | 0.228 +/-0.12 [0..0.387] n=11 | 250 +/-0 [250..250] n=11 | 865 +/-1.9e+02 [601..1.19e+03] n=11 | 4.45e+03 +/-1.2e+03 [2.78e+03..6.21e+03] n=11 | 6.34 +/-1.5 [4.41..8.73] n=11 | 2.81 +/-0.34 [2.08..3.18] n=11 | 0 +/-0 [0..0] n=11 |
| Pal-old(6100-6123) (Pal) | 10 | 1/10 | 14.8 +/-5.6 [9.48..28.5] n=10 | 0.638 +/-0.13 [0.405..0.891] n=10 | 217 +/-0 [217..217] n=10 | 63 +/-40 [36..156] n=10 | 2.07e+03 +/-2.3e+02 [1.54e+03..2.27e+03] n=10 | 8.16 +/-0.95 [6.2..9.36] n=10 | 1.96 +/-0.31 [1.68..2.56] n=10 | 0 +/-0 [0..0] n=10 |
| LA/LB/LC (Sor) | 4 | 0/4 | 10.9 +/-2.5 [8.57..14.2] n=4 | 1.15 +/-0.25 [0.87..1.41] n=4 | 115 +/-0 [115..115] n=4 | 58.8 +/-9.6 [49..67] n=4 | 3.28e+03 +/-7.1e+02 [2.35e+03..3.99e+03] n=4 | 15.8 +/-3.5 [11.2..18.8] n=4 | 2.35 +/-0.2 [2.22..2.66] n=4 | 69.1 +/-11 [57.8..79.1] n=4 |
| Nova RN (Sor) | 5 | 2/5 | 16.6 +/-5.3 [11.3..24.4] n=5 | 0.856 +/-0.27 [0.615..1.25] n=5 | 116 +/-1.8 [115..119] n=5 | 59.4 +/-9.5 [46..72] n=5 | 3.43e+03 +/-5.4e+02 [2.54e+03..3.92e+03] n=5 | 16.7 +/-3.1 [11.8..19.9] n=5 | 2.44 +/-0.19 [2.19..2.7] n=5 | 135 +/-29 [114..184] n=5 |
| RG3 (Sor) | 1 | 1/1 | 10.6 (n=1) | 2.06 (n=1) | 115 (n=1) | 83 (n=1) | 4.62e+03 (n=1) | 18.7 (n=1) | 2.87 (n=1) | 116 (n=1) |
| Sorc DMG-scn (sorc-b, not recert) (Sor) | 3 | 2/3 | 23.7 +/-2.6 [20.7..25.6] n=3 | 0.428 +/-0.21 [0.195..0.615] n=3 | 95.7 +/-5.8 [89..99] n=3 | 2e+03 +/-8.7e+02 [1.01e+03..2.65e+03] n=3 | 4.36e+03 +/-1.8e+03 [3.26e+03..6.45e+03] n=3 | 8.24 +/-1.5 [6.84..9.8] n=3 | 2.99 +/-0.41 [2.53..3.31] n=3 | 36.1 +/-1.7 [34.1..37.2] n=3 |
| Sorc G-pins (Sor) | 6 | 0/6 | 16.7 +/-2.9 [12.4..20.7] n=6 | 1.02 +/-0.11 [0.895..1.16] n=6 | 115 +/-0 [115..115] n=6 | 26.2 +/-11 [16..41] n=6 | 2.38e+03 +/-2.9e+02 [2.1e+03..2.88e+03] n=6 | 9.36 +/-0.91 [8.37..10.9] n=6 | 2.22 +/-0.13 [2.05..2.36] n=6 | 44.8 +/-16 [30.3..71.8] n=6 |
| Sorc old (6110-6133, A, sum) (Sor) | 1 | 0/1 | 53.1 (n=1) | 0.96 (n=1) | 151 (n=1) | 51 (n=1) | 1.95e+03 (n=1) | 8.85 (n=1) | 1.99 (n=1) | 105 (n=1) |
| ctrl RK (Sor) | 4 | 0/4 | 14.4 +/-6.9 [8.97..24.2] n=4 | 1.53 +/-0.84 [0.645..2.61] n=4 | 115 +/-0 [115..115] n=4 | 66.2 +/-15 [51..87] n=4 | 3.74e+03 +/-5.5e+02 [3.09e+03..4.37e+03] n=4 | 15.5 +/-1.5 [14.2..17.3] n=4 | 2.67 +/-0.33 [2.28..3.05] n=4 | 86.7 +/-25 [54.9..107] n=4 |

### 1b. EXT set (adds stalled/unverified arms that reached clvl 16, >=15 virtual h)

| group | arms | kills/arms | game h to clvl16 | deaths/vh | life@clvl16 | median purse | gold sold/vh | scrolls/vh | potions/shop visit | backoffs/vh |
|---|---|---|---|---|---|---|---|---|---|---|
| Pal-old(6100-6123) (Pal) | 14 | 1/14 | 15.8 +/-7.6 [9.48..36.1] n=14 | 0.656 +/-0.12 [0.405..0.891] n=14 | 217 +/-0 [217..217] n=14 | 64.8 +/-46 [21..159] n=14 | 2.07e+03 +/-2.5e+02 [1.54e+03..2.46e+03] n=14 | 8.16 +/-1.1 [6.2..10.6] n=14 | 1.95 +/-0.32 [1.42..2.56] n=14 | 0 +/-0 [0..0] n=14 |
| LA/LB/LC (Sor) | 5 | 0/5 | 12.7 +/-4.7 [8.57..20.2] n=5 | 1.09 +/-0.25 [0.842..1.41] n=5 | 115 +/-0 [115..115] n=5 | 113 +/-1.2e+02 [49..330] n=5 | 3.17e+03 +/-6.7e+02 [2.35e+03..3.99e+03] n=5 | 15.4 +/-3.1 [11.2..18.8] n=5 | 2.44 +/-0.27 [2.22..2.81] n=5 | 62.2 +/-18 [34.5..79.1] n=5 |
| Nova RN (Sor) | 7 | 2/7 | 14.9 +/-5.3 [9.6..24.4] n=7 | 1.01 +/-0.36 [0.615..1.62] n=7 | 116 +/-1.5 [115..119] n=7 | 71.6 +/-28 [46..132] n=7 | 3.78e+03 +/-7.5e+02 [2.54e+03..4.73e+03] n=7 | 18.5 +/-4.3 [11.8..25.7] n=7 | 2.48 +/-0.18 [2.19..2.7] n=7 | 141 +/-31 [114..186] n=7 |
| RG3 (Sor) | 1 | 1/1 | 10.6 (n=1) | 2.06 (n=1) | 115 (n=1) | 83 (n=1) | 4.62e+03 (n=1) | 18.7 (n=1) | 2.87 (n=1) | 116 (n=1) |
| Sorc DMG-scn (sorc-b, not recert) (Sor) | 3 | 2/3 | 23.7 +/-2.6 [20.7..25.6] n=3 | 0.428 +/-0.21 [0.195..0.615] n=3 | 95.7 +/-5.8 [89..99] n=3 | 2e+03 +/-8.7e+02 [1.01e+03..2.65e+03] n=3 | 4.36e+03 +/-1.8e+03 [3.26e+03..6.45e+03] n=3 | 8.24 +/-1.5 [6.84..9.8] n=3 | 2.99 +/-0.41 [2.53..3.31] n=3 | 36.1 +/-1.7 [34.1..37.2] n=3 |
| Sorc G-pins (Sor) | 19 | 0/19 | 14.7 +/-3.6 [10.4..21.2] n=19 | 1.04 +/-0.21 [0.566..1.37] n=19 | 115 +/-0 [115..115] n=19 | 70.7 +/-72 [16..244] n=19 | 2.85e+03 +/-5.9e+02 [2.1e+03..3.86e+03] n=19 | 12.4 +/-3.6 [8.37..20.1] n=19 | 2.32 +/-0.25 [1.71..2.84] n=19 | 52.3 +/-21 [25.7..114] n=19 |
| Sorc old (6110-6133, A, sum) (Sor) | 3 | 0/3 | 42.1 +/-17 [22.9..53.1] n=3 | 0.588 +/-0.42 [0.128..0.96] n=3 | 131 +/-35 [91..151] n=3 | 259 +/-3.9e+02 [20..705] n=3 | 2.36e+03 +/-9.9e+02 [1.64e+03..3.5e+03] n=3 | 6.9 +/-2 [4.91..8.85] n=3 | 1.86 +/-0.23 [1.6..2.01] n=3 | 69.1 +/-45 [18.7..105] n=3 |
| castGuard GA/GB/GC (Sor) | 5 | 0/5 | 12 +/-1.3 [9.95..13.1] n=5 | 0.936 +/-0.28 [0.616..1.36] n=5 | 115 +/-0 [115..115] n=5 | 86.6 +/-36 [55..133] n=5 | 3.8e+03 +/-6.6e+02 [2.89e+03..4.68e+03] n=5 | 17.6 +/-3.2 [12.7..19.9] n=5 | 2.5 +/-0.25 [2.06..2.66] n=5 | 97 +/-34 [56.8..140] n=5 |
| ctrl RK (Sor) | 7 | 0/7 | 12.8 +/-5.3 [8.97..24.2] n=7 | 1.52 +/-0.71 [0.645..2.61] n=7 | 115 +/-0 [115..115] n=7 | 81 +/-40 [51..169] n=7 | 4e+03 +/-5.2e+02 [3.09e+03..4.44e+03] n=7 | 17.8 +/-3.5 [14.2..24] n=7 | 2.64 +/-0.24 [2.28..3.05] n=7 | 89.2 +/-20 [54.9..107] n=7 |
| replay R* (Sor) | 1 | 0/1 | 9.8 (n=1) | 1.47 (n=1) | 115 (n=1) | 87 (n=1) | 4.42e+03 (n=1) | 20 (n=1) | 2.74 (n=1) | 79.9 (n=1) |

### 1c. Class level (EARNED set; Paladin split into the four arm-F GREEN seeds and all Earned Paladins)

| set | n | kills/n | game h to clvl16 | deaths/vh | life@clvl16 | median purse | gold sold/vh | scrolls/vh | potions/shop visit | backoffs/vh |
|---|---|---|---|---|---|---|---|---|---|---|
| Paladin four GREEN arm-F (6120, 6140, 6141, 6142) | 4 | 4/4 | 5.25 +/-0.17 [5.05..5.42] n=4 | 0.314 +/-0.32 [0..0.741] n=4 | 250 +/-0 [250..250] n=4 | 952 +/-1.1e+02 [818..1.1e+03] n=4 | 4.96e+03 +/-5.7e+02 [4.42e+03..5.7e+03] n=4 | 5.27 +/-0.58 [4.64..5.84] n=4 | 3.06 +/-0.7 [2.23..3.79] n=4 | 0 +/-0 [0..0] n=4 |
| Paladin all EARNED (old + current code) | 37 | 28/37 | 8.07 +/-5.2 [4.65..28.5] n=36 | 0.389 +/-0.22 [0..0.891] n=37 | 241 +/-15 [217..250] n=36 | 659 +/-4e+02 [36..1.19e+03] n=37 | 3.99e+03 +/-1.5e+03 [1.54e+03..6.79e+03] n=37 | 7.12 +/-2 [4.41..14.2] n=37 | 2.63 +/-0.59 [1.68..4.09] n=37 | 0 +/-0 [0..0] n=37 |
| Paladin EARNED, current code (arm F and after: F, GH, GP, GQP, DMG) | 27 | 27/27 | 5.48 +/-0.99 [4.65..10.1] n=26 | 0.296 +/-0.17 [0..0.741] n=27 | 250 +/-0 [250..250] n=26 | 879 +/-1.8e+02 [400..1.19e+03] n=27 | 4.69e+03 +/-1e+03 [2.78e+03..6.79e+03] n=27 | 6.73 +/-2.1 [4.41..14.2] n=27 | 2.88 +/-0.47 [2.08..4.09] n=27 | 0 +/-0 [0..0] n=27 |
| Paladin EARNED, old code (6100-6109, 6101-6106 pins before F) | 10 | 1/10 | 14.8 +/-5.6 [9.48..28.5] n=10 | 0.638 +/-0.13 [0.405..0.891] n=10 | 217 +/-0 [217..217] n=10 | 63 +/-40 [36..156] n=10 | 2.07e+03 +/-2.3e+02 [1.54e+03..2.27e+03] n=10 | 8.16 +/-0.95 [6.2..9.36] n=10 | 1.96 +/-0.31 [1.68..2.56] n=10 | 0 +/-0 [0..0] n=10 |
| Sorceress all EARNED | 24 | 5/24 | 17.5 +/-9.3 [8.57..53.1] n=24 | 1.06 +/-0.51 [0.195..2.61] n=24 | 114 +/-10 [89..151] n=24 | 296 +/-7.1e+02 [16..2.65e+03] n=24 | 3.3e+03 +/-1e+03 [1.95e+03..6.45e+03] n=24 | 13.2 +/-4.2 [6.84..19.9] n=24 | 2.48 +/-0.35 [1.99..3.31] n=24 | 78.9 +/-40 [30.3..184] n=24 |
| Sorceress EXT | 51 | 5/51 | 16 +/-8.7 [8.57..53.1] n=51 | 1.06 +/-0.45 [0.128..2.61] n=51 | 115 +/-9.4 [89..151] n=51 | 203 +/-5e+02 [16..2.65e+03] n=51 | 3.39e+03 +/-9.2e+02 [1.64e+03..6.45e+03] n=51 | 14.5 +/-4.8 [4.91..25.7] n=51 | 2.45 +/-0.33 [1.6..3.31] n=51 | 76.7 +/-39 [18.7..186] n=51 |

## 2. Per-arm table (every parsed log) (V)

Columns: class, arm (folder), seed, tip (9 chars of ARM.txt pin or RUN.txt tip), label (results.json status / ledger run_label), kills/attempts, clvl at first Andariel attempt, virtual game hours, deaths per vh, life at clvl 16, median purse, gold sold per vh, scrolls per vh, potions per shop visit, backoffs per vh, group, flags (X = excluded from groups, L = live).

| cls | arm | seed | tip | label | k/att | clvl@1st att | vh | deaths/vh | life@16 | purse med | sold/vh | scrolls/vh | pot/visit | backoff/vh | group | flag |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| Pal | A | 6122 | c7ac8b736 | BLOCKED/Unverified | 0/0 | - | 16.2 | 0.68 | - | 84 | 2711 | 8.8 | 2.32 | 0 | Pal-A |  |
| Pal | DMG | 3000 | 0ecc4857b | GREEN/Earned | 1/1 | 17 | 6.4 | 0.47 | 250 | 724 | 5190 | 9.9 | 3.14 | 0 | Pal-DMG |  |
| Pal | DMG-dmgfix | 3000 | 0ecc4857b | GREEN/Earned | 1/1 | 18 | 8.4 | 0.24 | 250 | 802 | 4822 | 6.3 | 3.37 | 0 | Pal-DMG |  |
| Pal | DMG | 3001 | 0ecc4857b | GREEN/Earned | 1/1 | 18 | 8.2 | 0.24 | 250 | 1166 | 6786 | 6.9 | 3.16 | 0 | Pal-DMG |  |
| Pal | DMG-dmgfix | 3001 | 0ecc4857b | GREEN/Earned | 1/14 | 17 | 8.2 | 0.49 | 250 | 900 | 4398 | 9.6 | 2.80 | 0 | Pal-DMG |  |
| Pal | DMG | 3002 | 0ecc4857b | GREEN/Earned | 1/1 | 14 | 4.1 | 0.49 | - | 400 | 3838 | 14.2 | 2.82 | 0 | Pal-DMG |  |
| Pal | DMG-dmgfix | 3002 | 0ecc4857b | GREEN/Earned | 1/1 | 18 | 8.2 | 0.12 | 250 | 878 | 3835 | 5.5 | 2.29 | 0 | Pal-DMG |  |
| Pal | DMG | 3003 | 0ecc4857b | GREEN/Earned | 1/1 | 17 | 6.9 | 0.29 | 250 | 808 | 6050 | 6.2 | 2.64 | 0 | Pal-DMG |  |
| Pal | DMG-dmgfix | 3003 | 0ecc4857b | GREEN/Earned | 1/1 | 18 | 8.8 | 0.23 | 250 | 1050 | 4768 | 4.9 | 2.19 | 0 | Pal-DMG |  |
| Pal | DMG | 3004 | 0ecc4857b | GREEN/Earned | 1/1 | 17 | 7.1 | 0.42 | 250 | 1074 | 4172 | 4.6 | 4.09 | 0 | Pal-DMG |  |
| Pal | DMG-dmgfix | 3004 | 0ecc4857b | GREEN/Earned | 1/1 | 18 | 7.7 | 0.26 | 250 | 950 | 5943 | 7.9 | 2.65 | 0 | Pal-DMG |  |
| Pal | DMG | 3005 | 0ecc4857b | GREEN/Earned | 1/1 | 18 | 7.4 | 0.41 | 250 | 783 | 3552 | 7.7 | 2.80 | 0 | Pal-DMG |  |
| Pal | DMG-dmgfix | 3005 | 0ecc4857b | RED/Earned | 1/1 | 17 | 6.8 | 0.59 | 250 | 878 | 4605 | 6.9 | 2.59 | 0 | Pal-DMG |  |
| Pal | F | 6120 | 6c033f5d1 | GREEN/Earned | 1/1 | 18 | 8.1 | 0.74 | 250 | 1096 | 5120 | 5.7 | 3.79 | 0 | Pal-F |  |
| Pal | F | 6140 | 6c033f5d1 | GREEN/Earned | 1/1 | 17 | 6.9 | 0.14 | 250 | 950 | 4421 | 4.9 | 2.23 | 0 | Pal-F |  |
| Pal | F | 6141 | 6c033f5d1 | GREEN/Earned | 1/1 | 18 | 8.1 | 0.37 | 250 | 945 | 4616 | 5.8 | 3.45 | 0 | Pal-F |  |
| Pal | F | 6142 | 6c033f5d1 | GREEN/Earned | 1/1 | 18 | 7.5 | 0.00 | 250 | 818 | 5699 | 4.6 | 2.77 | 0 | Pal-F |  |
| Pal | GD | 6144 | 204c3f389 | BLOCKED/Unverified | 0/0 | - | 2.0 | 0.00 | - | 490 | 5153 | 5.6 | 0.14 | 0 | Pal-G/H/Q |  |
| Pal | GD2 | 6144 | 204c3f389 | RED/Earned | 1/1 | 18 | 12.8 | 0.23 | 250 | 737 | 2780 | 4.7 | 2.76 | 0 | Pal-G/H/Q |  |
| Pal | GH1 | 6146 | d37f3e38b | GREEN/Earned | 1/1 | 18 | 7.8 | 0.39 | 250 | 1185 | 5464 | 5.9 | 2.55 | 0 | Pal-G/H/Q |  |
| Pal | GH2 | 6147 | d37f3e38b | GREEN/Earned | 1/1 | 17 | 6.7 | 0.15 | 250 | 779 | 5671 | 7.3 | 3.09 | 0 | Pal-G/H/Q |  |
| Pal | GH3 | 6160 | d37f3e38b | GREEN/Earned | 1/1 | 18 | 7.8 | 0.39 | 250 | 1186 | 3733 | 6.5 | 2.76 | 0 | Pal-G/H/Q |  |
| Pal | GH4 | 6161 | d37f3e38b | GREEN/Earned | 1/1 | 16 | 6.3 | 0.31 | 250 | 822 | 5258 | 4.4 | 2.74 | 0 | Pal-G/H/Q |  |
| Pal | GH5 | 6162 | d37f3e38b | GREEN/Earned | 1/1 | 17 | 6.9 | 0.29 | 250 | 945 | 5281 | 8.7 | 3.18 | 0 | Pal-G/H/Q |  |
| Pal | GH6 | 6145 | d37f3e38b | GREEN/Earned | 1/1 | 17 | 7.3 | 0.00 | 250 | 774 | 6208 | 5.8 | 3.02 | 0 | Pal-G/H/Q |  |
| Pal | GP | 6143 | 204c3f389 | GREEN/Earned | 1/1 | 17 | 7.6 | 0.13 | 250 | 691 | 3434 | 7.1 | 2.54 | 0 | Pal-G/H/Q |  |
| Pal | GP2 | 6145 | 204c3f389 | BLOCKED/Unverified | 0/0 | - | 1.6 | 0.65 | - | 600 | 4470 | 5.2 | 2.20 | 0 | Pal-G/H/Q |  |
| Pal | GQP1 | 6163 | ab3ee193f | GREEN/Earned | 1/1 | 17 | 7.7 | 0.26 | 250 | 981 | 4745 | 5.7 | 2.08 | 0 | Pal-G/H/Q |  |
| Pal | GQP2 | 6164 | ab3ee193f | GREEN/Earned | 1/1 | 18 | 8.7 | 0.23 | 250 | 818 | 3430 | 5.0 | 3.17 | 0 | Pal-G/H/Q |  |
| Pal | GQP3 | 6165 | 0ecc4857b | GREEN/Earned | 1/1 | 18 | 7.9 | 0.13 | 250 | 601 | 2898 | 8.7 | 3.04 | 0 | Pal-G/H/Q |  |
| Pal | P1 | 6166 | 644274844 | BLOCKED/Unverified | 0/0 | - | 7.7 | 0.65 | 250 | 868 | 5336 | 5.6 | 3.59 | 0 | Pal-G/H/Q |  |
| Pal | day-2026-12-17-X | 6121 | e60b0d858 | VOID/Unverified | 0/0 | - | 66.7 | 1.02 | 217 | 15 | 1709 | 7.0 | 1.39 | 0 | Pal-old(6100-6123) |  |
| Pal | day-2026-12-17-X | 6123 | e60b0d858 | RED/Unverified | 0/41 | 14 | 66.7 | 0.68 | 217 | 21 | 1639 | 6.7 | 1.42 | 0 | Pal-old(6100-6123) |  |
| Pal | night-2026-12-15 | 6100 | 91bba9d58 | VOID/Unverified | 0/0 | - | 63.6 | 0.88 | 217 | 20 | 1662 | 5.1 | 1.56 | 0 | Pal-old(6100-6123) |  |
| Pal | night-2026-12-15 | 6101 | 91bba9d58 | RED/Earned | 0/43 | 18 | 66.7 | 0.41 | 217 | 66 | 1542 | 6.2 | 1.81 | 0 | Pal-old(6100-6123) |  |
| Pal | night-2026-12-15 | 6102 | 91bba9d58 | RED/Earned | 0/47 | 18 | 66.7 | 0.63 | 217 | 38 | 2222 | 8.2 | 1.80 | 0 | Pal-old(6100-6123) |  |
| Pal | night-2026-12-15 | 6103 | 91bba9d58 | BLOCKED/Unverified | 0/3 | 18 | 56.7 | 0.81 | 217 | 24 | 2065 | 7.5 | 1.74 | 0 | Pal-old(6100-6123) |  |
| Pal | night-2026-12-16 | 6105 | 428d771e5 | RED/Earned | 0/5 | 18 | 66.7 | 0.55 | 217 | 108 | 2275 | 9.4 | 2.56 | 0 | Pal-old(6100-6123) |  |
| Pal | night-2026-12-16 | 6106 | 428d771e5 | RED/Earned | 0/10 | 18 | 66.7 | 0.78 | 217 | 42 | 2052 | 7.8 | 1.89 | 0 | Pal-old(6100-6123) |  |
| Pal | night-2026-12-16 | 6107 | 428d771e5 | VOID/Unverified | 0/7 | 18 | 50.0 | 0.42 | 217 | 111 | 1963 | 7.3 | 2.21 | 0 | Pal-old(6100-6123) |  |
| Pal | night-2026-12-16 | 6108 | 0a1ffffab | RED/Earned | 0/13 | 18 | 66.7 | 0.61 | 217 | 39 | 2175 | 9.1 | 1.70 | 0 | Pal-old(6100-6123) |  |
| Pal | night-2026-12-16 | 6109 | 0a1ffffab | RED/Earned | 0/12 | 18 | 66.7 | 0.56 | 217 | 36 | 1827 | 7.3 | 1.73 | 0 | Pal-old(6100-6123) |  |
| Pal | night-2026-12-16.run1 | 6100 | 6279428cb | VOID/Unverified | 0/0 | - | 66.7 | 0.45 | 217 | 102 | 1312 | 4.9 | 1.94 | 0 | Pal-old(6100-6123) |  |
| Pal | night-2026-12-16.run1 | 6101 | 6279428cb | RED/Earned | 0/25 | 18 | 66.7 | 0.57 | 217 | 38 | 2025 | 8.4 | 1.68 | 0 | Pal-old(6100-6123) |  |
| Pal | night-2026-12-16.run1 | 6102 | 6279428cb | GREEN/Earned | 1/3 | 18 | 32.5 | 0.89 | 217 | 156 | 2101 | 7.7 | 2.06 | 0 | Pal-old(6100-6123) |  |
| Pal | night-2026-12-16.run1 | 6103 | 6279428cb | RED/Earned | 0/9 | 18 | 66.7 | 0.68 | 217 | 36 | 2247 | 8.9 | 1.95 | 0 | Pal-old(6100-6123) |  |
| Pal | night-2026-12-16.run1 | 6104 | 6279428cb | RED/Earned | 0/6 | 18 | 66.7 | 0.71 | 217 | 71 | 2262 | 8.6 | 2.45 | 0 | Pal-old(6100-6123) |  |
| Pal | night-2026-12-16.run1 | 6105 | 6279428cb | BLOCKED/Unverified | 0/2 | 18 | 42.2 | 0.59 | 217 | 159 | 2455 | 10.6 | 2.26 | 0 | Pal-old(6100-6123) |  |
| Pal | night-2026-12-16.run1 | 6106 | 6279428cb | BLOCKED/Unverified | 0/5 | 18 | 51.6 | 0.72 | 217 | 73 | 2086 | 7.8 | 2.23 | 0 | Pal-old(6100-6123) |  |
| Pal | night-2026-12-17 | 6120 | a3f2e9006 | VOID/Unverified | 0/2 | 18 | 66.6 | 0.50 | 217 | 48 | 1502 | 5.6 | 1.82 | 0 | Pal-old(6100-6123) |  |
| Pal | night-2026-12-17 | 6121 | a3f2e9006 | BLOCKED/Unverified | 0/0 | - | 3.3 | 0.60 | - | 250 | 3148 | 11.4 | 2.23 | 0 | Pal-old(6100-6123) |  |
| Pal | act2hop-2026-12-12/s3633 | 3633 |  | ?/Unverified | 1/1 | 18 | 4.2 | 0.00 | 257 | 1439 | 3352 | 0.9 | 2.78 | 0 | act2hop | X |
| Sor | LA6191 | 6191 | 0041f555c | RED/Earned | 0/29 | 16 | 66.7 | 0.87 | 115 | 67 | 3623 | 18.2 | 2.29 | 77 | LA/LB/LC |  |
| Sor | LA6192 | 6192 | 0041f555c | VOID/Unverified | 0/68 | 16 | 64.5 | 1.07 | 115 | 80 | 3891 | 20.5 | 2.35 | 72 | LA/LB/LC |  |
| Sor | LB6191 | 6191 | 0041f555c | RED/Earned | 0/27 | 14 | 61.1 | 1.41 | 115 | 52 | 3162 | 14.9 | 2.22 | 58 | LA/LB/LC |  |
| Sor | LB6192 | 6192 | 0041f555c | RED/Earned | 0/36 | 16 | 66.7 | 1.29 | 115 | 67 | 3992 | 18.8 | 2.66 | 79 | LA/LB/LC |  |
| Sor | LC6191 | 6191 | 0041f555c | RED/Earned | 0/18 | 13 | 66.7 | 1.02 | 115 | 49 | 2347 | 11.2 | 2.24 | 62 | LA/LB/LC |  |
| Sor | LC6192 | 6192 | 0041f555c | BLOCKED/Unverified | 0/1 | 16 | 23.8 | 0.84 | 115 | 330 | 2703 | 14.2 | 2.81 | 35 | LA/LB/LC |  |
| Sor | RN6178 | 6178 | 169d67da8 | RED/Earned | 0/20 | 17 | 66.7 | 0.62 | 119 | 46 | 3379 | 16.0 | 2.70 | 114 | Nova RN |  |
| Sor | RN6179 | 6179 | 169d67da8 | RED/Earned | 0/42 | 18 | 66.7 | 1.01 | 115 | 61 | 3468 | 17.2 | 2.36 | 117 | Nova RN |  |
| Sor | RN6180 | 6180 | 169d67da8 | GREEN/Earned | 1/19 | 16 | 41.7 | 0.77 | 115 | 56 | 3916 | 19.9 | 2.19 | 184 | Nova RN |  |
| Sor | RN6181 | 6181 | 169d67da8 | RED/Earned | 1/59 | 16 | 39.4 | 1.25 | 115 | 62 | 3824 | 18.7 | 2.45 | 130 | Nova RN |  |
| Sor | RN6182 | 6182 | 169d67da8 | RED/Earned | 0/5 | 17 | 66.7 | 0.65 | 115 | 72 | 2544 | 11.8 | 2.48 | 127 | Nova RN |  |
| Sor | RN6183 | 6183 | 169d67da8 | BLOCKED/Unverified | 0/2 | 17 | 24.6 | 1.62 | 115 | 72 | 4611 | 20.3 | 2.45 | 186 | Nova RN |  |
| Sor | RN6184 | 6184 | 169d67da8 | BLOCKED/Unverified | 0/9 | 18 | 27.2 | 1.14 | 115 | 132 | 4725 | 25.7 | 2.69 | 125 | Nova RN |  |
| Sor | RN6185 | 6185 | 169d67da8 | BLOCKED/Unverified | 0/0 | - | 24.0 | 0.33 | - | 190 | 2059 | 8.8 | 2.97 | 66 | Nova RN |  |
| Sor | RG3-6196 | 6196 | 169d67da8 | LIVE (no results.json) | 0/86 | 14 | 35.2 | 2.90 | 115 | 84 | 5374 | 21.9 | 2.71 | 98 | RG3 | L |
| Sor | RG3-6197 | 6197 | 169d67da8 | LIVE (no results.json) | 0/23 | 16 | 36.2 | 1.05 | 115 | 73 | 3980 | 18.3 | 2.79 | 154 | RG3 | L |
| Sor | RG3-6198 | 6198 | 169d67da8 | RED/Earned | 1/84 | 14 | 36.9 | 2.06 | 115 | 83 | 4615 | 18.7 | 2.87 | 116 | RG3 |  |
| Sor | RT6186 | 6186 | fb48b7cfa | LIVE (no results.json) | 0/0 | - | 31.1 | 1.57 | 115 | 94 | 5341 | 25.2 | 2.97 | 133 | RT | L |
| Sor | RT6187 | 6187 | fb48b7cfa | LIVE (no results.json) | 0/17 | 16 | 30.0 | 1.30 | 115 | 74 | 4246 | 21.9 | 2.60 | 139 | RT | L |
| Sor | RT6188 | 6188 | fb48b7cfa | LIVE (no results.json) | 0/0 | - | 37.0 | 0.81 | 115 | 53 | 3428 | 17.4 | 2.25 | 143 | RT | L |
| Sor | DMGS | 3006 | e7640e9e1 | BLOCKED/Unverified | 0/0 | - | 4.8 | 1.46 | - | 336 | 5201 | 9.4 | 2.38 | 32 | Sorc DMG-scn (sorc-b, not recert) |  |
| Sor | DMGS-dmgfix | 3006 | e7640e9e1 | BLOCKED/Unverified | 0/0 | - | 4.5 | 0.88 | - | 351 | 5658 | 11.9 | 2.55 | 14 | Sorc DMG-scn (sorc-b, not recert) |  |
| Sor | DMGSORC | 3006 | 2e7fd71c3 | GREEN/Earned | 1/11 | 18 | 52.9 | 0.47 | 89 | 2344 | 3257 | 8.1 | 3.12 | 37 | Sorc DMG-scn (sorc-b, not recert) |  |
| Sor | DMGSORC-dmgfix | 3006 | 2e7fd71c3 | RED/Earned | 0/3 | 18 | 66.7 | 0.62 | 99 | 2650 | 3388 | 9.8 | 3.31 | 34 | Sorc DMG-scn (sorc-b, not recert) |  |
| Sor | DMGSORC | 3007 | 2e7fd71c3 | GREEN/Earned | 1/2 | 18 | 35.8 | 0.20 | 99 | 1014 | 6449 | 6.8 | 2.53 | 37 | Sorc DMG-scn (sorc-b, not recert) |  |
| Sor | GK | 6150 | 4a031b73d | RED/Earned | 0/19 | 14 | 66.7 | 1.16 | 115 | 20 | 2100 | 8.4 | 2.07 | 32 | Sorc G-pins |  |
| Sor | GK | 6151 | 4a031b73d | RED/Earned | 0/41 | 17 | 62.1 | 1.11 | 115 | 38 | 2880 | 10.9 | 2.20 | 72 | Sorc G-pins |  |
| Sor | GK | 6152 | 4a031b73d | RED/Earned | 0/15 | 14 | 59.2 | 0.90 | 115 | 41 | 2103 | 9.1 | 2.05 | 43 | Sorc G-pins |  |
| Sor | GK2 | 6153 | 4a031b73d | BLOCKED/Unverified | 0/33 | 15 | 28.8 | 1.01 | 115 | 52 | 2469 | 11.5 | 2.11 | 47 | Sorc G-pins |  |
| Sor | GK3 | 6154 | 4a031b73d | BLOCKED/Unverified | 0/0 | - | 10.5 | 0.86 | - | 327 | 4230 | 17.8 | 2.45 | 54 | Sorc G-pins |  |
| Sor | GK4 | 6155 | 4a031b73d | BLOCKED/Unverified | 0/0 | - | 15.5 | 0.97 | - | 89 | 3005 | 10.8 | 2.08 | 85 | Sorc G-pins |  |
| Sor | GL1 | 6170 | 5b3f979a7 | RED/Earned | 0/39 | 13 | 66.7 | 1.11 | 115 | 19 | 2448 | 9.1 | 2.36 | 30 | Sorc G-pins |  |
| Sor | GL2 | 6171 | 5b3f979a7 | BLOCKED/Unverified | 0/48 | 17 | 64.1 | 0.97 | 115 | 29 | 2347 | 9.8 | 2.28 | 51 | Sorc G-pins |  |
| Sor | n12-18-L.void-pinf456968be-restart/s6172 | 6172 | f456968be | VOID/Unverified | 0/0 | - | 0.2 | 0.00 | - | 100 | 6325 | 0.0 | 0.00 | 50 | Sorc G-pins | X |
| Sor | GQ1 | 6172 | e7640e9e1 | RED/Earned | 0/70 | 12 | 66.7 | 0.91 | 115 | 16 | 2288 | 8.7 | 2.32 | 53 | Sorc G-pins |  |
| Sor | n12-18-L.void-pinf456968be-restart/s6173 | 6173 | f456968be | VOID/Unverified | 0/0 | - | 0.2 | 0.00 | - | 19 | 0 | 0.0 | 0.00 | 0 | Sorc G-pins | X |
| Sor | GQ2 | 6173 | e7640e9e1 | BLOCKED/Unverified | 0/1 | 17 | 30.8 | 0.97 | 115 | 30 | 3009 | 12.7 | 2.32 | 73 | Sorc G-pins |  |
| Sor | n12-18-L.void-pinf456968be-restart/s6174 | 6174 | f456968be | BLOCKED/Unverified | 0/0 | - | 0.1 | 0.00 | - | 8 | 0 | 0.0 | - | 0 | Sorc G-pins | X |
| Sor | GQ3 | 6174 | e7640e9e1 | BLOCKED/Unverified | 0/7 | 16 | 31.3 | 1.34 | 115 | 57 | 3116 | 12.4 | 2.45 | 32 | Sorc G-pins |  |
| Sor | n12-18-L.void-pinf456968be-restart/s6175 | 6175 | f456968be | BLOCKED/Unverified | 0/0 | - | 0.1 | 0.00 | - | 34 | 0 | 0.0 | 0.00 | 0 | Sorc G-pins | X |
| Sor | GQ4 | 6175 | e7640e9e1 | RED/Earned | 0/68 | 14 | 64.4 | 0.96 | 115 | 23 | 2447 | 9.9 | 2.30 | 38 | Sorc G-pins |  |
| Sor | n12-18-L.void-pinf456968be-restart/s6176 | 6176 | f456968be | VOID/Unverified | 0/0 | - | 0.2 | 0.00 | - | 12 | 12802 | 0.0 | 0.00 | 0 | Sorc G-pins | X |
| Sor | GQ5 | 6176 | e7640e9e1 | BLOCKED/Unverified | 0/4 | 17 | 28.2 | 0.57 | 115 | 86 | 3073 | 14.7 | 2.18 | 65 | Sorc G-pins |  |
| Sor | GQG | 6177 | cb62bff29 | BLOCKED/Unverified | 0/6 | 13 | 28.8 | 1.35 | 115 | 33 | 2366 | 9.5 | 2.29 | 26 | Sorc G-pins |  |
| Sor | GR1 | 6178 | d6f6c69da | VOID/Unverified | 0/2 | 15 | 29.7 | 0.84 | 115 | 33 | 2125 | 9.9 | 2.31 | 36 | Sorc G-pins |  |
| Sor | GR2 | 6179 | d6f6c69da | BLOCKED/Unverified | 0/12 | 14 | 26.1 | 1.22 | 115 | 41 | 3099 | 12.4 | 2.53 | 64 | Sorc G-pins |  |
| Sor | GS | 6130 | 204c3f389 | BLOCKED/Unverified | 0/0 | - | 34.9 | 0.26 | - | 0 | 895 | 1.8 | 2.64 | 6 | Sorc G-pins |  |
| Sor | GS | 6131 | 204c3f389 | BLOCKED/Unverified | 0/17 | 16 | 46.7 | 1.01 | 115 | 28 | 2277 | 10.1 | 1.71 | 69 | Sorc G-pins |  |
| Sor | GS1 | 6181 | 2e7fd71c3 | BLOCKED/Unverified | 0/9 | 16 | 19.7 | 0.91 | 115 | 244 | 3643 | 16.2 | 2.84 | 37 | Sorc G-pins |  |
| Sor | GS2 | 6182 | 2e7fd71c3 | BLOCKED/Unverified | 0/0 | - | 15.4 | 0.91 | 115 | 201 | 3864 | 20.1 | 2.50 | 114 | Sorc G-pins |  |
| Sor | GS3 | 6183 | 2e7fd71c3 | BLOCKED/Unverified | 0/2 | 14 | 19.6 | 1.28 | 115 | 41 | 3060 | 13.4 | 2.37 | 52 | Sorc G-pins |  |
| Sor | GS4 | 6184 | 2e7fd71c3 | BLOCKED/Unverified | 0/8 | 15 | 18.3 | 1.37 | 115 | 136 | 3785 | 17.9 | 2.72 | 36 | Sorc G-pins |  |
| Sor | GS5 | 6185 | 2e7fd71c3 | BLOCKED/Unverified | 0/0 | - | 15.1 | 0.73 | 115 | 209 | 3767 | 18.8 | 2.47 | 61 | Sorc G-pins |  |
| Sor | GT1 | 6150 | 204c3f389 | BLOCKED/Unverified | 0/0 | - | 0.0 | 0.00 | - | 5 | 0 | 0.0 | - | 0 | Sorc G-pins |  |
| Sor | MA | 6178 | 3fa190797 | BLOCKED/Unverified | 0/0 | - | 7.6 | 1.18 | - | 295 | 4299 | 21.0 | 2.99 | 37 | Sorc G-pins |  |
| Sor | MB | 6179 | 14c34982d | VOID/Unverified | 0/0 | - | 8.2 | 0.85 | - | 264 | 3835 | 16.2 | 2.60 | 70 | Sorc G-pins |  |
| Sor | MC | 6178 | 3fa190797 | VOID/Unverified | 0/0 | - | 8.2 | 1.22 | - | 382 | 3736 | 15.7 | 2.81 | 39 | Sorc G-pins |  |
| Sor | MD | 6179 | 3fa190797 | BLOCKED/Unverified | 0/1 | 13 | 8.7 | 1.15 | - | 403 | 5266 | 15.6 | 3.26 | 26 | Sorc G-pins |  |
| Sor | P2 | 6180 | 644274844 | BLOCKED/Unverified | 0/7 | 13 | 9.2 | 1.41 | - | 408 | 4496 | 15.6 | 2.93 | 40 | Sorc G-pins |  |
| Sor | A | 6116 | c7ac8b736 | BLOCKED/Unverified | 0/0 | - | 23.4 | 0.13 | 91 | 705 | 3496 | 4.9 | 2.01 | 19 | Sorc old (6110-6133, A, sum) |  |
| Sor | F | 6130 | 6c033f5d1 | BLOCKED/Unverified | 0/0 | - | 2.9 | 1.04 | - | 383 | 4857 | 8.7 | 1.93 | 42 | Sorc old (6110-6133, A, sum) |  |
| Sor | F | 6131 | 6c033f5d1 | BLOCKED/Unverified | 0/0 | - | 3.2 | 1.55 | - | 346 | 3577 | 11.5 | 1.77 | 45 | Sorc old (6110-6133, A, sum) |  |
| Sor | day-2026-12-17-X | 6132 | e60b0d858 | RED/Unverified | 0/0 | - | 66.7 | 0.75 | - | 17 | 1560 | 7.1 | 1.63 | 86 | Sorc old (6110-6133, A, sum) |  |
| Sor | day-2026-12-17-X | 6133 | e60b0d858 | RED/Unverified | 0/0 | - | 66.7 | 0.67 | 151 | 20 | 1643 | 6.9 | 1.60 | 84 | Sorc old (6110-6133, A, sum) |  |
| Sor | night-2026-12-12 | 6110 | adb520656 | VOID/Unverified | 0/0 | - | 8.0 | 0.00 | - | 311 | 3008 | 11.3 | 3.03 | 93 | Sorc old (6110-6133, A, sum) |  |
| Sor | night-2026-12-12 | 6111 | adb520656 | VOID/Unverified | 0/0 | - | 0.1 | 0.00 | - | 16 | 0 | 0.0 | - | 0 | Sorc old (6110-6133, A, sum) |  |
| Sor | night-2026-12-12 | 6112 | adb520656 | VOID/Unverified | 0/0 | - | 0.4 | 0.00 | - | 47 | 4889 | 2.6 | 0.00 | 29 | Sorc old (6110-6133, A, sum) |  |
| Sor | night-2026-12-12 | 6113 | adb520656 | VOID/Unverified | 0/0 | - | 14.2 | 0.21 | - | 283 | 2945 | 12.0 | 2.62 | 46 | Sorc old (6110-6133, A, sum) |  |
| Sor | night-2026-12-12 | 6114 | adb520656 | VOID/Unverified | 0/0 | - | 0.5 | 0.00 | - | 36 | 5920 | 2.2 | 0.50 | 138 | Sorc old (6110-6133, A, sum) |  |
| Sor | night-2026-12-12 | 6115 | adb520656 | VOID/Unverified | 0/0 | - | 16.6 | 0.00 | - | 48 | 2638 | 10.7 | 2.59 | 88 | Sorc old (6110-6133, A, sum) |  |
| Sor | n12-12.void-armorjson-race/s6110 | 6110 | adb520656 | VOID/Unverified | UNPARSED: no minute lines | | | | | | | | | | Sorc old (6110-6133, A, sum) | X |
| Sor | n12-12.void-armorjson-race/s6111 | 6111 | adb520656 | VOID/Unverified | 0/0 | - | 0.1 | 0.00 | - | 16 | 0 | 0.0 | - | 0 | Sorc old (6110-6133, A, sum) | X |
| Sor | n12-12.void-armorjson-race/s6112 | 6112 | adb520656 | VOID/Unverified | UNPARSED: no minute lines | | | | | | | | | | Sorc old (6110-6133, A, sum) | X |
| Sor | n12-12.void-armorjson-race/s6113 | 6113 | adb520656 | VOID/Unverified | 0/0 | - | 0.1 | 0.00 | - | 29 | 0 | 0.0 | 0.00 | 0 | Sorc old (6110-6133, A, sum) | X |
| Sor | n12-12.void-armorjson-race/s6114 | 6114 | adb520656 | BLOCKED/Unverified | 0/0 | - | 0.5 | 0.00 | - | 40 | 5531 | 1.9 | 0.00 | 49 | Sorc old (6110-6133, A, sum) | X |
| Sor | n12-12.void-armorjson-race/s6115 | 6115 | adb520656 | BLOCKED/Unverified | 0/0 | - | 0.4 | 0.00 | - | 41 | 25835 | 2.7 | 4.33 | 123 | Sorc old (6110-6133, A, sum) | X |
| Sor | n12-12.void-armorjson-race/s6116 | 6116 | adb520656 | BLOCKED/Unverified | 0/0 | - | 0.4 | 0.00 | - | 168 | 876 | 2.4 | 0.67 | 226 | Sorc old (6110-6133, A, sum) | X |
| Sor | night-2026-12-17 | 6116 | a3f2e9006 | VOID/Unverified | 0/0 | - | 66.1 | 0.89 | 151 | 40 | 1786 | 8.7 | 1.85 | 82 | Sorc old (6110-6133, A, sum) |  |
| Sor | night-2026-12-17 | 6117 | a3f2e9006 | VOID/Unverified | 0/0 | - | 66.4 | 0.68 | 151 | 28 | 1680 | 8.2 | 1.96 | 80 | Sorc old (6110-6133, A, sum) |  |
| Sor | night-2026-12-17 | 6118 | a3f2e9006 | RED/Earned | 0/0 | - | 66.7 | 0.96 | 151 | 51 | 1947 | 8.9 | 1.99 | 105 | Sorc old (6110-6133, A, sum) |  |
| Sor | n12-18/s6130 | 6130 |  | ?/? | 0/0 | - | 34.8 | 0.26 | - | 0 | 897 | 1.8 | 2.64 | 6 | Sorc old (6110-6133, A, sum) | X |
| Sor | sum/s6110 | 6110 | f2da05a42 | BLOCKED/Unverified | 0/0 | - | 43.8 | 0.07 | 151 | 46 | 2071 | 7.6 | 2.10 | 68 | Sorc old (6110-6133, A, sum) | X |
| Sor | sum/s6111 | 6111 | f2da05a42 | BLOCKED/Unverified | 0/0 | - | 11.8 | 0.00 | - | 279 | 3144 | 10.2 | 2.48 | 50 | Sorc old (6110-6133, A, sum) | X |
| Sor | sum/s6112 | 6112 | f2da05a42 | BLOCKED/Unverified | 0/0 | - | 42.6 | 0.02 | 151 | 59 | 2751 | 8.7 | 2.40 | 98 | Sorc old (6110-6133, A, sum) | X |
| Sor | sum/s6113 | 6113 | f2da05a42 | BLOCKED/Unverified | 0/0 | - | 37.0 | 0.11 | 149 | 35 | 3484 | 11.6 | 2.46 | 92 | Sorc old (6110-6133, A, sum) | X |
| Sor | sum/s6114 | 6114 | f2da05a42 | BLOCKED/Unverified | 0/0 | - | 40.9 | 0.12 | 151 | 79 | 2680 | 11.4 | 2.66 | 67 | Sorc old (6110-6133, A, sum) | X |
| Sor | sum/s6115 | 6115 | f2da05a42 | BLOCKED/Unverified | 0/0 | - | 40.6 | 0.10 | 156 | 56 | 2411 | 10.8 | 2.53 | 104 | Sorc old (6110-6133, A, sum) | X |
| Sor | act2hop-2026-12-12/s3622 | 3622 |  | GREEN/Earned | 1/9 | 18 | 12.0 | 0.00 | 209 | 41 | 1346 | 6.3 | 2.20 | 33 | act2hop | X |
| Sor | GA6186 | 6186 | c42b5231b | VOID/Unverified | 0/1 | 18 | 43.2 | 1.50 | 115 | 77 | 4919 | 21.0 | 2.91 | 91 | castGuard GA/GB/GC |  |
| Sor | GA6187 | 6187 | c42b5231b | RED/Unverified | 0/36 | 17 | 67.2 | 0.77 | 115 | 67 | 2886 | 12.7 | 2.64 | 57 | castGuard GA/GB/GC |  |
| Sor | GA6188 | 6188 | c42b5231b | VOID/Unverified | 0/0 | - | 37.4 | 1.10 | 115 | 85 | 4499 | 21.7 | 2.87 | 80 | castGuard GA/GB/GC |  |
| Sor | GA6189 | 6189 | c42b5231b | BLOCKED/Unverified | 0/0 | - | 3.4 | 0.29 | - | 333 | 4796 | 10.5 | 2.33 | 17 | castGuard GA/GB/GC |  |
| Sor | n12-18-L/s6189-old1 | 6189 | c42b5231b | BLOCKED/Unverified | 0/0 | - | 2.9 | 1.04 | - | 343 | 2907 | 9.4 | 2.54 | 41 | castGuard GA/GB/GC | X |
| Sor | GA6190 | 6190 | 66c8deebb | BLOCKED/Unverified | 0/0 | - | 27.6 | 0.62 | 115 | 133 | 3808 | 16.1 | 2.66 | 112 | castGuard GA/GB/GC |  |
| Sor | GA6191 | 6191 | 66c8deebb | BLOCKED/Unverified | 0/0 | - | 0.0 | 0.00 | - | 10 | 0 | 0.0 | - | 0 | castGuard GA/GB/GC |  |
| Sor | GB6186 | 6186 | c42b5231b | VOID/Unverified | 0/0 | - | 64.2 | 0.36 | 115 | 52 | 3096 | 16.2 | 2.06 | 82 | castGuard GA/GB/GC |  |
| Sor | GB6187 | 6187 | c42b5231b | BLOCKED/Unverified | 0/107 | 16 | 54.8 | 1.02 | 115 | 55 | 3548 | 19.5 | 2.06 | 68 | castGuard GA/GB/GC |  |
| Sor | GB6188 | 6188 | c42b5231b | VOID/Unverified | 0/0 | - | 50.3 | 0.36 | 115 | 45 | 3689 | 19.6 | 2.03 | 118 | castGuard GA/GB/GC |  |
| Sor | GB6189 | 6189 | c42b5231b | BLOCKED/Unverified | 0/0 | - | 3.6 | 0.00 | - | 408 | 6702 | 13.7 | 1.86 | 20 | castGuard GA/GB/GC |  |
| Sor | GB6190 | 6190 | 66c8deebb | BLOCKED/Unverified | 0/0 | - | 39.1 | 0.20 | - | 0 | 835 | 4.7 | 2.17 | 3 | castGuard GA/GB/GC |  |
| Sor | GB6191 | 6191 | 66c8deebb | BLOCKED/Unverified | 0/0 | - | 0.0 | 0.00 | - | 10 | 0 | 0.0 | - | 0 | castGuard GA/GB/GC |  |
| Sor | GC6186 | 6186 | c42b5231b | VOID/Unverified | 0/1 | 19 | 48.0 | 1.21 | 115 | 73 | 4508 | 19.6 | 2.81 | 131 | castGuard GA/GB/GC |  |
| Sor | GC6187 | 6187 | c42b5231b | BLOCKED/Unverified | 0/95 | 14 | 48.5 | 1.36 | 115 | 61 | 4683 | 19.9 | 2.62 | 108 | castGuard GA/GB/GC |  |
| Sor | GC6188 | 6188 | c42b5231b | VOID/Unverified | 0/0 | - | 50.8 | 0.57 | 115 | 59 | 3018 | 16.1 | 2.54 | 101 | castGuard GA/GB/GC |  |
| Sor | GC6189 | 6189 | c42b5231b | BLOCKED/Unverified | 0/0 | - | 3.7 | 0.82 | - | 317 | 5278 | 12.5 | 2.15 | 31 | castGuard GA/GB/GC |  |
| Sor | n12-18-L/s6189-old1 | 6189 | c42b5231b | VOID/Unverified | UNPARSED: no minute lines | | | | | | | | | | castGuard GA/GB/GC | X |
| Sor | GC6190 | 6190 | 66c8deebb | BLOCKED/Unverified | 0/7 | 17 | 22.0 | 0.91 | 115 | 117 | 4088 | 19.9 | 2.54 | 140 | castGuard GA/GB/GC |  |
| Sor | GC6191 | 6191 | 66c8deebb | BLOCKED/Unverified | 0/0 | - | 0.0 | 0.00 | - | 10 | 0 | 0.0 | - | 0 | castGuard GA/GB/GC |  |
| Sor | RK6172C | 6172 | 58da71a73 | RED/Earned | 0/94 | 13 | 66.7 | 1.16 | 115 | 87 | 3520 | 14.3 | 3.05 | 107 | ctrl RK |  |
| Sor | RK6173C | 6173 | 58da71a73 | BLOCKED/Unverified | 0/4 | 17 | 44.6 | 1.50 | 115 | 70 | 4185 | 20.1 | 2.51 | 106 | ctrl RK |  |
| Sor | RK6174C | 6174 | 58da71a73 | RED/Earned | 0/30 | 14 | 66.7 | 2.61 | 115 | 63 | 4367 | 16.2 | 2.81 | 55 | ctrl RK |  |
| Sor | RK6175C | 6175 | 58da71a73 | RED/Earned | 0/103 | 13 | 66.7 | 1.71 | 115 | 51 | 3972 | 17.3 | 2.28 | 78 | ctrl RK |  |
| Sor | RK6176C | 6176 | 58da71a73 | BLOCKED/Unverified | 0/21 | 17 | 38.4 | 0.86 | 115 | 169 | 4427 | 24.0 | 2.70 | 93 | ctrl RK |  |
| Sor | RK6177C | 6177 | 58da71a73 | BLOCKED/Unverified | 0/10 | 14 | 37.9 | 2.19 | 115 | 63 | 4438 | 18.8 | 2.58 | 79 | ctrl RK |  |
| Sor | RK6186 | 6186 | 2f5174bd9 | RED/Earned | 0/0 | - | 66.7 | 0.65 | 115 | 64 | 3090 | 14.2 | 2.54 | 107 | ctrl RK |  |
| Sor | RK6186B | 6186 | 50e1d9004 | VOID/Unverified | 0/0 | - | 66.7 | 0.68 | 115 | 2397 | 3210 | 9.5 | 5.89 | 12 | ctrl RK |  |
| Sor | RK6186C | 6186 | 58da71a73 | VOID/Unverified | 0/0 | - | 63.4 | 1.02 | 115 | 68 | 4282 | 17.2 | 2.87 | 113 | ctrl RK |  |
| Sor | NA6186 | 6186 | 4eb50f90b | BLOCKED/Unverified | 0/0 | - | 7.2 | 1.52 | - | 288 | 5056 | 19.0 | 3.16 | 37 | guard N* |  |
| Sor | NA6187 | 6187 | 4eb50f90b | BLOCKED/Unverified | 0/0 | - | 7.0 | 0.43 | - | 373 | 4829 | 15.2 | 3.22 | 31 | guard N* |  |
| Sor | NA6188 | 6188 | 4eb50f90b | BLOCKED/Unverified | 0/0 | - | 5.7 | 0.53 | - | 329 | 3858 | 16.9 | 2.69 | 7 | guard N* |  |
| Sor | NB16186 | 6186 | 4eb50f90b | BLOCKED/Unverified | 0/0 | - | 6.1 | 0.98 | - | 370 | 4464 | 18.4 | 3.02 | 25 | guard N* |  |
| Sor | NB16187 | 6187 | 4eb50f90b | BLOCKED/Unverified | 0/0 | - | 6.9 | 0.44 | - | 315 | 4472 | 20.2 | 2.43 | 27 | guard N* |  |
| Sor | NB16188 | 6188 | 4eb50f90b | BLOCKED/Unverified | 0/0 | - | 5.7 | 0.35 | - | 334 | 5096 | 18.7 | 2.53 | 46 | guard N* |  |
| Sor | NB26186 | 6186 | 4eb50f90b | BLOCKED/Unverified | 0/0 | - | 6.7 | 1.34 | - | 318 | 4858 | 18.7 | 3.07 | 46 | guard N* |  |
| Sor | NB26187 | 6187 | 4eb50f90b | BLOCKED/Unverified | 0/0 | - | 6.6 | 0.91 | - | 335 | 4629 | 18.9 | 3.12 | 25 | guard N* |  |
| Sor | NB26188 | 6188 | 4eb50f90b | BLOCKED/Unverified | 0/0 | - | 6.0 | 0.50 | - | 340 | 5680 | 17.5 | 3.10 | 32 | guard N* |  |
| Sor | RA6186 | 6186 | 96864e6a3 | BLOCKED/Unverified | 0/0 | - | 32.5 | 0.31 | - | 0 | 1054 | 3.0 | 3.09 | 5 | replay R* |  |
| Sor | RA6188 | 6188 | 96864e6a3 | VOID/Unverified | 0/0 | - | 49.7 | 1.05 | 115 | 53 | 3957 | 20.5 | 2.27 | 115 | replay R* |  |
| Sor | RB6186 | 6186 | 96864e6a3 | VOID/Unverified | 0/0 | - | 48.4 | 0.89 | 115 | 40 | 3597 | 19.1 | 1.97 | 97 | replay R* |  |
| Sor | RB6188 | 6188 | 96864e6a3 | VOID/Unverified | 0/0 | - | 64.8 | 0.40 | 115 | 51 | 2796 | 17.6 | 1.78 | 92 | replay R* |  |
| Sor | RC6186 | 6186 | 0041f555c | VOID/Unverified | 0/0 | - | 49.0 | 1.06 | 115 | 75 | 4389 | 17.2 | 2.90 | 92 | replay R* |  |
| Sor | RG6186 | 6186 | 134a3c669 | VOID/Unverified | 0/0 | - | 45.4 | 0.95 | 115 | 64 | 4198 | 20.2 | 2.75 | 78 | replay R* |  |
| Sor | RH6186 | 6186 | 134a3c669 | BLOCKED/Unverified | 0/0 | - | 8.0 | 1.12 | - | 208 | 3866 | 17.0 | 2.74 | 66 | replay R* |  |
| Sor | RJ6186-run1 | 6186 | b97a7fd29 | BLOCKED/Unverified | 0/0 | - | 26.5 | 1.47 | 115 | 87 | 4425 | 20.0 | 2.74 | 80 | replay R* |  |

## 3. Correlation of each mechanism metric with outcome (V; n is SMALL)

Targets: (a) attempts to first kill, using total Andariel attempts for arms that never killed (a lower bound: the true value is larger, so this is a CENSORED target; with Paladin all at 1 the pooled number mostly measures class); (b) kill yes/no. Reported: Spearman rho for (a), point-biserial r (Pearson with 0/1) and AUC for (b) (AUC 0.5 = no separation; 1.0 or 0.0 = perfect). With n of 10 to 30 and 8 correlated metrics, |rho| below about 0.4 is noise; nothing here is a test (no p-values, no correction).

### 3a. Pooled both classes, EARNED  (n=61 arms, 33 with a kill, 28 without) (class-confounded: Paladins are all 1 attempt and a kill)

| metric | Spearman vs attempts-to-first-kill (censored) | point-biserial r vs kill | AUC for kill |
|---|---|---|---|
| game h to clvl16 (n=60) | 0.59 | -0.57 | 0.09 |
| deaths/vh (n=61) | 0.74 | -0.54 | 0.11 |
| life@clvl16 (n=60) | -0.73 | 0.61 | 0.87 |
| median purse (n=61) | -0.65 | 0.61 | 0.94 |
| gold sold/vh (n=61) | -0.43 | 0.70 | 0.91 |
| scrolls/vh (n=61) | 0.64 | -0.41 | 0.18 |
| potions/shop visit (n=61) | -0.39 | 0.53 | 0.81 |
| backoffs/vh (n=61) | 0.58 | -0.37 | 0.25 |
| shop spend/vh (n=61) | 0.68 | -0.46 | 0.17 |
| purse median before clvl16 (n=61) | -0.59 | 0.63 | 0.87 |

### 3b. Sorceress only, EARNED (the useful one: within-class)  (n=24 arms, 5 with a kill, 19 without) 

| metric | Spearman vs attempts-to-first-kill (censored) | point-biserial r vs kill | AUC for kill |
|---|---|---|---|
| game h to clvl16 (n=24) | -0.41 | -0.07 | 0.48 |
| deaths/vh (n=24) | 0.66 | -0.11 | 0.39 |
| life@clvl16 (n=24) | 0.16 | -0.39 | 0.29 |
| median purse (n=24) | -0.25 | 0.31 | 0.80 |
| gold sold/vh (n=24) | 0.28 | 0.58 | 0.85 |
| scrolls/vh (n=24) | 0.43 | 0.15 | 0.58 |
| potions/shop visit (n=24) | 0.08 | 0.24 | 0.66 |
| backoffs/vh (n=24) | 0.18 | 0.29 | 0.64 |
| shop spend/vh (n=24) | 0.30 | 0.29 | 0.72 |
| purse median before clvl16 (n=24) | -0.24 | 0.49 | 0.75 |

### 3c. Sorceress only, EXT (adds stalled arms; kill is censored for them)  (n=51 arms, 5 with a kill, 46 without) 

| metric | Spearman vs attempts-to-first-kill (censored) | point-biserial r vs kill | AUC for kill |
|---|---|---|---|
| game h to clvl16 (n=51) | -0.02 | 0.01 | 0.54 |
| deaths/vh (n=51) | 0.36 | -0.08 | 0.38 |
| life@clvl16 (n=51) | 0.04 | -0.29 | 0.30 |
| median purse (n=51) | -0.38 | 0.34 | 0.72 |
| gold sold/vh (n=51) | 0.02 | 0.37 | 0.79 |
| scrolls/vh (n=51) | 0.07 | -0.00 | 0.47 |
| potions/shop visit (n=51) | -0.04 | 0.19 | 0.64 |
| backoffs/vh (n=51) | 0.04 | 0.21 | 0.64 |
| shop spend/vh (n=51) | 0.01 | 0.07 | 0.57 |
| purse median before clvl16 (n=51) | -0.21 | 0.36 | 0.71 |

### 3d. Sorceress arms with a kill (all of them, any label)

| arm | seed | tip | label | first-kill attempt | vh | h16 | deaths/vh | life@16 | purse med | scrolls/vh | pot/visit | backoff/vh |
|---|---|---|---|---|---|---|---|---|---|---|---|---|
| DMGSORC | 3006 | 2e7fd71c3 | GREEN/Earned | 11 | 52.9 | 25.6 | 0.47 | 89 | 2344 | 8.1 | 3.12 | 37 |
| DMGSORC | 3007 | 2e7fd71c3 | GREEN/Earned | 2 | 35.8 | 20.7 | 0.20 | 99 | 1014 | 6.8 | 2.53 | 37 |
| RG3-6198 | 6198 | 169d67da8 | RED/Earned | 84 | 36.9 | 10.6 | 2.06 | 115 | 83 | 18.7 | 2.87 | 116 |
| RN6180 | 6180 | 169d67da8 | GREEN/Earned | 19 | 41.7 | 12.5 | 0.77 | 115 | 56 | 19.9 | 2.19 | 184 |
| RN6181 | 6181 | 169d67da8 | RED/Earned | 59 | 39.4 | 11.3 | 1.25 | 115 | 62 | 18.7 | 2.45 | 130 |

## 4. Which metrics separate Paladin from Sorceress most (V)

### 4a. four arm-F Paladins vs all Sorceress EARNED  (Paladin n=4, Sorceress n=24)

| metric | Pal mean [min..max] | Sorc mean [min..max] | ratio Sorc/Pal | Cohen d (pooled sd) | ranges overlap? | AUC Pal>Sorc |
|---|---|---|---|---|---|---|
| life@clvl16 | 250 [250..250] | 114 [89..151] | 0.46x | 13.9 | NO (disjoint) | 1.00 |
| shop spend/vh | 1.05e+03 [794..1.34e+03] | 2.55e+03 [1.55e+03..3.88e+03] | 2.4x | -2.2 | NO (disjoint) | 0.00 |
| backoffs/vh | 0 [0..0] | 78.9 [30.3..184] | infx | -2.1 | NO (disjoint) | 0.00 |
| scrolls/vh | 5.27 [4.64..5.84] | 13.2 [6.84..19.9] | 2.5x | -2.0 | NO (disjoint) | 0.00 |
| gold sold/vh | 4.96e+03 [4.42e+03..5.7e+03] | 3.3e+03 [1.95e+03..6.45e+03] | 0.66x | 1.7 | yes | 0.95 |
| deaths/vh | 0.314 [0..0.741] | 1.06 [0.195..2.61] | 3.4x | -1.5 | yes | 0.07 |
| potions/shop visit | 3.06 [2.23..3.79] | 2.48 [1.99..3.31] | 0.81x | 1.4 | yes | 0.76 |
| game h to clvl16 | 5.25 [5.05..5.42] | 17.5 [8.57..53.1] | 3.3x | -1.4 | NO (disjoint) | 0.00 |
| median purse | 952 [818..1.1e+03] | 296 [16..2.65e+03] | 0.31x | 1.0 | yes | 0.89 |

### 4b. all current-code EARNED Paladins vs Sorceress EARNED  (Paladin n=27, Sorceress n=24)

| metric | Pal mean [min..max] | Sorc mean [min..max] | ratio Sorc/Pal | Cohen d (pooled sd) | ranges overlap? | AUC Pal>Sorc |
|---|---|---|---|---|---|---|
| life@clvl16 | 250 [250..250] | 114 [89..151] | 0.46x | 18.9 | NO (disjoint) | 1.00 |
| backoffs/vh | 0 [0..0] | 78.9 [30.3..184] | infx | -2.9 | NO (disjoint) | 0.00 |
| shop spend/vh | 1.2e+03 [782..2.21e+03] | 2.55e+03 [1.55e+03..3.88e+03] | 2.1x | -2.5 | yes | 0.03 |
| deaths/vh | 0.296 [0..0.741] | 1.06 [0.195..2.61] | 3.6x | -2.0 | yes | 0.04 |
| scrolls/vh | 6.73 [4.41..14.2] | 13.2 [6.84..19.9] | 2x | -2.0 | yes | 0.06 |
| game h to clvl16 | 5.48 [4.65..10.1] | 17.5 [8.57..53.1] | 3.2x | -1.9 | yes | 0.00 |
| gold sold/vh | 4.69e+03 [2.78e+03..6.79e+03] | 3.3e+03 [1.95e+03..6.45e+03] | 0.7x | 1.4 | yes | 0.84 |
| median purse | 879 [400..1.19e+03] | 296 [16..2.65e+03] | 0.34x | 1.2 | yes | 0.88 |
| potions/shop visit | 2.88 [2.08..4.09] | 2.48 [1.99..3.31] | 0.86x | 1.0 | yes | 0.76 |

### 4c. all current-code EARNED Paladins vs Sorceress EXT (more arms)  (Paladin n=27, Sorceress n=51)

| metric | Pal mean [min..max] | Sorc mean [min..max] | ratio Sorc/Pal | Cohen d (pooled sd) | ranges overlap? | AUC Pal>Sorc |
|---|---|---|---|---|---|---|
| life@clvl16 | 250 [250..250] | 115 [89..151] | 0.46x | 17.7 | NO (disjoint) | 1.00 |
| backoffs/vh | 0 [0..0] | 76.7 [18.7..186] | infx | -2.4 | NO (disjoint) | 0.00 |
| shop spend/vh | 1.2e+03 [782..2.21e+03] | 2.77e+03 [1.34e+03..4.7e+03] | 2.3x | -2.2 | yes | 0.02 |
| deaths/vh | 0.296 [0..0.741] | 1.06 [0.128..2.61] | 3.6x | -2.0 | yes | 0.04 |
| scrolls/vh | 6.73 [4.41..14.2] | 14.5 [4.91..25.7] | 2.2x | -1.9 | yes | 0.06 |
| median purse | 879 [400..1.19e+03] | 203 [16..2.65e+03] | 0.23x | 1.6 | yes | 0.94 |
| game h to clvl16 | 5.48 [4.65..10.1] | 16 [8.57..53.1] | 2.9x | -1.5 | yes | 0.01 |
| gold sold/vh | 4.69e+03 [2.78e+03..6.79e+03] | 3.39e+03 [1.64e+03..6.45e+03] | 0.72x | 1.4 | yes | 0.83 |
| potions/shop visit | 2.88 [2.08..4.09] | 2.45 [1.6..3.31] | 0.85x | 1.1 | yes | 0.78 |

### 3e. Sorceress recert-scenario only, EARNED (drops the 3 DMGSORC sorc-b rows)  (n=21 arms, 3 with a kill, 18 without) 

| metric | Spearman vs attempts-to-first-kill (censored) | point-biserial r vs kill | AUC for kill |
|---|---|---|---|
| game h to clvl16 (n=21) | -0.23 | -0.22 | 0.26 |
| deaths/vh (n=21) | 0.56 | 0.18 | 0.63 |
| life@clvl16 (n=21) | -0.34 | -0.10 | 0.44 |
| median purse (n=21) | 0.03 | 0.32 | 0.74 |
| gold sold/vh (n=21) | 0.46 | 0.50 | 0.89 |
| scrolls/vh (n=21) | 0.27 | 0.54 | 0.96 |
| potions/shop visit (n=21) | 0.39 | 0.15 | 0.59 |
| backoffs/vh (n=21) | -0.02 | 0.62 | 0.96 |
| shop spend/vh (n=21) | 0.27 | 0.54 | 0.94 |
| purse median before clvl16 (n=21) | -0.00 | 0.14 | 0.62 |

## 4d. Within-class controls: same class, different outcome (V)

If a metric separates classes but not a failing and a succeeding arm of the SAME class, it is a class property, not the cause. Two within-class contrasts exist in the data.

### 4d-1. Paladin, current code (arm F and later, all kill) vs old code (before F, 1 kill in 10)  (PalNew n=27, PalOld n=10)

| metric | PalNew mean [min..max] | PalOld mean [min..max] | ratio PalOld/PalNew | Cohen d | ranges overlap? | AUC PalNew>PalOld |
|---|---|---|---|---|---|---|
| life@clvl16 | 250 [250..250] | 217 [217..217] | 0.87x | inf | NO (disjoint) | 1.00 |
| backoffs/vh | 0 [0..0] | 0 [0..0] | infx | inf | yes | 0.50 |
| median purse | 879 [400..1.19e+03] | 63 [36..156] | 0.072x | 5.2 | NO (disjoint) | 1.00 |
| game h to clvl16 | 5.48 [4.65..10.1] | 14.8 [9.48..28.5] | 2.7x | -3.1 | yes | 0.00 |
| gold sold/vh | 4.69e+03 [2.78e+03..6.79e+03] | 2.07e+03 [1.54e+03..2.27e+03] | 0.44x | 2.9 | NO (disjoint) | 1.00 |
| potions/shop visit | 2.88 [2.08..4.09] | 1.96 [1.68..2.56] | 0.68x | 2.1 | yes | 0.96 |
| deaths/vh | 0.296 [0..0.741] | 0.638 [0.405..0.891] | 2.2x | -2.1 | yes | 0.06 |
| shop spend/vh | 1.2e+03 [782..2.21e+03] | 1.72e+03 [1.41e+03..2.03e+03] | 1.4x | -1.7 | yes | 0.09 |
| scrolls/vh | 6.73 [4.41..14.2] | 8.16 [6.2..9.36] | 1.2x | -0.7 | yes | 0.21 |

### 4d-2. Sorceress DMGSORC (sorc-b scenario, 2 kills of 3) vs Sorceress recert EARNED (3 kills of 21; all lucky late kills)  (SorcDMG n=3, SorcRecert n=21)

| metric | SorcDMG mean [min..max] | SorcRecert mean [min..max] | ratio SorcRecert/SorcDMG | Cohen d | ranges overlap? | AUC SorcDMG>SorcRecert |
|---|---|---|---|---|---|---|
| median purse | 2e+03 [1.01e+03..2.65e+03] | 51.8 [16..87] | 0.026x | 7.4 | NO (disjoint) | 1.00 |
| life@clvl16 | 95.7 [89..99] | 117 [115..151] | 1.2x | -2.8 | NO (disjoint) | 0.00 |
| potions/shop visit | 2.99 [2.53..3.31] | 2.4 [1.99..3.05] | 0.8x | 2.0 | yes | 0.90 |
| deaths/vh | 0.428 [0.195..0.615] | 1.15 [0.615..2.61] | 2.7x | -1.6 | yes | 0.01 |
| scrolls/vh | 8.24 [6.84..9.8] | 13.9 [8.37..19.9] | 1.7x | -1.5 | yes | 0.08 |
| backoffs/vh | 36.1 [34.1..37.2] | 85 [30.3..184] | 2.4x | -1.3 | yes | 0.10 |
| gold sold/vh | 4.36e+03 [3.26e+03..6.45e+03] | 3.14e+03 [1.95e+03..4.62e+03] | 0.72x | 1.3 | yes | 0.70 |
| game h to clvl16 | 23.7 [20.7..25.6] | 16.6 [8.57..53.1] | 0.7x | 0.8 | yes | 0.90 |
| shop spend/vh | 2.19e+03 [1.86e+03..2.55e+03] | 2.6e+03 [1.55e+03..3.88e+03] | 1.2x | -0.6 | yes | 0.37 |

## 5. The old-code Paladins (V)

Paladin arms before arm F also fail: see group `Pal-old(6100-6123)` in 1a/1b and section 2 (e.g. 6101 and 6102 on pin 91bba9d58: 43 and 47 Andariel attempts, no kill). So the Paladin result is NOT a class property alone; it changed with the code between pins 6279428cb/428d771e5/0a1ffffab/a3f2e9006/e60b0d858 and arm F pin 6c033f5d1 (S: the SoloLeveling flips, per ARM.txt note "main WITH all SL flips"). The mechanism metrics of the old-code Paladins are in the table; they are the within-class control for H5/H6.

## 6. Observations (max 10; no recommendations) (V unless marked)

1. R1 section 1.7 reproduces on 183 logs: current-code Paladins (n=27 EARNED, all 27 kill, 26 at the first attempt except one with 14) arrive at clvl 16 after 5.5 game h with 250 life and a median purse of about 880 gold; Sorceress EARNED arms (n=24) arrive after 17.5 h (sd 9) with 114 life and a median purse of about 300 (about 60 in the Nova and control groups). Four-arm F Paladin column: 5.3 h, 250 life, 952 gold, 5.3 scrolls/vh, 0 back-offs.
2. Five metrics are disjoint (no overlap at all) between the four arm-F Paladins and the 24 Sorceress arms: life at clvl 16, game hours to clvl 16 (5.1 to 5.4 against 8.6 to 53), back-offs per vh (0 against 30 to 184), scrolls per vh (4.6 to 5.8 against 6.8 to 19.9) and shop spend per vh. With the 27 current-code Paladins only life and back-offs stay disjoint. Largest standardised gaps: life@16 (d 14), shop spend (d -2.2), back-offs (d -2.1), scrolls (d -2.0). Gold SOLD per vh overlaps (Paladin 4.4k to 5.7k, Sorceress 2.0k to 6.5k; Sorceress mean 0.66x): income is not the separator, spending and the state at clvl 16 are.
3. The Paladin is not a class property. 10 EARNED Paladin arms on code before arm F (pins 91bba9d58, 6279428cb, 428d771e5, 0a1ffffab) killed once (6102, 3 attempts) and failed 9 times (5 to 47 Andariel attempts each); their profile is Sorceress-like in purse (median 63 gold), life (217), income (2.1k sold/vh) and potions per visit (1.96), but with 0 mana back-offs. Current-code Paladins differ from old-code Paladins on purse (disjoint, 879 against 63), life (250 against 217, disjoint), income (4.7k against 2.1k, disjoint). So the same class goes from failing to winning when purse, life and income change, with scrolls/vh barely different (6.7 against 8.2) and back-offs identical (0). This is a within-class control that the cross-class comparison lacks.
4. Back-offs per vh are zero for every Paladin (37 of 37) and 30 to 184 for every Sorceress: it separates classes perfectly but cannot explain old-code Paladin failures (0 there too), so on this data it is a Sorceress mana-model signal, not by itself the kill cause. Same reading for scrolls/vh: old-code Paladins buy 8.2/vh and fail, current-code buy 6.7/vh and win; the difference is small against the purse and income differences.
5. Within the Sorceress recert arms (n=21 EARNED, 3 kills; all kills late: attempts 19, 59, 84) the metrics that look separating point the WRONG way for the supply-spiral reading: killers have MORE scrolls/vh (AUC 0.96) and MORE back-offs/vh (AUC 0.96) and more gold sold/vh (AUC 0.89). The three killers are all in the Nova / RG3 group (pin 169d67da8), so group and kill are confounded; rates over the arm do not capture the hours before the kill. I read this as: none of the 8 metrics predicts a late Sorceress kill, and the kills look like draws from a low per-attempt rate (U, not tested).
6. Two Sorceress arms DO kill early: DMGSORC seeds 3006 (attempt 11) and 3007 (attempt 2), scenario `level.fresh-andariel-sorc-b` (not the recert row; U what differs, I did not read the scenario file). Their mechanism profile is the odd one out among Sorceresses: median purse 1,010 and 2,344 (about 40x the recert Sorceress median of 52), scrolls 6.8 to 8.1/vh, back-offs 37/vh (about 0.4x), deaths 0.2 and 0.47/vh (0.2 to 0.4x), income 3.3k to 6.4k. Life at 16 is LOW (89 and 99), so low life alone does not block a kill when the purse is full. DMGSORC arms reached clvl 16 late (21 and 26 h), so the purse is the only item that moves with the early kill. n=2.
7. Pooled correlation with kill yes/no (n=61, class-confounded): median purse AUC 0.94, gold sold/vh 0.91, life@16 0.87; against attempts-to-first-kill (censored) deaths/vh rho 0.74, life@16 -0.73, shop spend 0.68. Within the Sorceress alone (3b, n=24, 5 kills) the same metrics are weak or reversed: purse AUC 0.80, income AUC 0.85, back-offs 0.64, deaths/vh rho 0.66 for attempts. Treat the pooled figures as class separation, the within-class ones as the only evidence about cause, and both as small-n.
8. Group spread inside one code group is small compared with the class gap: Nova RN (n=5) purse 46 to 72, life 115 to 119, scrolls 11.8 to 19.9, back-offs 114 to 184, h16 11 to 24; control RK (n=4 EARNED, 7 EXT) purse 51 to 87, life 115, scrolls 14 to 17, back-offs 55 to 107, deaths/vh 0.65 to 2.6. Nova versus control: deaths/vh 0.86 against 1.53, back-offs 135 against 87, scrolls 16.7 against 15.5; the 5-arm and 4-arm groups overlap on every metric, which fits R1 point 6 (same economy). RT (3 live arms) and RG3-6196/97 (live) are unfinished and excluded; RG3-6198 (1 arm, kill at attempt 84) has the same economy as Nova (purse 83, scrolls 18.7, deaths 2.06/vh, the highest death rate of any killing arm).
9. Parse coverage: 183 of 186 logs parsed; 3 void logs (a few hundred bytes) had no minute line. The 2 act2hop logs and 1 evidence copy are parsed but not in any group; the 6 RT/RG3-live logs are parsed but not in any mean or correlation. Arms counted: Earned 61 (37 Paladin, 24 Sorceress), EXT (stalled or unverified arms that reached clvl 16 and ran at least 15 h) brings the Sorceress side to 51 arms and the old-code Paladin group to 14. Several seeds appear in more than one arm folder (restarts, castGuard A/B/C replays of seed 6186-6191); these are different runs on different pins and I did not collapse them, so seeds are not independent samples.
10. Scope limits: rates are whole-log averages, not time series, so a mechanism that appears only after clvl 16 (the farm-death loop) is mixed with the levelling hours; the median purse is carried gold at minute lines (a hero that banks gold reads low; `town budget` shows a `bank` chore, U whether purse understates wealth); I did not separate gold lost on death; potions/shop visit counts potion purchase lines, not belt contents at the fight; the per-attempt Andariel kill probability is not estimable from 5 killing Sorceress arms. Nothing here establishes cause; it gives the effect sizes and the order of the metrics for the next round.