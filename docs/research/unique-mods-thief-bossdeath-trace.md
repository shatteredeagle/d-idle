# Unique monster mods: the thief and the act bosses' deaths (umoddeath, TASK-76249)

> status: current (2026-12-31, card umoddeath, Sonnet). Docs only: no game, no emulator run by this card, no Go, nothing pushed or posted. Upstream = psi29a/d2decomped main, read with GET only. Every game.exe fact below is S (shown by a merged upstream proof, which I read as text) or V read in our earlier traces; nothing here is V run by this card.

## Question
docs/research/d2d-fidelity-riskmap.md (todo 26, line 29 and 127) lists "unique monster mods untraced: the thief, the act bosses' deaths" and four untraced `uniques.hpp` picks. Is that still true, and does d2d match game.exe 1.14d?

## Q1 to Q4
| Q | Answer | Tag |
|---|---|---|
| Q1 Which mod is "the thief"? | MonUMod row 24 (`thief`), disabled in MonUMod (the enabled byte at row +6 is 0). The picker FUN_005a03e0 / the pick loop refuses a disabled row, so game.exe never gives it to a monster. Our earlier traces: monster-mods-trace.md line 77 ("24 thief: not built; disabled in MonUMod, equal, never rolled"), uniqmods-trace.md line 57 (`cmp byte [row+6], 0` refuses a disabled row). | V read (our traces), S (upstream PR 370, merged 2026-11-11: "Unique mod 24 (thief): traced, never applied by game.exe") |
| Q2 What would the thief hook do if a row enabled it? | Hook `FUN_005a30e0`, event 3 (a landed hit, unique flag set), table `0x73c0b8`: roll rand(100) on the monster's seed, at least 30 (7 in 10); target must be a player; takes the first belt item (slots 0..15, mode 2) if the cursor is empty; drops a copy at the player's feet. Never reached in play. | S (PR 370 body; addresses `0x73c0b8`, `0x5a3124`, `0x5a3150`), not re-read here |
| Q3 What does game.exe do when an act boss dies? | The death hook of mod 22 (questcomplete) at `0x4ad2f0` (client side, mode 0, class switch `0x4ad444`): Andariel `FUN_0046ba50`, Duriel (0xd3) `FUN_0046bb90`; on the server the boss class's death code kills its followers: radius-35 kill-around `FUN_005dfbf0` (Blood Raven: only undead, mod 21 killself; her own handler at `0x5dfd90`, flags 25 to 124 frames), the other bosses by the `005dfe00 / 005dfe20 / 005dfdb0 / 005e0020 / 005e0040` family; Radament `FUN_00599020`, Summoner `FUN_0059c150`, Duriel `FUN_0059d050` set the quest words; Duriel shakes the screen 6 s from 3 s after the kill and Mephisto's body stops drawing at 70 frames (client only). Fire Enchanted death blast, Cold Enchanted nova: decomp50-act1-unique-mods-trace.md (V run / V read). | S (PRs 258, 1236, 1330, 1343, 1434; `docs/research/re/deaths-verified.md` upstream), V read (act2-monster-fidelity-d-bosses Q8) |
| Q4 Does d2d match? | Death hooks: yes for the rows proven by oracle: PR 1343 (merged 2026-12-27) runs game.exe's `005a25f0`, `005a2c20`, `005a2ee0`, `005a3800` and the party XP gather against d2d (26 cases, 0 differ for XP); PR 1434 (OPEN) claims `boss_killself.py --mutation-check` agrees for the kill-around functions `005dfbf0 / 005dfe00 / 005dfe20 / 005dfdb0 / 005e0020 / 005e0040`. Blood Raven's undead kill-around gap was reported in PR 258 and ported by #249. Duriel quake and Mephisto body: PR 1236 merged. Act 2/4 boss credit, Izual: PR 1330 merged. The only known d2d-strong item is the Fire Enchanted blast size (D1 below). | S (not re-run) |

