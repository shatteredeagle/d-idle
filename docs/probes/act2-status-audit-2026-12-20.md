# Act 2 status audit, lens 1 (2026-12-20)

> status: current, docs only (read-only audit; no game, no run, no code, no card edited). Tags: V = checked in a named file this session, S = read in a doc and not re-checked against run data, U = unverified or inferred. Freeze (AGENTS.md): no Act 3 to 5 chains; a cheated Act 2 drill is mechanics evidence only and never progress evidence. Every drill record below is CHEATED unless the row says EARNED.

## 0. One-line answer

No Act 2 quest has an earned (zero-write, fresh hero) record. The only earned Act 2 facts are the two earned ENTRY saves (12-12). Everything past Lut Gholein is lab drills on stand-in heroes with SETUP writes (CHEATED, `writes after start: 0`, label Unverified), merged but "not verified live" by their own cards. The owner order (decisions.md "Order of work", 2026-12-14, V) puts earned Act 2 after "Act 1 reads 5 of 10"; Act 1 earned evidence today is single kills, not a count (S: earned-andariel-f6140 and -sorc3007, 12-18, "one run, does not move G1").

## 1. Quest by quest

| quest (board id, V data/questboard/act2.json) | state | record |
|---|---|---|
| Entry (Andariel dead, Warriv, Lut Gholein) | EARNED, both classes, one run each | S probes/act2-entry-2026-12-12.md: Paladin seed 3631 (job 20261212-133709), Sorceress seed 3620 (job 20261212-133805), `act2_entry` split saved, ledger runstart only. Promotion to the corpus was blocked by a runner gap (no `state.writes_after_start` on the stop-after-split path); fix owner not in that card (U whether done) |
| Radament (`radament`: Atma, Sewers 3, Book of Skill, scroll, Cain read) | CHEATED drills only | S probes/act2-integration-2026-12-13.md: `drill.act2.radament.stepexec`, `cain.scroll`, `cain.read` Paladin GREEN 3/3 each; S act2-rerun / act2-maggot: Sorceress GREEN 3/3 each. Epic page (S) lists "Radament l30" fight flaky (11-25). Never earned |
| Horadric Cube (`horadric_staff/cube`, Halls of the Dead 3) | CHEATED drills; earned never | S integration: `drill.act2.cube` Paladin GREEN; Sorceress BLOCKED (setup selfcheck) then GREEN in rerun (205948). S act2-cube-amulet-triage-2026-12-13: the 12-12 REDs were the crowd-on-arrival rule, offline read only; later GREEN so the triage's live checklist (knob arrival off) was not needed |
| Horadric Amulet (`tainted_sun`, Claw Viper, Fangskin) | CHEATED drills; earned never | V data/stepgrounds/verdicts/drill.act2.json: amulet RED 0/3 on 2026-11-25 (hero died in the temple). S integration 12-13: Paladin GREEN; S rerun: Sorceress GREEN. Single rep each, not a 3-rep gate row (U) |
| Horadric Staff shaft (`shaft`, Maggot Lair 3) and assemble | CHEATED drills | S rerun 12-14: Paladin shaft GREEN 3/3 (2/3 on 12-13), Sorceress shaft RED 0/3 (Maggot 62/63 bounce loop), fixed by act2maggot (S probes/act2-maggot: Sorceress GREEN 3/3, door `openPocketDoor`); assemble Paladin 2/3 (rep3 BLOCKED by setup) then Sorceress 3/3 |
| Summoner / Arcane Sanctuary (`arcane_sanctuary`, `summoner`) | CHEATED drills only | S act2-summoner 12-13: stepexec RED 0/3 both classes (no route into 74, pad hops); S integration (same day, later): Paladin GREEN 3/3; S rerun: Sorceress GREEN 3/3. Journal and red portal to the Canyon: "not reached" in the 14:43 run, matrix row 12; U whether the GREEN runs cover them |
| Tal Rasha's tomb (orifice scan, place staff) | CHEATED, partial | S act2-duriel: place verb works on the Tyrael-door Linux binary (2 of 4 judged runs "done"); tomb scan stalls ("still exploring for object class 152", 140 s still leg) seen in one run; `drill.act2.duriel` (legacy path, executor off) RED, hero died in tomb 66 to Burning Dead |
| Duriel kill + Tyrael | CHEATED, 6000 life stand-in, not balance evidence | S act2-tyrael-linux: Paladin 2/3; S act2-duriel: Sorceress 3/3; S integration: Paladin stepexec 3/3 (12-13 evening). Tyrael npc class 251 missing after the kill in 1 of 2 on the unpatched line; the door patch is a fork commit (S, on the private remote; not cited here). Never earned; also the Duriel life-column fix is card durielhp (Verify) |
| Jerhyn / Meshif sail (`act2_done`) | CHEATED | S act2-tests-2026-12-12: faithful `drill.act2.sail` RED (board "locked until The Seven Tombs"); the `.pending` companion (stand-in reward bit 0x202a) GREEN both classes. Fix: card act2sailgate (V backlog task-74358, Verify, "merged, not verified live": bits 5|13 now read Cleared). S act2-tyrael-linux: `drill.act2.sail` GREEN 1/1 (13 Dec, before the fix merge, so on a different path; U) |
| Lam Esen's Tome | not an Act 2 quest | S docs/act3.md, questboard.md (Act 3); no Act 2 board row (V data/questboard/act2.json lists radament, tainted_sun, horadric_staff, arcane_sanctuary, summoner, seven_tombs, act2_done) |
| Act 2 earned runs that were attempted | never got to Act 2 | S probes/m4-act2-andariel-stall-2026-12-10.md: seeds 2800 and 3800 stalled in Act 1 (gold/potion spiral, 272/222 chickens); not Act 2 findings. S m4-act2-arming-fix: playcap park found and fixed. No later earned Act 2 run is in the repo (V `git log` of docs/probes since 12-15 shows none) |

