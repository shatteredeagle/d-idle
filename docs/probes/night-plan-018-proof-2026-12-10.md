# Night plan: proving the 0.1.8 Group 1 fixes live (2026-12-10)

> status: current, docs only (card night018). Nothing was built, run or merged. Classic 1.14d. Tags: V = read in the cited file or tree today, S = another doc or card, U = unverified or estimate, I = my inference. Short names: G1C = `docs/process/didle-0.1.8-group1-cards-2026-12-10.md` (read on branch agent/w-act4; it is not on main yet); NP2 = `docs/probes/night-plan-v2-2026-12-10.md`; PRE = `docs/probes/night-preflight-2026-12-10.md`; HOP = `docs/probes/act-hop-review-2026-12-10.md`; ES = `docs/probes/earned-snapshots-2026-12-08.md`; QDM = `docs/probes/quest-drill-matrix-2026-11-23.md`.

Owner decisions this rests on (brief, 2026-12-10): 0.1.8 = the Group 1 set, Go-only, config hash `bfaf8094fdc6` unchanged; held branches W-HOP `agent/w-hop` 277c1422d, W-ACT3 `agent/w-act3` f5b155fcd (V `git log main..agent/w-act3`: Council roster 345/345/346, Durance stairs 386), W-ACT4 `agent/w-act4` 4c49f1d09 (V: words 26/27 swap plus Harrogath portal 566; the brief says it is still running), W-ACT5 `agent/w-act5` (no commit of its own yet, V `git log main..agent/w-act5` lists only merged main commits). Window: unlimited runs 00:00 to 08:30 EST on the worker host, hidden instances only (owner decision 2026-12-10, S NP2).

## 0. Bottom line

1. Two proof nights, a third only if a row is red. Night 1 = every CHEATED mechanics drill of all four fixes (cheap, minutes each, two classes, two or three slots). Night 2 = the one earned run that exercises the real Andariel-to-Act-2 hop and a repeat of anything red. No fix can be proved gate-grade in Acts 3 to 5 tonight or on night 1, because no earned snapshot past Act 2 exists or has a split to be captured (section 3).
2. Tonight's window (2026-12-11 00:00 to 08:30) is already full: the Andariel recert drain and soak E use 5 to 8 of the about 8 slots (V NP2 section 2; PRE 4a says 7 d2d slots, 0-3 free, 4-6 admission-gated). The 0.1.8 proof also needs a build with the held branches merged and the engine unchanged, which does not exist yet. So the first possible night is the one after the four branches merge (I: 2026-12-12 at the earliest). Do not add these rows to tonight's flex slot (NP2 section 5 is for placerlive and red triage).
3. Owner action: none expected (section 6).

## 1. Fix by fix

All rows run through `tools/provingground/run.sh -id <row> -class <C> -seed <n> -parallel 1` as in NP2 section 5 (V text), on a d2d slot with the shipped engine pin (V PRE item 2: `e882f88b`). "Slot" means a d2d slot from `tools/d2dslot.sh status`, not an i1..i5 game instance; U whether any of these rows needs `tools/live.sh` instead (AGENTS.private.md ties live.sh to i1..i5; Proving Ground rows use d2d slots per PRE). Matrix rows in `questdrill.json` use classes Paladin and Sorceress with seeds 11 and 3 (V `drill.act3.council`, `drill.act4.izual`, `drill.act5.baal`, `drill.act5.ancients`: `matrix {classes [Paladin, Sorceress], seeds [11, 3]}`). Seeds for NEW rows must be registered in `data/seeds/` before the run (S ES, NP2 practice, U exact file); I propose Paladin 11 and 3, Sorceress 3 and 11 (HOP names Paladin 11, Sorceress 3).

Every drill row below starts from setup verbs, so every one is CHEATED: mechanics only, never evidence about play, balance or parity (S AGENTS.private.md provenance rule, QDM line 3). Duration figures are U unless a doc is cited.

