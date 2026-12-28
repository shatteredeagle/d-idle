# Amazon stall-exit lever, night 2 (amajab), 2026-12-28

Card amalever2 (TASK-76084). Read-only analysis of finished lever arms; follows [amazon-lever-night1-2026-12-28.md](amazon-lever-night1-2026-12-28.md) (card amalever1, on its own branch until merged) and [amazon-pace-2026-12-28.md](amazon-pace-2026-12-28.md).

Tags: V = measured, read from `zstdcat out/*.bot.log.zst` of each arm and re-run with the night-1 script on 2026-12-28 (`minute` lines: `age`, `clvl`, `kills`, `deaths`, `ammo`, `gold`); U = computed from V fields or unverified. Nothing was run in the game. These are lever arms (cap hit, none judged), so all are Unverified-labelled (docs/process/run-labels.md) and carry no gate weight.

## Setup (V: manifests, `ARM.txt`)

| | treatment | control |
|---|---|---|
| experiment | `lever-amazon-amajab-r-2026-12-28` (replacement; the first manifest `lever-amazon-amajab-2026-12-28` drew seeds 129440 to 129443 but never started, so it was replaced) | night-1 `lever-amazon-ammoctl-2026-12-28` (serves both nights) |
| tree | pin `d07a200e9c` plus amajab `081cc73638` and `04138c528c` | pin `d07a200e9c` |
| knobs | `town.ammoFirst` 1, `town.ammoFallback` 1 (dark: javelin Jab fallback when the quiver is empty and gold is under the arrow price), `bot.deathPauseResumeMin` 30 | `town.ammoFirst` 1, `bot.deathPauseResumeMin` 30 |
| seeds | 129444 to 129447 | 129436 to 129439 |

Row `level.fresh-andariel-amazon-b`, cap 1000 vmin. The night-1 treatment amahold (129432 to 129435) is shown for comparison.

Pass rule: stretch at 0 arrows under 81 gold at most 60 vmin; kills/h above 300 over 1000 vmin; at least 3 of 4 arms green at 1000 vmin; deaths/h not above the green arms.

## Per-seed table (V unless marked)

Cells are clvl / kills / deaths at the last `minute` line at or below the mark. "0-arrow min" = `minute` lines with `ammo` 0. "Stretch" = longest run of consecutive `minute` lines with `ammo` 0 and `gold` under 81 (U). kills/h = kills at the last line over lines/60 (U). "Flat" = 250, 500 and 1000 identical. "no-skill" = count of `no bound attack skill` lines.

| arm | seed | 250 | 500 | 1000 | 0-arrow min | stretch | kills/h | no-skill | green (U) |
|---|---|---|---|---|---|---|---|---|---|
| amajab | 129444 | 9 / 1560 / 0 | flat | flat | 812 | 394 | 92 | 21229 | no |
| amajab | 129445 | 10 / 1739 / 1 | 13 / 3527 / 5 | 16 / 6979 / 10 | 41 | 18 | 416 | 5606 | yes |
| amajab | 129446 | 11 / 1759 / 0 | 12 / 2915 / 3 | 16 / 7017 / 9 | 75 | 52 | 419 | 6638 | yes |
| amajab | 129447 | 8 / 1074 / 1 | flat | flat | 875 | 156 | 63 | 42629 | no |
| control | 129436 | 11 / 1760 / 6 | 14 / 3621 / 11 | 17 / 7239 / 18 | 56 | 41 | 434 | 7036 | yes |
| control | 129437 | 9 / 1482 / 0 | flat | flat | 731 | 724 | 98 | 19026 | no |
| control | 129438 | 9 / 1281 / 0 | flat | flat | 864 | 814 | 75 | 39068 | no |
| control | 129439 (VOID) | 11 / 1574 / 1 | flat | flat | 819 | 818 | 93 | 31652 | no |
| amahold (night 1) | 129432 | 7 / 769 / 0 | flat | flat | 817 | 817 | 50 | 39278 | no |
| amahold (night 1) | 129433 | 11 / 1761 / 3 | 13 / 3391 / 6 | 13 / 3703 / 6 | 297 | 146 | 274 | 26143 | no |
| amahold (night 1) | 129434 | 11 / 1751 / 1 | 11 / 2094 / 1 | 11 / 2096 / 1 | 766 | 744 | 119 | 30228 | no |
| amahold (night 1) | 129435 | 10 / 1729 / 0 | 12 / 3294 / 5 | 15 / 6369 / 18 | 121 | 57 | 385 | 13537 | yes |

Control and amahold rows match the night-1 doc exactly (re-run, V). Writes after start: not obtained; no arm dir carries a run id and `d2cheat ledger --since-run` has no marker (same as night 1), so no arm counts as earned.

## Verdict against the pass rule

