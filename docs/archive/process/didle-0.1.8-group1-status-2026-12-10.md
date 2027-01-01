# d.idle 0.1.8 Group 1: status after decomp72, 75, 76, sealcheck and the held integration check (2026-12-10)

> status: current, docs only (card g1status). Updates `docs/process/didle-0.1.8-group1-cards-2026-12-10.md` (GCARDS), which was written before the held branches existed. Nothing built, run or merged. Classic 1.14d only.
> scope update 2026-12-10 (notes018c): Group 1 is the whole of 0.1.8; Group 2 (hash-changing) is 0.1.9. Player wording per card: ../releases/0.1.8-draft.md.

Tags: **V** = read by me today from the cited file or `git log` of the held worktree under `~/code/d2lod-wt/<name>`; **S** = taken from another doc or card result; **U** = not recorded or not checked. "Red-before" quotes the card's own `result:` line (S); I did not rerun it. Short names: HELD `docs/probes/held-integration-2026-12-10.md`; D70..D76 `docs/research/decomp7N-*-2026-12-10.md`; RQ = `~/.cache/tick/ready-queue.md` (2026-12-10 entries); GCARDS as above.

## 1. Status table

All eight branches are unmerged (V: `git rev-list --count origin/main..agent/<name>` gives 4, 4, 2, 3, 2, 1, 1, 1). Whole-package `internal/bot` run: no card records one (U for all rows; HELD section 3 says the full package was never rerun after the Durance fix). Hash: `bfaf8094fdc6` per the card result where it says so.

| Card (GCARDS id) | Branch tip (V) | Red-before shown | Hash check | Drill that proves it live (row on agent/drillrows unless "exists") | Gates to re-evidence | Queue order | Blockers / notes |
|---|---|---|---|---|---|---|---|
| W-HOP (C01), TASK-42300 | agent/w-hop `c07df787e` | yes: 5 runtime failures listed in the card result (S) | not stated in result (U) | `drill.act1.warriv-nobit`, `drill.act1.warriv-nightmare` (new), `drill.act1.kill-to-sail` (exists) | G1 bind note: Andariel-to-Act-2 hop code changed (GCARDS 4) | 1 | held until 22:00 pin (S: card title). Card says per-difficulty record offsets were U; D75 section 3 table now has them: recheck `saveQuestReader.status` against it |
| W-A4WORDS + W-ACT4PORTAL (C10, C11), TASK-42600 | agent/w-act4 `60352fa3c` | yes: 4 failing tests; one test passed on old code and was replaced by a stronger one (S) | not stated (U) | `drill.act4.hop` (new, CHEATED) | G7 stays synthetic; any live Act 4/5 run needs this first (GCARDS 3) | 2, after w-hop | text conflict with w-hop in `internal/saves/saves_test.go`: keep both tests (HELD 1). Card deviates from GCARDS: one step (talk then click 566), not two nodes |
| W-ACT3A + W-ORB (C06, C07), TASK-42500 | agent/w-act3 `95d94052d` (V: top commit is "list Durance stairs as a plain object in the campsim adapter test", i.e. the HELD one-word fix; `f5b155fcd` is the commit below it) | yes: boss, task and d2bot tests, Paladin and Sorceress (S) | not stated (U) | `drill.act3.council` (exists), `drill.act3.orb-stairs` (new) | none beyond G7 | 3, after w-act4 | roster is 345/345/346 (not "drop script 3" as in GCARDS); `objects.go` also edited by w-act4 (clean merge, HELD 1). Full `internal/bot` run still owed |
| W-BAALWALK + W-WAVES (C17, C18), TASK-43301 | agent/w-act5 `a519a5f01` | yes: 6 named tests (S) | yes `bfaf8094fdc6` (S) | `drill.act5.baal`, `drill.act5.siege` (exist) | G7 (real Baal kill reachable, stays U) | 4, independent | Decrepify NOT done (section 3); `sim_test.go` shared with w-seals, clean (HELD 1) |
| W-ACT4SEALS (C12), TASK-43302 | agent/w-seals `1d93024aa` | yes: 4 on the first tip, 3 more at `a3e4f8f7c` (S) | yes `bfaf8094fdc6` (S) | `drill.act4.seals` named in GCARDS 5; NOT among the six drillrows rows (V: drillrows adds warriv-nobit, warriv-nightmare, act2.sail, orb-stairs, act4.hop, summit-stairs) | none | 4, independent | sealPos note-and-error not done (section 3). Older HELD note lists tip `a3e4f8f7c`; current tip is `1d93024aa` (V) |
| W-STAIRS (C16), TASK-43401 | agent/w-stairs `64a854fc8` | yes: 3 tests red at runtime (S) | yes; nav transitions JSON is NOT hashed (S: a note edit left it unchanged), settles GCARDS open question 5 | `drill.act5.summit-stairs` (new), then `drill.act5.ancients` (exists) | none | 4, independent | U: the step after the crossing (home2 from area 128) |
| baalrestart (new, D76 B1/B2), TASK-44100 | agent/w-baalrestart `769efe3be` | yes: 6 of 8 subtests plus `TestOkDifficulty` (S) | not stated (U) | none exists. D76 U3 names the check: restart with `--start-screen charselect`, press Return, expect the box | G7 (D76: fixture bytes wrong) | not in HELD; after the others (I) | HELD by its own result: changes every managed d2d start of a hero with progression >= 5. Needs an owner go. Keys R/N/H are d2d code read, game.exe hotkeys U (D76) |
| drillrows (proof rows), TASK-43100 | agent/drillrows `f0477e891` | n/a (data) | yes unchanged (S) | n/a | n/a | 4, independent (touches only `tools/provingground/*`, HELD 1) | rows are CHEATED, never run; assert strings are U until first run. No row for seals, baalrestart |