| # | Fix (card, branch) | Drill / earned row | Exists on main today? | Class, seeds | Duration (U) | Success line (grep the bot log) | Prerequisite snapshot / tag | Gates |
|---|---|---|---|---|---|---|---|---|
| 1 | W-HOP Normal hop: Warriv "Go East" gated on quest 6 bit 0 (C01) | `drill.act1.kill-to-sail` | NO: only on `agent/hopreview` (V PRE 4f; `grep -c` on main questdrill.json = 0 today). Merge hopreview first or the row cannot run | Paladin 11, Sorceress 3, `-repeat 3` (HOP) | about 20 min per run (U) | `quest board: starting chunk` andariel, `npc: talk ... pick go east`, `Entered Lut Gholein`, `writes after start: 0` (V HOP) | CHEATED stand-in hero; mechanics only | G1 (evidence stays bound to hash, bind note names the changed hop); not required by gates.json (S G1C section 4) |
| 2 | W-HOP edge: bit 0 missing, no click on Talk | NEW `drill.act1.warriv-nobit` (G1C W-HOP) | NO (not in any branch diff, V grep) | Paladin 11, Sorceress 3 | about 10 min | no `pick` click logged, step ends "not ready", `ErrHopRowAbsent`, no `Entered Lut Gholein` | CHEATED: setup clears quest 6 bit 0 | none |
| 3 | W-HOP Nightmare: hop reads the live difficulty (no `Status(0,..)`) | NEW `drill.act1.warriv-nightmare` (G1C) | NO | Paladin 11, Sorceress 3 | about 10 min | a logged "quest 6 word" for difficulty 1, no click on Talk, `ErrHopRowAbsent` | CHEATED: Nightmare hero, Normal bit 0 set, Nightmare bit 0 clear. U: whether the runner can start a Nightmare hero (G1C says so). If not, the unit test `TestStatusReadsTheLiveDifficulty` is the only proof and the report must say it | none |
| 4 | W-HOP Act 2 hop sanity (Meshif sail east) | NEW `drill.act2.sail` (G1C section 5 run A; HOP says Meshif and portal hops have no dedicated drill, GAP). Add the Tyrael-in-tomb bit-14 probe (G1C W-HOP, hopgate G2) here | NO | Paladin 11, Sorceress 3 | about 10 min | `npc: talk ... sail east`, arrival in Act 3 (`Kurast Docks`, U exact string) | CHEATED | none |
| 5 | W-ACT3A Council: no third script (class 347) | `drill.act3.council` (exists, V `questdrill.json`, budget 90 virtual min) | YES | Paladin 11, Sorceress 3 | 90 virtual min cap; about 95 s shorter per run than before (S G1C W-ACT3A, I) | Council kill logged, the run does not idle after the second script, run time compare against the pre-fix log of the same seed (S: compare against the last green log in QDM) | CHEATED (setup). Gate-grade: not available | none (Act 3 not in G1..G8) |
| 6 | W-ORB / Durance stairs 386 (W-ACT3 branch b04bbe5a9) | NEW `drill.act3.orb-stairs` (G1C W-ORB; the f5b155fcd branch does not add a row, V diff: no new `drill.act3` id) | NO | Paladin 11, Sorceress 3 | about 15 min | orb clicked twice, poll of object 386 reaches mode 2, then `interact` 386 and `Durance of Hate` level 1 (area 100) entered | CHEATED: Will in the pack, Travincal start | none |
| 7 | W-A4WORDS words 26/27 (C10) | no live drill; read by the hop drill (G1C) | n/a | n/a | 0 | unit test `TestAct4QuestWordsFollowGameExe` green; live: the hop drill below logs word 26 | none | none |
| 8 | W-ACT4PORTAL Tyrael talk then portal 566 (C11) | NEW `drill.act4.hop` (G1C: word 26 = 0x2001, Fortress start, expansion) | NO | Paladin 11, Sorceress 11 (G1C A4P run 1: seed 11) | about 5 min | log `talk:Tyrael:harrogath` then `interact:Harrogath portal`, then `Harrogath` entered; also the negative case (no talk) refused | CHEATED, listed in `docs/probes/test-characters.md` (G1C) | none |
| 9 | W-ACT4SEALS mandatory seal boss (C12) | NEW `drill.act4.seals` (CHEATED, Chaos Sanctuary, clvl 30+; leave one seal boss alive) | NO | Paladin 11, Sorceress 3 | about 25 min background (G1C) | `ErrSealBossAlive` naming the boss, retried by the step, no 30 s `DiabloWait` poll; on the normal path all three seal bosses dead before Diablo | CHEATED | none. Not part of the user's four named fixes but a G1C card; kept in as a free slot filler (I) |
| 10 | W-STAIRS Summit stairs 547 (C16) | NEW `drill.act5.summit-stairs`, then existing `drill.act5.ancients` | ancients YES (V), summit NO | Paladin 11, Sorceress 3 | summit about 10 min; ancients cap 90 virtual min | `ObjectMode(547)` read, two clicks about 3 s apart, area 128 entered; a refusal without credit logged as no credit (D72, S G1C) | CHEATED: Rite credit set by setup | G7 only as a precondition for a real Baal kill (still U) |
| 11 | W-BAALWALK class 559 and portal 563 (C17), W-WAVES stall rule (C18) | existing `drill.act5.baal` (cap 30 virtual min) and `drill.act5.siege` | YES (V); W-ACT5 branch has no commits of its own yet | Paladin 11, Sorceress 3 | background up to 45 min (G1C) | wave loop continues while 559 is in `Hostiles()`, portal 563 clicked and retried every 2 s, area 132 entered; no "wave stalled" fired falsely | CHEATED. This is the only chain that reaches Baal; no earned path exists | G7: a real kill stays U; do not mark MET from this (S G1C section 4) |