Town and merc: S act2-town-waypoints / act2-tests: `drill.act2.town`, `waypoints.oasis` GREEN both classes; `merc.standin` GREEN 3/3 seed 11 after the mana kit (seed 3 RED, dropped); no auto hire of Greiz is a unit test (S, `cmd/d2bot/mercact2hire_test.go`).

## 2. Cards (read only, from backlog/tasks; V file status)

- Epic: TASK-937 epic-act2 is Proposed, never moved since written (V; page says written 2026-11-25). It is the only card covering "Act II complete"; its body is stale (see section 3).
- Open (To Do, Act 2 data): 1873 act2xp (areaxp rows, 12-05), 1875 act2targets, 1879 summonercaster. All three predate the freeze and the 12-13 drill wave; U whether still wanted.
- Verify, merged, "not verified live": about 40 Act 2 cards (e.g. 1023 act2temple, 1041 placefix, 1045 act2handin, 1104 summonerstall, 1107 act2night, 1126 durieltyrael, 5600/5700 gate fixes, 7100 act2earned, 74358 act2sailgate, 74389 act2duriel, 74420 act2fixes, 74434 act2rerun, 74438 act2maggot). plan.py lists 52 "merged, open boxes" repo-wide; docs/live-checks.md still lists the Act 2 live boxes as open (S lines 118-172).
- Stale: 7100 act2earned and the M4 jobs (12-10) read as results of runs that never reached Act 2; 94 (fid-quest-andariel) is Deferred since 11-07. 74434 and 74389 supersede the Tyrael and Sorceress REDs of 1126, 1107 (same drills, later GREEN): close candidates once an earned or live read exists.
- Near-duplicates: 1104 summonerstall vs act2-summoner probe vs 74362 act2fix3; 1126 durieltyrael vs 1053 tyrael-open vs 74359 tyrbot vs 74389 act2duriel (four cards for "bot talks to Tyrael"). U on the exact overlap; I did not diff the owns lines.
- Not found: a card for the earned Act 2 run itself (owner order "earned Act 2 to Duriel"), for the runner gap that blocked promoting the earned entry saves, or for a drill that taps in town (act2duriel item 6).

## 3. Contradictions between docs

