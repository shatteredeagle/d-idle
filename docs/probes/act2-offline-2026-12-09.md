# Act 2 offline checks O1-O7 (2026-12-09)

> status: probe result (card act2offline). Plan: docs/research/act2-validation-plan-2026-12-09.md section 4.2. No game, no code changed. Commands ran on the worker host at nice 19 through `labrun <worker host> -- nice -n 19 ...` from the worktree on commit e981fa7c4.

Tags: V run or read today (command or file named), S secondary, U unverified.

## Verdicts

| check | verdict | evidence |
|---|---|---|
| O1 scenario validity | V green | `go run ./cmd/d2scenario validate` printed `ok: 380 scenarios, 103 behaviours`, exit 0 |
| O2 questboard and knob | V green | `go test -p 1 -count=1 ./internal/questboard ./internal/env ./internal/reach ./internal/plandata` all ok (DropRequires and `quests.staffNeedsRadament` tests included) |
| O3 reachcheck, Act 2 | V green for the three default Normal tables, 81 known flags elsewhere | `go run ./cmd/reachcheck` exits 1 overall (known flags); 81 Act 2 FAIL lines, all already in `internal/reach/known_flags.txt` (0 new, comm against `-keys` output). `paladin_normal30_v2`, `sorceress_normal30_atk`, `necromancer_summoner_normal30`: every Act 2 admission row and act2plan slice met (Paladin Duriel floor 220 first met clvl 16, floor clvl 24; Sorceress 220 first met clvl 18, floor 26; Necromancer 220 first met clvl 23, floor 26). Sorceress Duriel meets the 150 act2plan floor far earlier. Fails sit in opt-in builds (blova, druid fury/rabies, barbarian, smiter, hammerdin guide) and in Sewers caster 130 at clvl 16 (all sololeveling sorceress builds except atk), items ignored (S: reachtriage doc) |
| O4 nav tables | V green | `go test -p 1 -count=1 ./internal/nav ./internal/quest ./internal/questspec` ok. Does not prove the Canyon is on foot only through the Summoner portal (that stays V card 5700, lab); U |
| O5 Summoner word | V (source read) fork is right, bot and drill are wrong | see below |
| O6 floor homes | V conflicts listed | see below |
| O7 drop-requires simulation | V | see below |

## O5: record 13 (0x2006) after the journal

Read-only, fork source copy the private fork source copy (no git there, so the commit is U; a doc may only cite a pushed commit: the fork is not cited here, only read).

- `SummonerQuest::killed` (components/rules/quests/quests.cpp): a player near the Summoner at death gets bits 13 and 1 of record 13 (word 0x2002); no bit 0. Bit 0 is set only in `SummonerQuest::said` when the town's thanks line (strings 419..429, an Act 2 town NPC talk after returning) is heard, which also clears bit 1 (V source, U live).
- Horazon's Journal (`ArcaneQuest::journal_credit`) credits record 12 (Arcane Sanctuary), not 13: it sets bits 13, 1, 0 of record 12. The fork's own test asserts `bits(12) & 1` after the journal and `bits(13) & 1` only after talking to Atma in town (tests/quests_d2d.py lines 509-547).
- Bot side: `internal/quest/state.go` `Interpret` reads Done as bit 0 or bit 15 only, so 0x2006 (0x2000, 0x4 started, 0x2 pending) is "started, reward pending", never Done.
- Therefore: `data/questspec/act2.json` step `touch_journal` post `quest_state(summoner,done)` can never hold in the Sanctuary, and the drill assertion `quest_bits record 13 set 1` (stepexec-act2chunks.json, "U" in its own why) is expected only after a town thanks talk. The red result `got 0x2006` is the correct fork word with the wrong expectation on both sides. Bits 0x2 and 0x4: 0x2 is the kill credit (V source); 0x4 comes from the quest log mark (U, not traced).
- The correct journal post is `quest_state(arcane_sanctuary,done)` (record 12 bit 0) or the pending bit of record 13; the chunk should end at the town thanks (Atma or Drognan talk) where record 13 bit 0 flips. Whether the board's `summoner` quest Done needs that talk follows the same rule (U live).

## O6: Act 2 floors across homes

