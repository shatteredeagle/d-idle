# Why the earned Paladin heroes reached Andariel broke (2026-12-10)

> status: diagnosis, read-only. Nothing applied. Consumer: the coordinator's 0.1.8/0.1.9 Andariel follow-up cards; companion of [../probes/m4-act2-andariel-stall-2026-12-10.md](../probes/m4-act2-andariel-stall-2026-12-10.md) (branch agent/andystall), which it corrects on the merc point.

Evidence: the two M4 lab jobs, both cancelled before this read, fetched with `tools/labmac.sh fetch` (copy, no prune): seed 2800 job `20261210-180707-23c3de-6b99fa` (row `level.fresh-act2`) and seed 3800 job `20261210-181655-2c2c2a-031efe` (row `level.fresh-act2-nostaffx`). Both Paladin, label EARNED, `writes after start: 0`. Files read: `out/*.bot.log` (JSON lines), `out/*.taps.log`, `out/*.board.jsonl`, `out/results.json`. Sums come from small jq/Python passes over the bot log lines named below (`town budget`, `shop: bought`, `sell: sold`, `merc: revived`, `boss run`, `town: withdrew`, `split`). Tags: V = read in those logs or in the code at origin/main f10e8e3c0; S = secondary (another doc or card); U = not checked (game rules from memory).

## Verdict

The brief's hypothesis (no sells, no merc, because those need player taps) is wrong for these runs. The hero sells on its own, had a merc and banked its surplus. It went broke because a **retry loop on The Smith** (Tools of the Trade, an optional quest) spent the 23-25k gold it held at clvl 13 on kit restocks, portal scrolls and merc revives. After that, the hero's **income only matched its potion spend**, which kept it at the route guard's potion floor.

1. Peak wealth, both seeds, around clvl 13 (V, `split` and `town: withdrew ... stash` lines): seed 2800 had 25,545 gold at the `cain` split; seed 3800 had 23,541 in the stash at 18:53.
2. Smith loop (V, `boss run` lines between the first Smith attempt and the `smith` split): 51 attempts with 1 kill (2800) and 35 attempts with 1 kill (3800). Over that window the shop took 24.1k and 30.3k, repair 1.8k and 3.6k, and the boss purse withdrew 15.8k and 14.6k from the stash. Sales brought in 7.8k and 14.9k. The `smith` split reads gold 7 (2800, clvl 17) and 414 (3800, clvl 17).
3. Merc revives (V, `merc: revived price=N`): 22 revives for 19,380 gold (2800) and 15 for 12,060 (3800). Most fall in the Smith window (11 of the 15 in 3800). The `town budget` line has no merc key, so these revives appear only as gold missing between visits.
4. Andariel window, after the `smith` split (V): sales 34.1k against shop 26.7k plus repair 1.8k (2800, 6 Andariel attempts); sales 13.4k against shop 11.7k plus repair 1.5k (3800, 12 attempts). Andariel was never killed. Each failed attempt drains the kit, and the next kit costs about what one farm trip sells.

## (1) Economy trace

Whole-run totals from the `town budget` byChore sums (V):

| | 2800 | 3800 |
|---|---|---|
| sell (automatic chore) | +68,751 (263 items) | +53,834 (197 items) |
| shop | -53,618 | -46,404 |
| repair | -4,193 | -5,669 |
| bank (deposits) | -34,025 | -29,364 |
| withdraw + bosspurse (from stash) | +29,767 | +26,399 |
| merc revives (outside the budget line) | -19,380 | -12,060 |

What the shop bought (V, `shop: bought`; 3800 in brackets): Minor Healing 818 (769) for 22.1k (20.9k); Minor Mana 217 (153) for 11.7k (8.3k); Scroll of Town Portal 199 (176) for 18.1k (16.1k); Antidote 35 (23). Nothing else was bought: no gambling, no identify scrolls, no gear except one Belt and two Sashes in 2800. Vault pay does not appear (no `--vault-pay` spend lines). Town trips per clvl climb from 2 to 7 per level up to clvl 15 to 61 and 145 (2800) or 75 and 41 (3800) at clvl 17 to 18. The top trip reasons are "heal below the resume line", "low on mana potions" and "kit: healing potions n/4".

- Sell flow (V): selling is the town chore `sell` (`sell: sold`, `sell: N marked, N sold`). It is not gated by player orders. ADR 0036 (docs/decisions.md current truth) lists "town chores" under "always automatic". The loot rules engine runs only in shadow mode: the `loot shadow: sell X today=sell rules=keep` lines (internal/loot/lootshadow.go) log what the rules engine would decide, and today's engine decides. The top sales were unidentified Rings (19.1k and 16.1k) and Amulets.
- Stash (V): the bank chore deposits the surplus above the carry line before the shop runs (internal/town/chores.go, `bankFirst`). Withdrawals then top the purse back up. The last `town: withdrew` line of each run reads `stash 0`, so the stash really was empty at the end. The 200-plus `town: no withdrawal for the shop, stash gold reads 0` lines are correct reads, not gold trapped in the stash. The running ledger ends at 3-4k rather than 0 because the revives, which are outside the budget line, also drew on the gold (U: whether the game takes revive and repair costs from the stash).
- Vendor grade (V, `shop: potion stock`): Akara offered only `Minor Healing Potion/30` and `Minor Mana Potion/60` through clvl 19. The runs never reached Act 2. U: whether a better grade unlocks in Act 1 Normal in 1.14d.

## (2) What `needs_gold_farm` does

