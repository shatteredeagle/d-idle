# Faithful boss arena, Andariel readiness levels, 8 seeds per cell (card arenagates, 2026-12-04)

> status: IN PROGRESS (section 1 and 2 final, section 3 onward filled from the sweeps as they finish; see the end for what is done). Owner decision 2026-12-04 (popup "Yes: faithful arena, 8 seeds per cell"). Tags: V = read from code, the setup ledger or the run files named here; S = derived from V lines; U = not shown. Every arena run is CHEATED setup of a faithful hero; the rule for what that may set is in docs/process/boss-arena.md "Owner rule".

## 1. Fidelity audit: what the arena writes against what a played or staged hero has

Sources (V): the setup ledger of the smoke runs on the exploratory seed 13 (`debug` and `cmd` verbs in order, quoted below), the runner result files (hero stats and skills read at the end of the run, worn set at the start), `cmd/d2scenario/bossarena.go`, `internal/scenario/setup.go`, `cmd/d2scenario/run.go`.

Order of the verbs (V, Paladin clvl 17 ledger): level, experience, unspent stat points `5*(L-1)`, unspent skill points `L-1`, purse, every waypoint, quest records 4, 1, 2, belt (clear, then boxes), merc hire and level and heal, goto the boss area, `kill spare` (duel), full life; then the played profile spends the points by the build table (`cmd stat`, `cmd skillpt`, `cmd select` for the main attack); then the tier: `debug clearinv`, the tier's items given and worn, the tier's kit, the extra kit; then the self-check (level, points 0, attack bound, purse, at least 4 potions).

