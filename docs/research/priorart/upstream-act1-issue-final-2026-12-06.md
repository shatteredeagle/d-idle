# Act 1 tracking issue for upstream, final text (DRAFT HOLD)

> status: DRAFT HOLD, 2026-12-06, card `issuefinal`. NOT POSTED. Nothing was posted, commented or changed upstream; only read-only `gh api` GETs and a shallow clone of upstream main (8a946dd9d, 2026-12-06) were used. Posting needs the owner's separate go (ADR 0003 and its 2026-11-07 amendment). Supersedes the "Act 1" section of `upstream-issue-drafts-2026-12-06.md`. Docs only.
> status 2026-12-07: still DRAFT HOLD, nothing posted. Re-run on upstream main `32caac449` (`docs/research/act1-refresh-upstream-main-2026-12-07.md`): Fetish 0 of 3,000 on three seeds (the old 14 and 16 were a replay-feed artifact, fixed upstream in the test by `70a2d11`; control reproduces them), Arach, Foul Crow Nest, Skeleton Mage, Vampire 0; mode rate and get-hit length 0 differ. No open Act 1 think row is left from this draft's three; the draft's value as an issue is now close to nil (recommend posting nothing for Act 1).
> Tags: V (read or run by me this round, with address or file), S (secondary or earlier trace, not re-run), U (unverified). The fork docs branch `didle/fidelity-docs` is not on this box; the counts below come from `docs/research/act1-monster-fidelity-2026-12-04.md` and `act5-monster-fidelity-2026-12-06.md` in this repo (V read), so the chart file itself was not re-read (U).

## Result in one paragraph

Upstream moved while the draft sat. Of the 13 draft rows, 10 are removed (fixed on upstream main, already traced there, or no usable address) and 3 stay, all three needing a re-run on current main before posting. Two of the three proven deviations (Foul Crow Nest, Arach) are already fixed on main. The honest value of the issue is now small: a count summary plus three open rows. The owner may prefer to post nothing and open a single issue per row only when a re-run on main gives counts (recommended: re-run the Fetish row first, it is one command).

## Final title

`Act 1 monster audit against game.exe 1.14d: 15 of 23 families match, 3 rows still open (FUN_005f53e0, FUN_005fd470, FUN_005a25f0)`

## Final body

```
What differs

An audit of the 23 Act 1 Normal monster families against game.exe 1.14d. Stats, wake, think cadence, melee roll and velocity of 15 families equal game.exe over the cited counts (0 differ). Of the other 8, three deviated: the Arach (charge is a walk, #969, and the Spider Lay at no unit) and the Foul Crow Nest end are fixed on main, and the Fetish back-off is small and still open. Five were not compared in full. This issue is the list of what is left, so each row can become its own issue when it has a differential with counts.

Open rows

- [ ] Fetish back-off (FUN_005f53e0, the Fetish think). d2d asks one back-off more than game.exe in the think replay: 14 of 3,000 cases at the compared fork build with seed 20261204, 16 of 3,000 at a later build with seed 20261206. Oracle: `tools/emu/mon_ais_act1.py` (Fetish row, 0x5f53e0). Not re-run on current main; it may be fixed there.
- [ ] A skill's usable test for the Fallen Shaman's raise (FUN_005fd470, 0x5fd4b9 to 0x5fd4f5: the selectable target, the open spot, the clear line). The think replays hook it and feed a scene value (`tools/emu/mon_ais.py:413`, `mon_ais_pace.py`), so no oracle runs the real body. monster-ai.md describes it; d2d wires `input.usable`. Oracle to build: run FUN_005fd470 on a populated room with real collision. Ours, the PR that proves it brings it.
- [ ] Unique runtime effects: the Fire Enchanted death blast (FUN_005a25f0, FUN_005a2620), the Lightning Enchanted spark, Spectral Hit (FUN_005a3040, FUN_005a30b0) and Multiple Shots (FUN_005a3610). `umod_stats.py` compares the stat inits (157,618 cases, 0 differ), not these events. monsters.md has the rules; no differential runs them. Oracle to build: ours, events at hit and death on a spawned unique; the PR that proves a row brings it.

Closed or fixed since the audit, listed so nobody re-checks them: Arach walk (#969), Arach Spider Lay at no unit and Foul Crow Nest collapse (both in `thinks/act1.hpp` and `ai.cpp` on main), Fallen dying scan (#974), Countess fire wall point (#975), Baboon back-offs (#970).

Found during: a docs only fidelity audit of Act 1 Normal, 2026-12-04, compared build is upstream main plus fork changes. Rows marked "not re-run on main" were last measured on that build.
Agent: Claude Code
```

## What changed from the draft and why