Queue order is HELD section 4 (V) plus RQ "HELD INTEGRATION" (w-hop c07df787e, then w-act4, then w-act3 with the one-word fix, then the rest). The baalrestart position is my inference: HELD predates the branch.

## 2. What changed since GCARDS (V unless tagged)

- D72 verified the Act 5 rules (stairs 547 two clicks, Baal 559, wave block set): carried by w-stairs and w-act5.
- D75 (hop words): Meshif's own greeting sets quest 14 bit 0, after Jerhyn and Tyrael have set bits 3 and 4; Tyrael never sets bit 0 (D75 verdict 1). This answers GCARDS "unverified, hopgate G2" for the Act 2 hop. The A4 to A5 hop is a click on object 566 made by Tyrael's greeting (D75 verdict 2), which is what w-act4 implements. The current-difficulty block is read for every hop test (D75 verdict 4), which is what w-hop's difficulty fix needs.
- D76: the Baal kill writes word 0x28 = 0x2001 and the progression byte `5*(d+1)`; the next difficulty depends on the progression byte alone; the bot cannot restart a hero after the kill (B1, B2). This created w-baalrestart. G7 synthetic fixture is PARTIAL (writes 0x8001 and progression 0, RQ).
- GCARDS C08 is dropped and the Council rule changed to 345/345/346 (w-act3 result).

## 3. Not done, with a new card spec each (effort is my estimate, U)

