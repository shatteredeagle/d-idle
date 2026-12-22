# dx-fkfollow2: dx-verbfiles wire check, test_mpq classified and fixed

> status: written 2026-12-22 (card fkfollow2, TASK-75440). Follows [dx-fkverbfiles.md](dx-fkverbfiles.md) (its unmet AC2 "wire unchanged"), [dx-fkline.md](dx-fkline.md) and [fork-rebase-20261221-tests.md](fork-rebase-20261221-tests.md). Tags: V verified by the run named, U unverified, S shown by an earlier doc. Fork code is not in this repo (GPL, docs/decisions.md). Verified by headless d2d runs and the unit test, not live (no game).

## 1. dxwirelive: dx-verbfiles against the line tip

Builds (V, `d2d --help` banner after `cmake .` re-ran the configure step so the baked hash is current; the old build dirs still said `ed3d39ff6` and `039748532`, the hashes of an older checkout, which is why they were rebuilt: target `d2d` only, `nice -n 19`, `-j4`, through `tools/agentrun.sh`; no file under `bin/` touched):

| build dir | banner hash | branch | binary sha256 |
|---|---|---|---|
| `build-verbfiles` | `b4e94518a` | `dx-verbfiles` | `baf2441eafdcc2f35f85736cb8057cec46f61db270afea856922bcd7d1adb3d6` |
| `build-line-20261219` | `16d447f33` | `didle/line-20261219` | `146616072d78d672b63d043394883b41f9878d1793adacf93efdc3f4e7050bf2` |

Command (V, one engine at a time, load under 35): `tools/d2ddet/wirecheck.sh <binary> -v`, output kept; both exit 1.

Result (V): **equal**. The two outputs (296 lines each, with `-v` so skipped blocks are listed, and the verb-map probe lines with the first reply line of every verb) are byte-identical after dropping the `binary:` line. Per file: input.txt pass 14, FAIL 3, note 1, state 1, skip 59; lockstep.txt pass 8, FAIL 3 (two files runs, 2 + 1), skip 1; reads.txt pass 34, FAIL 8, note 9, state 1, skip 7; vault.txt pass 6, FAIL 3, note 2, skip 49; verb map 115 answer, 6 unknown, 10 skipped. Failing blocks, the same 17 on both: `reward-state`, `quest-status`, `quest-text`, `lockstep-on`, `events-since-0`, `step-free-running`, `items`, `debug-players`, `debug-presets`, `debug-objectlist`, `debug-grid`, `debug-itemat-missing`, `debug-states`, `debug-passives`, `item-decode`, `item-price`, `item-price-npc`. The passing blocks and every verb's first reply line agree, so the verb move did not change what the wire says on a fresh hero (the same limit as dx-wirelive: write verbs and state-dependent replies are not reached).

Context (S, [dx-labcut.md](dx-labcut.md) line 90): the candidate `ff1c0d9cd` fails 17 blocks and the shipped default `d2d.line20261209-e882f88b` 18 (it also lacks `hash`). `16d447f33` and `b4e94518a` give the same 17 (V here), so the number is unchanged along the line: the golden files are ahead of the lab binaries, not a regression of the verb move.

Limit (V, `cmd/d2ddet/wirecheck.go`): the tool judges grammar per block and prints verdicts and the verb probe lines; it has no raw dump of every reply. A byte comparison of passing replies for state-dependent verbs would need a dump option (a lab card, U).

Closes the open item of dx-fkverbfiles AC2 (wire unchanged): V on the fresh-hero set, not on write verbs.

## 2. test_mpq: classification

- Whose test: upstream's (V). `tests/test_mpq.cpp` was written by upstream authors (history: 2026-09 to 2026-11, last touched by `59836f461`); the fork has no commit of its own on it, and `git diff upstream/main ff1c0d9cd -- tests/test_mpq.cpp` is empty.
- Same bug upstream (V, read): on upstream main `acc0a953c` lines 180-181 are `fs::temp_directory_path() / "test_mpq_damaged.mpq"` and `fs::copy_file(sfx, copy, overwrite_existing)`; the copy keeps the source's mode, then line 183 opens it for write and 189 asserts the junk landed.
- Cause (V run, before the fix, `D2_MPQ_DIR` = the lab data dir whose `d2sfx.mpq` is `-r--r--r--`): the copy is `-r--r--r--`, the junk write fails silently, the copy is not damaged, and `Assertion damaged.files == intact.files && !damaged.damaged.empty() failed` at line 189, rc 134. Second hazard (V, read): the fixed `/tmp` name survives a failed run read-only, so the next `overwrite_existing` copy dies on `Permission denied` (seen in dx-fkline and the 17 Dec stale copy). On upstream CI the data is user-writable, so it passes there: an environment-dependent test bug, not a fork regression.

## 3. The fix

Fork branch `dx-mpqtest` off `dx-cmdfeed` tip `ff1c0d9cd`, one commit `919d07413` (owner noreply identity, `Agent: Claude Code`), worktree `wt-mpqtest`. V: `git ls-remote` of the private remote printed `919d07413c3cce41e5fd487d15ba7c656ba12c7d refs/heads/dx-mpqtest`. Pushed to the private remote only; no GitHub PR or issue.

The change (8 lines added, 3 removed): the copy goes to a fresh scratch dir named with the steady clock, `fs::copy_file` without overwrite, `fs::permissions(copy, owner_write, add)`, and `fs::remove_all(scratch)` at the end.

Evidence (V run, `build-mpqtest`, target `test_mpq` only, `D2_MPQ_DIR=<lab data dir>`): before the change `Assertion ... failed`, rc 134, and `/tmp/test_mpq_damaged.mpq` left `-r--r--r--`; after: `verify: 2328 files, 6 damaged in the junked copy`, `OK`, rc 0, no `/tmp/test_mpq_*` left. Not run: the full ctest (the change is in one test file; the installer case prints SKIP because `LODPatch_114d.exe` is not in the lab data dir, as before).

## 4. PR candidate text (draft only, not posted; upstream code, so this is upstream's test)

Title: `test_mpq: make the junked copy writable, in its own scratch dir`.
Body: the verify case copies a game MPQ and writes junk into the copy. A read-only data dir (a packaged or shared install) leaves the copy read-only, so the junk write is lost and the assert at the damaged-archive step fails; the fixed temp name also breaks the next run. The copy now goes to a unique scratch dir, gets the owner write bit, and the dir is removed at the end. Checked with a read-only `d2sfx.mpq`: fails before, passes after. One claim, one test file. Posting needs the owner's go (it is a test-only change, not a fidelity claim, so it does not fall under the standing upstream-PR go of the decomp lane unless it passes `docs/contracts/upstream-pr.md`; U).

## Deviations and bot findings

None: this card is a fork-test and wire-check record. No bot file read. No matrix cell changes.

## Drill recipe (U, for later; no game run here)

None needed: both items are closed by headless runs. To go further on the wire: add a raw reply dump to `d2ddet wirecheck` and compare the two binaries on a fresh hero with `--lab-verbs --item-verbs --vault-verbs --read-combat`.
