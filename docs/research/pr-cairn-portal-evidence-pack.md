# PR candidate evidence pack: Cairn Stones' Tristram portal offset (fid/cairn-portal-r1)

> status: current, 2026-12-17 (card cairnpack, TASK-74943, Sonnet; docs only). Nothing pushed, posted or commented; no game, emulator or build was run for this pack, so every number is copied from the file named (tag S) and none is a V run of this card. What I ran: read-only `git` queries on the private fork checkout (V read; its `upstream/main` ref is 2026-12-11 `7d2e71db1`, not fetched today). Sources: [../upstream/cairn-portal-2026-11-18.md](../upstream/cairn-portal-2026-11-18.md), [decomp40-cairn-portal.md](decomp40-cairn-portal.md), inventory `docs/upstream/pack-inventory-2026-12-17.md` (branch agent/packinv).

PROOF: incomplete

Reason: the claim is **already merged upstream by the maintainer**, so no claim PR can be opened. Also, for what the pack would show: no independent verifier ran (gate 5), five U links remain in the chain (gate 2), the numbers are from a base that is now 2,900 commits old, and nothing was rerun on a current base (gate 1).

## 1. The new fact that changes this pack (V read)

On the fork checkout, ref `upstream/main`:

| Item | Value |
|---|---|
| Commit | `d8c4c89ad`, 2026-11-18 22:25 +0100, author the maintainer, "The Cairn Stones' portal in the ring: offsets are subtiles (FUN_00593710)", `Reported-by` the contributor whose report started decomp40 |
| Lines changed | `quests/shared.cpp` (stones' portal `lambda->x + 6 / 5.f`, `lambda->y - 3 / 5.f`; and the Gibbet fallback `object.x + 6 / 5.f, object.y + 6 / 5.f`), `setup.cpp` (the timer's `alpha->x + 4 / 5.f, alpha->y + 4 / 5.f`), `tests/game/test_cairn_missile.cpp` (+4 lines: the flash stands within 1 tile of lambda + (1.2, -0.6)) |
| Contained in main | yes (the lines are at `shared.cpp:901`, `:920`, `setup.cpp:688` on the 2026-12-11 ref, V read) |
| Our branches | `fid/cairn-portal-r1` (base `52d4cdd1`, 2026-11-18 15:34) and a rebase `fid/cairn-portal-r2` (base `9b64c11a`, 2026-11-18 18:50), both on the private remote (V read: remote branch list). Neither is an ancestor of upstream main. The maintainer's fix landed 3 to 4 hours after r2's base and was never mentioned in our docs: the inventory lists r1 as "not posted" and does not know r2 |
| Our oracle | `tools/emu/cairn_portal.py`, `tests/game/test_cairn_portal.cpp`: not on upstream main (V read: `git ls-tree`). Upstream has `tools/emu/cairn_event.py` only |

Consequence: our claim commit (`f8e4ac32` / `0fc5d5cb`) is the same edit the maintainer made, so on current main it would be an empty or conflicting commit. A "claim" PR is obsolete. What our branches still hold that main does not: the game.exe differential (the oracle) and the 8-place pin test.

## 2. The claim (one sentence, now merged)

The 5th Cairn Stone's portal stands at StoneLambda + (6, -3) SUBTILES and the timer's at StoneAlpha + (4, 4); d2d added them as tiles (5x too far). Upstream fixed it in `d8c4c89ad`; the Gibbet fallback is fixed there too, as (6, 6) subtiles.

## 3. Proof that exists (S, copied from cairn-portal-2026-11-18.md sections 3 to 5; V run on 2026-11-18 as that doc tags it)

An emulator differential: game.exe's own code natively (`FUN_00593710` with `FUN_0056ede0` hooked to record its stack arguments, then `FUN_005a9930` native on a missile at that position with `FUN_0056d130` recorded; the timer path `FUN_00592d50` native), against d2d's two portals for the same stone layouts.

| Tree | rows | stones portal differs | timer portal differs | exit |
|---|---|---|---|---|
| parent (oracle commit alone, seeds 1 to 40) | 39 | 39 | 39 | 1 |
| claim | 39 | 0 | 0 | 0 |

