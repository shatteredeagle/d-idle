# Death avoidance in Kolbot, SoloPlay, SoloLeveling and Koolo, against ours (2026-12-07)

> status: research, offline (card `deathprior`, TASK-11900). Docs only: no Go changed, no game, nothing pushed or posted. Owner rule: read deep, keep the register; one difficulty-agnostic system with per-mode variables (hardcore stricter). Kolbot, SoloPlay and SoloLeveling are GPL-3: ideas only, nothing copied. Companion of `corpse-retrieval-prior-art-2026-12-07.md`.

Tags: **V** read in source (file, function) or in our code; **S** inferred. Clones (outside this repo): kolbot `f74106d`, SoloPlay `cf741fd`, SoloLeveling `e938a70`, koolo `91a0455` (MIT, design only). Trackers read through `gh api`. Reddit: Arctic Shift timed out once, not read.

## 1. Chicken logic

- One loop, fixed order (V kolbot `threads/ToolsThread.js`, SoloPlay `Threads/ToolsThread.js`): healing potion line, rejuvenation line, LIFE CHICKEN, mana potion, mana rejuvenation, stamina, antidote on Poison, thawing on Frozen, MANA CHICKEN, Iron Golem chicken, then the merc (merc chicken first, then merc healing and rejuvenation lines). Everything is skipped in town.
- "Exit game" is the chicken: life at or under the line ends the loop and quits (V `Common/Tools.js exit`). "Town chicken" is a different thing: `TownHP`/`TownMP` or a missing-potion check make a background worker open a portal, visit town and come back (V `modules/workers/TownChicken.js`); with no portal tool it does nothing and only the exit line is left. SoloPlay disables the worker during the Diablo and Baal dodge sequences and in six town areas (V `Core/Me.js canTpToTown`, `Core/SoloEvents.js`).
- No chicken on poison or cold: the answer is a potion (antidote, thawing) from the same loop (V SoloPlay `drinkSpecialPotion`); Kolbot's only status exits are revived Tomb Vipers and high ping (V `Common/Tools.js checkVipers`, `checkPing`).
- Koolo (V `internal/health/health_manager.go HandleHealthAndMana`): rejuvenation first and the chicken test runs only when no rejuvenation was drunk this tick; heal and mana gaps 4 s, rejuvenation 2 s; merc rejuv 30, merc chicken 10, own chicken 30 (V `config/config.yaml.dist`). No hardcore branch.
- Hardcore profile (V):

| Line | Softcore | Hardcore | Where |
|---|---|---|---|
| Life chicken | 10 | 45 | SoloPlay `Core/Globals.js SetUp.config` |
| Town chicken | 35 | 0 (off) | same |
| Healing potion | 80 | 90 | same |
| Rejuvenation | 50 | 65 | same |
| Mana potion | 65 | 75 | same |
| Ancients fight chicken | 10 | 25 | SoloPlay `Scripts/ancients.js` |
| Dodge below life | 75 | 90 | SoloPlay `Config/Sorceress.js` |
| SoloLeveling life chicken, drink, rejuv, mana | 10, 75, 50, 65 | 60, 90, 65, 75 | `config/*.SoloLeveling.js` (`playertype`) |
| SoloLeveling ancients chicken | 5 | 30 | `Scripts/ancients.js` |

Kolbot's stock templates are one set for both: chicken 30, potion 75 and 40, merc 75, mana chicken and merc chicken off (V `config/_BaseConfigFile.js`). Hardcore also turns TownHP off: a hardcore hero does not stroll to town mid fight, it drinks, then leaves the game.

## 2. Potions

Belt `hp, mp, mp, rv`, each non-rejuvenation column kept at belt size minus 1 (V SoloPlay `SetUp.belt`); inventory rejuvenation buffer 4 (V). Drink gaps: 1 s for life and mana, 0.3 s rejuvenation, 2 s merc rejuvenation, 8 s others (V `Common/Tools.js drinkPotion`); highest grade first; the game's own potion state blocks a second drink. Kolbot buys on belt column shortfall and an inventory buffer, right after heal, identify and tomes in the chore order (V `Town.js doChores`, `buyPotions`); a shop visit before leaving buys potions again. SoloPlay buffer sizes scale with `1/sqrt(max life)` (V `SetUp.buffers`). Koolo buys when healing or mana is under 75 percent of the plan (V `belt_manager.go ShouldBuyPotions`). Hardcore changes only the drink lines, not the belt.

## 3. Fight avoidance

