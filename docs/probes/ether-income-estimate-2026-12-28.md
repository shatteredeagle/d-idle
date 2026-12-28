# Ether income estimate per class, from existing lab runs, 2026-12-28

> status: estimate (card etherincome, TASK-76083). Docs only. Nothing was run in the game; `data/vault/ether.json` and every price are untouched (placeholders). Purpose: let Ether prices be set as hours-to-afford, like the gold prices.

Tags: V = read or computed in this job from a named file or log (path given), S = secondary (a doc or card says so), U = unverified (assumption, or computed on an unproven premise). Read-only: the arm logs (`out/` of each `level.*` arm directory of the G1 and lever experiments) on the worker host were only read.

## 1. Headline

- **The credit path did not fire in any of these runs, so every Ether figure below is a REPLAY, not a measurement.** The G1 arms are measured runs; the wallet is off in a measured run (section 3). No arm directory holds an `ether.jsonl` (V: `find -name ether.jsonl` under the experiment cache and the slot directory of the worker host, depth 6, found none). The replay applies the shipped earn rules (`data/vault/ether.json`, `internal/ether/earner.go`) to the events in the arm bot logs.
- **Income is front-loaded and one-time.** A first hero on a fresh account replays to a median of 713 to 2067 Ether over its first Act 1 run (Sorceress 1573, Paladin 713, Assassin 1529, Druid 1048, Necromancer 2067; section 5), mostly from "first monster", "first area" and "boss" rows. The proposed Ether prices (10, 25, 25, 40, 60, 100, 150, 150; total 560) are all affordable inside the first run: all eight in 2.3 to 6.9 game hours (median, section 6).
- **After Act 1 the only repeatable source is the kill trickle, 10 Ether per local day** (`dailyCap` 10; one Ether per 25 kills is reached within the first game hour at every class's kill rate, section 5). That is 0.4 Ether per game hour if a day is 24 game hours and 1.25 if a day is 8 played hours (U: the day mapping, section 7).
- **Two earn rules inflate the Act 1 pool and probably should be fixed before prices are set** (section 3, both V by code read, the second also by the logs): the boss row pays per distinct monster NAME flagged boss, which includes random unique names (40 to 148 distinct names per run), and the "first monster" row pays 5 per distinct monster name per hero (59 to 200 per run).

## 2. Inputs and where they live

| input | value | tag |
|---|---|---|
| Earn table | `data/vault/ether.json`: quest hook (`maxHook` 100, by difficulty), first 5, boss 10 / 15 / 25 (normal / nm / hell), milestones clvl10 5, clvl20 10, clvl30 15, clvl50 25, diff_nm 20, diff_hell 40, kills 1 per 25 kills with `dailyCap` 10 | V (file read) |
| Earn rules | `internal/ether/earner.go` (`First`, `Kill`, `Level`, `Reached`, `Trickle`), `docs/ether.md` "Earn sources" | V |
| Proposed Ether prices | `data/unlocks/automations.json`, `prices` with `currency: ether`, scope account: vault tidy 10, route picker 25, merc swap 25, auto-cube 40, route rotations 60, auto-gamble 100, auto-imbue 150, auto-runewords 150 (total 560). The file's own `prices_note` says "Ether: PLACEHOLDER until a live measurement of Ether income (owner, 2026-12-27)" | V |
| Gold prices to match | same file: 900, 1300, 2200, 3400, 5200, 7800, 10300, 10300 gold, "hours to afford at about 430 gold per game hour": 2, 3, 5, 8, 12, 18, 24, 24 hours (cumulative 96 hours) | V (file); the 430 gold per hour is the owner's figure (S) |
| Ladder part B rows 220 to 860 | gold only (220, 220, 290, 360, 430, 500, 540, 570, 860, paid from the savings pot, card ladderpartb, TASK-76053). `data/unlocks/ladder.json` has no Ether price (V: `grep -c ether` is 0). No Ether column exists for these rows | V |
| Where the design lives | `docs/adr/0046-unlock-ladder-and-metaprogression.md` (item 2: account-wide upgrades cost Ether; "Gold and Ether prices of every buy row" listed as open); cards ladderkinds TASK-76044, ladderspend TASK-76045, ladderprices TASK-76051 | V |
| Arm records | G1 Sorceress `docs/probes/g1-sorceress-2026-12-27.md`, Paladin `g1-paladin-2026-12-27.md` (older reading `g1-paladin-current-tip-2026-12.md`), Assassin `g1-assassin-2026-12-28.md`, Druid `g1-druid-2026-12-28.md`, Necromancer `g1-necro-2026-12-28.md`, Amazon `amazon-pace-2026-12-28.md` and `amazon-lever-night1-2026-12-28.md`; raw arms: experiments `exp-g1-{sorc,pal,assassin,dru,necro,amazon,amazon-repl}-*` and `exp-lever-amazon-{amahold,ammoctl}-2026-12-28` in the experiment cache of the worker host | V |

## 3. How Ether is actually earned (code read) and why the lab never credited it

1. **Measured runs earn nothing.** `etherFor(..., vaultOn, ...)` binds the wallet to `vaultOn()`, which is `!measuredRun()` (`cmd/d2bot/vaultpage.go` line 146); `measuredRun()` is `D2BOT_RUN != ""` (`cmd/d2bot/vaultkeep.go` line 664); `Wallet()` returns nil while the knob reads off (`cmd/d2bot/etherwire.go`), and `etherFeed` returns at once on a nil wallet. The arm effcfg dumps list `D2BOT_RUN` as "set by the runner for every measured run" (V: `out/*.effcfg.json`, `env`). Every G1 arm is a measured run (the `runstart` marker is in `out/*.cheats.jsonl`, V). So no credit, no `ether.jsonl`. The knob `loot.vault` itself is retired and default-on (`data/darklaunch/loot.vault.json`, status default-on; V).
2. **"First" pays per hero and per monster NAME.** `Earner.Kill` calls `First(hero, "monster", name)` for every kill and `Earner.First(.., "area", ..)` fires on every non-town area change: key `first/<hero>/monster/<name>`, 5 each (V: `internal/ether/earner.go`, `cmd/d2bot/etherwire.go` `etherFeed`). A second hero on the same account earns its own set.
3. **"Boss" pays per distinct boss-flagged NAME, once per account and difficulty.** `Kill(h, monster, boss)` books `boss/<monster>/<difficulty>` (10 on normal) whenever the kill event carries `boss=true`. In the arm logs the `combat kill` lines with `"boss":true` include named super uniques and random uniques (examples in the Necromancer 129410 log: Corpsefire, Bishibosh, "Dragon Thorn the Slasher"; V). Whether the goals event `ev.Boss` equals this log flag is U (I read `etherFeed`, not the producer of `EvKill`).
4. **Milestones and quests are once per account**; the quest hook pays only for quests the board started and handed in (`byHand` pays nothing, `docs/questboard.md`, S) and only while a wallet exists.
5. **The trickle uses the wall clock.** `ether.Open(dir, ether.Options{Content: ...})` leaves `Options.Now` at `time.Now` (V: `cmd/d2bot/etherwire.go` line 92, `internal/ether/ether.go` lines 94 and 95); the key is `kills/<local day>/<k>`. In a time-compressed lab run the cap would count wall days, not virtual days.

## 4. Method (replay of the arm logs)

For each arm that has `out/*.bot.log.zst` the scan reads the log from the start to the first `killtime` line with `monster` Andariel (the measured event), or to the end of the log for the Amazon arms, which never killed Andariel. It counts, with the earn table:

- `combat kill` lines: every kill; first sight of a monster name (5); first sight of a name on a `"boss":true` line (10, normal); every 25th kill (1, capped at 10 per 1440 virtual minutes, my day mapping, U).
- `zone entry` lines: first visit to each non-town area id (5; towns are ids 1, 40, 75, 103, 109).
- `minute` lines: `age` (virtual minutes), `clvl` (clvl10 pays 5, clvl20 pays 10), `deaths`. Each event is stamped with the `age` of the latest `minute` line.
- `out/*.board.jsonl`: an Act 1 optional quest (Den of Evil, Sisters' Burial Grounds, Search for Cain, Forgotten Tower, Tools of the Trade) whose chunks are all `done` pays its quest-level `meta` normal value, 2 each (`data/questboard/act1.json`, V; the value is a "U placeholder" per its own tag). Sisters to the Slaughter (5) is not counted: it completes after the kill. Whether the board started and handed in these quests is U.

Two modes: "fresh account" (every source), "later hero" (an account that already holds the boss, milestone and quest keys: first monster, first area and trickle only). Classes use the arms whose runner status is a kill (Sorceress 9 of 10 seeds, Paladin 8, Assassin 10, Druid 10, Necromancer 8; the kill is the `killtime` Andariel line, V; the seeds are those of the G1 docs, one pin `d07a200e9c`). Amazon: no arm killed Andariel; the 6 + 2 + 4 + 4 arms run to a cap of 1000 to 4000 virtual minutes (V). The scan scripts were scratch files in the session scratchpad and are not committed (outside `owns:`); the method above reproduces them.

## 5. Per class results (replay; min / median / max over arms)

Virtual minutes, kills, deaths, level and counts are V from the logs. Ether is a replay (rules V, whether the live credit path matches is U, section 7).

| class | arms | virtual min | clvl at kill | deaths | kills | kills per game hour (median) | distinct monster names | distinct non-town areas | distinct boss-flag names |
|---|---|---|---|---|---|---|---|---|---|
| Sorceress | 9 | 680 / 1291 / 1684 | 16 / 19 / 19 | 17 / 30 / 44 | 5431 / 9993 / 12646 | 490 | 87 / 126 / 139 | 30 / 30 / 31 | 40 / 77 / 90 |
| Paladin | 8 | 151 / 206 / 252 | 12 / 13 / 14 | 0 / 1 / 3 | 1788 / 2395 / 3189 | 715 | 59 / 66 / 79 | 22 / 24 / 30 | 18 / 25 / 33 |
| Assassin | 10 | 352 / 861 / 1407 | 15 / 18 / 20 | 2 / 13 / 23 | 3533 / 7903 / 12567 | 542 | 83 / 121 / 148 | 29 / 29 / 32 | 37 / 74 / 100 |
| Druid | 10 | 421 / 572 / 881 | 14 / 16 / 17 | 1 / 4 / 6 | 3432 / 5215 / 8108 | 534 | 73 / 88 / 110 | 24 / 24 / 31 | 33 / 44 / 62 |
| Necromancer | 8 | 1364 / 2079 / 2540 | 19 / 20 / 20 | 5 / 13 / 19 | 12796 / 17561 / 21814 | 532 | 126 / 157 / 200 | 30 / 32 / 32 | 80 / 108 / 148 |
| Amazon (no kill) | 6 | 2670 / 3999 / 3999 | 10 / 15 / 19 | 0 / 7 / 20 | 2449 / 5421 / 12707 | 81 | 25 / 85 / 131 | 8 / 23 / 30 | 9 / 43 / 81 |

Counts per source and Ether per run, fresh account, median (min to max) of the arm replay:

| class | first monster (5 each) | first area (5 each) | boss names (10 each, incl. Andariel) | milestone (clvl10 5, clvl20 10) | quests (2 each, U) | trickle (cap 10 per day) | **total Ether per run** | Ether per game hour |
|---|---|---|---|---|---|---|---|---|
| Sorceress | 630 (435 to 695) | 150 (150 to 155) | 770 (400 to 900) | 5 | 8 (6 to 10) | 10 (10 to 20) | **1573** (1008 to 1766) | 79 |
| Paladin | 330 (295 to 395) | 120 (110 to 150) | 250 (190 to 330) | 5 | 6 (6 to 8) | 10 | **713** (616 to 898) | 214 |
| Assassin | 607 (415 to 740) | 145 (145 to 160) | 750 (380 to 1000) | 5 (5 to 15) | 8 (6 to 8) | 10 | **1529** (968 to 1908) | 110 |
| Druid | 440 (365 to 550) | 120 (120 to 155) | 450 (330 to 620) | 5 | 6 (4 to 8) | 10 | **1048** (836 to 1343) | 101 |
| Necromancer | 785 (630 to 1000) | 160 (150 to 160) | 1085 (810 to 1480) | 15 (5 to 15) | 8 (6 to 8) | 20 (10 to 20) | **2067** (1626 to 2683) | 63 |
| Amazon (capped, no Andariel) | 425 (125 to 655) | 117 (40 to 150) | 430 (90 to 810) | 5 | 6 (2 to 8) | 10 (10 to 20) | 993 (272 to 1648) | 15 |

"Ether per game hour" is each arm's total divided by its virtual hours, then the median; it is a rate over a front-loaded run, not a steady rate. Later hero (no boss, milestone, quest keys), median total: Sorceress 790, Paladin 457, Assassin 762, Druid 580, Necromancer 960, Amazon 552; per game hour 40, 136, 56, 58, 30, 8.

Trickle detail (V code, U mapping): at 490 to 715 kills per game hour one Ether per 25 kills is 20 to 29 Ether per hour, so the cap of 10 per day binds within the first hour. With the wall-day clock the lab runs (wall 39 to 190 minutes each, V from the G1 docs) would each earn exactly 10; I used 1440 virtual minutes per day, which gives 20 for runs over a day (Necromancer, some Sorceress and Assassin arms).

Deaths (V: logs; U: the effect). Deaths per run are 0 to 3 (Paladin), 1 to 6 (Druid), 5 to 19 (Necromancer), 2 to 23 (Assassin), 17 to 44 (Sorceress). Across the 45 killed arms the correlation of deaths with kills per game hour is -0.56; within a class it is -0.10 (Druid), -0.20 (Necromancer), -0.30 (Sorceress), -0.42 (Assassin) (V: computed on the arm logs). The arms carry `bot.deathPauseResumeMin=30` (V: `ARM.txt`), so each death adds a pause to the virtual minutes. Because most Ether is one-time and front-loaded, deaths mostly stretch the time to reach a total (they lower income per game hour); they cannot lower the one-time total. Class differences in kills per hour mix kill rate with death time and cannot be separated here (U). Hardcore and retire rules (ADR 0046 item 9) are not modelled.

## 6. Hours to afford at the proposed prices

Sequential purchase in table order (cumulative 10, 35, 60, 100, 160, 260, 410, 560), median game hours to reach each cumulative total, fresh account first, then later hero (replay, V arithmetic on the V event stream; the first row is reached in the first minute at every class because the first monster and first area pay 5 each). "n/a" means fewer than half the arms got there inside the run.

| class | mode | 10 | 35 | 60 | 100 | 160 | 260 | 410 | 560 |
|---|---|---|---|---|---|---|---|---|---|
| Sorceress | fresh | 0 | 0.2 | 0.3 | 1.0 | 1.8 | 3.4 | 5.3 | 6.9 |
| Sorceress | later | 0 | 0.2 | 0.5 | 1.3 | 3.1 | 5.6 | 8.1 | 11.2 |
| Paladin | fresh | 0 | 0.2 | 0.3 | 0.5 | 0.9 | 1.3 | 1.8 | 2.3 |
| Paladin | later | 0 | 0.2 | 0.3 | 0.8 | 1.2 | 1.8 | 2.5 | n/a (0 of 8) |
| Assassin | fresh | 0 | 0.1 | 0.2 | 0.4 | 0.7 | 1.1 | 2.1 | 2.8 |
| Assassin | later | 0 | 0.1 | 0.3 | 0.7 | 1.1 | 2.0 | 3.3 | 7.2 |
| Druid | fresh | 0 | 0.2 | 0.6 | 1.4 | 1.7 | 2.7 | 3.6 | 4.8 |
| Druid | later | 0 | 0.2 | 0.6 | 1.6 | 2.6 | 3.6 | 6.1 | 8.2 (5 of 10) |
| Necromancer | fresh | 0 | 0.2 | 0.4 | 0.9 | 1.2 | 2.2 | 3.1 | 3.8 |
| Necromancer | later | 0 | 0.2 | 0.6 | 1.1 | 2.2 | 3.1 | 4.7 | 8.9 |
| Amazon | fresh | 0 | 0.1 | 0.3 | 0.6 | 1.1 | 2.1 | 6.2 | 6.6 (4 of 6) |
| Amazon | later | 0 | 0.1 | 0.3 | 1.0 | 1.9 | 4.0 | 7.5 | 11.7 (3 of 6) |

Against the gold ladder (2, 3, 5, 8, 12, 18, 24, 24 game hours, cumulative 96) the Ether list is about 10 times too cheap at the later-hero rate (560 against about 5400 for 96 hours at 56 per hour), if the aim is the same pacing, because the Act 1 pool of a first hero (713 to 2067) exceeds the whole list (560) by itself. Two ways to price by hours (the owner picks the rate; U which is intended):

- **Rate = Act 1 later-hero income, the per-hour figures above (about 30 to 136 Ether per game hour, median of the five classes about 56).** Hours 2, 3, 5, 8, 12, 18, 24, 24 then mean prices of roughly 110, 170, 280, 450, 670, 1010, 1350, 1350 Ether (rate 56). That rate only holds while a hero is still finding new monster names and areas; it falls to the trickle after Act 1 (U: Acts 2 to 5 were not measured, section 7).
- **Rate = the repeatable trickle (10 per local day).** At 8 played hours a day that is 1.25 Ether per hour and the same hours mean 2.5, 3.8, 6, 10, 15, 22, 30, 30 Ether; at 24 game hours a day it is 0.42 per hour and the prices would be about a third of those. Today's list (10 to 150) then reads as 8 to 120 hours of trickle alone.

Boss and first rows would be the lever to change either way: a named list of bosses for the boss row (rather than any `boss=true` name) and a per-kind cap on first-monster credit would remove most of the 700 to 2000 Ether of the Act 1 pool; I did not simulate those variants.

## 7. Unknowns (stated, not guessed)

1. **Quest hook amounts.** `ether.json` gives only `maxHook` 100 and `byDifficulty`; the amounts live in the `meta` column of `data/questboard/act*.json`, all tagged "U placeholder" in their own `tags.meta`. Read V: quest-level meta normal 2 for optional Act 1 quests and 5 for Sisters to the Slaughter; across Acts 1 to 5 the quest-level totals are 99 normal, 158 nm, 244 hell, and chunk-level extras 33, 60, 93 (V: sum of the files; U whether chunk values add to the quest value). Quests are small next to first and boss rows (8 of about 1500 in section 5).
2. **Virtual minutes to wall-clock days.** The daily trickle cap is per local wall day (V code), the arms run about 20 times faster than real time (`official.speedup` 19.6 in `out/results.json`, Necromancer 129410, V), and the bot never passes a clock to the wallet. How many real days a player's game hours span is not in any log (U: no play-time data per day). I show both mappings in section 5.
3. **Deaths and income per game hour.** Deaths are V per arm; their effect on income per hour below the kill rate is not isolated (correlations in section 5 only). Because the big sources are one-time, deaths delay but do not reduce the total; for the trickle they cannot matter at all (the cap binds). Not modelled: Hardcore loss, hero retire.
4. **Whether the live credit path fires at all.** Not proven by any run: no lab or arm ledger exists (section 1) and the arms are measured runs that switch the wallet off by design. Unproven items behind that: that `EvKill.Monster` equals the `combat kill` name, that `EvKill.Boss` equals the log `boss` flag, that `EvAreaChange.Area` is not empty for field areas, and that the quest hand-in hook fires for quests the bot plays through the board. Docs say the same ("whether the bot's journal carries `Monster` for every kill and `Area` for every change is U until a run", `docs/ether.md`, "Not done", V).
5. **Acts 2 to 5, Nightmare and Hell.** No existing run reached them with this pin; per-act Ether is unknown. The data gives the one-time ceilings only (boss 15 and 25, diff_nm 20, diff_hell 40, clvl30 15, clvl50 25: sum of milestone rows 115, V).
6. **Amazon.** No Andariel kill at this pin; Amazon numbers are capped arms and say nothing about a kill run. Their low kills per hour (81 median) come from arrow and gold stalls (`docs/probes/amazon-pace-2026-12-28.md`, S).

## 8. The single live check that would prove the credit path

On one non-measured sandbox profile (no `D2BOT_RUN`, no runner; a normal bot start so `vaultOn()` is true), with a fresh hero on a fresh account directory:

1. Start the bot, let it clear Den of Evil and hand it in through the board, kill 25 monsters, enter one new area.
2. Read `<state dir>/currency/ether.jsonl` (or `D2BOT_CURRENCY_DIR`) and `GET /api/ether`.
3. Pass: the ledger holds `first/<hero>/monster/<name>` and `first/<hero>/area/<name>` entries, one `quest/den_of_evil/clear_den/normal` entry (2), a `milestone/clvl10` entry after level 10, a `boss/<name>/normal` entry after a boss-flag kill, and one `kills/<local day>/1` entry per 25 kills, with the wallet balance equal to their sum and `earned` per source matching the replay rules. That one run settles unknown 4 and gives the measured per-hour figure that the card ladderprices asked for.

No game was run for this document; this is the checklist.

## 9. What I changed

Only this file and its task card (`backlog/tasks/task-76083*`). Proposed text for others: none for ADR, GLOSSARY or decisions. A pricing decision (rate basis, and whether to restrict the boss and first rows) is the owner's.