12 of 12 mutants of the claim fail the pins. Seed 20 gave no d2d row (not diagnosed). 39 rows is under the 100,000 rule; the whole space is argued to be the eight stone places (I, not proven). pr_guard 0/0, presubmit 0 FAIL, tidy 0 (r1). ctest 393 of 394 with `smoke_d2d` failing on upstream main too (r1 base).

## 4. Commands a reviewer can paste (from the doc, worker host with game data; the oracle lives on the fork branch, not on main)

```sh
cd <fork checkout> && git switch fid/cairn-portal-r2   # or r1
cd build && ninja test_cairn_portal && cd ../tools/emu && uv sync
set -o pipefail
uv run python cairn_portal.py game > /tmp/g.tsv
../../build/tests/test_cairn_portal --cairn-portal 40 1 | grep -E '^[0-9]' > /tmp/d.tsv
uv run python cairn_portal.py compare /tmp/g.tsv /tmp/d.tsv     # claim: 0 differ, exit 0; parent (oracle commit alone): 39, exit 1
../../build/tests/test_cairn_portal
```

(Exact argument spellings are the doc's section 3 names; not re-checked here: U.)

## 5. Callers (S/I)

`World::cain_operate` (stones, Gibbet fallback) and `World::stones_portal` (timer) are the only writers of `portal[2]` for this quest; the bot takes the portal from the portal list or object class 60, never from a computed offset (decomp40 section 4 B3, V read), so the merged fix does not break it.

## 6. Chain links

| # | Link | Tag | How to settle |
|---|---|---|---|
| C1 | `FUN_00593710` adds (6, -3) to StoneLambda and calls `FUN_0056ede0` | V read and V run (hooked call recorded, 39 rows) | none |
| C2 | the missile's position equals the arguments (`FUN_0059fa30` stores x, y at `+0x10/+0x14`) | V read at `0x56ee70..0x56ee79`; not run | read again by a second reader, or run `FUN_0059fa30` unhooked in the oracle |
| C3 | `FUN_005a9930` places the portal at the missile's position through `FUN_0056d130` | V run (native on a missile at (x, y), call recorded) | none |
| C4 | `FUN_0056d130` does not move a blocked spot; d2d's `nearest_free` does | **U** (body hooked in the oracle; on all 39 maps the d2d spot equalled game.exe's, so no nudge fired) | read `FUN_0056d130` (0x56d130) for a free-spot call, or run it unhooked on a blocked subtile |
| C5 | the 100-unit gate `FUN_006417f0 <= 0x64` is a subtile quantity | V read; fits a subtile unit; the unit scale is the project's convention (I) | one run of the placer on a known preset object |
| C6 | the timer path `FUN_00592d50` offset (4, 4) | V run (same oracle) | none |
| C7 | the Gibbet fallback: the maintainer's merge treats (6, 6) as subtiles; our scan of the call sites of `FUN_0056d130` found no (6, 6) (`0x5933eb` adds (3, 3) and makes object `0x3b`; `0x594228` and `0x59b0e7` pick a free spot) | **U**: the merged line has no differential from us and our own scan did not confirm its source | card 3 below; a bot-free finding |
| C8 | the eight stone places are all of them | I | more seeds, or the preset table (D) |
| C9 | d2d side after the fix on current main | V run on r1/r2 bases only; the merged code is a different spelling of the same arithmetic, so not rerun | card 1 |

Gates (standard s7): 1 differential: pass on the old base; on main it is the maintainer's fix, not ours, and unrerun: n/a for a claim PR; 2 addresses: fail (C4, C7 are U); 3 statistics: pass (absent); 4 scope: fail as a claim (already merged); 5 verifier: **fail, none exists** (r1 doc header: "an independent Opus verifier runs first"; task-648 result says it is awaiting one); 6 limits: written in the r1 doc; 7 their rules: r1 commits are the noreply identity with `Agent: Claude Code`; 8 spacing: n/a.

## 7. Verifier verdict

Absent. No independent report exists for r1 or r2 (V read: `ls docs/upstream` has no verifier file for this claim; the doc names none).

## 8. Residual risks and limits

