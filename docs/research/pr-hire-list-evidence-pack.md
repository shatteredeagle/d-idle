# P12 hire list: evidence pack (HIREPACK, 2026-12-23)

> status: SUPERSEDED in part (2026-12-23, card hirefollow): Q3 and D1 are superseded, no deviation expected; see `docs/upstream/hirepack-assessment-2026-12-23.md` (d2d also rolls the list at the talk join, upstream notes say game.exe does too). This banner depends on agent/hirepack (3c4af308e4) being merged first, which brings that file.

> status: finished 2026-12-23 by agent hirepack (Sonnet). Verdict in one line: the queue's claim "game.exe builds the list once, d2d rebuilds it on every open" is FALSE (d2d keeps the list too); one narrower, real deviation exists (WHEN the list is rolled for Asheara, which moves the shared proxy stream); the game.exe side is V run, the d2d side is V read only, so the PROOF is INCOMPLETE and no PR is built. Task `backlog/tasks/task-75556`. Oracles: `tools/emu/hp_recs.py`, `tools/emu/hp_order.py`, `tools/emu/hp_run.sh`, `tools/emu/hp_compare.py`.

Tags: V run (game.exe's own code in the emulator), V read (disassembly or d2d source), S (existing test or proof), I inferred, U unverified. d2d source read: upstream main 4c5eb09c (2026-12-23, GitHub GET) and the fork checkout `local/pal-d2d3` (fc2f7c48); the two agree on every function below.

## Q1. Does d2d rebuild the hire list on every open?  NO (V read, S)

- d2d `World::hire_list(act)` (`components/game/world/quests/shared.cpp:453` on main) rolls only `if none_of(entries, for_hire)`, the same test as game.exe's FUN_00577010 (count of entries with offered (+0xc) set and hired (+8) clear, 0x577087..0x57709c; none left: free the table, clear `[rec+0x21]` and `[rec+0x10]`, call FUN_00576070, 0x5770be..0x5770c9). `cmd::OpenHire` calls it (`commands.cpp:236`) and `cmd::Hire` calls it after marking the entry hired (`commands.cpp`, Hire branch), which is game.exe's call after a hire (FUN_00577010 callers 0x57738c and 0x57933a, V read by call address).
- d2d's own test `tests/game/test_game.cpp:1002` ("Charsi's stock and Kashya's offers outlast their windows") opens Kashya's hire twice and asserts the same size and the same first seed. Ran it on the worker host: `build-upstream-10cc534/tests/test_game` prints `OK: Charsi's stock and Kashya's offers outlast their windows` (V run, an older upstream build; the function is unchanged on main, V read). So a re-open does not re-roll: the player sees the same ten offers in both programs. The 2026-12-17 inventory row 4 ("d2d rebuilds on every open") and `fid-stock-oracle.md` D1 are wrong on this point; `merc-hire-reader-2026-12-11.md` Q3 had it right.
- game.exe: FUN_00576070 (0x576070) returns at once when `[rec+0x21] != 0` (0x57607a), else sets it and builds one entry per name of the seller's first hireling.txt row, each entry's seed a step of the proxy seed, then ten picks (V read; the d2d copy `rules::hire_entries` equals it on 400 lists, S, `hire.py`/`ss_store.sh`).

## Q2. Where does game.exe roll the list?  Two places, one flag (V read + V run)

| Where | What | Tag |
|---|---|---|
| FUN_00576770 (`SendMercForHireList`), 0x5767d5..0x5767eb | the hire menu: `[rec+0x21]` clear -> FUN_00576070 | V read |
| FUN_00578b30 (0x578b30), 0x578bd3..0x578c04 | called at 0x579475 by FUN_00579430 (the NPC interact), which the C->S NPC message handler FUN_00579d60 calls at 0x579e94 for sub-command 1 (Trade) for NPC classes 0x93..0xca (table), 0x195, 0xfc..0xff, 0x101, 0x1ff..0x201. For the NPC's record: `[rec+0x23] != 0` required (0x578ba5), then stock FUN_00576980 once (`[rec+0x20]`, 0x578bbc..0x578bd0), then **the hire list FUN_00576070 once for classes 0x96, 0x203, 0xc6, 0xfc** (0x578bd9..0x578bff, sets `[rec+0x21]` at 0x578c04) | V read |
| the record flags | `hp_recs.py` builds a real new game (monsters.new_game, FUN_00536070) and dumps the 64 NPC records: `[+0x23]` is 1 for the vendors (Akara 0x94, Charsi 0x9a, Asheara 0xfc, Alkor 0xfe, Ormus 0xff, Larzuk 0x1ff, ...) and **0 for Kashya 0x96, Greiz 0xc6 and Qual-Kehk 0x203**; `[+0x20]`, `[+0x21]` are 0 in every record. So the list is rolled at the Trade click only for Asheara (class 0xfc, the one hire seller that is also a vendor, vendor index 10); Kashya, Greiz and Qual-Kehk roll at the hire menu, where d2d rolls too | V run (seed 7; the table is not seed-dependent, I) |

This closes the "+0x23 setter unknown" part of `fid-stock-oracle.md` for the four hire classes: +0x23 is a per-class "has a store" byte filled by FUN_00536070 (V run), not a regenerate flag (the byte store `[reg+0x23], 0` at 0x56a12b clears it).

## Q3. What does d2d do at the same click?  Nothing for the list (V read)

`cmd::OpenTrade` (`commands.cpp:44..58` on main) opens or re-shows the stock (`open_store` on `fight.spawning.proxy`) and does not call `hire_list`; the list is rolled at `cmd::OpenHire` (or by `kashya_merc`, `shared.cpp:470`). `fight.spawning.proxy` is the stream both draw on (FUN_00536b40, `store.py`/`hire.py`).

So for Asheara, in a game where the player opens her Trade first:

| Step | game.exe | d2d |
|---|---|---|
| Trade click on Asheara | stock, then the list (ten picks + 21 seed steps on the same proxy stream) | stock |
| another vendor's stock opened next | draws after the list | draws right after Asheara's stock |
| Hire click on Asheara | list kept | list rolled now (after the other vendor) |

The stock of the other vendor and Asheara's list therefore differ. Whether a re-open changes what the player sees: it does not (Q1); what differs is which numbers the proxy stream hands out to whichever vendor or the list is served next. No timer, no level trigger (fid-stock-oracle D2, unchanged).

## Q4. Differential (V run for game.exe, d2d order modelled)

`tools/emu/hp_order.py` runs game.exe's code for one proxy seed `{s, 666}` and three (clvl, difficulty) jobs ((30,0), (60,1), (85,2), act 3), with four second-vendor cases (none, Hratli 6, Alkor 7, Ormus 8). Mode `game` calls the real FUN_00578b30 (hooked: FUN_00535f10 for the record, FUN_00536cb0 for the talker, the item maker FUN_00576330, FUN_00625480 clvl, the quiver fills, FUN_00575ff0 gives 21 names) for Asheara and then the second vendor. Mode `d2d` calls FUN_00576980 for Asheara, FUN_00576980 for the second vendor, then FUN_00576070 for Asheara: d2d's order (Q3). Each line carries the second vendor's asks, Asheara's list (name:seed:offered per entry) and the proxy seed after.

Run: `tools/agentrun.sh hirepack --ttl 3000 -- tools/emu/hp_run.sh 8500` (seeds 1..8500, 4 chunks, about 20 minutes at nice 19); output 102,000 lines per mode (8,500 seeds x 3 jobs x 4 cases, V run).

| second vendor case | cases | line differs | Asheara list differs | second vendor's asks differ |
|---|---|---|---|---|
| none (Trade Asheara, then Hire) | 25,500 | 0 | 0 | 0 |
| Hratli (vendor 6) | 25,500 | 25,500 | 25,500 | 25,500 |
| Alkor (vendor 7) | 25,500 | 0 | 0 | 0 |
| Ormus (vendor 8) | 25,500 | 25,500 | 25,500 | 25,500 |

51,000 of 102,000 cases differ, every one of them a case where a vendor that draws from the proxy stream is opened between Asheara's Trade and her Hire; the two control cases are identical (none between: 0 of 25,500; Alkor, whose lines are equal in both orders, so his stock does not move the stream, I). That is the whole effect: the order, not the content of either routine.

Notes on the harness: `store.py`'s hook for FUN_00625480 says one stack argument; the function is `ret 0xc` (0x62548b). It does not matter there (nothing reads the registers after the call) but it unbalances FUN_00576980's frame by 8 bytes; `hp_order.py` uses 3 (needed, because the real FUN_00578b30 uses the registers after the call). `hp_order.py` also hands back its hook slots after each seed (the stub area holds about 4,000).

What the "d2d" side is: the game.exe functions run in d2d's call order. d2d's own `rules::store_fill` and `hire_entries` equal them for a fresh stream (S: 40,800 stock lines and the hire lists, `fid-stock-oracle.md`, `ss_store.sh`), and the order is read from d2d's source (V read), so the model equals d2d unless something else draws on the proxy stream in between (I). It is not d2d running.

## Deviations (d2d against game.exe)

| id | what | tag | differential |
|---|---|---|---|
| D1 | Asheara's list is rolled at her first Trade click right after her stock in game.exe; d2d rolls it at the hire open, after whatever drew on the proxy stream in between | game.exe V run (counts above), d2d V read | emulator side exists (`hp_order.py`); the d2d side needs a World test in an Act 3 town: `tests/game/test_game.cpp` builds an Act 1 world only (Charsi, Kashya), so it cannot open Asheara. To build: a `test_game` block (fork branch) that makes an Act 3 `World` at seed s, applies `OpenTrade{Asheara}`, `OpenTrade{Ormus}`, `OpenHire{Asheara}` and prints the same line format; oracle = the `game` lines |
| D2 | Kashya, Greiz and Qual-Kehk: none (record `[+0x23] = 0`, the list is rolled at the hire menu in both) | V run + V read | none needed |
| D3 | after the last offer is hired the list is re-rolled at once in both (FUN_00577010 vs `cmd::Hire`); `kashya_merc` (free Rogue) rolls before taking the first offer, game.exe's FUN_00579180 calls FUN_00577010 at 0x57933a after taking it; only different when the list had one offer left, which a fresh list cannot | V read, I | none (unreachable) |

## Bot findings

B1 none. The bot never reads the hire list from memory (merc hiring is not automated); D1 matters to a bot only through which stock a later vendor shows, which no decision depends on (`docs/research/merc2-trace.md` B1..B7 cover the merc side). Not changed.

## PR candidate

No PR candidate. D1 is a real order difference proven on the game.exe side, but (a) the d2d side is not run (Q4), (b) its player-visible effect is a different draw of the same distribution (a different vendor stock or hire list for a given map seed), which cannot be seen without a seed-matched side-by-side, (c) `docs/contracts/upstream-pr.md` needs the claim proven by the existing differential before and after, and a World-level differential for it does not exist. If the owner wants it: build the Act 3 `test_game` block above in the fork (private branch, never GitHub), the fix is three lines in `World::deal`, `OpenTrade` branch: after `open_store` for a new stock, `if (level->npcs[trade->npc].hc_idx == monster_ids::kAsheara) hire_list(act());` (draft, not applied, not built).

## Drill recipe and lab card DRAFT (the live part, not run)

Question: in the lab binary, does opening Asheara's Trade first change the list she offers and the stock Ormus shows, against opening Ormus first or her Hire first? Line to look for: after sequence A (Trade Asheara, Trade Ormus, Hire Asheara) on `--seed N`, `menu` on the hire window lists her first rows (names), and `dump store` (or the buy list of Ormus) shows his stock; repeat on a fresh game with sequence B (Trade Ormus, Hire Asheara). d2d should show A's Asheara list equal to B's list only if Ormus drew first (it does in B); in game.exe A and B differ because the list was already rolled before Ormus.

1. Lab binary at the fork head, a fresh Act 3 character (`debug act 3`, `docs/forkcheats.md`), same `--seed N` for both runs.
2. Drive with `docs/forkdbg.md` verbs: open the NPC window by walking to Asheara (docs/d2d-probes.md), click Trade, close; click Ormus's Trade, close; click Asheara's Hire; `menu` prints the rows shown (first text line per row, no seeds, V read `verbs.hpp:316..337`).
3. game.exe side (needs a live game.exe instance, owner go; out of scope here): the same clicks, read Asheara's hire rows by the hire reader (`merc-hire-reader-2026-12-11.md`) and Ormus's stock by the vendor probe (`docs/probes/vendor-restock-2026-12-11.md`), map seed from the game record; compare with `hp_order.py` mode `game` for the proxy seed the game starts on (`drlg-dump ... store` proxy chain, `fid-stock-oracle.md` Q3).
4. Expected if D1 holds: d2d lists differ between A and B only after Ormus is opened before Hire; game.exe's list is the same in A and B (rolled at the Asheara Trade click in both). Cell U until run.

## Matrix and queue updates (proposed text)

- `docs/decomp-queue.md` 2026-12-22 note: replace "hire list P12 ... are U / no deviation" with "P12 hire list: d2d does NOT rebuild on open (V read, V run test); one real order deviation for Asheara only (V run game side, d2d side V read), no PR candidate (docs/research/pr-hire-list-evidence-pack.md)".
- `docs/upstream/pack-inventory-2026-12-17.md` row 4: the "d2d rebuilds on every open" wording is wrong; the open question is the roll point (Q2/Q3).
- `docs/probes/fid/fid-stock-oracle.md` D1: superseded by this pack; the +0x23 note is answered (Q2).

## Glossary

Missing term for the report: "proxy stream" (the sunitproxy seed `{s, 666}` at game +0x1d24 +8 that vendor stocks and hire lists draw on).