- amajab: 2 of 4 green (129445, 129446). Fails the 3-of-4 bar.
- Control (ammoFirst alone): 1 of 4 green. amahold: 1 of 4 green. amajab is one arm better than either; with 4 arms each that is not significant (U).
- Deaths: the green amajab arms die less (10 and 9 deaths at 1000 vmin, clvl 16) than both night-1 green arms (18 each, clvl 15 and 17) (V). The deaths/h condition is met; it is a gain on the green arms only.
- The failing amajab arms stall flat at clvl 8 to 9: kills frozen from about vmin 190 to 250 (129447) and 250 (129444), 21k and 43k `no bound attack skill` lines, 812 and 875 minutes at 0 arrows (V). That is the same failure shape as 3 of 4 control arms and 3 of 4 amahold arms.
- Recommendation: `town.ammoFallback` should not merge as it stands. It did not remove the stall.

## What the failing arms do (V from 129444 and 129447 `bot.log`)

- Both ran out of arrows in the field at clvl 8 to 9 with gold 19 to 27, i.e. under the 81-gold arrow price (V: `minute` lines).
- From then on the hero shuttles between the Blood Moor / Rogue Encampment and town. Decision journal: `saving_for` "a town portal scroll" (need 73 gold) 106 times in 129444 and 153 in 129447; `town entry` with cause `saving_for` 44 and 119 times (V).
- In the field, with a bow and no quiver, combat logs `weapon problem, not attacking` (`why: launcher without quiver`, `ammo` 0) followed by `no bound attack skill, swinging the basic attack` with `known: 1, keys: 0` (V). The hero stands in melee range (journal `engage ... dist 1`) and does not kill: kills stay at 1560 and 1074 for 700+ minutes, gold stays at 19 and 27 (V).
- Deadlock (U, inferred from those facts): no arrows means no kills, no kills means no gold, no gold means the 73-gold portal and 81-gold arrow purchase never happen. Gold never rises, so the poverty advice (`play-lean`, later `sell-trip`) has nothing to act on.
- The jab fallback never engaged in either arm: no log line mentions `ammoFallback` or a Jab cast (only the experiment path contains "jab") (V). `known: 1` says the only known attack is the basic one, so Jab is not learned or not bound at clvl 8 to 9, and the weapon in hand is the short bow (`weapon: sbw`) (V). Why the fallback did not apply (skill never trained, no javelin in the pack, or the gold check) was not traced in code (U). The fallback also needs a Jab skill point, which the Fire/Exploding Arrow plan (`sololeveling_amazon_start`) does not spend (U).
- The two green arms differ from the failing ones by how they got through the first arrow gap: both bought arrows in the first 250 vmin with gold of 87 to 291 at hand (V: `minute` rows); the failing arms had gold when they ran out of arrows at vmin 182 to 188 but it was 27 or 0 at the moment of need, after the kit purchases (U).

## Needs: an exit that works when the hero starts broke

The stall is an economic deadlock with no income path, so a fix has to create income without arrows or a weapon swap that attacks without a quiver. Candidates:

1. Melee exit: when `ammo` is 0, gold is under the arrow price and no Jab is bound, swap to or keep an off-hand melee weapon and attack with the basic skill (the hero already swings "the basic attack" but the combat guard `launcher without quiver` blocks it with a bow in hand). Unequip the bow (or equip any melee weapon) in the town trip that finds gold under the price, then hunt weak monsters (Blood Moor, Cold Plains) to earn the 81 gold, then re-equip.
2. Gold reserve: reserve the arrow price ahead of potion and portal buys in the first 250 vmin (amahold tried a variant with 162 gold and did not help on night 1, V), or sell vendor-sellable drops under the quest `play-lean` rule when gold is under the price (the sell-trip advice fired in 129447 but with gold 82 against kit cost 364, V).

## What I would test next (proposal, not implemented)

1. `town.ammoMeleeExit` (dark): melee swap rule above. Arms: 4 treatment seeds, plus an extra 2 seeds that are forced broke at the start (setup gold 0 and 0 arrows declared in the run record), against the existing control (ammoctl, 129436 to 129439). Pass: no stretch over 60 vmin on 4 of 4 treatment arms; kills/h above 300 on at least 3 of 4; zero arms flat at clvl 8 to 9 at 1000 vmin; deaths at 1000 vmin no higher than 18 on a green arm.
2. A broke-start probe, one arm class only: start with 0 gold and 0 arrows (declared setup, not a measured run), 3 seeds, cap 300 vmin. Pass: gold at least 81 and ammo above 0 by vmin 60 in 3 of 3. This isolates the exit from seed luck and costs one third of a night.

Run order: probe 2 first (cheap), lever 1 only if it passes.

## Not known

- Whether the failing arms would have recovered on a death (deaths reset the town path; control and amahold flat arms had 0 to 1 deaths, V).
- Why the fallback did not engage (see above, U).
- Writes after start (see above).
- n = 4 per arm is too small for any claim of a small effect.

## Reproduce

`python3 -I /tmp/claude-1000/lever_stats.py ~/.cache/andyrecert/exp-lever-amazon-{amajab-r,ammoctl,amahold}-2026-12-28/*/out/*.bot.log.zst` (throwaway script). Log reading: `zstdcat <arm>/out/*.bot.log.zst | grep -e 'weapon problem' -e 'saving_for' -e 'no bound attack skill'`.
