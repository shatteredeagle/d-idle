# dx-labcut: moving the lab default binary to the scenario-runner line (prepared, NOT flipped)

> status: prepared 2026-12-22 (card dxlabcut, TASK-75136, plan item 16, gate D4 of [../research/devctl-exit-plan-2026-12-19.md](../research/devctl-exit-plan-2026-12-19.md)). NOT flipped: `d2d.current` was not moved or edited; no pair run, no game, no earned run. Tags: V = read from a command run on the worker host this day (named), S = shown by an existing record, U = unverified. Fork code is not in this repo (GPL); this file is the record. Inputs: dx-fkcmdfeed.md (branch `agent/fkcmdfeed`, not yet on main), [dx-fkjournal.md](dx-fkjournal.md), [dx-fkverbfiles.md](dx-fkverbfiles.md), [dx-fkline.md](dx-fkline.md), [dx-wirelive.md](dx-wirelive.md).

## 1. The "3 + 3" problem: cause found

The fkcmdfeed record had two checks that were not green on the candidate (`dx-cmdfeed` tip `ff1c0d9cd`) and were identical at its parent `dx-journal`: `tests/input_items_diff_d2d.py` with 3 differences of 19 steps, and the golden `input.txt` with 3 FAIL. They are two separate causes, both older than the card, neither an engine regression of the fork's commits.

### 1a. The item differential: a stale test, cause upstream commit `0fe32648f` (V)

