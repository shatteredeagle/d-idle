# Act 4 fix plan: A4-1, A4-2, A4-3 and what is still only S/U (2026-12-10)

> status: plan, docs only (card act4plan, Sonnet). No Go change, no game, no emulator run, nothing pushed. Consumer: the card list in section 6. Inputs: `docs/research/earned-run-risk-register-2026-12-10.md` (branch agent/riskreg, queued as #2742, read from the worktree: rows A4-1 to A4-8) and `docs/research/decomp69-act4-2026-12-10.md` (on this tree). Target classic 1.14d.

Tags: **V read** = I read the cited line of this tree today (grep/sed on `origin/main` 54b75447c), or decomp69's own V run / V read of game.exe (named, not redone here); **S** = derived from a V line or from the d2d source via decomp69; **U** = not read or not run. Every game.exe fact below is decomp69's, not re-derived.

## 0. Answer

1. **A4-1 (Tyrael portal never clicked): data + code, small, hash-neutral (S).** Add one node after the Tyrael talk that clicks object 566, and one `objSpecs` row naming it. Whether a plain click enters it is not read (decomp69 Q10: object 566 has `Selectable0` 0 and `OperateRange` 0, what makes it enterable is "not read"), so the first card is code plus a fake-driven test and the second is the live proof, with a walk-in fallback ready.
2. **A4-2 (words 26/27 swapped): two lines of Go plus consumers, hash-neutral (S), but gated by a read-only live check first**, because `docs/saves.md:33` carries an older "V live" row that says the Act V tab needs "Terror's End (word 27)". game.exe (decomp69 V read) and d2d say Terror's End is word 26. One of them is mislabeled; the read costs minutes.
3. **A4-3 (seal boss left alive means no Diablo): code only in `internal/boss/seals.go`, no knob, hash-neutral (S).** Make a boss that is not dead after the first retry mandatory: bounded re-rounds, and a typed error instead of the 30 s Diablo poll. The rule that three counted kills are the seal bosses is I (decomp69 Q7), so the live proof is also the test of that assumption.
4. **None of these can ship in stable 0.1.7.** The owner decision (docs/process/didle-cut-0.1.7-from-rc.md) is 0.1.7 = the rc contents. Any Go change is a code difference; the hash question only decides whether the evidence bound to `bfaf8094fdc6` survives. All three land on main now and ride with 0.1.8 (or a later rc).
5. **After A4-2 lands, A4-4 (Cain) stops blocking the hop** (the hop then reads Diablo's word, not the Hellforge's); it is WASTES, and optional (section 5).

## 1. How the hash question is answered (V read for the mechanism, S for each verdict)

`internal/effcfg/effcfg.go:379-417`: `Plan.TablesHash` is the sha256 of the embedded `internal/plandata` files (V read), and the config hash covers the whole `Config` JSON (knobs, layers, that tables hash). docs/process/didle-0.1.8-plan.md line 52 (V read): the hash "covers 96 of 247 embedded data files and no Go" (cfgscope). So:

| Change | Moves the config hash? | Why |
|---|---|---|
| Go in `internal/task`, `internal/boss`, `internal/saves`, `cmd/d2bot` | No (S) | Go is outside the hash; it moves the report-only ship digest (`effcfg --digest`, docs/process/ship-digest.md) |
| `data/questboard/act4.json` | Not by the cfgscope statement (S, U: I did not run `effcfg`) | questboard is embedded by `data/questboard/embed.go`, not by `internal/plandata`; confirm with the command below |
| Any file under `internal/plandata/` (plan tables, `actgates.json`, `boss_levels.go` data) | **Yes** | tables hash |
| A new or changed knob (a `group.key`) | **Yes** | the knob list is part of `Config` |

None of the three fixes below needs a plandata file or a knob if built as written. **Check on each branch** (clean environment, cfgscope: the hash reads `D2BOT_RUN`): `env -u D2BOT_RUN go run ./cmd/effcfg --app --check` must still print `bfaf8094fdc6`. If it prints anything else, the card stops and says which file moved it. Evidence bound to `bfaf8094fdc6` (G1 to G8) is then not invalidated by the configuration, but the shipped diff must still be listed (bind by diff, docs/process/didle-promote-rc-to-stable.md).

## 2. A4-1: click the Harrogath portal after Tyrael's talk

**What is wrong (V read, this tree):** `act4HopNodes` (`internal/task/act4.go:156-164`) returns one node, `StepTalk(.. "Travel to Harrogath", NPCTyrael, "harrogath", done, ready)`, with `done = w.Act >= 5`. After the talk nothing runs. `quest.ObjHarrogath` (566, `internal/quest/act4.go:41`) has no user; `objSpecs` in `cmd/d2bot/objects.go:85-113` has no row for it. The legacy hop table `internal/quest/hops.go:63-73` (`A4->A5 Tyrael`) also stops at `KPick` then `KWaitArea`. The test fake sidesteps the gap: `act45Game.Talk` (`internal/task/act45_test.go:155-160`) sets `Act = 5` the moment the talk happens, so `TestAct4Campaign*` never saw it.

**Smallest correct change:**

| File | Function | Change |
|---|---|---|
| `internal/task/act4.go` | `act4HopNodes` | Keep the talk node. Add a second node `StepInteract(id(q,"portal"), "Enter the Harrogath portal", "Harrogath portal", done, ready2)` with `ready2 = ready(w) && w.InTown` (the Fortress is the act town, `world.go` `InTown`), `req(..., id(q,"tyrael"))`, and `Evidence = done` as the talk node has. Same shape as the Act 3 portal (`act3HopNodes`, `internal/task/act3.go:253-264`), which already uses `StepInteract(.., "red portal", ..)`. |
| `internal/task/act4.go` | the doc comment above `act4HopNodes` | Replace "the row text and whether it is a dialog row or a town portal object (566) are U" with the decomp69 reading (V read game.exe `5b4670`, `5b45e0`, `5b5880`). |
| `cmd/d2bot/objects.go` | `objSpecs` | One row: `"Harrogath portal": {quest.ObjHarrogath, objLeave, ""}`. `objLeave` already waits for the area to change (8 s, `objects.go:190-195`) and reports "the click did not change the area" otherwise. No class or skill literal: it is an object class from `internal/quest`. |
| `internal/quest/hops.go` | `Hops` row `A4->A5 Tyrael` | Insert `{Kind: KUseObject, Obj: ObjHarrogath, Area: AreaFortress, Tag: "V read game.exe 5b5880"}` between `KPick` and `KWaitArea`, so the legacy hop and the task hop agree. |

**Data vs code:** all code. No data file. The object name is a string literal shared by the node and the adapter row; add it as a constant next to `ForgePlaceObject` in `internal/bot/task.go:914-918` only if a second user appears (not now).

**Fallback if the click does not enter it (U, decomp69 Q10 says `OperateRange` 0):** a second `objKind`, `objWalkIn` (walk onto the object's cell, then wait for the area change), chosen for 566 only. Do not build it speculatively; build it in the card that sees the live failure (section 4, run 1).

**Offline proof, named tests:**

- `internal/task/act45_test.go`: change the fake so `Talk(.., NPCTyrael, "harrogath")` only records `portalOpen = true` (and keeps the "hopped before Diablo" violation), and `Interact("Harrogath portal")` requires `portalOpen && InTown` and then sets `Act = 5`, `at(Harrogath)`. Tests (both names new): `TestAct4HopClicksTheHarrogathPortal` (NormalAct4 with the fake as is: the log must show `talk:Tyrael:harrogath` then `interact:Harrogath portal`, ending in Harrogath; fails on today's code, which stalls in the Fortress) and `TestAct4HopPortalClickWithoutTalkIsRefused` (the fake returns KindNotFound if the portal was never opened, the node must not report done). Existing `TestAct4RestartAtEveryNode` then covers restart between the talk and the click for free.
- `cmd/d2bot/objects_room_test.go`: `TestObjSpecsHarrogathPortalIsALeave` (the row exists, class 566, kind `objLeave`), following the pattern of the neighbouring spec tests.
- `internal/quest/act45_test.go` (or `hops` test): `TestHopA4A5ClicksObject566`: the hop's step list has `KUseObject` 566 before `KWaitArea`.
- **Paladin and Sorceress:** the hop nodes carry no class data and `task.World` has no class field (only the `Caster bool` trait, `internal/task/world.go:125`), so the build-flexibility two-build rule is met by running `TestAct4HopClicksTheHarrogathPortal` as a two-row table with `Caster` false (Paladin trait) and true (Sorceress trait) through the campaign. Say in the card result that nothing here is build-specific.

**Hash:** none (S). No plandata, no knob.

**Live proof (section 4, run 1):** one Fortress hero after the Diablo word is set.

## 3. A4-2 and A4-3

### 3.1 A4-2: swap quest words 26 and 27

**What is wrong (V read, today):** `internal/saves/progress.go:68-69` has `{"hellforge", .., 26}` and `{"terrors_end", .., 27}`. decomp69 B2 (V read of game.exe `5b5535`, `5b4d20`, `5b5c44`, `5b5d34`, `5b5880`; S d2d `kQuest` 0x19..0x1b): word 26 is Terror's End, 27 the Hellforge, 28 the Act 5 gate.

**Smallest correct change:** swap the two numbers in that table. `Done` is `w&(QRewardGranted|QCompletedEarly) != 0` (`progress.go:217`, V read), and the Diablo kill sets bits 13 and 0 of word 26 (decomp69 Q9), so a Diablo-only kill then reads `terrors_end` Done, which is what `hops.go:65` (`Pre`) and `dialog.go:114` (the Tyrael row condition) already want. Which of bit 13 and bit 0 is `QCompletedEarly` versus `QRewardGranted` is not in the lines I read (U): check in `saves.go` before the test is written, because the Hellforge strike sets bits 13 and 1 and Cain's reward line bit 0 (decomp69 Q12, U1), so "hellforge Done" after the strike alone depends on that mapping.

| File | Consumer | Action |
|---|---|---|
| `internal/saves/progress.go:68-69` | the table | swap 26 and 27 |
| `internal/saves/saves_test.go` | `TestProgress` builds quest words by number (`setQ(h, 0, 40, ..)`) | add `TestAct4QuestWordsFollowGameExe`: set word 26 = 0x2001 and read `terrors_end` Done and `hellforge` not Done; set word 27 = 0x2002 and read the opposite. Keep the quest id strings, so `internal/task/act4.go:22-26`, `cmd/d2bot/task.go:56-57`, `internal/quest/*` need no edit |
| `internal/cheat/save_progress.go:224-229` | the cheat sets `izual`, `hellforge`, `terrors_end`, `act5_intro` by id for a tab V start | no code edit (it goes by id); re-read after the swap that the bits written are still the intended ones (V live 2026-10-29 note says all four were needed; that experiment wrote by number under the swapped table, so it says "both words" and stays true either way) |
| `docs/saves.md:32-33` | rows "Act IV words 26-27" and "Act V tab only once Terror's End (word 27)" | rewrite after the live read (owner of the doc, not this card, if it is outside the card's `owns:`) |
| `internal/watch/testdata/quests/*.json`, `internal/questboard`, `internal/bot/questboard_test.go:159` | fixtures name `terrors_end`/`hellforge` by id | run their package tests; edit a fixture only if one stores a raw word number (U: I did not open them) |

**Order inside the card:** first the read-only live check (section 4, run 0), because the swap contradicts `docs/saves.md:33` (V live). If the read agrees with decomp69, swap; if it agrees with the old row, stop and open a decomp card, do not swap.

**Two-class test:** the table is class-free. `TestAct4QuestWordsFollowGameExe` runs on a Paladin and a Sorceress save fixture built by the existing `build(..)` helper (the `Expansion` and class byte are the only difference); say "not build-specific" in the result.

**Hash:** none (S). Go table.

### 3.2 A4-3: a seal boss left alive must not end in a 30 s Diablo poll

**What is wrong (V read, today):** in `OpenSeals` (`internal/boss/seals.go`): a boss that `killSealBoss` times out on is pushed to `stubborn` (lines 258-263), retried once at the end (lines 286-301), and on a second `ErrTimeout` is appended to `res.Unkilled` with the comment "Diablo only needs the seals, so a boss that stays alive is not fatal" (line 286). A boss that is "not seen" (`killed == false, err == nil`) is only a note. Then the code polls `o.DiabloWait` (30 s) for Diablo and returns `ErrBossNotFound`. decomp69 Q8 (V read, six functions): Diablo is released when all five seals are open **and** `state+0x48 == 3` counted non-Diablo deaths; the comment is therefore false under the rule. That the three counted deaths are the three seal bosses is I (decomp69 Q7: delivery of the deaths to the record not read).

**Smallest correct change (no knob):**

| File | Function | Change |
|---|---|---|
| `internal/boss/seals.go` | `OpenSeals`, the retry loop at 286-301 | Turn the single retry into up to `SealOpts.RetryRounds` rounds (new field, default 3 in `withDefaults`, a struct default and not a knob, so no hash change) over the groups whose boss is not confirmed dead. A boss counts as confirmed dead only when `killSealBoss` saw it with `!Alive()`; "not seen" stays unconfirmed after the 12 s wait. Each round walks the group's path (`walk(path)`), which already calls `ClearAround`, so an unseen boss is found by the sweep. |
| `internal/boss/seals.go` | after the rounds | If a boss is still unconfirmed, return a new typed error `ErrSealBossAlive` that names the boss (like `ErrSealStuck` at line 134), without the 30 s poll. The caller's retry resumes mid-sequence: seals already open are skipped (`ObjectMode != 0`, lines 235-243), so a re-entry only re-walks the arm. |
| `internal/boss/seals.go` | `openSeal` (A4-5, folded in) | When `ObjectMode` stays 0 after `UseObject` (V read rule: no free flash spot means the seal stays shut, decomp69 Q6), run `a.ClearAround(ctx, at, o.ClearRadius, o.ClearBudget)` before the next try. And `sealPos` (lines 356-362): when a probe preset is missing, record a Note and return an error for that seal rather than clicking the path's last node, 31 to 39 subtiles away (decomp69 B6); the d2d backend always lists presets (`internal/d2dworld/world.go:367`, per decomp69), so this only changes the offline/other-backend path. |
| `internal/boss/act4.go` | `RunDiablo` | Map `ErrSealBossAlive` to the existing retryable class so the quest step re-enters. Not read: the exact mapping function (U); find where `ErrSealStuck` is classified (`task.Classify`) and add the new error beside it. |

**Data vs code:** code. Build-flexibility: nothing here names a class or skill; the seal groups are data already (`SealGroups`, `Layout`); the boss match comes from `g.Unique`/`g.Boss`. The Diablo kill itself still goes through the class combat profile.

**Offline proof, named tests (`internal/boss/act4_test.go`, using `objFake`/`newObjFake`):**

- `TestOpenSealsBossSurvivesFirstRetryIsRetriedUntilDead`: script a boss that dies only on the third round; expect `Diablo` found, `res.Unkilled` empty, one extra walk per round in the log. Fails today (ends after one retry).
- `TestOpenSealsBossNeverDiesReturnsSealBossAlive`: the boss never dies; expect `errors.Is(err, ErrSealBossAlive)` and, with the fake clock, **no** 30 s `DiabloWait` consumed (assert the clock advance is below `DiabloWait`). Today it returns `ErrBossNotFound` after the poll.
- `TestOpenSealsBossNotSeenIsNotConfirmed`: `killSealBoss` returns not-seen; expect the sweep round to run.
- `TestOpenSealClearsAroundBeforeRetry` (A4-5): `UseObject` leaves mode 0 on the first call; the log must show `ClearAround` between the two clicks.
- Two builds: `TestRunDiabloFloorAndCapability` already parameterizes on `Caster`; add the new tests as a two-row table `Caster` false and true (Paladin trait, Sorceress trait), because the kill budget path differs only by trait.
- Existing tests that must still pass: `TestOpenSealsStuckSeal`, `TestOpenSealsDiabloNeverSpawns`, `TestOpenSealsResumesAndSkipsOpenGroups`, `TestOpenSealsDeathAborts`.

**Hash:** none (S): no plandata file, no knob. If the card wants the round count tunable it becomes a knob and **does** change the hash: do not.

## 4. Live proof (what, on which instance, how long)

Nothing below was run. Lab rules: hidden instances only (i1..i5), one character, no writes after the start of a measured run (AGENTS.private.md). Worker-host night window 23:00 to 07:00 EST for heavy runs.

**Earned snapshot.** The earned-snapshot inventory (`docs/probes/earned-snapshots-2026-12-08.md`, V read of its title and the earnedsnap card) covers "before Andariel"; I found no Act 4 earned snapshot in `docs/`, `data/seeds` or the proving-ground status table (U: a negative from grep, not a listing of the corpus). The only Act 4 rows in `docs/process/proving-ground-status.md` are `drill.act4.hellforge` and `drill.act4.izual` for Paladin and Sorceress, all tagged CHEATED and RED. So:

| Run | Proves | Character and instance | Seed | Setup | Length | Label |
|---|---|---|---|---|---|---|
| 0 | the word order (A4-2) | any existing Act 4 hero, read only: `debug quest list` before and after a Diablo kill | any | none (no writes) | 10 min | mechanics, not a gate |
| 1 | the portal click (A4-1) and the hop end to end | a throwaway Paladin, then a Sorceress, on one hidden instance each (the Proving Ground default for the drill rows; pick by `tools/instances.conf`) | 11 (the seed of the existing act4 drill rows) | CHEATED setup: word 26 = Diablo done, standing in the Fortress, listed in `docs/probes/test-characters.md` as CHEATED | 5 min each | mechanics only; never evidence of play |
| 2 | the seal-boss rule (A4-3) and Q7 | same two heroes, Chaos Sanctuary start (clvl 30+, gear gate) | 11 and one more | CHEATED setup; leave one seal boss alive on purpose (stop the bot's kill) to see no Diablo, then kill it | 25 min each, background job | mechanics only |
| 3 | the whole Act 4 earned | an earned hero that reaches Act 4 (no such save exists yet) | registered seed | zero writes after start | a full earned run | the only run that can be Verified or Earned |

Gate wording for the cards: runs 1 and 2 close a mechanics question; the earned label needs run 3 and its own card (not in this plan). Every record carries `writes after start: N` and N must be 0 for run 3.

## 5. Every Act 4 item in decomp69 that is only S/U, and needs an emulator run before anyone codes it

The V run/V read items (reachability on 24 of 24 seeds, seal layouts over 40 seeds, release rule, portal creation, forge procedure in game.exe) are excluded: those are ready. What follows is the rest, with the smallest run that settles it. "Emulator" = the `tools/emu` harness of decomp69 (section 8 there); "drill" = decomp69 section 5.

| # | Item (decomp69 ref) | Tag | Run before coding | Blocks |
|---|---|---|---|---|
| E1 | Does a click on object 566 enter it? `Selectable0` 0, `OperateRange` 0, "what makes it enterable ... is not read" (Q10) | U | emulator: the operate rig `objects_mode_operate.py` extended to `FUN_005b5880` with the object in the state `FUN_005b45e0` leaves it; or drill U2 | the choice between `objLeave` and a walk-in in A4-1 |
| E2 | How the three seal boss deaths reach the kill counter `+0x48` (Q7, section 7); only the delivery is U | U (rule V read) | emulator: run `FUN_00545c30`/`FUN_0054e600` for the superunique creation and watch the record's death slot; or drill U4 | whether "mandatory boss" in A4-3 is exactly right or must count any three non-Diablo deaths |
| E3 | Seal operate functions were read, not run: the free-spot search, the flash object, the 27-frame boss spawn (Q6, section 7) | V read only | a D3 rig (decomp69 D3: hooked callees, byte-compare against d2d, start at the dispatch `FUN_00584420`) | A4-3's "crowd on the spot" retry design (A4-5) |
| E4 | Whether the quest word is bit 13 or bit 0 for "Done" in our reader versus the forge's bits 13+1 (B2 text) | U (our `QCompletedEarly`/`QRewardGranted` bit mapping not read) | read `saves.go` constants, then drill U1 | the Hellforge `Done` reading after A4-2 |
| E5 | The older live row "Act V tab needs word 27" (docs/saves.md:33) against game.exe's word 26 | V live vs V read: they conflict | drill U1 / run 0 | A4-2 itself |
| E6 | Hellforge: what `FUN_00558110` skips with `FUN_00628250 == 1`, whether `FUN_0063bef0` is the right hand only (D4); the forge ignores clicks in mode 1 and counts three blows (B4) | V read, I | D4 rig, then drill U7 | A4-4 (Cain card) and the 4-click loop `objSmash` |
| E7 | Diablo's think: 72 of 3,000 differ (D5); skills Hose, Wall, Run, Prison never run in game.exe (Q13, section 7) | S, U | `a4_replay.sh` per the monster-fidelity doc | A4-6 (fire-wall feed) tuning |
| E8 | Fire Wall's hazard shape and damage in Hell, and Finger Mage lightning-immune melee ban numbers (B5, B8) | S | emulator monster-skill run for class 243 and `fingermage3` | A4-6 and the Normal-versus-Hell ban rule |
| E9 | Izual's stand points when the preset does not reach the bot (B10); the Act 2 chest presets did not stream before the room did | V run (range), U (visibility) | one live read of presets on arrival in 105 | none today; only a card if a run misses |
| E10 | Seal packs' real cost (static collision only, no doors or monsters: sections 0.1 and 7) | U | emulator with monsters, or live | Normal gates (clvl 30) in B11 |
| E11 | The "bridge pocket" 107 to 106 of `internal/nav/transitions/act4.json` is not reproduced by decomp69 (section 7) | U | decide: re-run the flood fill from the warp tile's own cell | nav table, not the three fixes |
| E12 | `diff_drlg.py` five-kinds-in-one-process artifact (D2) | U | run one kind per process (decomp69 already did) | none |
| E13 | Classic-only 90 s warp and 94 s close in LoD (D6) | V read, out of scope | none (the bot runs LoD) | none |
| E14 | Cain's lines 679 and 680 for the Soulstone and the reward (B4) | V read of rules; the dialog row text is U | drill U7 | A4-4 |

## 6. Ordered card list

Sizes follow docs/agents/rules-short.md: S about 100 lines of Go plus tests (under 60 minutes), M about 250, L about 400. Everything runs after the riskreg doc and decomp69 are on main. No card touches `plandata` or adds a knob; each card's definition of done includes `env -u D2BOT_RUN go run ./cmd/effcfg --app --check` printing `bfaf8094fdc6`.

| # | Card | Owns (proposed) | Size | Needs first | Notes |
|---|---|---|---|---|---|
| 1 | `a4words-read`: live read of words 26 to 28 (run 0) | `docs/probes/a4words-*.md` | S, 10 min lab | none | settles E4 and E5; written result decides card 2 |
| 2 | `a4words`: swap 26/27 and the bit-mapping test (A4-2) | `internal/saves/progress.go`, `internal/saves/saves_test.go`, `docs/saves.md` rows 32-33 | S | card 1 says swap | the doc rows need the doc owner's `owns:` |
| 3 | `a4portal`: node, adapter row, hop row, fake and three tests (A4-1) | `internal/task/act4.go`, `internal/task/act45_test.go`, `cmd/d2bot/objects.go`, `cmd/d2bot/objects_room_test.go`, `internal/quest/hops.go` and its test | M | none for the code; E1 only if the click fails | offline, mergeable alone |
| 4 | `a4portal-live`: run 1 for Paladin and Sorceress | `docs/probes/a4portal-*.md` | S, lab 2 x 5 min | card 3 on main | a failure here opens the walk-in variant as card 3b (S) |
| 5 | `a4seals`: mandatory seal boss, `ErrSealBossAlive`, clear before retry, no last-node fallback (A4-3, A4-5) | `internal/boss/seals.go`, `internal/boss/act4.go`, `internal/boss/act4_test.go`, the error classifier | M | none for the code | offline, mergeable alone |
| 6 | `a4seals-live`: run 2 and drill U4 | `docs/probes/a4seals-*.md` | M, lab 2 x 25 min in the night window | card 5 on main | settles E2 and E3 for good; a surprise opens a decomp card |
| 7 | `a4cain` (A4-4, optional, WASTES once card 2 lands): Cain Soulstone and reward lines | `internal/task/act4.go` `hellforgeNodes`, `internal/talk`, `internal/bot/task.go` | M | E6, E14 (drill U7) | after cards 3 to 6; not on the path to Act 5 |
| 8 | `a4firewall` (A4-6): feed `FireWall` danger to the boss adapter | `cmd/d2bot/boss.go`, `internal/boss/act4.go` | M | E7, E8 | wastes only |
| 9 | `a4earned`: the first full earned Act 4 run (run 3) | probes doc | L, long | cards 2, 3, 5 on main | the only card that can produce an Earned label |

Order rationale: 1 then 2 (cheap, removes a contradiction in a V live row); 3 and 5 are independent and may run in parallel after card 2 if their `owns:` do not overlap (they do not); 4 and 6 are the lab cards and want the night window; 7 to 9 are after the three certain stops are closed.

## 7. What I could not confirm

- Whether a plain click on 566 enters it (E1); the plan has the fallback but no evidence for either.
- The `QCompletedEarly`/`QRewardGranted` bit mapping of our reader (E4): not read.
- The exact classifier that maps `ErrSealStuck` and `ErrBossNotFound` to a retry class (named only by pattern).
- Whether any fixture under `internal/watch/testdata/quests/` or `internal/questboard` stores raw word numbers (not opened).
- That `data/questboard/act4.json` is outside the hash: S from cfgscope text, not a run of `effcfg` (no Go toolchain run was done).
- That no Act 4 earned snapshot exists: grep negative, not a corpus listing.
- The riskreg branch is queued (#2742) but not on main: the register's rows are read from its worktree; the card ids above are proposals.