1. docs/epics/epic-act2.md says "Duriel: place_staff needs a hover-scan verb the backend lacks" and "drill.act2.* 6/9 GREEN, step.act2.* 2/6"; act2-duriel and act2-tyrael-linux (12-13) show the place verb working and Duriel killed in several runs. The epic was not updated (written 11-25). Verdict files (V data/stepgrounds/verdicts/drill.act2.json, 11-25) also still show amulet and duriel RED.
2. docs/act2.md header says "Nothing was run against a live game" and lists live checks A1..M1 as to-do; later probes ran drills (CHEATED), still none of A1..M1 is recorded as a dated line. Both are consistent with "never verified live", but act2.md reads as a fresh draft and still lists the Cube UI as "request for internal/town" while drills show the cube GREEN.
3. act2-cube-amulet-triage (12-13) says cube and amulet are regressed by the arrival rule; act2-integration (12-13, later) shows both GREEN on main with no knob. The triage's "default runs still bounce" claim is not reconciled (U which change cleared it).
4. act2-summoner 14:43 (RED 0/3, both classes, "Sanctuary walk without a route") versus act2-integration 18:11 (GREEN 3/3): the fix between them is in act2fixes/wpHub (S); neither doc names the other.
5. act2-tests: faithful `drill.act2.sail` RED, act2-tyrael-linux: `drill.act2.sail` GREEN 1/1 on 12-13; the former is dated 12-12, the sail gate card merged 12-13 (commit 599b045). Rows may differ in word; U.
6. act2-tyrael-linux cites `docs/probes/act2-tyrael-rerun-2026-12-13.md`; that file is not in the tree (V `ls` and `git ls-files`). Dangling cite.
7. act2-earned-m4 (12-10) and m4-act2-status say the M4 jobs are "the first EARNED Act 2 runs"; the stall doc shows they never left Act 1. The 12-10 names are misleading.
8. decisions.md "Order of work" calls for earned Act 2 once Act 1 reads 5 of 10; verify-matrix (12-17, S) class L-act2plus expects an "earned drain night reaching the Act 2+ step". Neither is scheduled by a card (see 2).
9. Freeze vs matrix: 41 cards in L-act2plus (S verify-matrix) are ranked "N", while Act 2 cheated drills are barred as progress evidence; the closing of those 40 cards would need earned evidence, which does not exist.

## 4. Five most valuable next steps (ranked)

1. [lab] Earned Act 2 entry-to-Radament run, both classes, zero writes, using the existing earned entry saves (act2entry rows, `pre.from_save`) once the runner writes `state.writes_after_start` on the stop-after-split path. This is the owner's own order and the only way to turn any Act 2 claim into EARNED. Gate it on the Act 1 read (owner: 5 of 10).
2. [bot] Fix the runner gap (stop-after-split must write `writes_after_start`) and promote `pal-earned-act2-entry` / `sorc-earned-act2-entry` to the corpus. Without it step 1 has to replay Act 1.
3. [lab] Close the Verify pile with one reconciling pass: for each of the ~40 Act 2 Verify cards, tick or leave open from the 12-13/14 GREEN rows (mechanics only), write one "mechanics only, not progress" line, so plan.py stops listing them as live debt. No new runs; this is a card edit for the owning lane (coordinator or lab lead files it).
4. [bot] Close the two real repro-risk gaps named in the probes: Lut Gholein west-walk stall near (111..123,74..78) (not explained, no grid recorded) and the Tyrael-after-kill flake with the `talk_tyrael outcome failed` log line; both bite the sail and Duriel handoff on the earned path. Needs a recorded level grid first (lab capture, then offline bot test).
5. [lab] Rerun, on the shipping engine, the rows that rest on a single rep or an unmerged binary: amulet (Paladin 3 reps; only 1 rep GREEN since 11-25 RED), `drill.act2.sail` faithful row after 74358, Sorceress tomb/Duriel on the default engine (the Tyrael door patch is a lab binary, not default, S act2-tyrael-linux flip commands). Label results Unverified/mechanics-only.

Not recommended (freeze): new Act 3 to 5 chains, more cheated Act 2 drills as progress evidence.
