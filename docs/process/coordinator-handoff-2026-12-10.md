# Coordinator handoff, 2026-12-10 evening (d.idle autonomous coordinator)

> status: written 18:30 EST 2026-12-10 for a fresh session or the watchdog copy. Distilled from the running log `~/.cache/tick/ready-queue.md` (RQ, outside the repo), `~/.cache/tick/status.sh`, today's memory files, `git log origin/main`, `tools/mergeq.sh list` and the four docs named below. Tags: V = read or run by me at 18:30 EST from the cited source; S = taken from RQ or another doc; U = not re-verified. Classic 1.14d only. Docs only; nothing run live.

> History (2026-12-10). Window text (ADR 0027 as first written; ADR 0037 item 3 moved it to 00:00 to 08:30 unlimited) is superseded 2027-01-01 (owner): the worker host is open all day.

Sources: night runbook `docs/process/night-runbook-2026-12-10.md` (NR); `docs/process/didle-0.1.8-group1-status-2026-12-10.md` (G1S); `docs/process/cut-0.1.7-evidence-collection-2026-12-10.md` (ECOL); `docs/probes/held-integration-2026-12-10.md` (HELD). Memory = `~/.claude/memory/<file>.md`.

## 1. The goal and the owner's standing rules

Goal (S: memory d2-endgame-twist-reveals, d2-standalone-priority, ECOL): ship stable d.idle 0.1.7 (= the 0.1.6 rc contents), then 0.1.8 (Group 1, Go-only fixes), then 0.1.9 (hash-changing Group 2), while the Andariel recertification, the soaks and the standalone-app plan run. Vanilla is the baseline; endgame = meta unlocks beyond vanilla.
1. Keep 4+ agents running; never let the count reach zero; refill from RQ in the same turn (memory keep-building-no-blocking, d2-loop-tick-refill-agents). V: `ListAgents` first every tick.
2. Ask owner decisions as popups at once, never hold them; end every reply with a WAITING ON YOU block (ask-questions-immediately, pending-go-visibility). Owner snooze: none open now.
3. Stable = the rc contents: nothing that changes `go run ./cmd/effcfg --app --check` (must print `bfaf8094fdc6`) merges before the 0.1.7 cut (d2-stable-equals-rc-contents).
4. Release split: 0.1.8 = Group 1 only, 0.1.9 = skill-cap table reorders + opener1 (d2-018-release-split-decisions).
5. the worker host: unlimited runs 00:00 to 08:30 EST, about 8 concurrent, hidden instances only, never i0 (memory d2-worker-window-0000-0830). Per-package tests at nice 19 any hour (memory full-access-worker-2026-12-05).
6. Windows 8 h soak is not a hard gate, a smoke is enough; Linux and macOS 8 h soaks and the Andariel table (8 of 10 per class) stay hard (d2-windows-soak-not-hard-gate).
7. Default to game behaviour when unclear; no skill locks; friction-free is earned (d2-default-to-game-behaviour, d2-no-skill-locks, friction-free-is-earned).
8. No Fable unless the owner asks (no-fable-unless-asked); one Opus reviewer at a time.
9. Implement proven research findings first, verify no regression after (feedback-implement-research-findings-first); fixed kits per level, never gate on drops (d2-gates-never-depend-on-drops).
10. Report times in EST (times-in-est); challenge the owner plainly when you disagree (feedback-challenge-me-when-you-disagree).
11. Never reply to the upstream maintainer; decomp PRs have standing push (see section 7).
12. Tag push, signing approval click and Publish are the owner's (d2-publish-standing-auth).
13. Parked, never raise: Neo tests, M4 notification, questions system, scheduled agent jobs, vault knob (parked-neo-tests-and-m4-notification, d2-questions-system-parked, scheduled-agent-jobs-parked, d2-dont-ask-vault-knob).

## 2. Timeline, EST (V: now is 18:30 on 12-10; steps from NR and RQ)