Homes: `internal/plandata/admission.json` (copy of docs/plan/data/admission.json, identical, V `cmp`), `docs/plan/data/act2plan.json` (copy at `internal/plandata/act2plan.json`), `internal/plandata/levelplan-normal.json`, questboard `legacyFloor` in `data/questboard/act2.json`. Conflicts only, no fix.

1. Duriel's Lair caster life: admission 220, act2plan duriel 150, admission act2_tombs caster 150 (same area 73 in both admission rows).
2. Claw Viper Temple entry: admission 18 melee / 20 caster; act2plan 21 melee (Barbarian, Amazon, Assassin too) / 23 caster; questboard tainted_sun legacyFloor 18 / 20.
3. Ancient Tunnels entry: admission 19 / 21; act2plan 22 / 24.
4. Arcane Sanctuary entry: admission 20 / 22; act2plan 24 / 26; questboard arcane_sanctuary legacyFloor 20 / 22 but `summoner` legacyFloor 28 / 28 (summoner family 29), against tombs 24 / 26.
5. Druid life gates in act2plan are melee-sized (Halls 190, Claw Viper 200, Tunnels 210, Arcane 220, Tombs 230) against admission caster 90-150.
6. Paladin `levelplan-normal.json` exits differ from act2plan: far_oasis exit 25 vs 21, lost_city 26 vs 23, claw_viper_temple 27 vs 25, ancient_tunnels 28 vs 27; the Dry Hills slice is `rocky_dry_hills` 16-24 there vs `dry_hills` 15-20.
7. Duriel level floors agree (24 melee, 26 caster) in admission, act2plan and questboard seven_tombs.

## O7: Act 2 order with the knob off

Temporary test in package questboard (deleted, not committed) ran `Derive` on the real board with facts `act1_done` only and completed quests in priority order; `go test -count=1 -run TestZZO7 -v ./internal/questboard`.

- Default: round 0 offers Radament, Tainted Sun amulet and Arcane portal; the cube, shaft and assemble chunks stay `locked until Radament's Lair`. After Radament all cube/shaft/amulet chunks open, assemble waits after the cube. Chain ends in order Radament, amulet, cube, shaft, arcane, summoner, tombs, act2_done.
- Dropped (`DropRequires horadric_staff: radament`): cube and shaft open at round 0 in parallel with Radament; the rest is unchanged.
- Radament never done (optional quest, a bad boss or area ban): default deadlocks after Tainted Sun, Arcane and Summoner with 0 offers; `horadric_staff` and `seven_tombs` stay locked forever (seven_tombs also waits for the Staff). Dropped: the board reaches `act2_done`.
- Note: `seven_tombs/duriel` is locked by both the Summoner and the Staff (the lock text names the Staff first); `data/questboard/act2.json` lists only `summoner` in `requires`, so another requirement is added elsewhere (U where; not traced).

## Ranked fix cards implied

| rank | title | owns | size |
|---|---|---|---|
| 1 | Summoner chunk ends at the word the game sets: `touch_journal` post to record 12 done or record 13 pending, hand-in at the town thanks talk, drill assertion moved to bit 0x0002 then 0x0001 | `data/questspec/act2.json`, `tools/provingground/scenarios/stepexec-act2chunks.json`, `internal/quest/act2_menus.go` | S |
| 2 | Radament must not deadlock the Act 2 board: make the cross term data-optional or default `quests.staffNeedsRadament` 0 after the paired earned rows | `data/questboard/act2.json`, `internal/env/tuning_quests.go` | S |
| 3 | One home for Act 2 floors: derive act2plan entries and life from admission roads (Duriel caster 220 vs 150, Claw Viper 18 vs 21, Tunnels 19 vs 22, Arcane 20 vs 24, summoner legacyFloor 28) and fix the Druid life rows | `docs/plan/data/act2plan.json`, `internal/plandata/admission.json`, `data/questboard/act2.json` | M |
| 4 | Align Paladin levelplan-normal Act 2 slice exits with act2plan | `internal/plandata/levelplan-normal.json` | S |
| 5 | Add a post-thanks step (town talk) test with the fork word 0x2002 to 0x2001 in `mem.Fake` | `internal/quest/`, `internal/questspec/` | S |
| 6 | Trace the extra requirement that locks `seven_tombs` behind the Staff and write it into the data row | `data/questboard/act2.json`, `internal/questboard/` | S |

## Not done

Teleport timing of the Sorceress against the cube step (plan section 3.3) was not checked (U). No live run, no change to code or data.