Every run below: `python3 -I <fork>/wt-cmdfeed/tests/input_items_diff_d2d.py <d2d>`, `D2_MPQ_DIR` = the lab data dir, nice 19, through `tools/agentrun.sh dxlabcut`, one engine at a time (the script's own sessions).

| Binary (build, tip, sha256 prefix) | Line state | Differences of 19 |
|---|---|---|
| `bin/d2d.current` = `d2d.line20261209-e882f88b-linuxbuild` (`a176430d`) | the shipped lab default | **0** |
| `bin/d2d.didle-rebase-20261221-94f590c9-linuxbuild` | rebase on upstream main, tip `94f590c99` (its own tree has the newer script) | 3 |
| `build-line-20261219` (tip `16d447f33`, `44eef49a`) | the line tip | 3 |
| `build-verbfiles` (`b4e94518a`) | dx-verbfiles | 3 |
| `build-journal` (`eaf4dd564`) | dx-journal | 3 |
| `build-cmdfeed` (`ff1c0d9cd`, `77c08e02`) | the candidate | 3 |

So the first binary where it appears is the line tip build `16d447f33` (the scenario-runner line after upstream's `564b44792`); the shipped `e882f88b` build is clean. The three differences are always the same: `gold deposit 300 (pointer path)`, `gold refusal: more than carried` and `move pack to stash 2,2`, each in `dump_player`, `dump_stats` and `gold`.

Cause (V read + V run): upstream commit `0fe32648f` (2026-12-19, "stash: the deposit box opens with all the gold carried (0x454150)", `gold_box_starts_full(mode)` true for mode 3) is an ancestor of `16d447f33` and not of `e882f88b` (V, `git merge-base --is-ancestor` in the fork checkout). The script's pointer path clicks the carried-gold coin and types `300`; with the box now pre-filled with all carried gold the text is appended to it (the click path deposits a different amount than the message path), so the carried/bank gold differs; the next step (the refusal) and the stash move are judged on the same gold digest and inherit it. The fork's rebase branch already fixed the test: commit `a29d5df66` adds ten `key Backspace` before the text ("the box opens holding all the carried gold (upstream 0fe32648f)"; also on the same line, `e3b366a32` made the input_verbs2 script need an NPC menu dismissal). That commit is on `didle/rebase-20261221` only, not on the `dx-*` chain.

Proof (V run): the same script with that one line (`a29d5df66`, copied from the rebase tree) run on `build-cmdfeed` and on `build-line-20261219`: **`steps: 19  differences: 0`** for both. So the verdict of fkcmdfeed AC2 becomes 0 differences once the script has the Backspace line; the engine and the feeder are equal to the click path.

Consequence: the two earlier "3 = 3" results were the test, not the engines. The fix belongs in the fork's `tests/` (one line, `a29d5df66` already exists); a `proposed-input_items_diff-backspace.patch` with the same line sits in the lab dir. U: other tests the same upstream commit may stale (`input_verbs2_diff_d2d.py`, fixed by the same commit; not run here).

### 1b. The golden `input.txt`: 3 FAIL, present on the shipped binary too (V)

`tools/d2ddet/wirecheck.sh`-equivalent (`d2ddet wirecheck -bin <d2d> -golden internal/d2dctl/testdata/wire -file input.txt`, `D2D_DATA` = the lab data dir) on: the shipped default (`a176430d`), the rebase binary, `build-line-20261219`, `build-verbfiles`, `build-journal`, `build-cmdfeed`: every run prints `input.txt: pass 14, FAIL 3, note 1, state 1, skip 59`, exit 1. The 3 FAIL are always `item reward-state` (the binary answers the usage list of `item`), `quest status` and `quest text` (`err unknown verb 'quest'`).

Cause (V): the golden file is ahead of the lab binary. `1f136abb4` (item reward-state) and `b5e2e924c` (quest verbs) are on the fork branches `didle/item-verbs` / `didle/quest-verbs` only: neither is an ancestor of `e882f88b`, `16d447f33`, `dx-cmdfeed` or `didle/rebase-20261221` (V, `git merge-base --is-ancestor`). So there is no "first binary where it appears": it appears on the shipped lab default, which is what `dx-wirelive.md` already recorded (14 / 3, S). Not a regression at any step.

What this means for AC1: "dxwirelive passes on the candidate" cannot be reached by any binary on the line today, the shipped one included. Options for the owner (U, decision): (a) judge AC1 as "no worse than the shipped default" (the same 3 here; the whole-set count in dx-fkline is 17 against 18, S), (b) merge the quest and reward-state verbs into the line first (a fork card), (c) mark those three blocks as not-on-this-line in the golden file (a bot-repo card, `internal/d2dctl/testdata/wire/input.txt`). This card does not choose.

## 2. Commands for lane-lab (not run; each needs the worker host)

Standing: one engine at a time, nice 19, `tools/agentrun.sh <agent> --ttl N --`, 1-minute load checked first (`labrun <worker host> -- top -bn2 -d1`), no `d2d.current` change.

AC1 (dxwirelive on the candidate), from a worktree of this repo on main, candidate = the line tip build that carries the verbs of the family (today `build-cmdfeed/apps/d2d/d2d`, sha256 `77c08e0269ca...`; pick the final line tip at flip time):

    labrun <worker host> -- tools/agentrun.sh dxlabcut --ttl 900 -- tools/d2ddet/wirecheck.sh <lab dir>/fork/build-cmdfeed/apps/d2d/d2d
    # compare with the shipped default, same command with no argument (default link); record both counts
    # fork's own tests (S, cite): dx-fkline.md (1035 of 1052 on 039748532), dx-fkcmdfeed.md (11 ctest names, 100 percent); re-run the item differential with the Backspace line:
    D2_MPQ_DIR=<lab data dir> nice -n 19 python3 -I <lab dir>/fork/wt-didle-rebase-20261221/tests/input_items_diff_d2d.py <candidate>   # expect: steps: 19  differences: 0

AC2 (ten same-seed pairs, old against new, 12,000 ticks). The pair tool is `tools/d2ddet/pair.sh` (commands-only verdict, `FULL=1` prints the full `d2ddet compare`), with the d2ddetfloor rules (TASK-75114: a journal with no command or a strict prefix of the other is REFUSED, exit 3). It runs one binary twice; an old-against-new comparison is two sets with the same seed and the same bot binary, one per `D2D_BIN`, then `pair.sh --compare`. In the det dir on the worker host (`<lab dir>/det`, bot built by `tools/d2ddet/build.sh`):

    for S in <ten held-out seeds>; do
      D2D_BIN=<old> ./pair.sh old-$S d2bot.det $S 12000 20m 1     # one journal: the old binary
      D2D_BIN=<new> ./pair.sh new-$S d2bot.det $S 12000 20m 1
      ./pair.sh --compare old-$S-A.jnl new-$S-A.jnl               # commands only; exit 0 same, 1 differs, 3 refused
      FULL=1 ./pair.sh --compare old-$S-A.jnl new-$S-A.jnl        # full journal incl. reply digests, to classify a difference
    done

Seeds: the ten held-out seeds of the release rule are named in `data/seeds/heldout.json` (`release_rule`, 10 seeds per class; U: this card needs seeds that are not spent for tuning: take the file's list, do not invent). Old = the shipped default build (`d2d.line20261209-e882f88b-linuxbuild`), new = the candidate. Same-binary determinism has to be shown first (a pair of the old with itself must be exit 0, S: dx-fkjournal / d2ddetfloor); a difference between old and new is classified into (i) the expected hash-column change (the statehash members upstream `564b44792` added, commit `16d447f33`; a reply digest or `hash` read differs, commands do not), (ii) an engine change from upstream (the rebase window `e882f88b..16d447f33` is 3602 commits; `0fe32648f`, `e3b366a32` already named above change the pointer flow and the NPC greeting), (iii) unexplained. Any unexplained blocks the flip. U: the card says "dump columns"; there is no verb named so in `pair.sh`, the closest are the journal's reply columns under `FULL=1`; the lab lane decides the column set and records it.

AC3 (the flip, at a paired-batch boundary, nothing running on the lab binary):

    # dry run, prints the rollback and changes nothing (tools/night.sh in the bot repo; NIGHT_ENGINE names the build in bin/)
    NIGHT_ENGINE=<new build name under bin/> tools/night.sh flip --dry
    # the flip (owner's go), then the rollback is one line from <lab dir>/fork/bin:
    NIGHT_ENGINE=<new build name> tools/night.sh flip --go
    ln -sfn d2d.line20261209-e882f88b-linuxbuild <lab dir>/fork/bin/d2d.current     # rollback (V: today's link target)

The candidate must first be installed as `bin/d2d.<name>-linuxbuild` plus its `.txt` (sha256, tip) like the others in that directory (U: not done; the cmdfeed build lives in `build-cmdfeed` only). The old build stays beside it.

AC4: nothing earned or gated runs on the new binary under this card; `release/fork-pins.json` (the product pin) is not touched.

## 3. NOT flipped (V)

`readlink <lab dir>/fork/bin/d2d.current` at write time: `d2d.line20261209-e882f88b-linuxbuild`. This card moved nothing: ACs 1 to 3 stay open (AC1 unreachable in its letter, see 1b), AC4 is true by construction. Card state: partial; reason: the pair run needs a night window, the owner's D4 confirmation and a decision on 1b.

## 4. Record of this run
Binaries and runs of section 1 were made on the worker host through `tools/agentrun.sh dxlabcut`; the fork checkout was read only (no commit, no branch move, no `bin/` change); the 1-minute load was 40 to 48 during the runs (differentials only, no build). Not run: the full wire set, any pair, any scenario digest, a build.

## Clean candidate build (2026-12-22, card dxlabcut3)

The earlier `build-cmdfeed` binary carried a dirty stamp (banner `geaf4dd564-dirty`, stamped at configure time), so it is **superseded, no evidence**: nothing measured on it counts. Its sha256 is `77c08e0269ca074edb4953623eed79cd38a24414b4e60a3f0c67accd922a58b5` (`bin/d2d.cmdfeed-ff1c0d9c-linuxbuild`, kept untouched).

Clean rebuild (V run, worker host): worktree `wt-cmdfeed` clean at `ff1c0d9cd` (`dx-cmdfeed`); new dir `build-cmdfeed-clean`, Release, `D2D_CHECK_HEADERS=OFF`, `D2D_WERROR=OFF` (the first configure left Werror on and GCC 16 stopped on `ui.cpp`; the old cache had it off), target `d2d` only. `d2d --help` prints `d2d v0.18.0-gff1c0d9cd`, `Git hash: ff1c0d9cd`, `Branch: dx-cmdfeed`, no `-dirty`.

| Binary | sha256 |
|---|---|
| clean candidate `bin/d2d.cmdfeed-ff1c0d9c-clean-linuxbuild` | `a04d14a4dd952f7e61ae8e014e20777af34bc10339f490f095aa12357ab2d081` |
| shipped default `bin/d2d.line20261209-e882f88b-linuxbuild` | `a176430d25274ac4c25e217487b42dc084632654c10d268bfd80c5e6947d294a` |

Smoke (V run, `tools/d2ddet/wirecheck.sh`, exit 1 for both): candidate 17 blocks differ, shipped default 18. Failing blocks, candidate: input.txt `reward-state`, `quest-status`, `quest-text`; lockstep.txt `lockstep-on`, `events-since-0`, `step-free-running`; reads.txt `items`, `debug-players`, `debug-presets`, `debug-objectlist`, `debug-grid`, `debug-itemat-missing`, `debug-states`, `debug-passives`; vault.txt `item-decode`, `item-price`, `item-price-npc`. The shipped default fails the same blocks plus `hash` (lockstep.txt), and `events-since-0` fails there as an unknown verb instead of a field count. The golden files are ahead of both lab binaries (see the cause above), so these are not regressions of the candidate.

## Known property: same-binary pair.sh runs diverge (V, lane-lab 2026-12-22)
Old against old on the shipped default (`d2d.line20261209-e882f88b-linuxbuild`, seed 101, 12000 ticks, two serial runs under load 20 to 35): commands-only DIFFERENT at command index 2430; FULL=1 DIVERGE at record 73 (tick 15, `state` reply 6bbc563226a3 against 993f9dade566, the reply differs for the same command); journals 66781 and 64881 lines. The same symptom was recorded for the earlier determinism run of 2026-12-17 (record 73, tick 15). Cause U (load or wall clock, the d2bot.det start-up, or the shipped line itself). Consequence: AC2 is based on the scripted scenario-runner arms, not on pair.sh pairs; the cause is a separate lab card (diagnosis: quiet-box run of 100 ticks, then the field that differs). Output: ~/.cache/dxlabcut-ac2/oo-101.out. Likely explanation (tag I, docs/probes/detfloor73-plan.md): that pair ran a stale bot (a5c3489) that predates the `sfx=`/`music_old=` state masks (d4f031475f, c11b337751), so 5998 of 6010 `state` reads differ; the journals hold digests only, so the field is unnamed (U). Lane-lab re-runs R1 with a post-mask bot.

## Flip (2026-12-22)
Flipped 23:06 EST by `NIGHT_ENGINE=d2d.cmdfeed-ff1c0d9c-clean-linuxbuild tools/night.sh flip --go` (no refusal, no `--force`). `bin/d2d.current` now points at `d2d.cmdfeed-ff1c0d9c-clean-linuxbuild` (sha256 `a04d14a4dd952f7e...`, V); the old `d2d.line20261209-e882f88b-linuxbuild` stays beside it. Before the swap: 36 of 36 running arms named the pin in `PG_D2D_BIN`, none was started through `d2d.current`; 8 orphans started through the link (old wirecheck and castdiff runs, parent 1, up 10 to 23 h) hold the old file open and were left alone. After: `wirecheck.sh` on the link path exit 0 (V). Roll back: `in the fork `bin/` directory: ln -sfn d2d.line20261209-e882f88b-linuxbuild d2d.current`. The product pin does not move.

## AC2 scenario-runner arms (2026-12-22, lane dxlabsr)

All V by the commands below, worker host, nice 19, through `tools/agentrun.sh dxlabsr`. Fork checkout read only (no branch, no `bin/` change, `d2d.current` untouched).

Binaries:
- NEW = the clean candidate, fork `dx-cmdfeed` `ff1c0d9cd`: `bin/d2d.cmdfeed-ff1c0d9c-clean-linuxbuild` (sha256 `a04d14a4...`, same as `build-cmdfeed-clean/apps/d2d/d2d`; banner `Git hash: ff1c0d9cd`). `scenario-run` was a separate target and not yet built there: `ninja -C build-cmdfeed-clean -j4 scenario-run` (nice 19, 1-min load 29 at start), result `build-cmdfeed-clean/tools/scenario-run/scenario-run` (sha256 `a04d...` is the d2d; the runner's own prefix is `60613234`).
- OLD = `build-line-20261219/tools/scenario-run/scenario-run` (sha256 prefix `89ef73a9`). Its banner says `039748532`, not `16d447f33`: the stamp is taken at configure time and is stale. The content is the `16d447f33` state: its `statehash.cpp.o` is byte-identical (sha256 `b8ba14de33...`, size 242576) to the one in `build-journal`, `build-verbfiles` and the new `build-cmdfeed-clean`, and the object was built 11:11:07, 27 s before commit `16d447f33` (the fkhash8 statehash change, which `039748532..16d447f33` adds). So OLD and NEW hash the same members (V, cmp of objects). The banner mismatch is a note for the record, not a difference in the code under test.
- Extra reference arm (not the AC arm) = `build-line-old` (older line build, statehash object 247128 bytes, built 09:28, tip not recorded here, U): a build from before fkhash8, to show the hash-column change is visible when it is there.

Scenarios (8; data `D2_MPQ_DIR` = the lab data dir; files under the lab dir `sr-work/`): `p5-out/p5a.json`, `p5-out/p5b.json`, `p5-out/p5a_seed4.json` (sr-p5 proof), `gate2-scn/mb-missile.json`, `gate2-scn/mb-bow.json`, `gate-out/x-dc-andariel.json`, `gate-scn/mb-andariel.json`, `gate-scn/mb-bosses.json`.

Command (per scenario, binary, repeat 1 and 2; script `run.sh` in the agent's cache dir):

    D2_MPQ_DIR=<lab data dir> nice -n 19 <scenario-run> <scenario.json> --events <k>.<old|new>.<1|2>.ev > <k>.<old|new>.<1|2>.raw
    grep -E '^(H |events |done )' <raw> > <out>      # the H lines (tick, fnv, sha256, rounded, monsters), the events digest, done tick; the raw file also has timestamps

Comparisons: `cmp` of the `.ev` files and of the filtered `.out` files; `sha256sum` of the `.ev`.

Results (V; all 32 runs exit 0):

| scenario | ticks | H lines | event lines | events sha256 prefix (old1 old2 new1 new2) | old1=old2 | new1=new2 | old=new (events, H lines) |
|---|---|---|---|---|---|---|---|
| p5a | 3300 | 132 | 51 | `6e638655` x4 | yes | yes | equal, 0 of 132 differ |
| p5b | 3300 | 132 | 70 | `e49b1e9e` x4 | yes | yes | equal, 0 of 132 |
| p5a_seed4 | 3300 | 132 | 37 | `c03f8122` x4 | yes | yes | equal, 0 of 132 |
| mb-missile | 3320 | 166 | 195 | `de8e7830` x4 | yes | yes | equal, 0 of 166 |
| mb-bow | 3320 | 166 | 212 | `e7fe0579` x4 | yes | yes | equal, 0 of 166 |
| x-dc-andariel | 1000 | 50 | 6 | `21b8b404` x4 | yes | yes | equal, 0 of 50 |
| mb-andariel | 600 | 30 | 44 | `ea3a201e` x4 | yes | yes | equal, 0 of 30 |
| mb-bosses | 600 | 30 | 47 | `ad4d89cb` x4 | yes | yes | equal, 0 of 30 |

The p5a and p5b event digests equal the ones recorded in sr-p5-proof.md (`6e638655...`, `e49b1e9e...`) (S, same values).

Classification of every difference:
- old against new (OLD = `16d447f33` content, NEW = `ff1c0d9cd`): none. Events files, H lines (all four columns), events digest and done tick are byte-equal for all 8 scenarios. Expected, because the candidate's commits over `16d447f33` (`b4e94518a` verbfiles, `eaf4dd564` journal, `ff1c0d9cd` cmdfeed) are fork-only files, and the statehash object is identical.
- new against new, old against old (repeat): none.
- Extra arm, pre-fkhash8 build against NEW: events files equal for 6 of 8 (p5a, p5b, p5a_seed4, mb-missile, x-dc-andariel, mb-andariel); every H line differs in the sha256 and rounded columns (132/132, 166/166, 50/50, 30/30; the first fnv column and monsters column are equal for the six) = the expected hash-column change of fkhash8 (`16d447f33`), class (i). `mb-bow` (215 against 212 event lines) and `mb-bosses` (46 against 47) differ in the events too, and there the first column differs as well: an engine difference between that older build and the line tip, class (ii) by construction (an older line build; not classified further, U, and not part of AC2 because OLD for AC2 is `16d447f33`). 
- Unexplained differences between OLD and NEW: none.

Limits (stated plainly): (1) the scenarios cover cast, hit, hurt, kill and missile events (see dx-fkjournal.md); the kinds miss, block, refuse are not shown to occur in these files (U, same gap as there). (2) These arms run the scenario runner, not the d2d verb path of the lab game (`pair.sh` is not used; see the known property above). (3) The old/new `d2d` binaries were not run; only their scenario-runner builds (same fork tree, same libraries). (4) `build-line-20261219` is a build whose banner hash is stale (see above); the statement "content is 16d447f33" rests on the object cmp and the build time, not on the banner.

AC2 reading: the scripted arms are equal old against new and new against new on 8 scenarios, with no unexplained difference. Whether this meets AC2 as the owner meant it (the ten pair runs were replaced by these arms) is the coordinator's decision; the AC box is not ticked here.

## AC1 after wirefix (card dxlabcut4, 2026-12-22)

Runs (V run, worker host, nice 19, one headless engine at a time, private HOME, no `bin/` change): `tools/d2ddet/wirecheck.sh <bin>` on the shipped default (exit 0, all blocks pass) and on the runner line tip build (`build-line-20261219`, 16d447f33), `dx-verbfiles`, `dx-journal` and the clean candidate `bin/d2d.cmdfeed-ff1c0d9c-clean-linuxbuild` (each exit 1, the SAME 3 FAIL blocks). The chain adds nothing; the difference is runner line against shipped line.

### What "line 7" of `items-recorded` is (V run)

`line 7` is the 8th payload line of the `items` reply, the golden expects a `[sst loc=.. ...]`/`[hp1 ...]` header there (the first potion). On the runner line the Short Staff of the fresh Sorceress has ONE MORE tooltip line, `  +50% Damage to Undead`, after `+1 to Fire Bolt (Sorceress Only)`, so line 7 is a tooltip line, not a header. Header lines are identical; only the tooltip of the starting wand or staff grows by one line. Raw replies of both binaries for Sorceress (class 4), Paladin (class 2) and Necromancer (class 1), seed 1, flags `--lab-verbs --read-combat --item-verbs --vault-verbs`, are kept off-repo in `~/.cache/dxlabcut-items/{shipped,candidate}-{sorc,pal,necro}.txt` (README there). Diff, all three heroes: Sorceress +1 line, Necromancer (Wand) +1 line, Paladin (Short Sword) no difference. Header field set `loc,slot,q,panel,id,size,at`: unchanged on all three, ids and positions equal.

### Cause (V read, git log)

Upstream commit `571b627a2` (Dec 20, "items: a blunt weapon's hover shows +50% Damage to Undead (FUN_004e48b0)", `components/game/items/item_text.cpp`): the line is added under the properties unless the item's own stat 122 is set; it follows game.exe's hover text. It is an ancestor of `didle/line-20261219` and `didle/rebase-20261221`, not of the shipped `e882f88bd` (V, `git merge-base --is-ancestor`, `git branch --contains`). So it is an engine change from upstream toward game.exe, not a wire regression. (Side note, V run: the candidate `state` line also gained `clock=` (devctl, `762219f65`, Dec 8) and its `radial_skill` is 0 where the shipped is -1 on a fresh hero; keyed reads ignore both, they are not among the failing blocks.)

### Parser verdict (V read, V run)

`internal/d2dctl/parse.go ParseItems` opens an item on a line that starts with `[` and ends with `]` and appends every other line to `Tooltip` (trimmed); it never matches tooltip text. The only consumers of `Tooltip` are `internal/d2dsrc/tooltips.go` (cached by item id, display text) and the d2bot tip display (`cmd/d2bot/d2dbackend.go`); no rule parses a mod line. A throwaway replay (not committed, deleted; the lane-bot unit test is the durable one) of the six raw replies: 7, 7, 8 items, 0 bad lines, all seven header keys present, shipped against candidate tooltip lines 16/17 (Sorceress), 16/17 (Necromancer), 20/20 (Paladin). `go test -p 1 ./internal/d2dctl`: ok. Verdict: the bot copes on all three heroes; the flip does not need a parser card.

Proposal for the owning lane (test text only, not applied): a table test in `internal/d2dctl` that reads the six files, calls `ParseItems` on the payload lines, and asserts for each: `len(bad)==0`, every header has the keys loc, slot, q, panel, id, size, at, equal item ids and codes between shipped and candidate, and `len(candidate.Tooltip) - len(shipped.Tooltip)` is 0 or 1 with the extra line equal to `+50% Damage to Undead`.

### Classification of the 3 FAIL blocks

| Block | Candidate answer | Class | Why |
|---|---|---|---|
| lockstep.txt `hash` | answers ok | expected | the verb exists only on the runner line (scenario runner P3, `dd14df49f`); the golden marks it [verb-absent] because it is true for the shipped binary only |
| lockstep.txt `events-since-0` | answers ok | expected | same family (`dd14df49f`, `dc9ebd242` journal events) |
| recorded.txt `items-recorded` | extra tooltip line | engine change from upstream (`571b627a2`) | grammar-only diff in the comparer; parser safe (above) |

No wire regression among the three.

### Proposed marker semantics (proposal text for a card to the owner of cmd/d2ddet and the golden files; not applied here)

- Rename the intent of `[verb-absent]` to `[verb-absent-on-shipped]`: the block expects `err unknown verb` on the shipped default and, when the binary answers ok, the check reports `note: verb present (runner line)` instead of FAIL. A binary that has the verb must still pass the block's own reply grammar only if the block also carries a recorded counterpart; otherwise it is a note.
- In `recorded.txt` add a `[line-reply]` note to `items-recorded`: "tooltip lines may carry one extra `+50% Damage to Undead` after the staff or wand properties on builds that contain upstream 571b627a2; compare the headers by key and the tooltip lines by count only (tooltip free text is not a golden)". In `sameGrammar` terms: a line that is not a header is checked for its leading-space shape, not for the golden line at the same index (today `gpay[i]` is compared with `lines[i]`, so an inserted line shifts all later lines).
- With both, the runner line passes wirecheck except the input.txt blocks of verbs that live only on fork branches (separate, section 1b).

### AC1 verdict

All 3 diffs are classified (2 expected, 1 engine change from upstream), no wire regression, parser safe on Sorceress, Paladin and Necromancer. AC1 is reworded in the card (no worse than the shipped default, every difference classified) and ticked. The flip stays safe from the wire and parser side; AC3 still needs the owner and the paired-batch boundary.
