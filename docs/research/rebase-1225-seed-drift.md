# Rebase 1225: seed drift on two Proving Ground cells

> status: verdict doc (docs only, 2026-12-28). The decision to flip `d2d.current` stays with the owner. Evidence files are in the scratch dirs `bisect/` and `night/` of the rebase work area on the worker host (not in the repo); tags: V (file) = read in that file this session, U = unverified.

## Verdict

- Cells A and B at seed 3 are seed-specific drift from an upstream-intended change (monster crit chance rolls an extra attacker_seed draw, upstream commit 8bcc0825a), not a fork bug. Basis: with crit forced to 0 on the rebased tree, both cells are GREEN 2/2 (V bisect/critoff-A.log, critoff-B.log); the same tree without that patch is RED (V bisect/ctl-A-s3.log, ctl-B-s3.log).
- The 53 private commits are not the cause: a binary with carried topics only (no private commits) is already RED on both cells (V ~/.cache/tick/bisect-notes.md, binary d7bfc730).
- Limits: all runs are CHEATED-setup Proving Ground cells (mechanics evidence, not play evidence); crit-off is a bisect aid, never a shippable change; whether other upstream commits also shift the RNG is U.

## What was compared

- OLD binary: d2d.cmdfeed-ff1c0d9c-clean-linuxbuild. NEW binary: d2d.didle-rebase-20261225-9f3a3858-linuxbuild (U: names as given in the brief; not re-read from a binary).
- Cell A: act1.forgotten.countess.sorc, Sorceress. Cell B: board.sm.busy-second-quest, Paladin. Seeds 3 (the reported regression), 4 and 5 (sensitivity check), `-repeat 2`, 2 green needed per cell.
- Control: host build of 9f3a38580 without the patch. Crit-off: host build of branch bisect/pg-crit b0321be95 = 9f3a38580 + monster crit chance forced 0 (V ~/.cache/tick/bisect-notes.md).
- Bisect aid: carried-topics-only binary d7bfc730 (base 86abad83b + 16 commits, no cmdfeed private commits) (V bisect-notes.md).
- Trace reading (V bisect-notes.md): A red = hero died in Tower Cellar 5 (Blood Clan, mana 2%) after the first boss run retreat; green killed the Countess. B red = the POST fired later in sim time (vt 165000 vs 94000), so the scroll chunk was not live and the den was accepted. Both look like combat or timing divergence, not quest-record logic.

## Results

| Cell | Binary | Seed | Result | File |
|---|---|---|---|---|
| A | OLD (linux) | 3 | GREEN (as reported in the brief; log not in the set read) | U |
| A | NEW (linux) | 3 | RED, hero died, quest bits 0x0054 vs wanted 0x0001 (brief) | U |
| A | control host build 9f3a38580 | 3 | RED 0/2, got 0x0054 | bisect/ctl-A-s3.log (V) |
| A | crit-off host build b0321be95 | 3 | GREEN 2/2 | bisect/critoff-A.log (V) |
| A | carried-topics-only d7bfc730 | 3 | RED 0/2, 0x0054 | bisect-notes.md (V) |
| A | OLD / NEW | 4 | GREEN 2/2 / GREEN 2/2 | old-A-s4.log, new-A-s4.log (V) |
| A | OLD / NEW | 5 | GREEN 2/2 / GREEN 2/2 | old-A-s5.log, new-A-s5.log (V) |
| B | OLD (linux) | 3 | GREEN (brief) | U |
| B | NEW (linux) | 3 | RED, status 200 where 409 busy wanted (brief) | U |
| B | control host build 9f3a38580 | 3 | RED 1/2, status 200 vs 409 busy | bisect/ctl-B-s3.log (V) |
| B | crit-off host build b0321be95 | 3 | GREEN 2/2 | bisect/critoff-B.log (V) |
| B | carried-topics-only d7bfc730 | 3 | RED 1/2 | bisect-notes.md (V) |
| B | OLD / NEW | 4 | RED 0/2 / RED 1/2 | old-B-s4.log, new-B-s4.log (V) |
| B | OLD / NEW | 5 | RED 0/2 / RED 0/2 | old-B-s5.log, new-B-s5.log (V) |

Run order and exit codes are in bisect/progress.txt (V): the GREEN runs exit 0, the RED runs exit 3.

## Reading

- Cell A: the RED at seed 3 appears on the control and on the carried-topics binary, and disappears with crit forced to 0. At seeds 4 and 5 OLD and NEW are both GREEN. That fits a seed-specific outcome change, not a systematic loss of ability: the fight at seed 3 goes a different way once the RNG stream shifts.
- Cell B: GREEN on both OLD and NEW is not available at seeds 4 and 5: both binaries are RED there (V logs above). So B is seed-sensitive on the OLD binary too, and seed 3 is one of the seeds where the NEW stream lands on the late side (den clear completes later in sim time). Crit-off makes seed 3 GREEN 2/2, which ties the change to the crit draw, but the pattern at seeds 4 and 5 says the cell is fragile, not that NEW is worse.
- The control reproducing the RED on a host build, with the same pattern as the NEW linux build, says the host-versus-linux build difference does not explain it (I; the linux seed-3 logs themselves were not re-read).
- The extra attacker_seed draw on a monster crit roll is an intended upstream change (brief: upstream commit 8bcc0825a; the diff itself was not re-read here, U), so a shifted RNG stream is expected: every cell whose outcome depends on exact roll order can flip at some seeds.

## What stays U

- Whether other listed upstream commits (a8aa47e5f, afe29c66a, fce50ea48, b0046e75f) also shift the RNG: no test isolates them. Crit-off turning both cells GREEN says crit is sufficient at seed 3 for these two cells, not that it is the only source.
- The night diff, old leg vs new leg: 17 of 201 shared cells differ (night/progress.txt notes and the handoff note), but the leg-to-directory mapping is unconfirmed, and the two legs differ in bot binary AND d2d binary, so that diff is not drift evidence for any single change. A third bot build ran in stage 2b and is in neither leg.
- The OLD and NEW linux seed-3 logs for A and B are quoted from the brief, not re-read here.
- Whether the same crit change flips cells beyond A and B: not tested.

## Options for the owner (not decisions)

1. Re-baseline the two cells to a seed that is GREEN on both binaries. For A, seeds 4 and 5 are GREEN on OLD and NEW; for B no tested seed is GREEN on either binary, so B needs a new seed search or a loosened assertion.
2. Accept A and B at seed 3 as known drift and record that in the cell notes; flip `d2d.current` with that note.
3. Hold the flip until the night diff is redone with one bot binary and one mapping (closes the U on other upstream commits and on the other 15 differing cells).

Never ship the crit-off patch: it only isolates the cause.