Run from `~/code/d2lod-wt/nightsh` until agent/nightsh is on a checkout you use (V: #2783 is in `git log origin/main`, so `tools/night.sh` is on main now). Always `--dry` first; `--dry` wins over `--go`.

| When | Step | Command / note |
|---|---|---|
| 18:30 on | tick loop | `~/.cache/tick/status.sh` (queue, CI, disk, load, Mac runs) plus ListAgents plus CronList; disk watch: if `df -h /` free < 120 GB run `go clean -cache` (S: RQ 59) |
| 21:15 | Mac G3 evidence fetch (stand-in is now run F, ends 01:37, so the 21:15 step in RQ 58 is replaced: fetch C now, F after 01:37) | `MAC_LABRUN_HOST=<mac worker> STANDIN_RUN=F tools/macsoak-gate-evidence.sh --fetch` (ECOL 4) |
| 22:00 | PIN | `tools/night.sh pin --dry` then `tools/night.sh pin`. Needs `lastnote=` in tools/macsoak.sh on origin/main (macsoakfix #2772 merged: V `git log` shows it; S: RQ 108), advances `~/code/d2lod-wt/main-night`, checks `effcfg --app --check` = `bfaf8094fdc6`, writes `~/.cache/tick/night-engine-commit.txt`. Refuses when load1/core > 2 (`--force` overrides; load was 39 on 16 cores at 13:00, S) |
| after pin | RE-RUN rcdiff commands on the pinned commit and cite both commits in the soak and recert write-ups (docs/probes/rc-vs-main-engine-diff-2026-12-10.md, S: RQ 81) | then QUEUE the held branches, section 3 |
| after pin | stand-in soak arm | `tools/night.sh soak --dry`, then `tools/night.sh soak --go` (arms linuxsoak5w with WT=main-night; launch.sh waits for 00:00; 8 h run, run dir `~/.cache/linuxsoak5/run-E`) |
| 23:30 | engine FLIP, only when no runs are active | `tools/night.sh flip --dry` then `--go` (= `ln -sfn d2d.line20261209-e882f88b-linuxbuild ~/d2d-lab/fork/bin/d2d.current`; rollback `ln -sfn d2d.rebase-20261208-e1c33aac-linuxbuild d2d.current`). First night run is the live smoke: if it fails to start, roll back (NR) |
| 00:00 | Andariel recert drain | `tools/night.sh drain --dry` then `--go` (= `agentrun.sh andyrecert --ttl 31000 -- tools/provingground/andyrecert.sh drain` with LABFORK, PG_D2D_BIN, PG_DATA, PG_HERO_CORPUS). Refused 00:20 to 08:30: a Sorceress slot needs 490 min, so slots MUST start by 00:20 (S: RQ 79) |
| 01:37 (12-11) | Mac run F ends (started 17:37:29, S: RQ 108) | fetch and write the G3 doc (ECOL 4): `RUN_DATE=2026-12-11 tools/macsoak-gate-evidence.sh ~/.cache/g3prep/final/run-C ~/.cache/g3prep/final/run-F > docs/probes/mac-soak-0.1.6-rc-bound-2026-12-11.md` |
| about 04:07 / 04:17 | M4 Act 2 runs end: 2800 (job 20261210-180707-23c3de-6b99fa) about 04:07; 3800 (20261210-181655-2c2c2a-031efe) and 3801 (20261210-181655-2c2e74-028f2d) about 04:17 (U, 600 wall min caps; S: RQ 121) | check each tick that `/api/playcap/resume` taps keep it unparked (grep resume in bot.log); report hop and Andariel lines |
| 08:15 | Linux G2 stand-in evidence | `RUN_DATE=2026-12-11 tools/linuxsoak-gate-evidence.sh ~/.cache/linuxsoak5/run-E > docs/probes/linux-soak-0.1.6-standin-2026-12-11.md`; check last line is `GATE G2:`; verify `tail -40 .../run-E/out/samples.log` has `stop exit` and 48 of 48; then `tools/agentreap.sh --list` empty (ECOL 3) |
| 08:15 | Andariel table | `python3 -I tools/provingground/andyrecert.py report --ledger <ledger.jsonl> --write docs/probes/andariel-table-e882f88b-2026-12-11.md` (ECOL 2); night 1 likely PARTIAL (about 4 of 10 Sorceress runs), MET about 12-12 (S) |
| after 08:30 | restart nightly timers | `systemctl --user start d2-pg-nightly.timer d2-nightly-race.timer` (stopped 09:54 on 12-10, S: RQ 49) |

Other standing items: sandbox roll plan `docs/process/sandbox-roll-2026-12-10.md` (gates first, nothing touched yet, S: RQ 47); fork rebase check every 2 days, last 2026-12-08 (S: RQ 23); upstream PR #1019 watch (S: RQ 27); duplicate knob `resource.potionTripMinGold` vs `town.potionTripMinGold` still to unify (S: RQ 30).

## 3. Held branches and the queue-after-pin procedure

V: tips from `git rev-parse agent/<name>` and ahead counts vs origin/main at 18:30. Whole-package `internal/bot` is recorded as passing for the rows marked yes (S: RQ 122, hash `bfaf8094fdc6`).

| Order | Branch | Tip (V) | What | Red-before | Whole-package run | Notes |
|---|---|---|---|---|---|---|
| 1 | w-hop | c07df787e | hop row reads live difficulty (cmd/d2bot/task.go:160), Meshif greeting sequence; adds TestQuestStridePerDifficulty | yes, runtime (S: RQ 87, 95) | U (not in RQ 122) | supersedes hoprowfix e02224599 (do not queue it) |
| 2 | w-act4 | 60352fa3c | Act 4 quest words 26/27 swapped; Tyrael portal 566 one-step hop | yes, 5 tests (S: RQ 90) | internal/bot ok (S: RQ 105) | conflicts w-hop in internal/saves/saves_test.go: merge main, keep both tests (V: HELD 1) |
| 3 | w-act3 | 95d94052d | Council roster 345/345/346 data, Durance stairs 386 click | yes (S: RQ 86) | whole internal/bot ok, "Durance stairs" added to plain list (S: RQ 105) | tip includes the one-word fix |
| 4 | w-act3chain then w-gidskip | 48179c6c4, 3bdb99332 (stacked on w-act3) | Flail radius, cube count, wrong-level search error, Ormus/g33; Gidbinn skipped by default (autoStart never) | S: RQ 109, 120 | yes (S: RQ 122) | queue the stack by queuing w-gidskip after w-act3 (it carries w-act3chain); act3.json not hashed |
| 5 | w-act5 | a519a5f01 | Baal walk and waves | 6 tests (S: RQ 92) | internal/boss only (S) | Decrepify NOT done |
| 6 | w-seals | 1d93024aa | seal boss alive handling, ErrSealBossAlive | 3 tests (S: RQ 98) | yes (S: RQ 122) | rule: five seals open and all three seal bosses dead (S: RQ 97); re-check effcfg hash |
| 7 | w-stairs | 64a854fc8 | Summit stairs obj 547 two clicks, ErrStairsShut | 3 tests (S: RQ 96) | U | overlaps internal/boss with w-act5: textually clean (HELD 2) |
| 8 | w-park | 866c409e5 | parked hero queues nothing; hint limit 200 with word-boundary cut | yes (S: RQ 119) | yes (S: RQ 122) | includes parksynth, already on main (trivial merge) |
| 9 | w-tidy1 | 1d4e9570c | Tidy in one press | red-before TestVaultTidyJS (S) | yes (S: RQ 122) | UI/JS only; preflight warned of a missing wireframe field: check |
| 10 | w-baalrestart | 769efe3be | char-select difficulty box for heroes past Baal | 6 of 8 subtests (S: RQ 103) | yes (S: RQ 122) | OWNER-VISIBLE NOTE below |
| 11 | drillrows | 4b28465e8 | questdrill rows (CHEATED, never run); add the baal-restart row JSON from saveedit (#2774) per docs/process/proving-ground.md section 15 | n/a | n/a | test infra, harmless |

Procedure (all from the ops checkout, V: a worktree has no `tools/mergeq.sh`; run `mergeq add` in the background, it takes 2+ minutes, poll `tools/mergeq.sh list`):
1. Only after `tools/night.sh pin` has written night-engine-commit.txt (the held set changes bot code, so the night engine must be recorded first).
2. For each branch in order: `cd ~/code/d2lod-ops && tools/mergeq.sh add agent/<branch> --card <card>`. Wait for merged before the next one when a conflict is listed (w-act4 after w-hop).
3. After each merge `go run ./cmd/effcfg --app --check` must still print `bfaf8094fdc6` (V: preflight does this per branch; the held integration at 18:xx also gave it, HELD 3).
4. BAALRESTART owner-visible note (must appear in the 0.1.8 notes and the queue message): "changes the game start path for heroes past Baal: managed d2d, saved hero, progression byte low 5 bits >= 5 (classic 4), sends the difficulty pick key if not in game after 2 s; Normal Act 1-2 heroes (progression 0) send only Return as before. U: keys r/n/h and the box state name unverified live." (S: RQ 103)
5. Also owed after the pin: TODO fold into w-hop a test that decodes Nightmare/Hell save words (done as c07df787e, S: RQ 95); check w-hop offsets against decomp75 (WHOPCHECK matched, S: RQ 91).
6. Still HELD and NOT to queue: agent/opener1 (76d1cad8a, hash 4a71d1a0e2b3) and agent/andyarms (f04ebcf17, hash 31f25e7f3dc8): 0.1.9 and "until a night reads the arms" (d2-018-release-split-decisions). Not-yet-built cards for Group 1: see G1S section 3 (Decrepify, sealPos, baalprog B3-B7, drill.charselect.box, drillrows2, heldbot, W-DOCS).
7. V: mergeq right now has nothing queued or running; stale failed rows #1895 #1767 #1898 #1971 #1973 #2352 are old, #2684 g2rejudge failed on a tip mismatch (12-10 10:51) and #2673 gateglobs on a release/gates.json conflict (U whether either still matters).

## 4. The 0.1.7 cut state

V: local branch `release/0.1.7-prep` at `d82b5d046` in `~/code/d2lod-wt/cut017` (never pushed, rooted at tag `didle-v0.1.6` = bot `1767faa24`; two commits above the tag: d63c9ff78 gate evidence files from main, d82b5d046 version 0.1.7 / seq 8 / stable / notes). Plan: docs/process/didle-cut-0.1.7-from-rc.md (S: RQ 50); commands: docs/process/cut-0.1.7-commands-2026-12-10.md (S).

Gate state (S: RQ 114 at cutcmds time; ECOL for how to close each):
| Gate | State | Missing |
|---|---|---|
| G1 Andariel table | MISSING | `docs/probes/andariel-table-*.md` from the 00:00 drain; MET needs 10 valid runs per class and 8 kills each, Paladin and Sorceress only. No 7-of-10 rule exists: a 7 writes PARTIAL and needs an owner waiver (ECOL 2). |
| G2 Linux soak | PARTIAL | the rc-bound doc is MET; needs `linux-soak-0.1.6-standin-*.md` from run E (08:15) |
| G3 Mac soak | MISSING in the tag tree | run C done (verdict 1-9 PASS, 17:03:56, S: RQ 97); the doc needs run F (01:37) |
| G4, G6, G7, G8 | MET | G7 note: Baal kill detection is verified on faithful synthetic saves only; restart NOT claimed (S: RQ 106). TODO: in the cut worktree replace lines 25, 38, 91 of `docs/releases/0.1.7-draft.md` ("U: Baal detection not checked...") with "Baal kill detection is verified on game-faithful synthetic saves only; the bot's restart into Nightmare after Baal does not work yet." |
| G5 update drill (real) | MISSING | CIRCULAR: 0.1.6 is still a DRAFT release (V per ECOL 5); the owner must Publish the 0.1.6 rc (pre-release) or waive G5. No G5 generator: the doc `docs/probes/update-drill-real-linux-2026-12-11.md` is hand-written from the owner's pasted output (Neo checklist item 14). Publishing 0.1.6 rc is on the critical path. |

Mechanics (ECOL 0, 6, 7): `tools/didle-gate-check.sh` reads the TAG's own tree, so every evidence doc must be committed on `release/0.1.7-prep` first (generators live only on origin/main: use `git checkout agent/evid017 -- docs/probes/<file>` in cut017). Work evidence in a worktree: `git worktree add ~/code/d2lod-wt/evid017 -b agent/evid017 origin/main`, queue it so main gets the docs too. Final check in cut017: `tools/didle-gate-check.sh didle-v0.1.7` exit 0, `go run ./cmd/effcfg --app --check` = `bfaf8094fdc6`, `tools/didle-release-meta.sh didle-v0.1.7 --dry-run` (channel stable, prerelease false, seq 8). shipdigest (20007b447) is deliberately left out of the cut.

Owner steps (ECOL 7): (1) `git tag didle-v0.1.7 HEAD && git push origin release/0.1.7-prep didle-v0.1.7`; (2) optional `didle-release` dry run; (3) approve the `sign` environment after reading the job summary, Mac notarization is the owner's; (4) read the draft (SHA256SUMS, MANIFEST.json.sig, assets) and press Publish; (5) a normal PR bumping main's release.json to 0.1.7 seq 8 stable plus `docs/releases/0.1.7.md`, post-publish drill, tell testers. Agents never push or tag.

## 5. Owner decisions

Answered today (memory files, all 2026-12-10 unless noted):
- Release split, skill cap table reorder to 0.1.9, Council fix-dead-script-only, andyarms/durielrow on hold (d2-018-release-split-decisions).
- Stable = the rc contents; opener1 and andyarms re-added after the cut (d2-stable-equals-rc-contents).
- Barbarian kit: two one-handers + Frenzy from clvl 24, extended Frenzy after clvl 30, War Cry later meta unlock (RQ 76; d2-018 memory).
- Act 3 to 4 hop automatic on a character's first Mephisto kill only, never while farming; config-hash-changing, held for 0.1.8 (d2-act3-to-4-auto-first-kill). NOTE: not a card in the held list yet (S: RQ 55-56 act34auto/act3portal merged, check).
- Config: dashboard edit beats automation; shipped-digest mismatch blocks a stable tag from 0.1.9 (0.1.8 reports only) (d2-config-consolidation-decisions).
- Windows soak is smoke only; the worker host unlimited 00:00 to 08:30 (memories above); upstream PR #855 does not count toward the one-open-PR rule (d2-pr-855-special); standing push for decomp PRs (d2-decomp-pr-standing-push).
- Hardcore: dial only, feats keep counting at weight 2 (d2-hardcore-dial-and-feats).
- Den of Evil SoloPlay arm drops the 1000-gold condition; Andariel unattended start clvl 18 -> 11 (B09) owner decision (S: RQ 15, 54).
- Class audits: lint first, then 5 audits (RQ 61); park: parked hero runs nothing queued (RQ 116).
- Neo checklist (RQ 110): Tidy must be ONE press (owner wants no preview+confirm: w-tidy1); park banner verified synthetically, owner reports when it occurs; items 11 and 12 the owner reports.

STILL OPEN (ask by popup when relevant; S: RQ 80, G1S 4, RQ 118):
1. 8-of-10 Earned vs Verified labelling and any 7-of-10 fallback / G1 waiver.
2. rc-first or stable-direct for 0.1.8.
3. Radament/Duriel fidelity funding; next class after Paladin/Sorceress; accept cheated Act 4 mechanics runs as mechanics-only.
4. Glossary proposals (#2722): act-done word, seal boss bind, throne wave block set, Rite credit, progression byte, difficulty box, Eve credit (agents may not edit GLOSSARY.md).
5. Gidbinn: skip the leg entirely (decomp78 recommends skip by default; w-gidskip implements it) vs build the guardian kill step. Confirm.
6. Publish 0.1.6 rc (needed for G5) or waive G5; release the baalrestart note; whether the difficulty-box/Baal-exit live probes run in the night window.
7. Whether to stop the watchdog copy (section 8) and the orphan 0.1.4 engine pid 68134 on the M4 (waits for the owner to stop it, S: RQ 39).
8. Cloudflare cleanup; Rent clean Windows/Linux VMs (moot after the smoke-only decision) (S: RQ 16-17).
9. Skill-cap fixes per class (Assassin/Druid/Barbarian/Necromancer audits): Necro default `necromancer_summoner_normal30` (SME), Barbarian cards order BA1, BA2, BA5, BA3, BA4/BA8 (RQ 68, 71).

## 6. Machines and gotchas learned today

- the worker host (16 cores, ~62 GB): heavy window 00:00 to 08:30; nightly timers stopped until after 08:30. Disk dropped 292 to 179 GB free on 12-10 (go build cache); `go clean -cache` when free < 120 GB (S: RQ 59). Never `find /`. Run mergeq from `~/code/d2lod-ops`, not from a worktree (6 branches silently unqueued on 12-10, S: RQ 42).
- Mac M4 (the Mac worker (labrun), jobs via `labmac`): one job per worktree on the mirror (use one worktree per row, S: RQ 121). macsoak lastnote bug fixed in #2772 (main was broken since 642acb2c7: a soak armed from an older WT fails). playcap resume tap #2780 (d2scenario POSTs `/api/playcap/resume` every `D2SCEN_PLAYCAP_RESUME_S` virtual s, default 600). Run C verdicts PASS; run F is the stand-in; orphan 0.1.4 engine pid 68134 awaits the owner. Cancel jobs only with `labmac cancel` (logs kept).
- Windows box: ssh user is in the owner memory (S: memory full-access-worker, user brief); sshd was down, the Windows smoke needs it (d2-windows-soak-not-hard-gate).
- The classifier denies are final: if the auto-mode classifier denies a force-push or similar, report and stop, do not work around (S: d2-decomp-pr-standing-push). Never raw-kill pids: use `tools/agentreap.sh <name>` and `agentrun.sh`, never pkill/killall (AGENTS.md).
- Soak launcher: default WT `soakh4` is gone: always `WT=$HOME/code/d2lod-wt/main-night`; `tools/night.sh soak` enforces it. In the drain export line set LABFORK on its own line first (a single `export` expands empty, S: RQ 57). Linux soak also runs tools/macsoak.sh.
- Hash facts: `D2BOT_RUN=x go run ./cmd/effcfg --app` prints a different hash (97f090d74ef5): always check with a clean env (S: d2-config-consolidation-decisions). Engine-diff since rc: cfgorder and placerwire could affect the Andariel run, others post-kill only (S: RQ 81, 83).
- Card ids: pick ids unique across ALL worktrees (V: 46700 is free as of 18:30; `ls ~/code/d2lod-wt/*/backlog/tasks | grep task-<id>`).
- Merge: `mergeq add` can take 2+ minutes; background it. Whole-package `go test` only on the worker host via labrun.

## 7. Agent rules

- No Fable unless the owner asks. Today the owner asked twice for standalone-app plans: plan 1 merged (#2784, `docs/research/` standalone plan, TASK-46100, V in git log), plan 2 (native UI) in progress (S: brief; not found in the log yet, U).
- One-open-PR rule: waived for upstream #855 (d2-pr-855-special). Standing push for decomp PRs and CodeRabbit remediation (d2-decomp-pr-standing-push). V: upstream PR #1034 (Fire Hit to-hit, psi29a/d2decomped) is MERGED (mergedAt 2026-12-10T21:55:25Z); the RQ 62 watch (agent a102dd4a73da5372c) can be removed from the tick list. Never reply to, mention or ping the maintainer; no private paths/hostnames in pushed text; commits as the owner's noreply identity plus `Agent: Claude Code`; force pushes with `--force-with-lease` only on our own PR branch.
- Keep 4+ agents running (section 1). Group 1 work remaining and lane order: `python3 tools/backlog/plan.py --lane next` (S: memory d2-loop-tick-refill-agents).
- Agents: one PR family per agent, own worktree `agent/<name>`, hand-written card with `owns:`, `tools/preflight-local.sh`, queue from the ops checkout, never push, never `--no-verify`, never `git stash` (AGENTS.md).
- Never touch the primary ops checkout branch: use `git worktree add ~/code/d2lod-wt/<name>-ops` (AGENTS.private.md 2026-12-08 note).

## 8. The watchdog copy

S: the watchdog (the watchdog hook, timer `d2-coordinator-watchdog.timer` every 5 min on the worker host; alert at 40 min stale, resume at 60 min, once per 3 h; its log under the coordinator state dir) started a copy at 15:23:56 EST, id `ffe10862` ("coordinator watchdog tick-restore"). V: watchdog.log shows `resume rc=0 ... started a copy as ffe10862`. RQ's first line calls the copy [5bc0a0], the brief says ffe10862: U which id is current; `claude agents` lists them. V: the coordinator state file still names the ORIGINAL session `81e729fd` (full id in the state file), so the heartbeat resume would target the wrong one if the original dies: update the file if the copy is to be the active coordinator.
It was messaged twice and has not answered (S: RQ 97). What to do:
1. Read-only first: `claude logs ffe10862` and `claude agents` to see if it is alive and what it did.
2. RQ's rule: the copy owns the night steps; the original must not launch night steps or duplicate agents. Whichever session reads this, EXACTLY ONE session runs the 22:00 / 23:30 / 00:00 steps. Before any step, `tools/night.sh status` and `tools/agentreap.sh --list` show whether the other session already armed (linuxsoak5w, andyrecert registered = already done).
3. If the copy is dead or silent after the 22:00 pin time, the current session takes over and states it in one line; do not wait on it.
4. Stopping it (`claude stop ffe10862`) is an owner question: ask by popup once (open item 7), do not stop it unasked.
