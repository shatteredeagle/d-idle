# Next upstream pack: the pick, 2026-12-23

> status: current (card nextpack, 2026-12-23, Sonnet; docs only: no code, no build, no game, nothing pushed or posted). Reads only: the pack docs under `docs/research/pr-*-evidence-pack.md`, `docs/upstream/pack-inventory-2026-12-17.md` (stale in several rows, corrected below), `docs/decomp-queue.md`, and a read-only `gh pr list` on the upstream repo. Tags: V read (read in the file named), S (another doc's number), U unverified. I ran nothing, so no number is V run by this card.

## Open slots (V read, `gh pr list --repo psi29a/d2decomped --author @me --state open`)

Three open: #1239 (frame clock), #1238 (determinism tests), #855 (lockstep clock, old). The cap is 5; two slots are free.
> update 2026-12-27: PR #855 (lockstep clock) was closed by the owner on 2026-12-27 (V, gh read); it no longer counts toward the cap of 5 open PRs.

## Upstream state of the old inventory's top rows (V read, `gh pr list --state all`)

The 2026-12-17 inventory ranks monster block and death-corpse-exp as the next packs. Both are merged: #1142 (monster block) and #1143 (corpse experience). Cairn is merged by the maintainer. PvP death is #1228, merged. So the inventory's section 1 is empty of claim-ready rows; what is left are the packs below.

## The pick: timedstate D4, "a state put with length 0 has no end" (Taunt)

Pack: `docs/research/pr-timedstate-d4-evidence-pack.md` (`PROOF: incomplete`). Fork branch `fid/timedstate-d4-r1`, tip `f92130072`, base upstream `4c5eb09ce`, on the private remote only (V read in the pack, section 6a; I did not open the fork checkout, it is not on this box). Claim: game.exe's put `FUN_0056e970` stores an end only for a non-zero length (0x56eb00); Taunt's length is 0 at every level; d2d floors it at 25 frames (`strike.cpp`, `std::max(length, 25)`) so a taunted monster loses the state after one second. Fix: one line plus a comment.

Why it is closest: it is the only pack with a built fix, a d2d-real harness (`test_state_length`, fork `state_length.py`) and a one-claim scope that is not refuted or already merged. What is done (S, pack head and section 6a): differential BEFORE on d2d's own code (`Fight::spot`) 16,950 of 100,000 mix, 81,379 of 100,000 Taunt focus, 18,930 of 109,230 exhaustive pairs differ, AFTER 0; the 15 related data-free tests plus `test_state_length` pass; pr_guard 0 FAIL, 0 WARN; one claim.

What is missing, exactly (pack head and sections 6a, 7, 8; each is U until done):

1. **Proof gap, gate 2 (the weighty one).** The causal chain has one U link, C5: "nothing else in game.exe ends a state that has no end". The put is V read; the taunt do's one-frame event (`FUN_005417d0` with type 2, frame + 1) was not read (handler unknown), and whether `FUN_005c35c0` or a monster think ends a no-end curse is unread. Either read those handlers, or close it by the drill.
2. **Drill R4 (lab card, drafted in the pack, section 7, not created).** Cast Taunt on a walled-in monster in stock game.exe; read the monster's state list (state 27, or stat 25) at 0, 2, 10 and 60 s; same on the d2d lab binary with `debug cast 137 unit <id>` and `debug states` (docs/forkdbg.md). Pass: game.exe still shows it at 60 s. If it drops earlier, the claim changes. Needs a lab card to lane-lab; no game by this lane.
3. **Verifier (gate 5).** None run. Needs an independent `d2-reviewer` pass with its own harness (Taunt with a non-zero length, a refresh over a finite old end, Confuse and Attract with a divisor that gives 0, Dim Vision on a swapped AI).
4. **State hashes (gate 4).** `tools/d2ddet` / `det.py` scenarios could not run: upstream `4c5eb09ce` has no `--lockstep` or `step`, and pair.sh needs the lab patch set; the base-versus-tip hash needs each binary built with the lab patches on top (section 6a). Six of the 22 related tests exit 77 (need game data) and are skipped.
5. Rebase check on current upstream main (base is of 2026-12-23, so a short one), then the owner's push-time spacing check.

Value caveat (S, `timedstate-d4-gate.md`): the Barbarian is frozen and no bot profile casts Taunt, so this is a fidelity PR with little bot impact. It is picked because it is closest to the contract, not because it matters to play.

## Ranked table of the others

| Rank | Candidate | State (source) | Missing for the contract |
|---|---|---|---|
| 2 | P12 hire list, Asheara roll order (`pr-hire-list-evidence-pack.md`, task-75556) | no deviation expected (hirepack assessment, `docs/upstream/hirepack-assessment-2026-12-23.md`, needs agent/hirepack merged first) | none unless the parked E1 check shows otherwise |
| 3 | Death-corpse D2: the 75 percent step (`FUN_0057f700`, `0x57f81c..0x57f86c`; d2d `told x 75 / 100`, game.exe `(told / 100) x 75` above 1,048,576, clvl 60 and up) | no differential, no branch (inventory section 5, V read) | an emulator oracle for the step, a fix, the 100,000-case run, verifier; trivial value above clvl 60 |
| 4 | DROP (shrine-roll-d4-trace.md, 2026-12-31: done in dc38, clean, 0 of 200,000 differ, V run) Shrine row roll D4 (`FUN_0054f9d0`; `fid/shrine-roll-oracle-r1`) | oracle branch only, no deviation shown; the other shrine rows U (inventory 0b, queue note) | split to one claim; run the oracle against d2d's `roll_shrine`; everything after |
| 5 | P11 pierce rows | REFUTED 2026-12-23 (verifier NO-GO: harness artefact, `docs/upstream/verifier-pierce-2026-12-23.md`); do not post | card pierceharness fixes the harness; then restart from the claim |

Not candidates: cairn (merged), monster block (#1142), corpse experience (#1143), pvp death (#1228), the lab-verb drafts (`fork-*`, fork-only). Stale rows to fix at merge: inventory section 1 ranks 1 and 2 are merged.

## Answer to "complete except the verifier?"

No. Timedstate D4 lacks the verifier AND the R4 drill (a U link) AND the state hashes. No pack in the tree is complete except the verifier; none can go to the standing loop today. Fastest route to a post: lab card for R4 (and the d2ddet pair build), then the Opus verifier, then re-score.

## Shared-file lines for the merger

- INDEX: `docs/upstream/next-pack-pick-2026-12-23.md` - which pack is next for upstream (timedstate D4), what it lacks, ranked others.
