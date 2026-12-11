# M4 earned Act 2 runs: evidence plan (2026-12-10)

> status: current, docs only, nothing run by this card (card m4evid). Tags: V = read in a file or on the M4 this session, S = derived, U = unverified. Classic 1.14d engine d2d, no D2R facts. Times EST. Companions: [act2-earned-m4](act2-earned-m4-2026-12-10.md), [arming fix](m4-act2-arming-fix.md), [status](m4-act2-status-2026-12-10.md), the Andariel stall probe `m4-act2-andariel-stall-2026-12-10.md` (branch `agent/andystall`, not on main; its findings are NOT used here), [gate readiness](andariel-gate-readiness-2026-12-10.md), [run labels](../process/run-labels.md).

## 1. What the three runs are, and what built them

| Job | Seed | Row | Class |
|---|---|---|---|
| 20261210-180707-23c3de-6b99fa | 2800 | `level.fresh-act2` | Paladin |
| 20261210-181655-2c2c2a-031efe | 3800 | `level.fresh-act2-nostaffx` | Paladin |
| 20261210-181655-2c2e74-028f2d | 3801 | `level.fresh-act2-nostaffx` | Paladin |

Seed to job mapping for the two 181655 jobs is U (not read); 2800 for 180707 is from the brief. All three were still running at 20:16 (V `labmac.sh status`, d2bot processes alive about 2 h).