1. **Decrepify** (D70 B7: Baal's Decrepify is ignored; "fight length"). Left out of w-act5 (card result).
   - Spec: `w-decrepify | owns internal/boss/waves.go, internal/boss/waves_test.go, internal/combat/classdata/* only if a curse state is needed (U: where Hazards lives) | detect the Decrepify state on the hero (D70 B7 names no curse state in Hazards today) and react (retreat or cast through); read D70 B7 and D72 Q7 first | 3 h + 1 night, after w-act5 merges (same file)`.
2. **sealPos note-and-error** (w-seals result: changes missing-preset behaviour, left for a follow-up).
   - Spec: `w-sealpos | owns internal/boss/seals.go, internal/boss/seals_test.go | a missing seal position preset logs a note and returns a typed error naming the seal instead of silently going on; Paladin and Sorceress rows | 1.5 h, after w-seals merges`.
3. **decomp76 B3 to B7** (D76 lines 48 to 52; B1 and B2 are in w-baalrestart).
   - Spec: `w-baalprog | owns internal/saves/progress.go, internal/saves/*_test.go, internal/task/act5.go, internal/quest/baaldone.go, cmd/d2bot/automation_baal_synth_test.go | B3 mask the progression byte with 0x1f; B4 drop the non-game "unlocked" fallback when the previous Eve word is Done (progression byte only); B5 the exit path from level 132 (U6: Town Portal in 132 allowed or refused, trace needed first); B6 fix the stale comment; B7 fixture bytes per D76 section 4 (word 0x2001, `h[0x25] = 5*(d_max+1)`, keep 0x8001 as a second hero) | 3 h; B5 needs a live probe or a trace (U)`. Note B4 and B7 change what G7 evidence says; rerun G7 after.
4. **Difficulty-box live keys** (D76 U3, w-baalrestart result: screen name and R/N/H keys are U).
   - Spec: `drill.charselect.box | owns tools/provingground/scenarios/questdrill.json | one row: hero with progression >= 5, start at character select, Return, expect the box, pick a key; CHEATED setup for the progression byte; records the screen name and which keys work | 1 h data + 0.5 night, after w-baalrestart merges`. Owner call: this is a live instance run.
5. **Missing drill row `drill.act4.seals`** (GCARDS 5 names it, drillrows does not add it).
   - Spec: `drillrows2 | owns tools/provingground/scenarios/questdrill.json, tiers.json, golden/setup-banked.tsv | add drill.act4.seals (CHEATED, Chaos Sanctuary start, clvl 30+, one seal boss left alive, 25 min background) | 1 h, after drillrows merges`.
6. **Full `internal/bot` package run and `go vet`** on the merged held set (HELD 3: never rerun after the fix; the whole-package worker `acbd1106c380f0958` outcome is not in any file I read, U).
   - Spec: `heldbot | owns nothing (run only) | on the worker host at nice 19: `go test -short -count=1 -p 1 ./internal/bot` on the merge of all eight branches in HELD order; report | 0.5 h`.
7. **W-DOCS (C33)** doc sweep (GCARDS section 1; wave 2, after code cards): `docs/saves.md`, `docs/act3.md`, `docs/act4.md`, `docs/act5.md`, `docs/nav-transitions.md`, `docs/cheats.md`. Add the Council 345/345/346 rows, the 26/27 swap, the 547 and 566 object rows, D76 progression byte. 1 h.
8. **C19 Ancients retry** stays in BOARD G-3, not 0.1.8 (GCARDS 7.4; owner confirmation not found, U).

## 4. Open owner decisions (S: GCARDS 7, RQ)

- rc-first or stable-direct for 0.1.8 (GCARDS 7.1): the soak gates G2/G3/G4 carry over by file name but do not measure the Group 1 bytes.
- Release the HELD queue: all eight branches wait for the 22:00 pin (RQ). baalrestart additionally needs an explicit go because it changes every managed start (its own result).
- 8-of-10 Earned versus Verified and the 7/10 fallback (RQ, "STILL OPEN").
- Whether the difficulty-box and Baal-kill exit live probes (D76 U3, U6) run in the night window.
- Glossary proposals (agents may not edit `GLOSSARY.md`): "act-done word", "seal boss bind", "throne wave block set", "Rite credit", "progression byte", "difficulty box", "Eve credit" (GCARDS 7.6, D76).

## 5. Owner-only steps for the 0.1.8 release (S: GCARDS section 6, `docs/process/didle-promote-rc-to-stable.md` steps 7 to 10)

1. Push the tag `didle-v0.1.8` (agents never push).
2. Signing approval click.
3. Read the draft release, then press Publish (RQ: the Neo install/Publish is snoozed to 18:07 EST today).
4. Before those, a coordinator step: the stable bundle needs `release/release.json` version 0.1.8 / seq 9 (S: 0.1.7 is 8), `docs/releases/0.1.8.md`, `tools/didle-gate-check.sh didle-v0.1.8` exit 0, `effcfg --app --check` printing `bfaf8094fdc6`.

## 6. Added branches (card notes018d, 2026-12-10 evening)

Tags: V = tip and commit count from `git -C ~/code/d2lod-wt/<name>` today; S = card `result:` line or the ready queue (RQ) entry; U = not recorded. Whole-package column quotes RQ (S); I did not rerun anything. All unmerged. Nothing here is verified live.

| Card, branch (tip V) | Commits over main (V) | Red-before (S, card result) | Whole `internal/bot` run (S) | Hash |
|---|---|---|---|---|
| TASK-47500 w-whywait `36510954d` | 2 | yes, runtime (hardened tip) | not stated (U) | not stated (U) |
| TASK-48601 w-dualwield `e704dddb8` | 4 | yes, gear/combat/schema-1 tests | not stated (U) | `bfaf8094fdc6`, hash-neutral; needs re-extracted gear cache or falls back |
| TASK-49101 w-routetable `4f61342ed` | 1 | yes (route added or removed fails) | not needed (server tests) | `bfaf8094fdc6`; ship digest moves |
| TASK-46800 w-nophone `7f899590a` | 2 | yes | not stated (U) | ok (S); may move ship digest. Fork TODO outside this repo |
| TASK-44100 w-baalrestart `769efe3be` | 1 | yes | pass | `bfaf8094fdc6`; HELD for owner go |
| TASK-45700 w-park `866c409e5` | 1 | yes | pass | ok (S) |
| TASK-44901 w-tidy1 `1d4e9570c` | 2 | yes (JS test) | pass | JS not hashed |
| TASK-46900 w-act2chain `15856aee3` | 2 | yes (tomb hint) | not confirmed (U) | ok (S); duplicate openAndTake hunk with act3chain |
| TASK-45900 w-gidskip `3bdb99332` | 3 (stacked on act3chain) | data only | pass (with act3chain) | unchanged |
| TASK-44400 w-act3chain `48179c6c4` | 2 | yes | pass | `bfaf8094fdc6` |

Test and infra: drillrows `4b28465e8` (eight CHEATED rows now, never run); saveedit, guirun and g7faithful are merged or queued test tools, not release content.

Queue order after the 22:00 pin (RQ, final rehearsal passed with two keep-both conflicts, saves_test.go and campsim_objects_test.go): w-hop `c07df787e`, w-act4 `60352fa3c`, w-act3 `95d94052d`, w-act3chain `48179c6c4`, w-act2chain `15856aee3`, w-gidskip `3bdb99332`, w-act5 `a519a5f01`, w-seals `1d93024aa`, w-stairs `64a854fc8`, w-park, w-tidy1, w-nophone, w-baalrestart (owner-visible), drillrows. Not in RQ's order line (U): w-whywait, w-dualwield, w-routetable; place them after w-park.

Honest limits: no change in Groups above has been seen on a real machine; the gate-grade chain past Andariel does not exist; the Gidbinn guardian kill is not built (decomp78 recommends skipping the leg).
