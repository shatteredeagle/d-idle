# Portal guard refusal capture, four earned Sorceress arms (card pgcapture)

> status: finding, lab lane, 2026-12-29. Reads kept logs of an existing run; no new live run. Tags: V = read from the kept logs with the command named, J = judgement, U = not verified.

Experiment `portalguard-sorc-capture-2026-12-29`: row `level.fresh-andariel-sorc-b-recert`, class Sorceress (lightning build), seeds 129451 to 129454, pin `f7fafdfd41` (tree of the lab-b3 worktree, the build that logs one `portal cast refused` line per episode, `noteCastRefused` in `internal/combat/fighter.go`). Kept files: `~/.cache/andyrecert/exp-portalguard-sorc-capture-2026-12-29/level.fresh-andariel-sorc-b-recert-<seed>/` (`run.log`, `RUN.txt`, `out/*.bot.log.zst`). All commands below are `zstd -dc out/*.bot.log.zst | ...` read through a `python3 -I` script (scratch only); nothing was started or stopped. The follow-up question this answers is in `docs/probes/portal-guard-refusals-2026-12-28.md`, section "Data a lab run must capture".

## 1. Arms, vh, deaths, episodes (V)

- vh played = `virtual_min / 60`, where `virtual_min` is the VMIN column of each arm's `run.log` and the `age` of its last `minute` log line (V: seed 129452 reads 2532.4 in `run.log`/`results.json` and age 2532 in the last `minute` line). Wall stamps in the bot log are not game time (the lab clock runs about 18 times faster, `speedup` 18.07 in `results.json` of 129452); game seconds below come from the `vtMs` field of the journal lines.
- Episodes = count of `"msg":"portal cast refused` lines (one per episode on this pin). Ticks = sum of `prevRepeats` (the refusals of the previous episode that were not logged; the last episode's repeats are never written, so the sum is a floor).
- Deaths = `death autopsy` lines; the same number as `deaths` in the last `minute` line (V, 129452: 39 and 39).

| seed | result | label | vmin | vh | episodes | ticks (sum prevRepeats) | episodes per vh | deaths |
|---|---|---|---|---|---|---|---|---|
| 129451 | GREEN | Earned | 2068.6 | 34.48 | 72 | 237 | 2.09 | 47 |
| 129452 | RED | Earned | 2532.4 | 42.21 | 84 | 304 | 1.99 | 39 |
| 129453 | GREEN | Earned | 1019.2 | 16.99 | 49 | 241 | 2.88 | 34 |
| 129454 | GREEN | Earned | 1706.9 | 28.45 | 50 | 166 | 1.76 | 42 |
| pooled | | | 7327.1 | 122.12 | 255 | 948 | 2.09 | 162 |

Ticks per episode: median 3 to 4 per arm, 45 of 255 episodes had `prevRepeats` 0, maximum 57. The ticks column (948) against 255 episodes shows the per-tick inflation the 12-28 note named: about 3.7 refusals per logged episode (J).

Deaths by area (from the `death autopsy` text, V): Catacombs Level 4 is the largest single place in three arms (26 of 47 in 129451, 22 of 42 in 129454, 6 of 34 in 129453, 2 of 39 in 129452); the rest are spread over Dark Wood, Stony Field, Cave Level 1 and 2, Barracks, Jail, Underground Passage, Tower Cellar, with a minority "on a town trip" (killed while the portal or town walk was running). In 129451 the first deaths come at game age 156 to 246 min (V, `death autopsy` order). All arms write `writes after start: 0` (V, `out/` run output line of 129451; `results.json` assert `no_writes` ok for 129452). There is no control arm in this experiment, so "deaths against control" is not available (U).

## 2. Per-episode data (V unless marked)

The `portal cast refused` line carries `obsKnown`, `obsDps`, `static`, `exposureSec`, `lifeFrac`, `prevRepeats` and, in the `cause` text, the absolute life ("reaches X (50% of life N)") and the percent in the message (`life=P%`). Max life is derived as N / (P / 100) (J: rounding of the percent).

- `obsKnown` is true on all 255 episodes (V). `exposureSec` is 4.0 and `lifeFrac` is 0.5 on every episode (V): they are the guard constants (`bot.portalCastMs`/walk window and `bot.portalLifePct`), not measurements, so they do not vary per episode. The refusal rule on every episode is expected damage = `obsDps` x 4 s reaching 50 percent of current life.
- Two episodes (both seed 129452) carry the count-rule cause "4 adjacent attackers (count rule, damage terms unknown)" and no absolute life.
- Life at the refusal (253 episodes with the number): min 13, p25 29, median 38, p75 55, p90 71, max 97. Max life: min 44, median 80, p90 135, max 155. Life percent: min 26, p25 41, median 51, p75 60, p90 66, max 74. Per arm median life / max life: 129451 40.5 / 83; 129452 48 / 100; 129453 30 / 56; 129454 36.5 / 72.
- By life (absolute): 30 or less 79 episodes, 31 to 60 124, over 60 50. By life percent: 116 under 50, 67 at 60 or above.
- `obsDps`: min 3, p25 6, median 8, p75 11, p90 15, max 26 (per arm median 9, 10, 6, 7). Buckets: 5 or less 40, 6 to 10 139, 11 to 15 57, over 15 19.

Outcome in the 10 virtual seconds after each refusal line (game time from the `vtMs` of the last journal line before it; the window is read from `combat decision` and `potion: drank` lines):

| window of 10 s after the refusal | 129451 | 129452 | 129453 | 129454 | pooled (of 255) |
|---|---|---|---|---|---|
| a `combat decision` town-portal | 27 | 36 | 19 | 10 | 92 |
| a `combat decision` crowd-abandon (the fallback that retreats and opens a portal) | 70 | 80 | 48 | 49 | 247 |
| any portal-type decision (town-portal, crowd-abandon, crowd-retreat or chicken) | 71 | 83 | 49 | 50 | 253 |
| a potion drunk | 53 | 61 | 30 | 39 | 183 |
| the hero died | 7 | 13 | 3 | 7 | 30 |
| died and no town-portal decision in the window | 0 | 4 | 1 | 2 | 7 |
| died with no portal-type decision at all | 0 | 0 | 0 | 0 | 0 |

Reading (J): a refusal is nearly always followed within 10 s by a portal-type decision, in 247 of 255 cases by `crowd-abandon`, which is a different path to town than the refused cast; a plain `town-portal` decision follows in 92. A potion follows 183 times (72 percent). 30 of 255 episodes (12 percent) end in a death within 10 s, 26 of those with a potion also drunk in the window. Against that, the hero dies about 1.3 times per vh in these arms (162 deaths in 122.12 vh), a random 10 s window would contain a death about 0.4 percent of the time, so refusal moments are far more dangerous than average; but they are chosen for low life, so this does not show the refusal caused the death (U). I did not find a way in the logs to tell "the guard saved the hero by waiting" from "the guard delayed a cast that would have worked"; that needs the paired control (castGuardMode 2, TASK-75849) the 12-28 note names. "Cast attempted" here is a decision line, not a confirmed cast: `d2d town portal attempt failed` / `no portal opened` lines also occur in these logs (V, 129452 near the invariant trigger, section 4).

## 3. The gate: episodes per vh against 2 (V numbers, gate text from the 12-25 note)

Gate (card threatobs 75267): portal casts refused under 2 per vh. Counting episodes over the whole run:

- Pooled: 255 / 122.12 = 2.09 per vh. Not under 2: FAIL (marginal).
- Per arm: 129451 2.09 FAIL, 129452 1.99 pass, 129453 2.88 FAIL, 129454 1.76 pass. Two arms of four pass.
- If the gate window is the pre-boss panel of `tools/provingground/rowmetrics.py` (game age 0 to 600 min, 10 vh; the code adds 1 per `portal cast refused` line, lines 398 to 401) the figures are higher: 129451 34 episodes (3.4 per vh), 129452 27 (2.7), 129453 35 (3.5), 129454 27 (2.7); all four FAIL. Which window the gate means is not stated in the 12-28 note (U); the panel window reads the early, low-max-life game, where the refusals concentrate (episodes by age: 129453 has 22 of 49 before age 300).
- Episodes are 255 against about 730 per-tick lines in the older 12-25 sample, and 8.5 to 18.5 per vh before the change; the episode count per vh is now 1.8 to 2.9, so the per-tick inflation named in the 12-28 note is gone and the residue is close to the gate (V for the numbers, J for the comparison, the older arms were other seeds and builds).
- Above 2, so the lever the 12-25 note names is the owner's choice, not chosen here: (1) measure the real cast plus walk time (`bot.portalCastMs` and `bot.portalWalkMs` are 3000 each, `exposureSec` is the fixed 4.0 seen on all episodes; drill R3, a lab job); (2) lower `bot.portalLifePct` (50 today; more casts at low life, more deaths on the walk; the data above: 116 of 255 episodes are below 50 percent life and median max life is 80); (3) redefine the gate (count refusals only at life 60 percent or more: 67 episodes, 0.55 per vh pooled; or per episode with life). Pooled 2.09 sits at the edge of the gate, so (3) is the cheapest to meet it and (1) shrinks `obsDps x exposureSec` directly.

## 4. The RED arm 129452 (V unless marked)

- Row result: RED, Earned, 2532.4 vmin, `invariant potion-not-drunk: wanted 0 hits, got 1 hits` (`run.log`, `results.json`). Andariel was killed (`boss_killed` assert ok) and `no_writes` is ok; the only failed assert is this invariant, so the row is RED for one hit of a hard invariant, not for a failed goal.
- What the invariant is (`internal/bot/invariants.go`, row `potion-not-drunk`, Hard, Secs 8, Recent 5): in the field, life percent under the drink line, a healing potion in the belt (`beltHP` at least 1), none drunk (`drank` counter unchanged) for 8 s, with a hostile near now or seen near within 5 s.
- The hit (log line 66000 of the 129452 bot log, wall 00:57:48): `life=29% line=75% beltHP=1 drank=137 for=13s hostiles=24 step="Walking to Dark Wood"`; clvl 9, max life 48, 2 deaths at that point by the `minute` line, in a 24-hostile crowd in Dark Wood (Act 1 early game).
- What the log shows in the lines just before it (V, wall 00:57:47.5 to 00:57:48.25, about the 13 s the invariant counts): at life 68 percent a drink and "not drinking because potion cooldown"; at 70 percent "not drinking because chose town-portal first" (belt hp 1) then `d2d town portal attempt failed`, `no portal opened`, `open portal did not lead to town`; then `crowd-abandon` at life 81 percent, six rounds of `crowd: stepping away` / `combat move failed` / `pinned: evasive moves go nowhere, fighting in place` while life fell from 85 to 62 percent; then `crowd: walk abandoned, retreated and opened a portal`, life 29 percent, `combat decision drink-life rule=crowd`, the invariant fires and the potion is drunk in the same tick, the hero reaches town at 14 of 48 life. So the hero skipped a drink at 70 percent for a town-portal that failed, then spent about 13 s of virtual time stepping away in a pack that pinned it, with the last belt potion not used until life was 29 percent.
- Related to portal refusals? No refusal line was in this window (V): no `portal cast refused` episode of seed 129452 lies within 120 virtual seconds before or after the trigger (checked on `vtMs`: trigger 12166640 ms, empty both sides). The potion was skipped for "chose town-portal first", a portal the guard allowed, not for a refusal; the town-portal then failed at the game level. I read it as a crowd-pinned drink delay (the cause is in the town-portal-before-drink ordering and the pinned step-away loop), not a guard refusal (J). Whether the same chain exists in the other three arms is not checked; the one hit in 2532 vmin on 129452 and none in the other three arms (V: zero `invariant potion-not-drunk` lines in the other three bot logs) is what is known.

## 5. Caveats

- Labels: all four arms are Earned (`results.json` tags EARNED for 129452; `RUN.txt` shows `rc 0` on three, `rc 3` on 129452; zero writes after start). Nothing here is an Unverified run. The RED label of 129452 is only the invariant (section 4).
- Four seeds, one class (Sorceress, lightning build), one row. The variation between seeds is large (1.76 to 2.88 per vh; deaths 34 to 47), so a pooled 2.09 has a wide margin of error (J, no interval computed).
- The vh differs by arm (17 to 42): 129453 ended after 1019 vmin, with its 49 episodes concentrated in the early game, which raises its rate.
- Ticks (948) are a floor: the repeats of the last episode of each arm are never logged.
- The outcome window uses journal `vtMs` of the last journal line before the refusal; a stale value would shift a window by a few game seconds (J). "Died within 10 s" is a count of `death autopsy` lines in the window, so it is bounded by when the autopsy is written (U).
- No control arm: whether a lower guard would cost deaths (the 12-28 pending data) is not answered here.
- This doc reports numbers; it does not tick the gate as met on anyone's behalf.
