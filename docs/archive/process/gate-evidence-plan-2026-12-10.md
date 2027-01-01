# Gate evidence plan for 0.1.6 rc to 0.1.7 stable (2026-12-10)

> status: plan, docs only, nothing run. Tags: V = read in the named file or script this session (or the gate table printed by `tools/didle-gate-check.sh didle-v0.1.6` on origin/main), S = derived from V lines, U = estimate or not shown. Target: classic 1.14d, no D2R facts. Companion to `docs/process/didle-promote-rc-to-stable.md` (steps after the gates) and `docs/process/soak-gates.md` (tripwires).

Gate table today (V, `tools/didle-gate-check.sh didle-v0.1.6`): G1 MISSING, G2 PARTIAL, G3 MISSING, G4 MISSING, G5 PARTIAL, G6 MET, G7 MISSING, G8 MET.

## 0. How the checker decides (V `tools/didle-gate-check.sh`, `release/gates.json`)

- MET needs EVERY file pattern of the gate to match at least one file AND EVERY matched file to hold the marker line (`^GATE Gn: MET`). One matching file without the marker keeps the gate PARTIAL, so a glob that also catches an older or stand-in file is a trap (see G2 and G5 below).
- `{soaked}` is `soaked_version` (0.1.6) in `release/gates.json`. For a 0.1.7 cut the evidence still binds to the soaked bundle by commit; the notes record `git diff --stat <soaked commit>..<0.1.7 tag>` (V promote doc section 0). Nothing here needs `soaked_version` changed if 0.1.7 is release.json plus notes only.
- A GATE line is a plain line at column 0 in the evidence file, for example `GATE G2: MET (...)`. It is written by the agent that wrote the evidence, only after the sentence's facts are true in that file. `GATE Gn: PARTIAL` lines are allowed and keep the gate PARTIAL (card gatelines adds them to the 0.1.6 probe docs, V task-27960 in its worktree; not merged when this was written).
- The coordinator decides every change to `release/gates.json` (glob narrowing). Agents propose, never edit it.

## 1. G1 Andariel kill, 8 of 10 seeds per class, bot-equipped, measured-run paths

- Means: on the shipped engine (pin `e882f88bd`, V `release/fork-pins.json` per the runbook) a fresh hero of each class kills Andariel in at least 8 of 10 registered seeds, label Earned, writes after start 0.
- Checker expects: `docs/probes/andariel-table-*.md` with the line `GATE G1: MET` (V gates.json). No such file exists.
- Produced by: `tools/provingground/andyrecert.sh drain` (rows `level.fresh-andariel-b-recert` Paladin seeds 6100-6109, `level.fresh-andariel-sorc-b-recert` Sorceress 6110-6119, spares 6120-6123 and 6130-6133), then `python3 -I tools/provingground/andyrecert.py report --ledger <ledger.jsonl> --write docs/probes/andariel-table-e882f88b-<date>.md`. V `docs/probes/andyrecert-runbook.md` and `night-plan-v2-2026-12-10.md` (both on branch `agent/nightv2`, not yet on main; `andyrecert.py` is also not on main today, U whether it merges before tonight). Host: the worker host, window 00:00 to 08:30 EST, hidden instances, 4 Sorceress slots plus later 2 to 3 Paladin slots (night plan v2 section 2). Wall time: Sorceress 318 to 490 min per run, Paladin 64 to 96 (S runbook).
- Who: agent arms and runs the drain (coordinator launches), agent writes the table. Owner: nothing, except the scope decision below.
- Earliest MET: night 1 (ends 08:30 12-11) yields 4 of 10 Sorceress and 8 to 10 of 10 Paladin at best (U night plan); the 6 remaining Sorceress runs need night 2 with 6 slots, so G1 is earliest MET on the morning of 2026-12-12 (about 08:30 EST), only if night 1's speed reading is clean (at least 5.6 virtual s per wall s, night plan section 4) and no seed VOIDs. A tripwire or load problem moves it one night each.
- Scope risk (owner): the checker's "per class" counts only the two recert rows. If the stable notes will claim Amazon or Barbarian, the gate does not cover them. Decide: stable notes claim Sorceress and Paladin only (open question 3 in the promote doc).
- GATE line once true: `GATE G1: MET (Paladin <k> of 10, Sorceress <k> of 10 valid Earned runs, engine e882f88b, writes after start 0)`; the report writes `GATE G1: MET` or `PARTIAL` itself, an agent must not hand-edit PARTIAL into MET.