1. C4 and C7 above.
2. The merged fix has no game.exe differential behind it; ours does, but only on the old base. If the owner values "the maintainer's fix confirmed against game.exe", that is the oracle-only PR of section 9, and it is a gift, not a requirement.
3. Seed 20 gave no d2d row on the old run; if the oracle is posted it must be diagnosed first (U).

## 9. Recommendation

**No-go for a claim PR: it would duplicate a merged commit.** Park `fid/cairn-portal-r1` and `-r2` (keep them on the private remote). The only live option is an **oracle-only PR** (the oracle commit alone: `cairn_portal.py`, `test_cairn_portal.cpp`, README row) shown green on current main (0 of N differ, before = n/a because the fix is already in). Upstream has accepted several such oracle PRs (inventory section 3: many merged PRs carry a `tools/emu` oracle with their claim), but a test-only PR is a new shape the contract does not name: ask the owner first (U). Do not count it as a fidelity slot; the next fidelity slot is [monster block](pr-monster-block-evidence-pack.md).

## 10. Unrun commands (each needs the owner's own go; nothing here was run; only if the owner chooses the oracle-only PR)

```sh
git -C <fork checkout> switch -c fid/cairn-oracle upstream/main
git -C <fork checkout> cherry-pick 8a98c838e        # the oracle commit of r2; conflicts expected in the README table
git -C <fork checkout> push <upstream fork remote> fid/cairn-oracle
gh pr create --repo psi29a/d2decomped --head <user>:fid/cairn-oracle --title "emu: cairn_portal.py, the oracle for the Cairn Stones' portal (FUN_00593710, FUN_00592d50)" --body-file <body with Agent: Claude Code and the Limits>
```

## 11. Lab differential cards drafted

1. **cairnoracle-rerun** (emu, worker host with game data). Scenario: cherry-pick the oracle commit onto current main, build `test_cairn_portal`, run `cairn_portal.py game` and `compare` for seeds 1 to 40 (and 41 to 200 for more places); also diagnose seed 20. Expected: game.exe rows byte-identical to the 2026-11-18 ones; d2d rows equal game.exe on both portals (0 differ, exit 0) because the fix is in main; the 8-place pins pass. Evidence line: compare output, rows count, the ctest line of `test_cairn_portal`.
2. **cairnportal-nudge** (emu, or lab binary per the r1 doc's drill recipe): run `FUN_0056d130` UNHOOKED on a blocked subtile next to StoneLambda (a made-up room record) and read the placed position; or read the body at `0x56d130`. Expected game.exe: either the requested spot (then d2d's `nearest_free` is a deviation only when the spot is blocked) or a nearby free spot (then equal in kind). Evidence line: the placed (x, y) for 5 chosen blocked spots. Settles C4. Drill form: the verbs of docs/forkdbg.md `debug portals`, `debug presets`, `debug objects` on the lab binary after the five stones; expected portal within 0.5 tile of the class 61 preset (not run).
3. **gibbetportal-67**: read game.exe's path when Cain is freed (the Gibbet click, quest record a1q4 state): which function makes the portal object and with which offset; run it in the emulator if it is not a plain add. Expected: (6, 6) subtiles as the maintainer wrote, or a different offset. Evidence line: the call site address and the recorded arguments; if different, a bug card against the merged line. Settles C7.
4. **cairn-verify** (verifier, Opus, own harness): read the oracle's hooks (is a hooked body hiding a nudge, C2 to C4) and mutate the pins. Only needed if the oracle-only PR goes ahead.

## 12. Bot findings and matrix text (not changed)

- B3 of decomp40 holds: no bot code computes the portal from the stones (V read in decomp40; I did not re-grep for this pack: U). After the merged fix the portal stands about 1.2 tiles from StoneLambda inside the ring; the generous interaction radius advice stays.
- Matrix row (proposed, replacing decomp40 s8's text): `A1Q4 Tristram portal | red object 60 at StoneLambda + (6,-3) subtiles (timer StoneAlpha + (4,4); Gibbet fallback + (6,6)) | d2d: fixed upstream by the maintainer in d8c4c89ad (2026-11-18); our differential (39 of 39 to 0 of 39, V run on r1) is the proof, not posted; C4 (nudge) and C7 (Gibbet) U`.

## Shared-file lines for the merger
Generated from the task card at merge.