| item | the arena wrote before (sweeps of 2026-12-03) | a played / staged hero at the same clvl | the faithful row now | residual |
|---|---|---|---|---|
| level, xp | level verb plus the xp of that level | the same level, xp somewhere in the level | same | xp at the bottom of the level (negligible; U) |
| stats | points spent by the build table (V: Paladin clvl 17 str 52 dex 21 vit 77 ene 15, total 165 = 85 base + 80; Sorceress clvl 14 str 12 dex 25 vit 75 ene 33, total 145 = 80 + 65) | the same table | same. The old Sorceress rows added a raw `debug stat 0 20` ON TOP (total 185 at clvl 20 against 175 legit, 10 free points) | none |
| Strength for the torso | raw write 20 (Sorceress, Hard Leather) | the staged Sorceress moves Energy to Strength to 12 (tier `stats` move) and wears Greyform | the Sorceress T10 is now the T18 item list, kit and the same Energy to Strength move (rev 2); no raw stat write | none |
| skills | unspent skill points spent by the build table (V: skill_levels read from the result, `skillpts 0`, `skillsspent` = L-1 or L) | the same table | same | the points are spent in one batch at the start, a played hero spends them level by level; same end state when the table is per-level data (S) |
| gear | tier T10 for every level 14-22 (Paladin and Sorceress), Sorceress wore Leather Armor, Cap, Gloves(L), Boots, Sash plain | the fixed tier for the level | `-gear auto`: the highest tier at or below the level (T10 below 18, T18 from 18); worn set compared with the table at the start by the runner (`worn_start_ok`) | the tier steps up at clvl 18 (a kit jump inside a sweep, named in the tables); rings, amulet, merc gear are gaps of the tier data (no verb) |
| healing potions | 8 `hp1` plus 6 `mp1`, 4 antidotes, 3 `tsc` given as items BEFORE the tier; the tier's `debug clearinv` wiped all of them (V ledger order; the result's pack held 3 antidotes = the tier kit). The hero started with only the belt (Paladin 4 `hp1`, Sorceress 2 `hp1` + 2 `mp1`), contrary to the sweep doc, which said 8, 6, 4, 3 | the gate wants 6 healing (`actgates` `potions`) | belt as before; `pre.kit_extra` (new, given after the tier's kit, V ledger) makes belt + tier kit + extra 6 healing: Paladin 4 belt + 2 pack, Sorceress 2 belt + 6 tier kit = 8; self-check "at least 4 potions: 6" (V Paladin ledger) | Sorceress carries 8 healing and only 2 mana potions in the belt (her staged kit has no mana potions either); the bot resupplies at its first town visit as it does on every run |
| scrolls, antidotes | wiped (above) | tier kit: 3 `yps`, 1 `tsc` | tier kit (V ledger) | the bot buys more `tsc` at its first visit, like the staged hero |
| gold | 5000 | the earned Paladin held 3,231 at clvl 20 (testreview finding 2) | 3000 | purse of a played hero varies; the first town visit spends about 2000 (V earlier logs) |
| merc | `debug merc hire 0` (Rogue), level = hero level, healed | the free Rogue of Blood Raven, own level, tier data has no merc gear | same, on or off per cell | the played merc lags the hero in level and carries no better gear; U size; the gate rows' merc cells bound it from one side |
| quests, waypoints | records 4 (0x2011), 1, 2; every waypoint | Act 1 done up to Andariel | same | Den of Evil point: see skills |
| position and monsters | goto the boss area, `kill spare`: a duel on a cleared level | the hero walks in, past the crowd | same | the dominant residual: no approach attrition, no crowd; the arena says nothing about arriving at the stage point wounded |
| life, mana | `debug stat 6` ran BEFORE the points and the gear, so the maximum grew afterwards and the hero started at about 30 percent (V: Paladin ledger "life to full (55 of 55)" then vit 52; the smoke boss run logged `outer clear skipped: life 57% < 70%`) | full | life and mana filled again after the points and the gear (`fillAgain`, ledgered) | none |
| budget | 20 virtual minutes | no budget | 12 virtual minutes (`-budget 12`); a run with no boss decision is VOID | a fight needing more than 12 minutes counts as no decision, rerun, then a fail if it repeats (none seen, see section 4) |
| engine | lab d2d `rebase-20261130-d7e6d776` | the shipped engine is another tag | same lab engine | U: difference to the shipped engine (testreview finding 3) |
| time | lockstep at 3 to 6 times real time under load 45 to 55 | real time | same | speed-ups change wall-time-driven bot paths (testreview finding 6); the arena fight itself runs on the game clock (S) |

Two defects found in the arena itself (both fixed here, both V by the ledger order): (a) potions, scrolls and antidotes given as plain items before a gear tier are wiped by the tier's `debug clearinv`; (b) life was filled before the points raised the maximum. Both existed in every arena result of 2026-12-03 (Paladin, Sorceress), so those cells described a hero at about 30 percent life with 4 belt potions (Paladin) and, for the Sorceress, the wrong armor and 10 extra Strength points.

## 2. Pre-registration (V)
`data/seeds/heldout.json` key `arena_gates`, committed before any sweep run of this card (commit 795a27093): seeds 501 to 508 for every cell (fresh), pass rule, cells, void rule, judge. The rule: gate level = lowest level L with at least 7 of 8 kills at L and at every higher tested level; reported with the 95 percent Clopper-Pearson interval (7 of 8: 47 to 100 percent, 8 of 8: 63 to 100 percent; so one cell can never show more than "not below about half").

## Controls (testreview section C)
1. Claim: at clvl L the faithful Paladin or Sorceress (kit, stats, skills as staged, 6 healing potions, merc as the row says) kills Andariel in at least 7 of 8 seeds, CHEATED setup, duel on a cleared level. Not a claim about arrival, drops or purse.
2. Measured event: the `boss_killed` assert of the runner; a run without a boss decision is VOID (rerun unchanged, max 2 rounds), never a fail.
3. Hero entry state: section 1; build tables by name in each cell (`build` column of the report).
4. Gear and supply: tier by level, `kit_extra`; nothing from drops or shop stock before the start; the bot's first resupply is the bot's own behaviour.
5. Seeds: 501 to 508, fresh, registered before the run, one run per seed per cell, replays never counted.
6. Code and engine: bot commit of this branch (`bot_sha256` per run in the report JSON), lab engine `rebase-20261130-d7e6d776`; the retreat-off Paladin arm is a scratch tree that differs by one data bit (`internal/boss/encounters.json`, Paladin row `onByDefault` false).
7. Clock and host: 12 virtual minute budget, wall cap only voids, host load 45 to 55 recorded per run (`load1`, `pace`).
8. Judge: the runner's result file per run; `bossarena report` reads it; no hand verdict.
9. Can fail: both outcomes were seen in the smoke runs on seed 13 (Paladin clvl 17 RED, clvl 18 GREEN).
10. Decision rule: section 2, written before the run.