## Riskmap pointers, stale check (read of upstream `components/rules/monsters/uniques.hpp`, 292 lines now)
| Pointer | Now | Verdict |
|---|---|---|
| `uniques.hpp:62` fast/teleport picks untraced | line 60 to 63: `can_take` cites FUN_005a03e0 (enabled; excluded MonType; fPick 2 multishot not for melee or nomultishot; fPick 1 teleport needs mA1; fPick 3 fast needs mWL, FUN_0046c140 bits 4/2); PR 590 (merged) added the multishot refusal | clean (S) |
| `:238` at most two immunities skipped `005a1370` | the file no longer has this at 238 (line drifted; line 238 is the `Rise` struct) | still U: not located in this pass, say so |
| `:282` boss auras | `BossAuraRow kRows[7]` from `FUN_00650e30 / FUN_0045c390`, superunique 37 Fanaticism | U (not re-read), the matrix row stays |
| `:141` hover-bar immunity lines | `kImmunities` six rows `0x6d6418`, client `FUN_004526c0`, `tools/emu/immunity_table.py` exists | clean for display only (no play effect, I) |

## Deviations
| D | Rule game.exe / d2d | Tag | Differential |
|---|---|---|---|
| D1 | Fire Enchanted blast: game.exe reads the MonLvl HP row, d2d the boss's own life, about 2.5x to 3x in Normal (decomp50-act1-unique-mods-trace.md D1) | V run (game side), V read (d2d), I (ratio) | can be built, not built there; `um50_blast.py` prints the game's low / high. Not a card of this pass; no PR candidate |
| D2 | Thief: neither side applies it | S | exists as a unit test pin upstream (PR 370) |
| D3 | The kill-around set of the other act bosses beyond Blood Raven (Act 1 Andariel's minions, Act 3 and 5) | S (PR 1434, open, not yet merged) | exists upstream (`boss_killself.py`); I did not re-run it |

## Bot findings (described, not changed)
- B1: thief has no bot effect (mod never rolled, I from Q1).
- B2: the bot treats the boss kill as complete when the boss falls; game.exe also kills the boss's minions at once by the killself hooks (S, PR 258 / 1434), so the bot should not plan to fight or loot a dead boss's pack. Code location not read in this pass (U): look at `internal/combat/affix.go:79` TargetDanger and the quest kill checks in `internal/quest/`. Numbers: none in docs for minion XP lost on a boss death (U). Open row.
- B3: Fire Enchanted and Lightning Enchanted not rated enough (existing B1/B2 of decomp50-act1-unique-mods-trace.md, `affix.go:89..105`): unchanged.

## PR candidate
No PR candidate. The thief is already traced and merged upstream (PR 370); boss deaths are already covered by merged PRs 258, 1236, 1330, 1343 and the open 1434; the one open d2d deviation (D1) has no differential built, so it cannot have before > 0 / after 0.

## Drill recipe (fork verbs, docs/forkdbg.md; nothing run here)
1. D1 in the lab binary: spawn a Fire Enchanted Act 1 unique (Bishibosh, Cold Plains), kill it with a known hit, read the hero's life change by the fire and physical blast; repeat 10 times; compare with the `um50_blast.py` low / high.
2. Boss kill-around: kill Blood Raven in the lab and count the corpses and `killself` states of the undead within 35 subtiles; expected: they die within 25 to 124 frames (S, PR 258).
3. Quest words after Radament, Summoner, Duriel kills: read the quest words in the lab hero before and after (docs/forkcheats.md for the lab binary).

## Matrix-cell updates (proposed text for docs/research/d2d-fidelity-riskmap.md)
- Line 29 todo 26: replace "unique monster mods untraced: the thief, the act bosses' deaths" by "thief traced and merged (PR 370, mod 24 disabled in MonUMod, never applied); act boss deaths traced and ported (PRs 258, 1236, 1330, 1343 merged, 1434 open); remaining: FE blast size (D1), `uniques.hpp` `005a1370` immunity cap (U)".
- Line 127: `uniques.hpp:62` clean (S); `:141` display only; `:238` pointer stale (drifted), `:282` boss auras U.

## Dead ends and limits
- No emulator or game run in this pass; everything is S or read from earlier traces. A V run of the thief is moot (never rolled).
- I did not locate the bot code for boss kill checks; B2 is I.
- Upstream PR 1434 body was truncated in the read; its claim table rows are quoted as claims, not verified.

## Files read
docs/research/d2d-fidelity-riskmap.md, monster-mods-trace.md, uniqmods-trace.md, decomp50-act1-unique-mods-trace.md, boss1-trace.md, act2-monster-fidelity-d-bosses-2026-12-05.md; upstream `components/rules/monsters/uniques.hpp` (main); upstream PRs 370, 258, 1236, 1330, 1343, 1434 (bodies).