If a CHEATED hero is used (all rows above), the outcome is a mechanics statement ("the click sequence works against the lab d2d"), not that a played hero would reach it.

## 2. Slots, order and timing (night 1)

Budget: unlimited runs in 00:00 to 08:30, knee near 8 concurrent, load1 per core at most 1.5 before adding a run (V NP2 sections 0 and 1). Each row is minutes, so the whole set fits in about 3 slots in about 2.5 to 3 hours; run it as three waiters, one per act group, all named `night018` for the agent-reap step:

| slot | start | rows (serial inside the slot, Paladin first then Sorceress) | est. total (U) |
|---|---|---|---|
| S1 (Acts 1 and 2) | 00:00 | 1, 2, 3, 4 | about 1.5 h |
| S2 (Act 3) | 00:00 | 5, 6 | about 1 h |
| S3 (Acts 4 and 5) | 00:00 | 8, then 9 (background), then 10, then 11 (45 min) | about 2.5 h |

Cross-slot dependency: S3 rows 8 to 11 must not start before W-A4WORDS (C10) and W-ACT4PORTAL are in the build, because the Act 4 drills read word 26 (S G1C section 3: "C10 must land before any live Act 4/5 run"), and row 11 needs row 8's hop in the build (RISK A5-1, S). Night 1 needs the four branches merged and the bot built from that main, engine unchanged (e882f88b); no part of it needs the Andariel drain to be finished.

Command shape (every row; replace the id):
```
run() { W=$LABWORK/night018/$1-$2-$3; mkdir -p $W/out; PG_DIR=$W/pg PG_D2D_BIN=$LABFORK/bin/d2d.<line>-e882f88b-linuxbuild PG_DATA=$LABDATA PG_HERO_CORPUS=$LABHERO \
  D2D_AGENT=night018 D2SCEN_SNAP_ROOT=$W/snaps tools/agentrun.sh night018 --ttl 12000 -- nice -n 19 \
  tools/provingground/run.sh -id $1 -class $2 -seed $3 -parallel 1 -out $W/out; }
```
(shape copied from NP2 section 5, V; `<line>` as in PRE command order). Load check before each start per NP2 section 1.

## 3. Where do the earned snapshots come from? (dependency order)

Honest answer: not from tonight's runs, and not past Act 2 at all.

