# Sorceress Static Field boss opener, Andariel arena A/B (2026-12-05)

> status: in progress (card staticboss, TASK-2042, agent sorcopener). Arena evidence, CHEATED setup (position, level, gear tier, potions, merc and the life and mana of a played level-up are SETUP writes): direction and a gate-level proposal only, it sets no data number. Tags: V = read from the game tables with `go run ./cmd/mpqcat /tmp/d2mpq ...` or from a run file; S = a source read; I = inference; U = unknown.

## 1. Mechanics (V, game data; not Koolo's D2R numbers)
- `skills.txt` Static Field: skill level 1 needs clvl 6, `mana` 9, `lvlmana` 0, `Param4` (calc1) 25, `Param3` (calc2) 0, `aurarangecalc` ln12 = 5 + (level - 1) yards, lightning (V mpqcat). Per cast: 25 percent of the target's CURRENT life, at most life - 1, then the lightning resistance path (V, docs/research/static-field-chill-trace.md, oracle over 309,664 cases).
- `DifficultyLevels.txt` column `StaticFieldMin`: Normal 0, Nightmare 33, Hell 50 (V mpqcat; the first line of the file reads 0 / 33 and the rest of the table is in the research doc). No boss, champion or minion rule exists in the cast code (V by reading, same doc). So in Normal there is no floor and no boss cap: the bot's own stop line (25 percent) is tuning, not a rule.
- `monstats.txt` Andariel (V): level 12 (Normal), boss 1, life 2562 x the level multiplier, `ResLi` 50 in Normal and Nightmare, 66 in Hell. Lightning resist 50 halves what the field would do: the effective cut is about 12.5 percent of her CURRENT life per cast in Normal (I: 25 percent times (100 - 50) percent; the resist path applies after the percent, as in the research doc), not 25. Eight casts leave about 0.875^8 = 34 percent of her life, four leave 59 percent (I). Koolo's D2R numbers (S, `docs/research/priorart/other-bots-and-tools-2026-12-05.md` section 3.2) therefore do not carry over as they stand.
- Range: the field hits everything within 5 + (level - 1) yards of the caster (V); the bot casts it only when the target is within `staticRange(level) = (level + 4) x 2 / 3` subtiles (3 at level 1), so with one point the hero must stand next to her (S `internal/combat/skills.go`).

## 2. Current main versus Koolo's rule
| | current main | Koolo 2026 fork (MIT, ideas only, nothing copied) |
|---|---|---|
| casts per fight | `combat.staticCasts` 4 (the old Koolo: 8 in Normal) | until the boss life share is under 40 percent, cap 8 in Normal |
| stop line | `combat.staticFloorNorm` 25, NM 33, Hell 50: no cast at or under it | stop at 40 percent (Normal, Nightmare), 70 (Hell) |
| range | the skill's own range, 3 subtiles at level 1 | 4 tiles |
| step back | none for this rule (the generic caster step back `combat.kiteLifePct` exists) | three fixed tiles in a column when she is within 10 |
| where | any elite or boss in reach, Blood Raven 0 casts | Andariel, Duriel, Izual, Diablo, Baal, ancients |

Licence: the Koolo fork is MIT (V, prior art doc table, section 1): ideas and numbers are fine; this work paraphrases the rule and copies no code.

## 3. What changed in the code (card staticboss)
`internal/combat/classdata/staticboss.json` (new, embedded): rows `{class, build?, boss?, casts?, stopLifePct{normal,nightmare,hell}?, range?}`; a field left out keeps today's knob (`combat.staticCasts`, `combat.staticFloor*`) and the skill's own range, so the shipped file with no rows plays exactly as before. The most specific row wins (build and boss each add one). `staticOpener` in `internal/combat/fight.go` reads it through `internal/combat/staticboss.go`; a class no profile has, an unknown difficulty or a negative number stops the load with an error naming it. Tests (written first, they failed to compile): `internal/combat/staticboss_test.go` (Sorceress row overrides casts, stop line and range; another boss and a Paladin row leave the Sorceress alone; unknown class and difficulty named; the shipped file loads). The step-back lane is NOT implemented: our caster step back rule differs and there is no data for it; named as not adopted.
Build-specific part: the rows are per class and optionally build; the Sorceress row (when shipped) lives in staticboss.json.