- Skip lists are data: immunities, enchants, auras, boss exceptions, class ids and free predicates (V `core/Attack.js skipCheck`). SoloPlay's sorceress skips Lightning Enchanted when she teleports with low lightning resist, except the three seal bosses so the Diablo route is not broken (V `Config/Sorceress.js`). No hardcore-specific skip list exists in any repo (V by absence).
- SoloPlay `Core/Me.js dangerScore` and `inDanger` (V): expected damage over the next 2 s from every monster in reach time and every missile on a lane, divided by the life above the chicken line; danger at 1 or when an enchanted elite (Mana Burn, Lightning, Fire) is within 10. It drives sorceress and amazon retreat, teleport away and pickit pauses (V `SorceressAttacks.js`, `PickitOverrides.js`).
- Retreat: `Config.Dodge` moves to a safe spot at `DodgeRange` 15 when life is under `DodgeHP` (V `Attack.js deploy`).
- Hardcore aborts: Soul Killer dolls at the Throne entrance (V `Scripts/baal.js`), revived vipers at Nith (V `Scripts/nith.js`), Hell Mephisto only with teleport (V `Tools/SoloIndex.js`), Barbarian skips the Achmel and Lister waves (V `Core/SoloEvents.js`).
- Difficulty gate (V `Core/Globals.js Check.nextDifficulty`, `CharInfo.levelCap`): level cap Normal 33 and Nightmare 60 softcore, 36 and 67 (71 with expansion) hardcore; resistances after the next difficulty's penalty must be above 0, else wait until cap plus 2 (Normal) or 5. SoloLeveling steps back one difficulty on low gold (V `Functions/Globals.js nextDifficulty`).

## 4. Failure classes (trackers)

Chickened by a life buff changing the percent (kolbot 326, fixed on a branch); sorceress chickens 4 of 5 Chaos runs by teleporting into seal packs (269); key wasted on a chicken (280); hardcore characters dying to dolls in Durance 2, open since 2022 (SoloPlay 35); sorceress dies "unable to chicken before" at level 88 (SoloLeveling 233, no fix); skip loop around an immune Lister for 40 minutes (291). Potion lag, desync and a chicken loop on every pack are not reported as such: the bots exit the game, so a loop is a game-restart loop.

## 5. Ours (V)

`combat.chickenPct` 25, Hell 30; drink 55, rejuv 35, crowd lines 65 to 70 (docs/knobs.md). `decideBase` (`internal/combat/safety.go`): rejuvenation first at the chicken line, a potion before leaving during a staged boss fight; `meleeCastGuard`; crowd, far crowd, burst rules. Boss rows carry their own `ChickenPct` (12 on Act 3 rows), retreat and crowd lines (`internal/boss/encounter.go retreatLine`, `yieldLine`: the line read in game time, #2374 and #2376); `PullMinPotions`. Death side: `death.go` hardcore returns "no corpse policy yet". No knob has a hardcore value.

## 6. Gaps and 5 ideas (per-mode variables)

Gaps: no hardcore variant for any line; no thawing or cold potion rule (antidotes only at boss rows); no damage-based danger term in the field retreat (only counts); no hardcore abort list; the next-act gates have no hardcore columns.

| # | Idea (per-mode variable, hardcore default, softcore keeps today) | Source | Tag | Cost |
|---|---|---|---|---|
| 1 | `combat.chickenPct`, `drinkLifePct`, `drinkRejuvPct`, `drinkManaPct` get hardcore twins (start: chicken 45, drink 90 or +20 over softcore, rejuv 65); town trip off mid fight | SoloPlay `SetUp.config`; SoloLeveling configs | V | Low: knob rows plus one selector; risk: a chicken loop, so pair with `bot.stalePackHostiles` |
| 2 | Boss rows `ChickenPct` and `RetreatPct` get a hardcore raise (+15) | SoloPlay `ancients.js`; ours `encounter.go` | V | Low: data |
| 3 | Field retreat uses expected damage over 2 s against life above the chicken line, next to the crowd counts; hardcore horizon longer | SoloPlay `Me.js dangerScore` | V | Medium: needs monster damage data; we have `resource.CastGuard` terms |
| 4 | Hardcore abort and skip list as profile data: dolls, revived vipers, Lightning Enchanted and Mana Burn elites when resist low, with boss exceptions | SoloPlay `baal.js`, `nith.js`, `Sorceress.js` | V | Medium: data plus one hook |
| 5 | Hardcore columns in `actgates.json` and the difficulty gate: level +3 to +7, resists above 0 after the penalty, no over-level shortcut, Hell only with a mover | SoloPlay `Check.nextDifficulty`, `levelCap`, `SoloIndex.js` | V | Low: data; also a thawing and antidote status rule (S) |

Build flexibility: all five are data per mode; none names a skill or class in Go.