- Tonight's drain runs `level.fresh-andariel-b-recert` and `...-sorc-b-recert` (V w-hop diff shows both rows) with `stop_on: boss_killed`, so they end at the Andariel kill (S ES section 3 point 2). They write `before_andariel` and `andariel` splits (V `internal/splits/splits.json`, commit a69f9ae2c `splitbandy`, on main) but nothing from Act 2 on. The earned Act 1 save is the Andariel-side start for a real hop run.
- The row that continues past the kill is `level.fresh-act2` (Paladin) and `level.fresh-act2-sorc` (V `levelfresh.json` lines 630 and 1353): no `stop_on`, cap 6000 virtual min (S `docs/probes/act2-earned-2026-12-07.md`), RED/censored by design, judged from the bot log. Splits for Act 2: `radament`, `staff`, `arcane`, `summoner`, `duriel` (V splits.json). At 6 virtual s per wall s the 6000-minute cap is about 1000 wall min, longer than the 510 min window (I from NP2 numbers), so expect it to be cut by `timeout`; it will still record the real Warriv hop (a hop with a real kill) and Act 2 splits up to wherever it gets (U: no result exists yet).
- Acts 3, 4 and 5 have NO splits (V `acts 3,4,5: []`): an earned hero cannot leave an Act 3, 4 or 5 snapshot until splits are added, and no earned run today reaches Act 3 (Act 2 is the stop, S act2-earned doc). So Acts 3 to 5 are proven only CHEATED, in this plan.
- Chain if one wanted gate-grade: Act 1 earned (recert) -> `level.fresh-act2*` earned Act 2 -> an Act 3 split plus its earned row -> ... each needs a card and many nights; none is in Group 1 (S G1C section 5 last paragraph: "The only gate-grade run in Acts 4 and 5 is an earned Act 4 hero (C15 ... no snapshot exists yet): not part of this skeleton and not required for the stable").

## 4. Night 2 (earned hop, repeats)

| item | what | start | duration (U) | success line | tag |
|---|---|---|---|---|---|
| A | `level.fresh-act2` Paladin, one fresh seed, and `level.fresh-act2-sorc` Sorceress one seed (seeds registered before the run; HOP/ES notes: 2800 used for Paladin; use new ones) | 00:00 | the whole window (cut at 08:30) | `combat kill` Andariel, then `npc: talk ... pick go east` and `Lut Gholein` in town change; `writes after start: 0` | EARNED: zero setup writes, the only non-CHEATED proof of the W-HOP Normal path. Tag: gate-grade for the hop only, not for anything after Act 2 |
| B | repeats of any red row from night 1, with the same seeds and a changed seed | after the first reading | per row | as in section 1 | CHEATED |
| C | optional: `drill.act3.council` plus `drill.act3.orb-stairs` with extra seeds (3, 7) | idle slot | 1 h | as above | CHEATED |

Item A uses one slot each for two long runs (about 1.2 cores each, S NP2); that is cheap next to the 8-slot recert drain, but run A only once the drain has finished (the Andariel gate needs the 10 valid runs first, S NP2 section 3: realistic end state is the second night).

## 5. Which gates each fix re-evidences (G1 to G8, S G1C section 4)

- G1 Andariel 8 of 10 per class: the Andariel kill is untouched; only the hop after it changes, so the proof of rows 1 to 4 and night 2 item A supports a bind-by-diff note, it does not re-measure G1 (no rerun required by the gate file).
- G2, G3, G4 soaks and G5 update drill: not part of this plan; the soaks run Act 1 loops, so they are not measurements of the Act 3 to 5 code (I; G1C section 4 recommends an rc soaked on the 0.1.8 bytes, owner decides).
- G6 offline release tests, G8 notes: no night work.
- G7 Baal-unlock detection: still synthetic. Rows 10 and 11 are the first real Baal-leg mechanics but CHEATED; do not mark MET from them.
- Not needed: none of the four fixes needs G2 to G4 reruns by file name; G5 and G8 are the two rerun gates for 0.1.8 (S G1C section 4, which cites the PLAN option 1).

## 6. What the owner has to do

None expected for the runs. The owner-only steps stay as written elsewhere: tag push, `sign` approval, draft read and Publish (S G1C section 6); the rc-first vs stable-direct call (G1C section 7 item 1). Coordinator, not owner, merges `agent/hopreview` (needed for row 1) and the four held branches and sets up the new drill rows and their seeds before the night.

## 7. Open questions (U)

1. Can the runner start a Nightmare hero for `drill.act1.warriv-nightmare`? If not, that fix is proved by unit tests only.
2. Is `data/seeds/` registration needed per new row, and where (S NP2: registered seeds)?
3. Is the W-ACT5 branch's code (summit stairs, Baal walk, waves) done? Rows 10 and 11 cannot run before it has commits; today it holds none (V git log).
4. Whether a 6000-virtual-minute `level.fresh-act2` can finish a night; if the owner wants the real hop proved in one night, give it the whole 510 min and accept censoring.
5. G1C is on a branch, not on main; this plan cites it as written there.