It is a hold code, not an action (V). `internal/task/gate.go` gateReady/guardFault returns it when the purse cannot pay the restock, and `internal/bot/kitgate.go` returns "kit trip held back ... gold below the price". The arbiter maps it to the `farm_gold` objective (internal/arbiter/arbiter.go:447). The quest board shows it as KindHold with remedy Train, "Not enough gold to restock: farming gold first." (internal/questboard/sm_reason.go:50). In practice the hero keeps clearing zones through the usual zone choice (Outer Cloister, Black Marsh, Dry Hills, Catacombs) and sells at the next town visit. It does produce gold (34k and 13k of sales in the Andariel window), but the same trips use up potions and the purse ends each cycle near the floor. Reasons seen in 3800 (V): "kit trip held back: healing potions n/n missing" 93, "route guard: kit (6 healing potions < 7)" 89, "needs N more gold for healing: recovery / sell, then recovery" 73. The merc gold farm ("skipped without a hire reader") is a separate path and plays no part here: these heroes had a merc.

## (3) Why the andystall doc says "no merc"

They had one (V, `merc: seen ... alive=true`): the free Rogue arrives right after Blood Raven (18:13 in 2800, 18:30 in 3800), and ADR 0036 lists "the free Rogue" as automatic. A paid hire cannot happen: `merc: none ... no hire window reader wired, so no paid hire can happen`. The merc then died 23 times (2800) and 16 times (3800). Once the purse could no longer cover him, revives stopped: `merc: revive skipped (gold) price=1080 need=1130` appears 130 and 95 times, plus the revive cap. From 19:27 (3800) and 19:26 (2800) he was mostly dead, which put the Andariel attempts on the `merc=none/dead` floor. So the merc is lost to the gold drain, not to a missing player tap.

## (4) What a real player would do

- Sell, identify, keep: nothing to tap. Selling is automatic, and unidentified jewelry is sold as it is.
- Hire: nothing to tap. The free Rogue is automatic and the paid hire window has no reader.
- **Quest choice: this is the tap that matters.** The stand-in (`cmd/d2scenario/tap.go`, campaign driver `*`) taps Start on every startable chunk in board order. When a chunk parks, it taps Stop and comes back to it after 600 s, up to `tapRetryMax` (8) Stops (V, taps.log: `start malus` 16 times in 2800 and 19 times in 3800, "stop n of 8"). A median player who failed the Smith three times would leave this optional quest until later and go to the Catacombs, Andariel's road. The stand-in instead keeps paying for Smith attempts at clvl 13 to 17 (U: the median-player claim is from general play knowledge, not measured).
- Gear: ADR 0036 makes gear the player's, and the stand-in covers it with a gear score (`gear equip` 15 lines in 3800). Whether a real player would have equipped better pieces is not read here (U).

## (5) Fix options, ranked

| rank | option | where | release | config hash |
|---|---|---|---|---|
| 1 | Stand-in quest policy: an optional quest (Tools of the Trade, also Countess and Charsi) that parks twice stays skipped until clvl rises by N or the main line is done; the main line (Andariel road) goes first | `cmd/d2scenario/tap.go` (harness only) | 0.1.8 Group 1 | unchanged: the harness is not in the app (S: cfgscope, the hash covers 96 data files and no Go) |
| 2 | Bot retry economics: a boss quest that parks K times stops withdrawing a boss purse for it; the merc revive rule weighs revives per hour against income (here 900 to 1080 per revive, 15 to 22 revives) | internal/bot (bosspurse), internal/merc | 0.1.9 if it adds or changes a knob or data row, otherwise Go-only (Group 1 possible but behaviour-changing, needs evidence by diff) | changes it if knob or data |
| 3 | Brief's option (a), the tapper taps "Sell all" or "Hire merc" | harness | n/a | n/a: sales are already automatic and no paid hire path exists, so nothing would change (V) |
| 4 | Lower the route-guard potion floor (5 to 7) | task gate data and knobs | 0.1.9 | changes it |

I advise against option 4. It sends a hero with only Minor potions into the lair with fewer of them, and the andystall doc shows attempts already failing at the chicken line with 4 to 9 potions. Option 2's bot-side ADR 0036 unlocks (auto-sell rules) would not help, because selling already happens.

## What it means

- **G1 Andariel table:** unaffected. Its rows run on SETUP kits with fixed gold and potions (memory rule "gates never depend on drops", S), so this drain never reaches them.
- **"Earned" claim:** an unattended fresh Paladin under the current campaign stand-in does not kill Andariel by clvl 18 to 19 (2 of 2 seeds, plus the earlier Sorceress probe 2710, S). The missing input is not a player Sell or Hire tap. Two things are missing: quest order (skip the optional Smith) and combat strength at Andariel (andystall). That fits ADR 0036 (quest Starts are the player's), but the stand-in is a poor median player on this point.
- **Dashboard:** the hold is visible as a chunk reason ("Not enough gold to restock: farming gold first", remedy Train), and it asks for no tap, which is consistent. What it does not show is the cause. Proposal (U, not designed): when a parked optional quest has cost more than X gold in kits and revives, the needs-you row says "Tools of the Trade has cost 25k gold in retries: Stop it and play Andariel's road".

## Open questions

- Should merc revive cost and repair come from the stash? (U, game rule; it explains the 3-4k ledger gap.)
- Is the Smith even winnable at clvl 13 to 15 for this Paladin? The single kill came at clvl 17 in both seeds. A Smith floor in the readiness data, docs/probes/readiness-floors-2026-11-24.md (S: Barracks floor 13 to 22 by hero k), may already say not yet.
- Deaths in 2800 (4) also cost gold. Not separated here.
