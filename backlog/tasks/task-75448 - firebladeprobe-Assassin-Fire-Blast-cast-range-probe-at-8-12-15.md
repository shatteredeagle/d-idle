---
id: TASK-75448
title: 'firebladeprobe: Assassin Fire Blast cast-range probe at 8, 12, 15'
status: Deferred
assignee:
  - credit-runner
created_date: '2026-12-22T21:30:00Z'
labels:
  - bot
  - probe
  - lane-lab
dependencies:
  - TASK-75318
priority: low
ordinal: 69245000
card: "firebladeprobe"
no_milestone: "follow-up of assassintrap (TASK-75318), lane-lab run text"
branch: agent/labtexts
lane: parked
lane_note: "owner-approved defer 2026-12-27 (ready-queue re-rank: player-facing work first)"
verify: live
verified: U
result: "not started: card only"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "lane-lab: fresh Assassin on a hidden instance casts Fire Blast at 8, 12, 15 and logs cast distance and hit/miss"
controls: "1 claim: the real Fire Blast (Fire Trauma) cast range, 8 or 15 | 2 measured event: logged cast distance and hit/miss per cast, 10 casts at each of 8, 12, 15 | 3 hero: throwaway fresh Assassin on a hidden instance, OOG-created, zero setup writes preferred, CHEATED row if any (mechanics only) | 4 gear: the table's own gear policy, no setup writes after the start | 5 seeds: none (fixed target) | 6 code: one pinned lab binary and bot commit, same pin no knobs, recorded in the run record | 7 clock: virtual minutes, wall minutes only a VOID cap, nice 19 | 8 judge: d2scenario runner and ledger run_label, no hand stop | 9 can fail: 15 may read as not castable; writes after start above 0 is Unverified | 10 decision rule: a distance is castable at 9 of 10 casts without walking closer; probe, not a gate"
owns:
  - "docs/probes/firebladeprobe-2026-12-22.md"
  - "docs/probes/test-characters.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Text for lane-lab. Tags: V verified, S secondary, U unverified; nothing here ran. Not CFG: no knob moves, this is a probe, no code and no data change. NO play evidence from CHEATED rows: any setup write makes the character mechanics-only.

Why: TASK-75318 (assassintrap, agent/assassintrap 53b0be562b) claims SoloLeveling casts Fire Blast at range 8 and ours at 15. V: `internal/combat/classdata/skills.json` already has `{"name":"Fire Trauma","kind":"bolt","range":8}` (Fire Blast is the 1.14d name Fire Trauma), so the card's claim of 15 does not match the data row; U which value the game really allows.

Run text (lane-lab picks the instance; a hidden one only, never i0):
1. Character: fresh Assassin created through the OOG tooling on a hidden instance, zero setup writes preferred. A level and Fire Blast points are needed: if the character needs a setup write (level, skill points), say so, tag the row CHEATED in docs/probes/test-characters.md and the reading is mechanics only (it is: a range probe is not balance evidence). Provenance rule: every created character gets a row in docs/probes/test-characters.md (name, class, how created, writes, date).
2. Same pin for every distance, no knobs: one lab binary and one bot commit, recorded in the run record; control is "same pin, no knobs" (the three distances differ only in where the target stands).
3. Target: one stationary monster in the open (Blood Moor, a fixed pack or a Fallen at rest), the hero placed by walking, not by position write. Measure distance as the hero-to-target tile distance read from memory (read only) at the cast.
4. Cast Fire Blast at 8, 12, 15 (tiles), at least 10 casts per distance, order interleaved (8, 12, 15, 8, ...). Log per cast: requested distance, measured cast distance, result (cast started, hit, miss, out of range / hero walked closer).
5. Pass: a distance counts as castable when the hero casts from it without first walking closer, in at least 9 of 10 casts. Reading: the largest castable distance (8, 12 or 15) is the probed range; TASK-75318 AC 2 then sets `skills.json` to that value. Fail (no reading): fewer than 10 casts per distance, a gameplay write after the cast series starts, or a hand stop; the run is VOID, not a miss.
6. Judge: d2scenario runner and ledger.jsonl run_label, no hand stop; virtual minutes, wall minutes only a VOID cap, nice 19. Writes after start must be 0 (`d2cheat ledger --since-run <run>`).

Report line for the card: the probed range, casts per distance, writes after start, tip and run id. Leave the character alive in town, stop only your own instance.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Run text below executed by lane-lab on one hidden instance: three distances, at least 10 casts each, cast distance and hit/miss per cast logged; reading written to docs/probes/firebladeprobe-2026-12-22.md and to TASK-75318's result
- [ ] #2 Pass or fail stated against the rule in the card, and a test-characters.md row exists for any created character
- [ ] #3 Live check: lane-lab: fresh Assassin on a hidden instance casts Fire Blast at 8, 12, 15 and logs cast distance and hit/miss (live check)
<!-- AC:END -->
