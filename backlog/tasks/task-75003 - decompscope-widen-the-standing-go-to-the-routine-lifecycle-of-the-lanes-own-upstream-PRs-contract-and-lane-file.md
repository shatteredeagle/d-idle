---
id: TASK-75003
title: >-
  decompscope: widen the standing go to the routine lifecycle of the lane's own
  upstream PRs (contract and lane file)
status: Done
assignee:
  - credit-runner
created_date: '2026-12-17T23:44:00Z'
updated_date: '2026-12-18T00:16:00Z'
labels:
  - docs
  - chore
  - lane-decomp
dependencies: []
priority: medium
ordinal: 68989000
card: "decompscope"
no_milestone: "decomp standing mode, owner decision 2026-12-17"
branch: agent/decompscope
lane: now
verified: U
result: "contract and lane file carry the widened standing go and the independence rules; docs only; scope as relayed by the coordinator (owner words 2026-12-17 18:05), decisions.md line owed by the coordinator"
evidence: "docs/contracts/upstream-pr.md standing-go requirement; lanes/decomp/CLAUDE.md Independence section; tools/preflight-local.sh"
owns:
  - "docs/contracts/upstream-pr.md"
  - "lanes/decomp/CLAUDE.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: owner 2026-12-17 18:05 as relayed by the coordinator ('the decomp lane needs to be more independent'). The owner's own confirmation reached me by popup only for single actions (open #1143, edit #1142); this text records the relayed scope and names its source. Done when: text on branch; the coordinator adds the decisions.md line.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 contract and lane file state the widened standing go (open, edit title/description, push fixes to the PR branches on the owner's fork, fix and reply to CodeRabbit, update packs and posted lines) and what stays out (human replies, close/merge/reopen, new issues, other repos)
- [x] #2 lane file: the lead queues its own docs-only branches through tools/ops.sh run mergeq.sh add, polls its PRs every 30 minutes and decides routine items itself; reports only PR opened/closed/merged, a human comment, a blocked action, an owner decision, a daily summary
<!-- AC:END -->
