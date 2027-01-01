# Ether live credit-path drill, 2026-12-29 (card etherlive, TASK-76087)

> status: measured (live, non-measured sandbox heroes, lockstep d2d). Docs only. `data/vault/ether.json` and every price are untouched. Follows section 8 of [ether-income-estimate-2026-12-28.md](ether-income-estimate-2026-12-28.md); the owner HOLD on Ether prices can be lifted on the figures below, with the caveats in section 6.

Tags: V = read or measured in this job (command, path or quoted line given), S = secondary (a doc says so), U = unverified. Paths are on the worker host; the run folder was `~/.cache/ether-drill` (outside the repo, not committed; copies of the ledgers and bot logs are kept there under `old/`).

## 1. Headline

- **The credit path fires under real play.** A normal bot start (no `D2BOT_RUN`, wallet on) wrote `ether.jsonl` and `GET /api/ether` returned the same totals (V, section 4). Replay and ledger agree to the row: first-monster rows equal the distinct `combat kill` names (35 of 35 and 63 of 63), boss rows equal the distinct `"boss":true` names (12 of 12, 30 of 30), first-area rows equal the distinct non-town `zone entry` areas (10 of 10, 15 of 15) (V: `analyze.py` over the two bot logs and ledgers).
- **Unknown 4 is settled in four of its five parts** (section 5): `EvKill.Monster` and `EvKill.Boss` match the log, `EvAreaChange.Area` is non-empty for field areas, and the quest hook fires for a quest the board started and handed in. Not settled: Acts 2 to 5, difficulties, clvl20 and above.
- **Measured income (fresh account, Paladin, Act 1 only, no Andariel kill): 130 Ether per game hour over the first 167 game minutes (clvl 10, run Ethc) and 75 per game hour over 568 game minutes (clvl 13, run Ethb).** The first run is the front-loaded start; the second shows how fast it flattens (section 3).
- **Two findings change the doc of the estimate:** the quest key is `quest/den_of_evil/-/normal`, not `.../clear_den/normal` (the checklist was wrong, the code and `docs/ether.md` are right), and the campaign planner plays Den of Evil itself before the board does, which pays NO quest Ether (section 5).

## 2. Setup (declared)

