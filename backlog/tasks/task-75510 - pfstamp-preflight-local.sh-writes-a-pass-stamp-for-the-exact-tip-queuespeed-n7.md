---
id: TASK-75510
title: 'pfstamp: preflight-local.sh writes a pass stamp for the exact tip (queuespeed n7)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-23T06:24:00Z'
labels:
  - ops
  - chore
  - lane-ops
dependencies: []
priority: medium
ordinal: 69283000
card: "pfstamp"
no_milestone: "queuespeed n7, coordinator 2026-12-23"
partial: true
partial_reason: "card only: work not started"
result: "not started: card only"
branch: agent/pfstamp
lane: next
verified: U
owns:
  - "tools/preflight-local.sh"
  - "tools/preflight_local_test.sh"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: ops-repo mergeq add can refuse an agent branch with no local preflight pass for its tip (queuespeed n7, default off); the pass has to come from preflight-local.sh. Proposed text, after echo preflight-local: clean: if [ -z "$(git status --porcelain --untracked-files=no)" ]; then d=$(git rev-parse --path-format=absolute --git-common-dir)/preflight-local-pass; h=$(git rev-parse HEAD); mkdir -p "$d" && printf 'sha=%s\nbase=%s\ntime=%s\n' "$h" "$(git rev-parse -q --verify "$base^{commit}" || echo none)" "$(date +%s)" >"$d/$h"; fi
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 after the clean line, tools/preflight-local.sh writes <git-common-dir>/preflight-local-pass/<HEAD sha> with sha=, base=, time= lines, only when the worktree is clean; a failed or dirty run writes nothing; shell test covers all three
- [ ] #2 the stamp format matches the ops repo n7 reader (docs/process/merging-speed.md, ops repo, section n7); the ops flag MERGEQ_REQUIRE_LOCAL_PF stays OFF until this merges
<!-- AC:END -->
