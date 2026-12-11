# wseals rule check: does agent/w-seals (a3e4f8f7c) match the game's Diablo release rule? (2026-12-10)

Docs only. Tags: V (read from the decomp docs below, whose own tags I repeat), S (code read here), U (unverified). Sources: decomp73 Q13 to Q18 (`docs/research/decomp73-act4-verify-2026-12-10.md`, commit 89b04cba0, on origin/main), decomp69 section 0.4 and B3 (`decomp69-act4-2026-12-10.md`, e4691faad); decomp75 is the hop words, not seals (nothing used). I did not re-run the emulator; the rule is decomp73's V run. Classic 1.14d.

## 0. Verdict

**Needs change** (small): the retry/ErrSealBossAlive logic matches the game rule, but two paths in the branch lose or waste the trigger (section 3). Old behaviour (decomp69 B3) was a real bug.

## 1. The game's rule (V run, decomp73)

- Diablo is released when **all five seal bytes are set AND the death counter `+0x48` == 3**, at whichever event comes last (Q16). Seal clicks alone are not enough.
- The counter counts every dying unit that carries quest record 0x17 (Q15): only the three seal bosses (super uniques 36 Infector, 37 De Seis, 38 Vizier, bound by `FUN_005a49b0`, Q14). Their packs do not count; killing both packs and two bosses gave counter 2, no Diablo after 12 timer runs. So **the bosses must be dead**; "seals activated" is not enough, and the boss spawn is a consequence of the click, not the release. A living boss blocks the release indirectly (counter stays 2), nothing else.
- Who kills them does not matter (any death of a unit with the record counts; S from Q15 wording, kill by merc/trap not run: U).
- Boss seals (392, 394, 396) need a free flash spot (Q13); with a crowd on it the click does nothing: no flash, no boss, seal mode stays 0. Then the seal is not open either, so the counter cannot reach 3 until a later click works.
- Release kills every level monster except Diablo (Q16, V read); Diablo appears about 10 timer ticks later at the star (Q17: appears V, "tenth" I).
- Order is free (scenarios A, B, D). Counter and seals live in the game's level state; objects are not saved, so a **new game starts with closed seals and counter 0** (Q12 shows the same for portals; for the seal state itself U).

## 2. Old code (origin/main `internal/boss/seals.go`)

Per group: click seals, `killSealBoss` (12 s wait for the boss, 3 min budget). Timeout -> one retry at the end; still alive -> `Unkilled`, a note, "Diablo only needs the seals" (wrong under Q15), then a 30 s poll for Diablo, `ErrBossNotFound`. With a living boss the poll could never succeed: 30 s wasted, and the step ended as a generic not-found. A boss never seen was just a note. Decomp69 B3 / decomp73 B3: confirmed bug (V rule, S code).

## 3. New code (agent/w-seals vs origin/main)

What it does (S): `RetryRounds` (3) rounds over groups whose boss is not confirmed dead; "not seen" counts as alive; after the rounds it returns `ErrSealBossAlive` (wraps `ErrBossNotFound`) without the Diablo poll; `openSeal` clears around the click before a repeat (Q13).

Matches the rule: unconfirmed boss blocks the run; no wait for Diablo while one is alive; the ClearAround before a repeated click is exactly the Q13 fix.

Problems:

1. **Resume shortcut defeats the retry (S, certain from the code).** In the group loop, `open == len(g.Seals)` sets `confirmed[gi]=true` ("boss presumed dead") and skips the group. After `ErrSealBossAlive` the goal runner restarts the boss step in the same game (restart gap 30 s, `internal/bot/task.go:699`); `RunDiablo`/`OpenSeals` then finds all seals open, presumes every boss dead and goes straight to the 30 s Diablo poll, which cannot succeed. The second attempt does no fighting. Change: `internal/boss/seals.go`, the `open == len(g.Seals)` branch: do not presume; leave `confirmed[gi]` false so the retry rounds (or the first visit) look at the boss (walk, `killSealBoss`: a corpse or a vanished boss returns dead, S), or at least confirm via the monster list when a Boss entry is in view. Cost if kept as is: a rerun costs about 30 s plus the walk to the star and never kills the boss.
2. **A boss killed unseen loses the trigger (S plus rule).** `killSealBoss` returns "not seen" after 12 s. If the hero's pack, merc or a fight earlier already killed the boss (Q15: counts), the game's counter is already 3 and Diablo arrives, but the new code spends 3 rounds (walk plus 12 s wait per group) and then returns `ErrSealBossAlive` without ever looking for Diablo, and the Diablo wait the old code had is gone. Change: before returning `ErrSealBossAlive` (and ideally before each retry round) check `findClass(v, ClassDiablo)` with a short poll (about 5 s: the release fires on the tenth tick after the third death, Q17); if Diablo is there, return success. Cheap and sound: Diablo existing means the counter reached 3.
3. Lesser: a no-flash seal (Q13) that still reads "open" after 5 tries returns `ErrSealStuck` as before; unchanged and fine (S).

## 4. Failure modes: boss that never dies, and the cost

- Immune boss (U): the Vizier carries the Finger Mage lightning-immune melee rule, immune only in Hell (resist 100; Normal 40, Nightmare 50, decomp69 B8, S). De Seis and Infector immunities were not looked up (U). A truly unkillable boss means no Diablo ever, so retries are pure cost.
- Cost per unconfirmed boss in the new code (S, defaults): the first visit up to 3 min fight (BossBudget) plus the walk (each node may spend an 8 s ClearBudget), then 3 rounds each walk plus up to 3 min again (12 s if the boss is simply not found). Worst case about 3 bosses x 4 x 3 min = 36 min of game time plus walks; typical single stubborn boss about 12 min. The old code spent at most one retry per boss (6 min) plus 30 s. The extra rounds only help when the first fight was cut by budget (a slow build) and are useless for a never-seen or immune boss; consider stopping a round early when the boss is seen at the same life as the previous round (U, optional).
- After the error: `mapBossErr` (`cmd/d2bot/boss.go:491`) gives `KindNotFound`; `internal/bot/task.go:756` only turns it into success if `bossDead(name)` for Diablo (not the seal bosses). The step is retried by the goal loop; how many tries before a park or fail is **not read** (U): the loop at `task.go:737-760` spaces starts by 30 s. With problem 1 unfixed each retry in the same game is a futile 30 s poll; with it fixed each retry repeats up to the full fight budget. Leaving the game resets the seals (section 1, U), so a restart does the whole sequence again.

## 5. Recommendation and open items

1. Fix problem 1 (no "presumed dead" skip) and problem 2 (Diablo check before the error) in `internal/boss/seals.go`; tests: reopen-after-ErrSealBossAlive keeps fighting; boss absent but Diablo in the list returns success.
2. U to settle in one V run (decomp73 drill recipe Q14 section 9 already lists it): after a boss seal opened and the boss killed by something else, does the hero's view still show a corpse for the `killSealBoss` dead check, and does the counter survive leaving and re-entering the area (it should; it is level state).
3. Look up De Seis / Infector immunities by difficulty before choosing the retry budget for Hell.