| item | value | tag |
|---|---|---|
| engine | the fork build `d2d.line20261209-e882f88b-linuxbuild`, lockstep (`--d2d-args "--lockstep"`), no lab verbs, game data of the lab, slot 1 of `tools/d2dslot.sh` (bot 9101), nice 19 (d2d nice 10 by the bot default), headless managed d2d launched by the bot (no desktop window; the exact `-w -ns` flags are the bot's managed defaults, U) | V (the run script) |
| bot | `d2bot play --backend d2d --managed --d2d-class 2 --char <name> --seed 7 --goals campaign --run-for 85m`, built from this branch (origin/main `f7fafdfd41`); `D2BOT_RUN` unset; `D2BOT_CURRENCY_DIR=~/.cache/ether-drill/cur` (empty at each start); own `--data` dir | V |
| heroes | Ethb (run 2: planner played Den, board never started it) and Ethc (run 3: Den of Evil started through the board); both fresh clvl 1 Paladins made by the managed d2d on a fresh state dir. A first start (Ethdrill, two minutes) was discarded: the API needs a token and I had given none | V |
| writes to the game | none. No cheat tool, no memory write, no lab verbs: `writes after start: 0`, not CHEATED. The run is NOT a measured run (no runner, no run label), so it is mechanics and credit-path evidence, not a gate reading | V |
| player stand-in | the play-time cap parks a hero after 30 virtual minutes without a player action (about 5 wall minutes at lockstep speed; log line "play-time cap: 30 min without a player action, the hero parks in town and waits for you"). A bounded loop POSTed `/api/playcap/resume` every 25 s (an ordinary Resume tap) and, in run 3, POSTed `/api/quests/den_of_evil/start` `{"chunk":"clear_den"}` once at the start (the player's Start tap) | V (`logs/poke.log`: `02:29:06 {"ok":true,"reason":"Den of Evil started."...}`) |
| API access | `GET` on the watch port with a fresh bearer token file of my own (`D2BOT_WATCH_TOKEN_FILE`); the shared watch token was not read | V |
| clock | the bot's minute line `age` (virtual minutes since the hero started) is the game time; lockstep runs about 6 virtual minutes per wall minute (playcap `remainingSec` 1750 to 1506 in 40 wall seconds) | V |

## 3. Measured Ether per game hour per source

Source: `~/.cache/ether-drill/old/cur3/ether.jsonl` and `old/cur2/ether.jsonl` (ledgers), `old/bot3.log` and `old/bot2.log` (bot logs, `minute` lines for `age`, `clvl`, `kills`), computed by a scratch script that is not committed (it sums the ledger by `source` and divides by the last `age`).

| run | hero | game min | clvl at end | kills (minute line) | deaths | total Ether | per game hour |
|---|---|---|---|---|---|---|---|
| 3 (board started Den) | Ethc | 167 | 10 | 1702 | 0 | 362 | 130.1 |
| 2 (planner played Den) | Ethb | 568 | 13 | 3732 | 3 | 705 | 74.5 |

| source | Ethc Ether (rows) | Ethc per game hr | Ethb Ether (rows) | Ethb per game hr |
|---|---|---|---|---|
| first (monster name, area) | 225 (45) | 80.8 | 390 (78) | 41.2 |
| boss (distinct boss-flag names) | 120 (12) | 43.1 | 300 (30) | 31.7 |
| kills trickle (cap 10 per day) | 10 (10) | 3.6 | 10 (10) | 1.1 |
| milestone (clvl10 5) | 5 (1) | 1.8 | 5 (1) | 0.5 |
| quest hand-in (Den of Evil 2) | 2 (1) | 0.7 | 0 (0) | 0 |
| total | 362 | 130.1 | 705 | 74.5 |

Hours to reach the cumulative price totals (10, 35, 60, 100, 160, 260, 410, 560), game minutes from the same ledgers (V):

| run | 10 | 35 | 60 | 100 | 160 | 260 | 410 | 560 |
|---|---|---|---|---|---|---|---|---|
| Ethc | 1 | 9 | 15 | 28 | 54 | 103 | not reached (362 at 167 min) | not reached |
| Ethb | 1 | 9 | 18 | 25 | 204 | 235 | 319 | 455 (7.6 h) |

- The replay (estimate doc section 5) put a first Paladin at 214 Ether per game hour (713 per run, 2.3 h to 560). The live Paladin is lower on the long run: 560 took 7.6 game hours in run 2, about three times the replay. The replay counted a whole run to Andariel at kill rates of 715 per hour; the live heroes made 611 and 394 kills per game hour (1702/167 and 3732/568, x 60; run 2 has 3 deaths and a slow stretch between 100 and 160 Ether, game minutes 25 to 204) (V arithmetic, U cause of the stall: not isolated).
- The shape of the replay holds: income is front-loaded and one-time (first and boss rows are 95 and 98 percent of the total in the two runs); the repeatable source is the kill trickle and it is 10 per local day.
- Only the first 3 to 9.5 game hours of Act 1 are measured; later heroes on the same account (no first-monster, boss or milestone repeats) and Acts 2 to 5 are not (section 6).

## 4. Ledger and API versus the replay rules (section 8 checklist)

| check | expected | live | tag |
|---|---|---|---|
| `first/<hero>/monster/<name>` | one per distinct monster name | 35 rows, 35 distinct `combat kill` names (Ethc); 63 and 63 (Ethb) | V |
| `first/<hero>/area/<name>` | one per distinct non-town area | 10 rows (Den of Evil, Blood Moor, Cold Plains, Stony Field ...) for 10 distinct non-town `zone entry` ids; 15 and 15 (Ethb) | V |
| `boss/<name>/normal` | one per boss-flag name, 10 each | 12 rows, 12 distinct `"boss":true` names, e.g. `{"seq":18,...,"amount":10,"source":"boss","key":"boss/Corpsefire/normal"}`; 30 and 30 (Ethb) | V |
| `kills/<day>/<k>` | one per 25 kills, cap 10 per day | rows `kills/2026-12-29/1` to `/10`, then nothing: 2387 `combat kill` lines (95 at 25 each) but the cap paid 10 | V |
| `milestone/clvl10` | 5 after level 10 | `{"seq":69,"ts":"2026-12-29T02:35:40-05:00","kind":"credit","amount":5,"source":"milestone","key":"milestone/clvl10"}` at the minute line with clvl 10 | V |
| quest hook | `quest/den_of_evil/clear_den/normal` (2) | `{"seq":44,"ts":"2026-12-29T02:31:48-05:00","kind":"credit","amount":2,"source":"quest","key":"quest/den_of_evil/-/normal"}`; the quest-level hook uses sub key `<quest>/-` as `docs/ether.md` says (V). The expected key in the estimate doc was wrong | V |
| balance equals sum | sum of rows | `GET /api/ether`: `balance` 362, `earned` `{"boss":120,"first":225,"kills":10,"milestone":5,"quest":2}`, `sources[].earnedToday` the same; ledger sum 362 over 69 rows (Ethc). Ethb: balance 705, earned `{"boss":300,"first":390,"kills":10,"milestone":5}`, 705 over 119 rows | V (`run3-api.json`, `run2-api.json`) |
| quest board record | paid chip | `GET /api/quests` `history`: `"paid":[{"kind":"ether","amount":2,"key":"quest/den_of_evil/-/normal"}]` | V |

The GET route is `/api/ether` on the watch port of the slot, bearer token. The credit key set matches the replay rules exactly for all five sources that fired (quest, first, boss, milestone, kills).

## 5. Verdict on unknown 4 (estimate doc section 7, item 4)

1. `EvKill.Monster` equals the `combat kill` name: PROVEN (35 of 35, 63 of 63 distinct names).
2. `EvKill.Boss` equals the log `boss` flag: PROVEN (12 of 12, 30 of 30). Because the flag is also set for random unique names, the boss row pays for them, as the estimate warned: Ethb earned 30 boss rows (300 Ether, 42 percent of its total) in 568 game minutes (V: names include `Corpsefire`, `Bishibosh`, `Flame Brow the Jagged`, `Ice Head the Hammer`; 12 to 30 distinct names in 167 to 568 game minutes). The "fix the boss row" recommendation of the estimate stands.
3. `EvAreaChange.Area` is not empty for field areas: PROVEN (Blood Moor, Cold Plains, Stony Field and the other named areas are keys).
4. The quest hand-in hook fires for a quest the bot plays through the board: PROVEN for Den of Evil (run 3). The hook does NOT fire when the campaign planner plays the quest by itself: in run 2 the planner log shows `"msg":"planner",...,"run":"den_of_evil","kind":"quest"` at clvl 3 and the board then reads the quest done by memory word, `GET /api/quests` shows it `done` with an empty `history` and the ledger has no `quest` row (V). That matches the code rule that `byHand` pays nothing. In run 3 the Start tap made the board accept the chunk at once; the planner still ran the Den, the board logged `auto-finish den_of_evil/clear_den: the quest reads done, the stale run was closed`, and the credit came about two wall minutes later (02:31:48), when the hero was back (U: whether the credit waits for the Akara hand-in or for the next board pass; not isolated).
5. Two other board chunks that are "ready" at clvl 5 to 13 gave up under play and paid nothing: `search_for_cain/scroll` (`gave up after 3 tries: tree clicked, but no Scroll of Inifuss dropped within 6 polls`) and `tools_of_the_trade/malus` (`The Smith: the hero left the fight 3 times`). That is a quest-play defect, not an Ether defect (U; reported, no card filed here).

Consequence for prices: a player who does not tap Start for each optional quest gets nothing from the quest hook, and quests are 2 Ether each on Act 1 anyway; the Ether income is the first and boss rows plus the trickle.

## 6. Gaps and what the estimate still lacks

- Not reached: clvl20 milestone, difficulty milestones (diff_nm, diff_hell), Act 2 to 5 bosses at 15 and 25, Sisters to the Slaughter (5): runs ended at clvl 10 (167 game minutes) and clvl 13 (568 game minutes), inside the 90-minute box and below Andariel. A boss-flag kill and a new area were reached (many).
- Later-hero rates (account that already holds the boss, milestone and quest keys) were not run: a second hero on the same currency dir would show first-monster and first-area rows only. The estimate's 30 to 136 per game hour for later heroes is still a replay (U).
- The trickle day: the ledger key is the wall date (`kills/2026-12-29/k`, V) and the whole day cap of 10 was paid inside the first 5 game minutes of each run, so in lockstep every run earns 10 and nothing more; how many real days a player's game hours span is still not measured (estimate unknown 2).
- One class (Paladin), one seed (7), lockstep speed with a player stand-in; deaths 0 and 3. Other classes are replay only.
- The discarded first start (Ethdrill) and the two-minute first start of Ethb were moved aside (`old/cur1`); every counted run started on an empty currency dir (V: `seq` 1 is the first row of each ledger).

## 7. What this means for the price decision (the owner's call)

The live Paladin pays 130 Ether per game hour in its first 2.8 hours and 75 per game hour over 9.5 hours; 560 Ether (the whole proposed list) takes 7.6 game hours on the second run and is not reached in 2.8 hours on the first. The table in section 3 gives hours to each cumulative total for a first hero. Rates for a later hero and for Acts 2 to 5 are not measured; set prices by hours-to-afford on a first hero only with that caveat, or fix the boss and first rows first (the estimate's recommendation, now with live support). No price or `data/vault/ether.json` change was made here.

## 8. What I changed on the heroes and how to re-run

- Heroes: Ethb (clvl 13) and Ethc (clvl 10), throwaway Paladins on slot 1, created and played by the bot only; no setup writes. Both were stopped with a graceful SIGTERM through `tools/agentreap.sh lane-lab-ether` (hero saved, d2d quit) mid-play, not in town; the state dirs are scratch in `~/.cache/ether-drill/old/`. Nothing of mine is left running (`tools/agentreap.sh --list` shows no `lane-lab-ether` entry).
- Re-run: build `go build -o ~/.cache/ether-drill/bin/d2bot.eth ./cmd/d2bot`, then the run script pattern above (`tools/d2dslot.sh run -- ... d2bot play --backend d2d --managed --d2d-class 2 --char NAME --seed 7 --d2d-args "--lockstep" --goals campaign` with `D2BOT_CURRENCY_DIR` on an empty dir and `D2BOT_WATCH_TOKEN_FILE` on a file you generate), a loop that POSTs `/api/playcap/resume` to the answer port, and one `/api/quests/den_of_evil/start` Start tap in the first minute.
