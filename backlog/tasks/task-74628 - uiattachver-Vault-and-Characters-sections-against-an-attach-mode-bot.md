---
id: TASK-74628
title: 'uiattachver: Vault and Characters sections against an attach-mode bot'
status: To Do
assignee:
  - credit-runner
created_date: '2026-12-16T16:49:00Z'
labels:
  - watch
  - probe
  - lane-ui
milestone: m-19
dependencies: []
priority: low
ordinal: 68874000
card: "uiattachver"
lane: next
verified: U
controls: TODO
owns:
  - "docs/probes/ui-attach-vault-2026-12-16.md"
exclusive: []
contracts: []
lane_note: "bclean-todo1 2026-12-20: kept To Do. Waits for attach404 (TASK-74622, Verify); needs a live instance and the lab Mac."
branch: agent/uiattachver
partial: true
partial_reason: "wire routes answered 200 on a live --watch bot (V); no UI window, no true --attach bot (U)"
result: 'wire check only: vault, characters, notify answered 200 against a live bot; UI render not seen, not verified live. docs/probes/ui-attach-vault-2026-12-16.md'
evidence: 'curl of /api/config, /api/vault, /api/characters, /api/notify on 2026-12-31, note in docs/probes/ui-attach-vault-2026-12-16.md'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: ui-rc row 19; depends on attach404 (api lane) and its fix. Needs a live instance and the lab Mac, asked through the coordinator.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Vault and Characters sections shown (or their error state recorded) against an --attach bot after the 404 fix, tagged V or U
<!-- AC:END -->