## 2. G2 Linux 8 h soak, shipped config

- Means: 8 h unattended run of the exact rc bundle on Linux; under the owner rule of 2026-12-10 the shipped config only has to park cleanly (no crash, memory, disk, death problem), progression is judged on a stand-in run.
- Checker expects: `docs/probes/linux-soak-0.1.6-*.md`, EVERY match holding `^GATE G2: MET`. Today two files match (V): `linux-soak-0.1.6-2026-12-09.md` (a pre-rc bundle, sha not the rc, clvl 13 plateau) and `linux-soak-0.1.6-rc-bound-2026-12-10.md` (runs C and D of the exact bundle, `997cf512`). Hence PARTIAL.
- State of the evidence (V rc-bound doc): run C (shipped config) 8 h 00 min, 0 deaths, RSS 826 MB, parked from about 01:03; its two FAILs are the parked-vs-stuck alert and the tray-helper `ps` artifact, both read as false FAILs. Run D (stand-in) stopped at 4 h by the h4 floor (clvl 9 < 10), so no 8 h stand-in on the rc bundle exists. The rc-bound doc's own "not met" list is the gap.
- Produced by: soak E, the fixed-harness 8 h stand-in on the same bundle: `tools/agentrun.sh linuxsoak5w --ttl 86400 -- ~/.cache/linuxsoak5/launch.sh` (starts 00:00 EST, ttl 29400 s, ends about 08:10; V night plan v2 section 7, launcher outside the repo, `bash -n` only). Verdict: `tools/macsoak.sh --verdict-only ~/.cache/linuxsoak5/run-E/out`. Judged with the h4 floor record-only and the h8 floor clvl 14 hard (V soak-gates.md "Two verdict rules"; the record-only change is on branch `agent/soakh4`, commit 642acb2c7, not merged when read, U).
- Who: agent writes the evidence doc (a new `linux-soak-0.1.6-e-2026-12-11.md` or an update of the rc-bound doc) once the verdict is in. Owner: accepts the rule that run C is a PASS and that run D's 4 h plus run E's 8 h together meet "8 h" (U: the contract text asks for 8 h, V rc-bound doc), and OKs the old file's treatment below.
- The glob trap: the 12-09 file cannot honestly say MET for the rc bundle. Two fixes, coordinator picks: (a) narrow the glob in `gates.json` to `linux-soak-{soaked}-rc-*.md` (owner or coordinator approval; the rc-bound file name already fits; soak E's doc must then be named `linux-soak-0.1.6-rc-e-...`), or (b) add to the old file `GATE G2: MET (superseded for the gate by <rc doc>, not evidence of the rc bundle)`, which is a claim about the file, not the bundle, and weaker. Prefer (a).
- Earliest MET: tonight's soak E ends about 08:10 EST 12-11; verdict and write-up that morning, so merged by about noon 2026-12-11. Needs the stand-in to reach clvl 14 at 8 h (the 12-09 run reached 13, V soak-gates; a miss FAILS it, so MET is not certain, U).
- GATE line once true: `GATE G2: MET (rc bundle sha256 997cf512, run C parked cleanly 8 h, run E stand-in 8 h clvl <n>, 0 deaths, harness fixed)`.

## 3. G3 Mac 8 h soak, final bundle

- Means: 8 h soak of the final signed macOS bundle on Apple silicon; stand-in for the shipped parking rule applies as on Linux.
- Checker expects: `docs/probes/mac-soak-0.1.6-*.md` holding `^GATE G3: MET`. None exists (the 0.1.5 files do not match the glob).
- Produced by: the Mac soaks of the 0.1.6 rc bundle on the M4 that are running now and end about 17:02 EST 12-10 (from the brief; V not seen by me, the run folders are on the Mac and worker host, U which bundle sha and which verdict). Command shape (V macsoak.sh header): `tools/macsoak.sh --bundle <dir> --game <folder> --name <Hero> --class Sorceress --hours 8`, verdict `--verdict-only <run dir>`.
- Who: agent reads the run folders after 17:02, checks the bundle sha256 and bot commit against `linuxsoak4/BINDING.md` values (commit `1767faa24`, darwin tarball sha from `SHA256SUMS`), writes `mac-soak-0.1.6-2026-12-10.md`. Owner: decides whether the soaked darwin bundle equals what ships. Note: the Neo checklist (V `docs/releases/0.1.6-neo-checklist.md`) is a separate manual check on the MacBook Neo and is not G3 evidence unless the owner wants it so.
- Earliest MET: 2026-12-10 evening if both soaks pass their verdicts (write-up merged about 19:00 to 21:00 EST, U), provided the soaked bundle is the exact final bytes. If the notarized dmg or darwin tarball at publish differs from the soaked bundle, G3 is not MET and a re-soak is another 8 h.
- GATE line once true: `GATE G3: MET (darwin bundle sha256 <sha>, bot 1767faa24, 8 h shipped-config park and 8 h stand-in, <deaths>, verdict <line>)`.

## 4. G4 Windows run of the exact bundle

- Means: the 0.1.6 Windows zip, run on a real Windows PC, at least the 30 min smoke (SmartScreen, paths with spaces, firewall prompt, DLLs); the promote doc leaves "hard gate or smoke only" to the owner.
- Checker expects: `docs/probes/windows-soak-0.1.6-*.md` holding `^GATE G4: MET`. None exists; `windows-smoke-2026-12-09.md` does not match (also: it records that nothing ran).
- Produced by: `tools/agentrun.sh winsmoke --ttl 5400 -- tools/winsoak.sh smoke`, then if the owner wants a soak `tools/winsoak.sh soak --hours 8` (V winsoak.sh header; runs from the head box, the PC only runs the bundle; exit 3 means PC unreachable). Host: the owner's Windows PC. Wall: 30 min smoke, 8 h soak. Blocker (V windows-smoke doc): on 12-09 the PC answered ping after wake-on-LAN but port 22 did not answer.
- Who: owner first (make ssh on the PC reachable, keep it awake and not in use), then agent runs the script and writes `windows-soak-0.1.6-<date>.md`.
- Earliest MET: smoke only, the same day the owner fixes ssh (about 1 h after, U). With an 8 h soak, started by about 22:00 EST it ends before 06:00 and the doc is merged the next morning. Without the owner action it never happens.
- GATE line once true: `GATE G4: MET (windows zip sha256 <sha>, smoke 30 min pass, soak <h> h verdict <line>)`, or `GATE G4: MET (smoke only, owner accepted)` if the owner drops the soak.

## 5. G5 Update path drill on a real client

- Means: `didle --update` on a real client moves it to the next release, keeps `data/` byte-identical, and `--rollback` works.
- Checker expects: `docs/probes/update-drill-*.md`, EVERY match holding `^GATE G5: MET`. Two files match today (V): `update-drill-0.1.5-to-0.1.6-2026-12-10.md` (the real 0.1.5 client cannot be driven: no `DIDLE_UPDATE_BASE`, drill refused) and `update-drill-standin-2026-12-10.md` (a STAND-IN client with a throwaway key, explicitly not the shipped binary). Neither can say MET about a real client.
- Same glob trap as G2: recommend narrowing the glob to a name such as `update-drill-real-*.md` (coordinator or owner approval) and naming the real-client evidence file that way; the two existing files stay as context.
- Produced by, two options (S, from both drill docs):
  1. Real feed, after the owner publishes 0.1.6 as a pre-release: on a 0.1.5 install set `"update_channel": "rc"` in `data/didle.json`, then `./didle --update --check`, `./didle --update`, restart, compare `data/` hashes, `./didle --rollback` (the Neo checklist item 14 is the same on macOS). Agent can do the Linux install on the lab or head box; owner the Neo.
  2. Pre-publish, 0.1.6 to 0.1.7: from 0.1.6 on the loopback override exists. With the real signed 0.1.7 draft assets (the owner approves the `sign` job, then the draft exists), `tools/updatedrill.sh --old didle-0.1.6-linux-x86_64.tar.gz --assets <draft dir> --new-version 0.1.7 --channel rc` (V command shape from the stand-in doc; U whether the release binary honors the override without `DIDLE_DEV=1`, the stand-in run set it). This tests the shipped client and the real key, which the stand-in cannot.
- Who: agent runs the drill and writes the doc; owner publishes (option 1) or approves the sign job (option 2) and runs the Neo part.
- Earliest MET: option 1 the hour after the owner publishes 0.1.6 rc (about 1 h of agent time); option 2 the hour after the owner approves signing of the 0.1.7 draft (the tag push and the approval are the owner's, so it sits at the end of the timeline). Either way not before the owner acts.
- GATE line once true: `GATE G5: MET (real <old> client updated to <new> through <the real feed or the draft assets>, data/ hashes equal, rollback ok, platform <linux|macos|windows>)`.

## 6. G7 Baal-kill unlock detection verified

- Means: `quest.BaalDead` (V `internal/quest/baaldone.go`; the `eve_of_destruction` word per difficulty) reads Done on a hero that really killed Baal and Needed or Started on one that did not; the unlock ladder (auto-equip on Baal in Nightmare, quest auto-start on Baal in Normal) hangs on it. 0.1.6 notes state it unverified (V `docs/releases/0.1.6.md` lines 7 and 33; `docs/diffready.md` line 15 names this exact check).
- Checker expects: `docs/probes/baal-unlock-*.md` holding `^GATE G7: MET`. None exists.
- Produced by, in order of honesty:
  1. Read-only: find a hero save that genuinely killed Baal (the owner's real Diablo II characters, or a lab corpus entry, U whether any exists; the test-character table lists only Paladin and Sorceress clones up to clvl 20, V `docs/probes/test-characters.md`, none noted as a Baal kill). Read the quest word with `quest.BaalDead` through the save reader on a copy; record the raw word. About 1 h of agent time if a save exists.
  2. Without a real save, a live drill on a throwaway hero with the quest flag SET by a ledgered cheat tests the reader only, never the real feat. Label it CHEATED/IMPOSSIBLE (provenance rule) and write `GATE G7: PARTIAL` only; it must not be MET.
  3. Owner alternative: drop the claim. Replace the 0.1.6/0.1.7 notes sentence with "Baal unlock detection is unverified" and remove G7 from `gates.json` (owner decision; the gate then no longer blocks, and the notes keep the U).
- Who: owner supplies a Baal-killed save (or decides option 3); agent reads and writes the doc.
- Earliest MET: tonight if the owner provides a real Baal-killer save today; otherwise never by agent work alone (option 3 is a policy change, not evidence).
- GATE line once true: `GATE G7: MET (real hero <name> killed Baal on <difficulty>, raw word <value>, BaalDead = Done; control hero not killed = <state>)`.

## 7. Not-MET gates at a glance

| gate | evidence file pattern | producer | host and time | earliest MET |
|---|---|---|---|---|
| G1 | `andariel-table-*.md` | `andyrecert.sh drain` then report | worker host, 2 nights of 00:00 to 08:30 | morning 2026-12-12 |
| G2 | `linux-soak-0.1.6-*.md` (all matches) | soak E, then write-up; glob fix | worker host, 8 h from 00:00 | noon 2026-12-11 |
| G3 | `mac-soak-0.1.6-*.md` | read the running M4 soaks | M4, ends about 17:02 | evening 2026-12-10 |
| G4 | `windows-soak-0.1.6-*.md` | `winsoak.sh smoke` (then soak) | owner's PC, 30 min or 8 h | owner fixes ssh, then same day or next morning |
| G5 | `update-drill-*.md` (all matches) | `didle --update` on a real client | any host after publish or sign | after the owner publishes or signs |
| G7 | `baal-unlock-*.md` | read a real Baal-killer save | head box | needs an owner-supplied save or a decision |

## 8. Timeline, tonight to a possible 0.1.7 stable cut (EST, estimates are U)

| when | event |
|---|---|
| 12-10 now to 17:02 | Mac soaks run. Agents: merge gatelines, soakh4, nightv2 and andyrecert branches so tonight's drain and soak E can start from main. Owner: fix the Windows PC ssh, supply a Baal-killer save or decide to drop G7. |
| 12-10 17:02 to 21:00 | Mac verdicts; agent writes `mac-soak-0.1.6-*` (G3). Windows smoke if the PC is up (G4); start the 8 h Windows soak by 22:00 if wanted. |
| 12-10 22:00 to 23:30 | arm the drain (4 Sorceress) and soak E; prerequisites of night plan v2 section 0; pause the scheduled nightly. G7 read if a save exists. |
| 12-11 00:00 to 08:30 | night 1: soak E, 4 Sorceress, Paladin slots from 01:00 on a clean speed reading. |
| 12-11 morning | soak E verdict, G2 write-up and glob fix (G2 MET about noon). Windows soak verdict (G4). Partial G1 table (Paladin may be complete). |
| 12-11 evening | arm night 2: 6 Sorceress slots at 00:00. |
| 12-12 00:00 to 08:30 | night 2. |
| 12-12 morning to noon | G1 table written, `GATE G1: MET` if 8 of 10 per class. All of G1 to G4 and G7 evidence merged to main. |
| 12-12 afternoon | agent: release.json 0.1.7 seq 8 stable, `docs/releases/0.1.7.md`, `tools/didle-release-meta.sh didle-v0.1.7 --dry-run` (promote doc section 3); owner reviews. |
| owner, same day | tag `didle-v0.1.7`, approve `sign`, read the draft assets. Agent runs the G5 real drill on the draft (option 2) and writes `update-drill-real-*` (about 1 h). |
| owner | Mac notarization (`mac-sign`), Publish. Post-publish checks (promote doc section 3 step 9). |
| earliest stable cut | 2026-12-12 late afternoon or evening, if nothing slips; realistic 2026-12-13. Any G1 miss, tripwire or VOID adds a night. |

## 9. What only the owner can do

- Make the Windows PC's ssh reachable and keep it free for the run (G4), and decide smoke only or smoke plus 8 h soak.
- Supply a hero save that really killed Baal, or choose to drop the Baal claim and G7 (G7).
- Accept the parking rule reading of run C and the "4 h plus 8 h stand-in" reading for G2; approve narrowing the G2 and G5 globs in `release/gates.json` (or accept the weaker old-file option).
- Decide the class scope of the stable notes (G1 covers Sorceress and Paladin only).
- Install the rc on the MacBook Neo and run the checklist; confirm the soaked darwin bundle is what ships (G3).
- Publish 0.1.6 rc as a pre-release (needed for G5 option 1), create and push the tag `didle-v0.1.7`, approve the `sign` job, run Mac signing and notarization, read the draft and press Publish, post to testers (V promote doc section 2: agents never push, tag, sign or publish).
- Agree to the 12-11 and 12-12 worker-host nights (the 00:00 to 08:30 window is already the owner's decision, V night plan v2).

## 10. Open items I could not resolve

- Which bundle sha the running Mac soaks use (U), and whether run folders for them are readable from the head box.
- Whether `andyrecert.py`, `andyrecert.sh` and the nightv2 plan are on main before tonight; they exist only in other worktrees (V).
- Whether the shipped binary honors `DIDLE_UPDATE_BASE` without `DIDLE_DEV=1` (U; needed for G5 option 2).
- Whether any Baal-killed save exists in the lab corpus (U).
