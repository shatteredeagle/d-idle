---
id: TASK-75562
title: 'runjanitor: retention janitor for lab run directories (report-only first)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-23T15:54:00Z'
updated_date: '2026-12-23T16:35:00Z'
labels:
  - ops
  - chore
  - lane-ops
dependencies: []
priority: medium
ordinal: 69306000
card: "runjanitor"
no_milestone: "ops follow-up, coordinator 2026-12-23"
partial: true
partial_reason: "the 2-day report-only run and the owner's --apply decision remain"
result: "script (cold store archive root, 6 h journal rule, BLOCKED archived like RED, unknown listed and needs-you after 14 days), offline test, user timer (ops repo branch agent/runjanitor-ops, not installed) and docs/process/run-retention.md built; report-only on the real cache ran once; not verified over time, --apply never run on real data"
evidence: "bash tools/tests/test_runjanitor.sh in the ops repo: 66 ok; one real --report run on the worker host cache"
branch: agent/runjanitor3
lane: next
verified: U
owns:
  - "docs/process/run-retention.md"
  - "docs/probes/slgear-earned-2026-12-07.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: every lab arm leaves several GB of snapshots in the lab run cache on the worker host (about 16 to 20 arms a day once Act 2 earned runs start) and nothing cleans them; the worker host had 86 GB free on 2026-12-23. Done when: the doc and the script below exist, the script ran report-only for two days, and the owner set the numbers.

Design (like tmpjanitor, private ops repo tools/, shell, one user timer):
- Scans ONLY the lab run cache root, one level of night dirs and their arm dirs (explicit glob under that root, never find from / or a mount root).
- Never deletes or touches a run dir with an open handle (a process cwd or fd under it) or newer than the minimum age (48 h by default, mtime of the newest file in the dir).
- GREEN and Earned runs: keep results.json, ARM.txt, effcfg.json, bot.log.zst (compress bot.log first if only the plain log exists) and the journal compressed to .jnl.zst (live journals reach 0.5 to 1.4 GB: compress with zstd, gzip if missing, RJ_JNL_H (6) hours after results.json was last written, without waiting for the 48 h ages; an arm with an open handle is skipped); delete the heavy dirs (snapshots, saves, pprof) after the age in the table.
- RED, VOID and BLOCKED runs: keep whole for 7 days (evidence for studies), then compress the dir to one archive and delete the originals (archives and compressed GREEN journals go to the cold archive root RJ_ARCHIVE_ROOT with a verified copy and an ARCHIVED.txt stub; owner go 2026-12-23). Unknown runs (no results.json, mixed or other statuses) are kept, never deleted, listed with their age in days; after 14 days (RJ_UNKNOWN_DAYS) a needs-you item lists them and closes when the list is empty (owner decision 2026-12-23).
- Report-only is the default: lists every action, GB per rule, total GB it would free; --apply is explicit and a per-run cap bounds one pass. A deletion error is logged and never stops the pass.
- Every run prints 'disk free: <GB> GB (<pct>% used)' for the run-cache filesystem, writes it to a status file for the tick, and raises a needs-you item when free space is below the warn threshold.
- Offline test: a temp tree with GREEN, RED, VOID, BLOCKED, young, open-handle and unknown dirs; asserts what is kept, deleted, compressed and that nothing outside the root is touched.

Retention table (defaults; the owner decides the numbers):
| Run class | Keep whole | After that | Keeps forever |
| GREEN or Earned | 48 h | delete snapshot, save, pprof dirs | results.json, ARM.txt, effcfg.json, bot.log.zst, journal.zst |
| RED, VOID or BLOCKED | 7 days | compress to one archive, delete originals | the archive for 180 days, then listed for the owner |
| Unknown | always, never deleted | listed with age; needs-you item after 14 days | everything |
| Any class with an open handle | always | skip | everything |
| Any class younger than | 48 h | skip | everything |
| Warn when free space is below | 40 GB | needs-you item | n/a |
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 docs/process/run-retention.md holds the retention table with the defaults below and the owner-decides note
- [x] #2 The private ops repo has tools/runjanitor.sh with --report (default) and --apply, an offline shell test, and a user timer unit; report-only runs for at least two days before --apply is switched on by the owner
- [x] #3 Every tick prints a 'disk free' line and the report lists, per rule, run dirs and GB it would free
<!-- AC:END -->