Build (V, read on the M4 at 20:16 from `MIRROR_FACTS.json` in the worktrees `m4relaunch-run-3800` and `m4relaunch-run-3801`): commit `581586ae5` ("Merge branch 'main' into m4relaunch", 18:12), `clean: true`, `on_main: false`. S: `581586ae5` is an ancestor of origin/main today (git, V), so the tree is now merged; at dispatch it was not. The 180707 job (2800) was dispatched 9 minutes before that merge commit existed (18:07 vs 18:12), so its commit is NOT proven to be `581586ae5` (U; read its `MIRROR_FACTS.json` through `tools/labmac.sh fetch 20261210-180707-23c3de-6b99fa` once it finishes, or from the run's mirror).

Engine (U): the arming launcher used the shipped bundle engine `e882f88b` for the first two jobs (V `~/.cache/act2m4/jobs.txt`: `engine=shipped-e882f88b`, commit `362e2fcbc`, those jobs parked at 17:11 and 17:34 and are superseded). For the three relaunch jobs the engine is not recorded in anything I read; check `RUN.txt` and `ENGINE.txt` in the fetched dir (the arming doc warns RUN.txt prints the M4 default `d7e6d776`).

What they prove: the code of main at about 17:00 plus the tapper cap-resume change (V arming-fix doc), not the held 0.1.8 Group 1 fixes. So they show the rc/main behaviour of the Andariel kill, the quest-word change and the Go East hop, not the behaviour after the held changes. A run that passes shows the hop works on rc; a run that stalls before Andariel is a finding about rc, not about the fix.

## 2. What a run must show to count as the Act 1 to 2 hop evidence

Hop contract (V `docs/contracts/act1-campaign.md` line 46, decomp67): the Go East row and the caravan gate on quest word 6 bit 0 (reward taken, `0x2009`); the Andariel kill writes `0x200a`; word 7 is written when the caravan lands. Required chain, in order:

1. `combat kill` line with monster Andariel (bot log; the row has no `stop_on`, so the run continues, V act2-earned-2026-12-07.md).
2. Quest word 6 moves `0x200a` to `0x2009` (kill, then reward taken), read from the `.board.jsonl` or the dump lines of the log (U exact line text; grep for `200a`, `2009`).
3. Act 1 quest board marks Andariel done, then the hop: a `Go East` row / `sail` / Warriv line (U exact wording; grep `-i 'go east|sail|warriv|caravan'`).
4. `act2_intro` fired and the area change to Lut Gholein (area 40): `grep 'Lut Gholein'`, area id 40 in the `minute` lines.
5. The difficulty read is Normal at the hop (U where the read is logged; the row is Normal by design).
6. No gameplay write after the start: `writes after start: 0`.

Extra, not required for the hop: first `starting chunk` of Act 2 (Radament), which shows the earned bot works past the hop.

Commands (V arming doc and act2-earned-m4 doc):

    tools/labmac.sh status
    tools/labmac.sh tail JOB            # fetch only after RUN.txt has an `rc N` line
    tools/labmac.sh fetch JOB           # to provingground-out/mac-JOB
    tools/provingground/levelfresh.sh report provingground-out/mac-JOB
    grep -E 'combat kill.*Andariel|boss run|quest board: starting chunk|parked|campaign stalled|Lut Gholein|act2_intro|Go East|sail' provingground-out/mac-JOB/*/*.bot.log | tail -60
    grep -c 'Parked: waiting' provingground-out/mac-JOB/*/*.bot.log        # 0 expected
    grep -c 'playcap resume' provingground-out/mac-JOB/*/*.taps.log        # grows, if the tapper change is in the build
    cat provingground-out/mac-JOB/MIRROR_FACTS.json 2>/dev/null; ls provingground-out/mac-JOB

## 3. Label rules: are the runs eligible?

Rules (V run-labels.md section 1 and "MIRROR_FACTS.json"): Earned needs a runner judgment (GREEN or RED), `writes after start: 0` observed, a registered seed, a clean tree and a commit on origin/main, plus the scored-equip policy. A mirror without `.git` takes the facts from `MIRROR_FACTS.json`.

| Condition | Status |
|---|---|
| Seed registered | 2800, 3800, 3801: listed in `data/seeds/heldout.d/act2earned.json` and `act2arm9.json` per the arming doc (V by that doc; recheck the grep before claiming) |
| Writes after start | expected 0 (zero setup writes by design); must be read from the ledger line, unknown is not zero |
| Clean tree | `clean: true` for 3800 and 3801 (V facts) |
| Commit on origin/main at dispatch | NO: `on_main: false` (V). That makes these runs Unverified by the rule, with a reason printed, even if everything else is clean |
| Runner judgment | the verdict is RED/censored by design (no `stop_on`, caps virtual_min 6000 / wall_min 600), which is a judgment, so it does not by itself block the label (S) |

Conclusion: label for all three is expected to print Unverified (commit not on main at dispatch), not Earned, though the play itself had no setup writes. The G1 counting rule needs Earned with the engine pin; these runs fail it twice (label, and the engine is not proven to be the pin). They are honest behaviour evidence, not label evidence. A re-run from a clean detached worktree of origin/main, as the first launcher did, would be Earned-eligible. `release/gates.json` G2-style claims must quote the label as the report prints it (U which hop gate row wants Earned; `docs/process/labels-and-claims.md` governs wording).

## 4. What they can and cannot be used for in the G1 Andariel table

V from the readiness doc: G1 is 8 of 10 per class, shipping engine `e882f88b`, label Earned, writes 0, one attempt per code version, evidence file `docs/probes/andariel-table-*.md` with marker `GATE G1: MET`, built by `andyrecert.py report` from the recert rows (Paladin `level.fresh-andariel-b-recert`, seeds 6100-6109, spares 6120-6123).

- Cannot count: these are the `level.fresh-act2*` rows, not the recert rows, seeds 2800/3800/3801 are not recert seeds, the label is expected Unverified, and the engine is not the proven pin. Count toward the table: 0 of 10 (S).
- Can use (as supporting, Paladin only): a kill by a fresh earned Paladin on a close engine is a fourth independent sample next to the 9 of 9 control (S readiness doc: control seeds 2620-2628 on `d7e6d7769`), and it is the first honest evidence for the hop, which the table does not test (the table stops at the kill).
- The table needs 10 valid runs for Paladin and 10 for Sorceress. Today 0 of 10 each (V readiness doc). Plan v2 (V `night-plan-v2-2026-12-10.md`): the window opens tonight 00:00 EST (to 08:30), 4 Sorceress slots (seeds 6110-6113) from 00:00 plus 2 to 3 Paladin slots from about 01:00 if the speed reading allows; Paladin runs take 64 to 96 min on the Linux worker (S runbook), so about 8 to 10 Paladin runs fit tonight and the 10 Paladin seeds can finish in night 1 only if no run is VOID. Sorceress: 4 per night, so 10 valid runs need 3 nights at that rate (S, arithmetic mine); the readiness doc says earliest MET is morning 2026-12-12 and needs two clean nights (V), which assumes a faster Sorceress ramp after night 1 (U).

## 5. Reporting template

    Act 2 earned Paladin, M4, job JOB, seed SEED, row ROW.
    Build: commit <hash> (clean=<>, on_main=<>), engine <ENGINE.txt/ RUN.txt line>, tapper cap-resume: <count of "playcap resume">.
    Label as printed: <Unverified|Earned> (reason: <reason>), writes after start: <N>, seed registered: <y/n>.
    Chain: Andariel kill <time, line> | word 6 0x200a -> 0x2009 <time> | Go East/sail <line> | act2_intro <line> | Lut Gholein area 40 <time> | Radament chunk <line or none>.
    Plateau (if no hop): last "starting chunk" <name>, Parked lines <N>, deaths <N>, clvl <N>, virtual min <N>.
    Counts toward G1: no (not a recert row, label) / supports: <what>.
    Fetch dir: provingground-out/mac-JOB (<kept|pruned>). Open: <list>.

## 6. Open questions
- Exact log wording of the hop lines (U); fix the greps after the first fetch.
- Which commit and engine the 2800 job used (U, needs its MIRROR_FACTS and RUN.txt).
- Whether the owner accepts a hop pass on an Unverified-labelled run as release evidence, or wants a re-run from a main worktree (decision for the coordinator).