1. Arach row removed. Its "the charge is a run" claim was wrong: the upstream oracle's label was an error and FUN_005ded40 is a walk with path type 13 (V: the disassembly note in `arach-walk-check.md`; upstream issue #969 and monster-ai.md say the same, V read). The Spider Lay at no unit is in upstream main (`thinks/act1.hpp` arach(): "Spider Lay at no unit (FUN_005dead0 unit 0)", V read). What stays unproven is only the 101 of 3,000 back-off residual at the fork head (U cause); it is not claimed in the issue because it was not re-run on main.
2. Foul Crow Nest row removed: main already has `gone_collapses` (FUN_005ddfc0 mode 0 with flag 0x20000 plays DT and drops nothing; `internal.hpp`, `ai.cpp` 1800 to 1803, V read) and `monster-ai.md` lines 1051 and 1096 to 1101 document it.
3. Fetish row kept and given its address: FUN_005f53e0 (V read, `monster-ai.md` "Thinks: Fetish, Arach, Vampire", `tools/emu/mon_ais_act1.py` line 17, `engine-knowledge-2026-12-05.md` symbol map). The count is 14 of 3,000 in the Act 1 audit (seed 20261204) and 16 of 3,000 in the Act 5 audit refresh (seed 20261206); the draft quoted 16 without saying which build. Both are given now.
4. Every kept row now says where its oracle lives. `mon_shaman_corpse.py`, `near_rooms.py`, `umod_stats.py`, `mm_launch.py`, `missiles.py`, `hit_len.py` all exist in upstream `tools/emu` (V read), so the draft's "oracle to build, ours" for them was wrong. The two kept "to build" oracles are marked ours.
5. A "Closed or fixed since" line added, so the maintainer is not asked to look at what is done.
6. Style: no dashes, no private names or paths, no card ids or agent names, `Agent: Claude Code` last. Counts "15 MATCH, 3 DEVIATES, 5 UNTESTED" are described in plain words because two of the three deviations are closed now.

## Counts check (V read, `act1-monster-fidelity-2026-12-04.md` section 14 and the "Updated verdicts" line)

23 families: 15 MATCH, 3 DEVIATES (F6 nest label, F16 Fetish, F17 Arach), 5 UNTESTED (F2, F15, F18, F20, F21). The title's "15 of 23 match" equals that. Note the doc's section 4 count line (15 / 1 / 7) is the pre-run text; section 14 supersedes it. The chart JSON in the fork branch was not on this box (U).

## Removed rows, with the reason

| Draft row | Reason | Tag |
|---|---|---|
| Foul Crow Nest end (FUN_005ddfc0) | fixed on main (`gone_collapses`) | V read |
| Arach charge and Spider Lay (FUN_005ded40) | charge: #969 closed, the draft claim was an oracle error; lay: in main | V read |
| Raise outcome (FUN_005ccb10, FUN_005cc960) | traced in upstream (`monster-ai.md` line 364: corpse at full life, flags 0x4020000; `revive_life.py`, `fr_revive.py`, `raised_look.py`, `skill_corpse.py` exist) | V read |
| Monster missile flight (FUN_0064a930) | upstream commit 8a946dd9d "missiles.py --act1: Act 1's shooters' flights, against d2d's MissileFlight" plus `mm_launch.py`, `missile_record.py` | V read |
| Attack and cast action frames (FUN_005a7c20, FUN_0062a710) | FUN_005a7c20 is the generic mode starter, FUN_0062a710 has no found role in monster frames; no specific claim; hit length has `hit_len.py` (0 of 110,836 differ in our run, S) | V read, S |
| Room list reach (FUN_00619790) | the Fallen scan is #974; `near_rooms.py` exists; no other claim | V read |
| Monster hit recovery gate (FUN_0057cb00) | covered by `hit_rule.py`, `soft_hit.py`, `crush_hit.py` (they reference it) and `monster-ai.md` | V read |
| Path and crowd at doors (FUN_005dec80) | FUN_005dec80 is the plain walk wrapper (FUN_005deb60 mode 2); no claim about it; path cores have `path_make.py`, `path_dynamic.py`, `walk_room_reach.py`; doors in `monster-ai.md` line 1142 | V read |
| Archers' second target (FUN_005ddc30) | upstream says Bighead, Corrupt Archer, Skeleton Mage and Vampire are checked natively (`monster-ai.md` second-target note); the gap was in our harness only | V read |
| Skeleton Mage and Vampire think (no address) | addresses are FUN_005f96c0 and FUN_005f4a70 and upstream's `mon_ais.py` already runs both (line 75; 48 and 88 recorded cases, `mon_ais_act1_cases.inc`, S) | V read |
| Unique runtime effects (address FUN_005a1080) | address was the Ghostly init, which `umod_stats.py` covers; re-addressed to the event handlers in `monsters.md` and kept | V read |

## Evidence tag per remaining row

| Row | Address | Oracle | Tag | Open |
|---|---|---|---|---|
| Fetish back-off | FUN_005f53e0 | `mon_ais_act1.py` (upstream) | V run at the compared fork builds (14 and 16 of 3,000); S for main | re-run on main before posting |
| Usable test | FUN_005fd470, 0x5fd4b9 to 0x5fd4f5 | none runs the real body; ours to build | V read (hooked in `mon_ais.py:413`); gate itself U | none claimed beyond "untested" |
| Unique events | FUN_005a25f0, FUN_005a2620, FUN_005a3040, FUN_005a30b0, FUN_005a3610 | ours to build | V read (`monsters.md` 422 to 427 names them); behaviour U | untested |

## For the owner

- Re-run `mon_ais_act1.py Fetish 3000 20261206` against upstream main's build before posting (one command on the worker host); if it is 0, drop the row and the issue reduces to two untested rows, which is not worth an issue.
- The 101-case Arach back-off residual is not in the issue; if a re-run on main still shows it, it is a fourth row.
